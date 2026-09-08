package billing

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSignatureRoundTripAndRejections(t *testing.T) {
	c := New("sk_test", "whsec_x", "price_1")
	body := []byte(`{"id":"evt_1"}`)
	now := time.Now()

	if err := c.VerifySignature(body, Sign("whsec_x", body, now), now); err != nil {
		t.Fatalf("a correctly signed body must pass: %v", err)
	}
	bad := strings.Replace(Sign("whsec_x", body, now), "v1=", "v1=0", 1)
	if err := c.VerifySignature(body, bad, now); err == nil {
		t.Fatal("a tampered signature must fail")
	}
	if err := c.VerifySignature(body, Sign("whsec_other", body, now), now); err == nil {
		t.Fatal("a signature with another secret must fail")
	}
	if err := c.VerifySignature(body, Sign("whsec_x", body, now.Add(-10*time.Minute)), now); err == nil {
		t.Fatal("a timestamp older than five minutes must fail, or a captured event replays forever")
	}
	if err := c.VerifySignature(body, "garbage", now); err == nil {
		t.Fatal("a malformed header must fail")
	}
}

func TestCheckoutBuildsTheSessionAndReturnsItsURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/checkout/sessions" || r.Header.Get("Authorization") != "Bearer sk_test" {
			t.Errorf("bad request: %s %s auth=%q", r.Method, r.URL.Path, r.Header.Get("Authorization"))
		}
		r.ParseForm()
		want := map[string]string{
			"mode": "subscription", "line_items[0][price]": "price_1", "line_items[0][quantity]": "1",
			"success_url": "https://app.example/app?paid=1", "cancel_url": "https://app.example/app/billing",
			"client_reference_id": "42", "subscription_data[metadata][user_id]": "42", "customer_email": "a@b.co",
		}
		for k, v := range want {
			if got := r.Form.Get(k); got != v {
				t.Errorf("form %s = %q, want %q", k, got, v)
			}
		}
		fmt.Fprint(w, `{"id":"cs_1","url":"https://checkout.stripe.com/c/pay/cs_1"}`)
	}))
	defer srv.Close()
	c := New("sk_test", "whsec_x", "price_1")
	c.BaseURL = srv.URL
	url, err := c.CheckoutURL(context.Background(), CheckoutParams{
		UserID: 42, Email: "a@b.co", SuccessURL: "https://app.example/app?paid=1", CancelURL: "https://app.example/app/billing",
	})
	if err != nil || url != "https://checkout.stripe.com/c/pay/cs_1" {
		t.Fatalf("checkout: %q %v", url, err)
	}
}

func TestCheckoutReusesAnExistingCustomer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.Form.Get("customer") != "cus_9" || r.Form.Get("customer_email") != "" {
			t.Errorf("a returning customer is named by id, not email: %v", r.Form)
		}
		fmt.Fprint(w, `{"url":"https://checkout.stripe.com/c/pay/cs_2"}`)
	}))
	defer srv.Close()
	c := New("sk_test", "whsec_x", "price_1")
	c.BaseURL = srv.URL
	if _, err := c.CheckoutURL(context.Background(), CheckoutParams{UserID: 42, Email: "a@b.co", CustomerID: "cus_9", SuccessURL: "s", CancelURL: "c"}); err != nil {
		t.Fatal(err)
	}
}

func TestPortalReturnsItsURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.URL.Path != "/v1/billing_portal/sessions" || r.Form.Get("customer") != "cus_1" || r.Form.Get("return_url") != "https://app.example/app/billing" {
			t.Errorf("bad request: %s %v", r.URL.Path, r.Form)
		}
		fmt.Fprint(w, `{"url":"https://billing.stripe.com/p/session/1"}`)
	}))
	defer srv.Close()
	c := New("sk_test", "whsec_x", "price_1")
	c.BaseURL = srv.URL
	url, err := c.PortalURL(context.Background(), "cus_1", "https://app.example/app/billing")
	if err != nil || url != "https://billing.stripe.com/p/session/1" {
		t.Fatalf("portal: %q %v", url, err)
	}
}

func TestStripeErrorsSurfaceWithoutTheKey(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(402)
		fmt.Fprint(w, `{"error":{"message":"Your card was declined."}}`)
	}))
	defer srv.Close()
	c := New("sk_test_secret", "whsec_x", "price_1")
	c.BaseURL = srv.URL
	_, err := c.PortalURL(context.Background(), "cus_1", "r")
	if err == nil || !strings.Contains(err.Error(), "402") || strings.Contains(err.Error(), "sk_test_secret") {
		t.Fatalf("status reported, key never: %v", err)
	}
}

func TestParseEventReadsWhatTheWebhookNeeds(t *testing.T) {
	sub := []byte(`{"id":"evt_2","type":"customer.subscription.updated","data":{"object":{
		"id":"sub_1","customer":"cus_1","status":"past_due","current_period_end":1760000000,
		"cancel_at_period_end":true,"metadata":{"user_id":"42"}}}}`)
	ev, err := ParseEvent(sub)
	if err != nil || ev.ID != "evt_2" || ev.Type != "customer.subscription.updated" || ev.Subscription == nil {
		t.Fatalf("subscription event: %+v %v", ev, err)
	}
	s := ev.Subscription
	if s.ID != "sub_1" || s.Customer != "cus_1" || s.Status != "past_due" || s.UserID != 42 || !s.CancelAtPeriodEnd || s.PeriodEnd.Unix() != 1760000000 {
		t.Fatalf("subscription fields: %+v", s)
	}

	checkout := []byte(`{"id":"evt_3","type":"checkout.session.completed","data":{"object":{"customer":"cus_1","subscription":"sub_1","client_reference_id":"42"}}}`)
	ev, err = ParseEvent(checkout)
	if err != nil || ev.Checkout == nil || ev.Checkout.Customer != "cus_1" || ev.Checkout.Subscription != "sub_1" || ev.Checkout.UserID != 42 {
		t.Fatalf("checkout event: %+v %v", ev, err)
	}

	// Events we do not act on still parse, so they can be acknowledged.
	ev, err = ParseEvent([]byte(`{"id":"evt_4","type":"invoice.paid","data":{"object":{}}}`))
	if err != nil || ev.Subscription != nil || ev.Checkout != nil {
		t.Fatalf("unrelated event: %+v %v", ev, err)
	}
	if _, err := ParseEvent([]byte(`not json`)); err == nil {
		t.Fatal("garbage must not parse")
	}
}

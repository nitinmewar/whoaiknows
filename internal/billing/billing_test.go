package billing

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

var secret = "whsec_" + base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))

func TestSignatureAcceptsBothKeySchemesAndRejectsTheRest(t *testing.T) {
	c := New("tok", secret, "prod", "")
	body := []byte(`{"type":"subscription.active","data":{}}`)
	now := time.Now()
	ts := fmt.Sprint(now.Unix())

	if err := c.VerifySignature(body, "msg_1", ts, Sign(secret, "msg_1", now, body), now); err != nil {
		t.Fatalf("standard scheme: %v", err)
	}
	if err := c.VerifySignature(body, "msg_1", ts, SignLegacy(secret, "msg_1", now, body), now); err != nil {
		t.Fatalf("legacy scheme (secrets before 2026-09-08): %v", err)
	}
	// Several signatures during a rotation: one match is enough.
	if err := c.VerifySignature(body, "msg_1", ts, "v1,AAAA "+Sign(secret, "msg_1", now, body), now); err != nil {
		t.Fatalf("rotation: %v", err)
	}
	other := "whsec_" + base64.StdEncoding.EncodeToString([]byte("another-secret-another-secret-xx"))
	if err := c.VerifySignature(body, "msg_1", ts, Sign(other, "msg_1", now, body), now); err == nil {
		t.Fatal("wrong secret must fail")
	}
	if err := c.VerifySignature(body, "msg_2", ts, Sign(secret, "msg_1", now, body), now); err == nil {
		t.Fatal("the id is part of what is signed")
	}
	old := now.Add(-10 * time.Minute)
	if err := c.VerifySignature(body, "msg_1", fmt.Sprint(old.Unix()), Sign(secret, "msg_1", old, body), now); err == nil {
		t.Fatal("an old timestamp must fail")
	}
	if err := c.VerifySignature(body, "", ts, Sign(secret, "", now, body), now); err == nil {
		t.Fatal("a missing id must fail")
	}
	if err := c.VerifySignature(body, "msg_1", "yesterday", "v1,x", now); err == nil {
		t.Fatal("malformed timestamp must fail")
	}
}

func TestAnEmptySecretRefusesEveryWebhook(t *testing.T) {
	c := New("tok", "", "prod", "")
	body := []byte(`{"type":"subscription.active","data":{}}`)
	now := time.Now()
	ts := fmt.Sprint(now.Unix())
	if err := c.VerifySignature(body, "msg_1", ts, Sign("", "msg_1", now, body), now); err == nil {
		t.Fatal("an unset secret must not verify")
	}
}

// fakePolar records the last JSON body and path and answers with reply.
func fakePolar(t *testing.T, reply string, status int) (*httptest.Server, *map[string]any, *http.Header) {
	t.Helper()
	last := map[string]any{}
	hdr := http.Header{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		json.Unmarshal(raw, &last)
		last["path"] = r.URL.Path
		for k, v := range r.Header {
			hdr[k] = v
		}
		w.WriteHeader(status)
		fmt.Fprint(w, reply)
	}))
	t.Cleanup(srv.Close)
	return srv, &last, &hdr
}

func TestCheckoutPostsTheProductAndOurUserId(t *testing.T) {
	srv, last, hdr := fakePolar(t, `{"id":"chk","url":"https://polar.example/checkout/abc","status":"open"}`, 201)
	c := New("polar_oat_tok", secret, "prod-uuid", srv.URL)
	url, err := c.CheckoutURL(t.Context(), CheckoutParams{UserID: 42, Email: "a@b.co", Plan: Default, SuccessURL: "https://app/ok", ReturnURL: "https://app/back"})
	if err != nil || url != "https://polar.example/checkout/abc" {
		t.Fatalf("%q %v", url, err)
	}
	l := *last
	products, _ := l["products"].([]any)
	if l["path"] != "/v1/checkouts/" || len(products) != 1 || products[0] != "prod-uuid" || l["external_customer_id"] != "42" ||
		l["customer_email"] != "a@b.co" || l["success_url"] != "https://app/ok" || l["return_url"] != "https://app/back" {
		t.Fatalf("request: %v", l)
	}
	if hdr.Get("Authorization") != "Bearer polar_oat_tok" || !strings.HasPrefix(hdr.Get("Content-Type"), "application/json") {
		t.Fatalf("headers: %v", *hdr)
	}
}

func TestPortalUsesTheExternalCustomerId(t *testing.T) {
	srv, last, _ := fakePolar(t, `{"customer_portal_url":"https://polar.example/portal/xyz","token":"t"}`, 201)
	c := New("tok", secret, "prod", srv.URL)
	url, err := c.PortalURL(t.Context(), 42, "https://app/billing")
	if err != nil || url != "https://polar.example/portal/xyz" {
		t.Fatalf("%q %v", url, err)
	}
	if l := *last; l["path"] != "/v1/customer-sessions/" || l["external_customer_id"] != "42" || l["return_url"] != "https://app/billing" {
		t.Fatalf("request: %v", l)
	}
}

func TestPolarErrorsSurfaceWithoutTheToken(t *testing.T) {
	srv, _, _ := fakePolar(t, `{"detail":[{"loc":["body","products"],"msg":"products: field required"}]}`, 422)
	c := New("polar_oat_SECRET", secret, "prod", srv.URL)
	_, err := c.CheckoutURL(t.Context(), CheckoutParams{UserID: 1, Plan: Default})
	if err == nil || !strings.Contains(err.Error(), "products: field required") || strings.Contains(err.Error(), "SECRET") {
		t.Fatalf("%v", err)
	}
	srv2, _, _ := fakePolar(t, `{"detail":"Customer not found"}`, 404)
	c.BaseURL = srv2.URL
	if _, err := c.PortalURL(t.Context(), 1, ""); err == nil || !strings.Contains(err.Error(), "Customer not found") {
		t.Fatalf("%v", err)
	}
}

func TestParseEventReadsWhatTheWebhookNeeds(t *testing.T) {
	body := `{"type":"subscription.active","timestamp":"2026-09-09T10:00:00Z","api_version":"2026-04","data":{
		"id":"sub_1","status":"active","current_period_end":"2026-10-09T10:00:00Z","cancel_at_period_end":true,
		"customer_id":"cus_1","customer":{"id":"cus_1","email":"a@b.co","external_id":"42"},"product_id":"prod","metadata":{}}}`
	ev, err := ParseEvent([]byte(body))
	if err != nil || ev.Type != "subscription.active" || ev.Subscription == nil {
		t.Fatalf("%+v %v", ev, err)
	}
	s := ev.Subscription
	if s.ID != "sub_1" || s.CustomerID != "cus_1" || s.Status != "active" || !s.CancelAtPeriodEnd || s.UserID != 42 ||
		s.PeriodEnd.Format(time.RFC3339) != "2026-10-09T10:00:00Z" {
		t.Fatalf("%+v", s)
	}
	// Other events parse to a type and nothing else.
	ev, err = ParseEvent([]byte(`{"type":"order.created","data":{"id":"ord_1"}}`))
	if err != nil || ev.Type != "order.created" || ev.Subscription != nil {
		t.Fatalf("%+v %v", ev, err)
	}
	if _, err := ParseEvent([]byte(`{"data":{}}`)); err == nil {
		t.Fatal("an event without a type is malformed")
	}
	for in, want := range map[string]string{"active": "active", "trialing": "active", "past_due": "past_due", "canceled": "canceled", "unpaid": "canceled", "paused": "canceled", "incomplete": "", "incomplete_expired": ""} {
		if got := PlanStatus(in); got != want {
			t.Fatalf("PlanStatus(%s) = %q, want %q", in, got, want)
		}
	}
}

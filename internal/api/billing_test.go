package api

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"geo/internal/auth"
	"geo/internal/billing"
)

// fakeStripe answers the two session calls and records the last form.
func fakeStripe(t *testing.T) (*httptest.Server, *map[string]string) {
	t.Helper()
	last := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		for k := range r.Form {
			last[k] = r.Form.Get(k)
		}
		last["path"] = r.URL.Path
		fmt.Fprint(w, `{"url":"https://stripe.example/session"}`)
	}))
	t.Cleanup(srv.Close)
	return srv, &last
}

func signedIn(t *testing.T, s *Server, srv *httptest.Server, email string) *client {
	t.Helper()
	c := newClient(t, srv)
	s.DB.CreateUser(context.Background(), email, auth.HashPassword("rightpassword"))
	c.post("/api/auth/login", map[string]string{"email": email, "password": "rightpassword"}, true)
	return c
}

func (c *client) webhook(body []byte, sig string) (int, map[string]any) {
	req, _ := http.NewRequest("POST", c.url+"/api/stripe/webhook", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Stripe-Signature", sig)
	return c.do(req)
}

func TestCheckoutSendsTheUserToStripeWithTheirId(t *testing.T) {
	s, srv := testServer(t)
	stripe, last := fakeStripe(t)
	s.Billing = billing.New("sk_test", "whsec_x", "price_1")
	s.Billing.BaseURL = stripe.URL
	c := signedIn(t, s, srv, "a@b.co")

	st, out := c.post("/api/billing/checkout", nil, true)
	if st != 200 || out["url"] != "https://stripe.example/session" {
		t.Fatalf("checkout: %d %v", st, out)
	}
	u := mustUser(t, s, "a@b.co")
	if (*last)["path"] != "/v1/checkout/sessions" || (*last)["client_reference_id"] != fmt.Sprint(u.ID) || (*last)["customer_email"] != "a@b.co" {
		t.Fatalf("session request: %v", *last)
	}
	if !strings.HasPrefix((*last)["success_url"], s.BaseURL) || !strings.HasPrefix((*last)["cancel_url"], s.BaseURL) {
		t.Fatalf("return urls must point at us: %v", *last)
	}
}

func TestPortalNeedsACustomerAndBillingNeedsConfig(t *testing.T) {
	s, srv := testServer(t)
	c := signedIn(t, s, srv, "a@b.co")

	// Not configured: a plain answer, not a crash, so dev environments run.
	if st, out := c.post("/api/billing/checkout", nil, true); st != 503 || out["error"] == nil {
		t.Fatalf("unconfigured checkout: %d %v", st, out)
	}

	stripe, _ := fakeStripe(t)
	s.Billing = billing.New("sk_test", "whsec_x", "price_1")
	s.Billing.BaseURL = stripe.URL
	if st, _ := c.post("/api/billing/portal", nil, true); st != 409 {
		t.Fatalf("portal without a customer: %d", st)
	}
	u := mustUser(t, s, "a@b.co")
	s.DB.Exec(context.Background(), `UPDATE users SET stripe_customer_id = 'cus_1' WHERE id = $1`, u.ID)
	if st, out := c.post("/api/billing/portal", nil, true); st != 200 || out["url"] == nil {
		t.Fatalf("portal: %d %v", st, out)
	}
	if st, _ := newClient(t, srv).post("/api/billing/checkout", nil, true); st != 401 {
		t.Fatalf("anonymous checkout: %d", st)
	}
}

func TestWebhookAppliesSubscriptionStateOnce(t *testing.T) {
	s, srv := testServer(t)
	s.Billing = billing.New("sk_test", "whsec_x", "price_1")
	c := newClient(t, srv)
	ctx := context.Background()
	u, _ := s.DB.CreateUser(ctx, "a@b.co", "")

	sub := func(id, status string, cancel bool) []byte {
		return []byte(fmt.Sprintf(`{"id":%q,"type":"customer.subscription.updated","data":{"object":{
			"id":"sub_1","customer":"cus_1","status":%q,"current_period_end":1760000000,
			"cancel_at_period_end":%v,"metadata":{"user_id":"%d"}}}}`, id, status, cancel, u.ID))
	}
	sign := func(body []byte) string { return billing.Sign("whsec_x", body, time.Now()) }

	// A bad signature writes nothing.
	if st, _ := c.webhook(sub("evt_1", "active", false), "t=1,v1=bad"); st != 400 {
		t.Fatalf("bad signature: %d", st)
	}
	if got := mustUser(t, s, "a@b.co"); got.PlanStatus != "none" {
		t.Fatalf("unsigned event must not change the plan: %s", got.PlanStatus)
	}

	// A signed one activates the plan and records the ids.
	body := sub("evt_1", "active", false)
	if st, _ := c.webhook(body, sign(body)); st != 200 {
		t.Fatalf("signed event: %d", st)
	}
	got := mustUser(t, s, "a@b.co")
	if got.PlanStatus != "active" || got.StripeCustomerID != "cus_1" || got.StripeSubID != "sub_1" || got.PeriodEnd == nil || got.PeriodEnd.Unix() != 1760000000 || got.CancelAtPeriodEnd {
		t.Fatalf("plan after activation: %+v", got)
	}

	// The same event id again is acknowledged and changes nothing, even if
	// its content differs: Stripe redelivers, and a replay must not win.
	replay := sub("evt_1", "canceled", true)
	if st, _ := c.webhook(replay, sign(replay)); st != 200 {
		t.Fatalf("replay: %d", st)
	}
	if got := mustUser(t, s, "a@b.co"); got.PlanStatus != "active" {
		t.Fatalf("a replayed id must not apply: %s", got.PlanStatus)
	}

	// Cancelling at period end keeps access until then; past_due keeps it too.
	body = sub("evt_2", "active", true)
	c.webhook(body, sign(body))
	if got := mustUser(t, s, "a@b.co"); got.PlanStatus != "active" || !got.CancelAtPeriodEnd {
		t.Fatalf("cancel at period end: %+v", got)
	}
	body = sub("evt_3", "past_due", false)
	c.webhook(body, sign(body))
	if got := mustUser(t, s, "a@b.co"); got.PlanStatus != "past_due" || !got.Paid() {
		t.Fatalf("past_due keeps access: %+v", got)
	}

	// Deleted ends it.
	del := []byte(fmt.Sprintf(`{"id":"evt_4","type":"customer.subscription.deleted","data":{"object":{"id":"sub_1","customer":"cus_1","status":"canceled","metadata":{"user_id":"%d"}}}}`, u.ID))
	c.webhook(del, sign(del))
	if got := mustUser(t, s, "a@b.co"); got.PlanStatus != "canceled" || got.Paid() {
		t.Fatalf("deleted subscription: %+v", got)
	}

	// An event for nobody we know, or of a kind we ignore, is still 200 so
	// Stripe stops retrying it.
	stranger := []byte(`{"id":"evt_5","type":"customer.subscription.updated","data":{"object":{"id":"sub_9","customer":"cus_9","status":"active","metadata":{}}}}`)
	if st, _ := c.webhook(stranger, sign(stranger)); st != 200 {
		t.Fatalf("unknown customer: %d", st)
	}
	other := []byte(`{"id":"evt_6","type":"invoice.paid","data":{"object":{}}}`)
	if st, _ := c.webhook(other, sign(other)); st != 200 {
		t.Fatalf("ignored type: %d", st)
	}
}

func TestWebhookCheckoutCompletedStoresTheCustomer(t *testing.T) {
	s, srv := testServer(t)
	s.Billing = billing.New("sk_test", "whsec_x", "price_1")
	c := newClient(t, srv)
	u, _ := s.DB.CreateUser(context.Background(), "a@b.co", "")
	body := []byte(fmt.Sprintf(`{"id":"evt_7","type":"checkout.session.completed","data":{"object":{"customer":"cus_7","subscription":"sub_7","client_reference_id":"%d"}}}`, u.ID))
	if st, _ := c.webhook(body, billing.Sign("whsec_x", body, time.Now())); st != 200 {
		t.Fatalf("checkout completed: %d", st)
	}
	got := mustUser(t, s, "a@b.co")
	if got.StripeCustomerID != "cus_7" || got.StripeSubID != "sub_7" {
		t.Fatalf("customer stored: %+v", got)
	}
	// The plan itself waits for the subscription event, which carries the
	// period end; checkout alone must not activate.
	if got.PlanStatus != "none" {
		t.Fatalf("checkout must not activate on its own: %s", got.PlanStatus)
	}
}

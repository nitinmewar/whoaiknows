package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"geo/internal/auth"
	"geo/internal/billing"
)

var whsec = "whsec_" + base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))

// fakePolar answers the two session calls and records the last JSON body.
func fakePolar(t *testing.T) (*httptest.Server, *map[string]any) {
	t.Helper()
	last := map[string]any{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		json.Unmarshal(raw, &last)
		last["path"] = r.URL.Path
		w.WriteHeader(201)
		fmt.Fprint(w, `{"url":"https://polar.example/checkout","customer_portal_url":"https://polar.example/portal"}`)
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

// webhook delivers body the way Polar does: id and timestamp in their own
// headers, the signature over all three.
func (c *client) webhook(id string, body []byte, sig string) (int, map[string]any) {
	req, _ := http.NewRequest("POST", c.url+"/api/billing/webhook", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("webhook-id", id)
	req.Header.Set("webhook-timestamp", fmt.Sprint(time.Now().Unix()))
	req.Header.Set("webhook-signature", sig)
	return c.do(req)
}

func TestCheckoutSendsTheUserToPolarWithTheirId(t *testing.T) {
	s, srv := testServer(t)
	polar, last := fakePolar(t)
	s.Billing = billing.New("polar_oat_test", whsec, "prod_1", polar.URL)
	c := signedIn(t, s, srv, "a@b.co")

	st, out := c.post("/api/billing/checkout", nil, true)
	if st != 200 || out["url"] != "https://polar.example/checkout" {
		t.Fatalf("checkout: %d %v", st, out)
	}
	u := mustUser(t, s, "a@b.co")
	l := *last
	products, _ := l["products"].([]any)
	if l["path"] != "/v1/checkouts/" || len(products) != 1 || products[0] != "prod_1" || l["external_customer_id"] != fmt.Sprint(u.ID) || l["customer_email"] != "a@b.co" {
		t.Fatalf("session request: %v", l)
	}
	if !strings.HasPrefix(l["success_url"].(string), s.BaseURL) || !strings.HasPrefix(l["return_url"].(string), s.BaseURL) {
		t.Fatalf("return urls must point at us: %v", l)
	}
}

func TestPortalNeedsACustomerAndBillingNeedsConfig(t *testing.T) {
	s, srv := testServer(t)
	c := signedIn(t, s, srv, "a@b.co")

	// Not configured: a plain answer, not a crash, so dev environments run.
	if st, out := c.post("/api/billing/checkout", nil, true); st != 503 || out["error"] == nil {
		t.Fatalf("unconfigured checkout: %d %v", st, out)
	}

	polar, last := fakePolar(t)
	s.Billing = billing.New("polar_oat_test", whsec, "prod_1", polar.URL)
	if st, _ := c.post("/api/billing/portal", nil, true); st != 409 {
		t.Fatalf("portal without a customer: %d", st)
	}
	u := mustUser(t, s, "a@b.co")
	s.DB.Exec(context.Background(), `UPDATE users SET billing_customer_id = 'cus_1' WHERE id = $1`, u.ID)
	if st, out := c.post("/api/billing/portal", nil, true); st != 200 || out["url"] != "https://polar.example/portal" {
		t.Fatalf("portal: %d %v", st, out)
	}
	if l := *last; l["path"] != "/v1/customer-sessions/" || l["external_customer_id"] != fmt.Sprint(u.ID) {
		t.Fatalf("portal request: %v", l)
	}
	if st, _ := newClient(t, srv).post("/api/billing/checkout", nil, true); st != 401 {
		t.Fatalf("anonymous checkout: %d", st)
	}
}

func TestWebhookAppliesSubscriptionStateOnce(t *testing.T) {
	s, srv := testServer(t)
	s.Billing = billing.New("polar_oat_test", whsec, "prod_1", "")
	c := newClient(t, srv)
	ctx := context.Background()
	u, _ := s.DB.CreateUser(ctx, "a@b.co", "")

	sub := func(typ, status string, cancel bool) []byte {
		return []byte(fmt.Sprintf(`{"type":%q,"timestamp":"2026-09-09T10:00:00Z","api_version":"2026-04","data":{
			"id":"sub_1","status":%q,"current_period_end":"2026-10-09T10:00:00Z","cancel_at_period_end":%v,
			"customer_id":"cus_1","customer":{"id":"cus_1","email":"a@b.co","external_id":"%d"},"product_id":"prod_1"}}`, typ, status, cancel, u.ID))
	}
	sign := func(id string, body []byte) string { return billing.Sign(whsec, id, time.Now(), body) }

	// A bad signature writes nothing and is refused the way Polar documents.
	if st, _ := c.webhook("evt_1", sub("subscription.active", "active", false), "v1,bad"); st != 403 {
		t.Fatalf("bad signature: %d", st)
	}
	if got := mustUser(t, s, "a@b.co"); got.PlanStatus != "none" {
		t.Fatalf("unsigned event must not change the plan: %s", got.PlanStatus)
	}

	// A pending payment applies nothing yet, but is acknowledged.
	body := sub("subscription.created", "incomplete", false)
	if st, out := c.webhook("evt_0", body, sign("evt_0", body)); st != 200 || out["applied"] != false {
		t.Fatalf("incomplete: %d %v", st, out)
	}
	if got := mustUser(t, s, "a@b.co"); got.PlanStatus != "none" {
		t.Fatalf("incomplete must not move the plan: %s", got.PlanStatus)
	}

	// A signed active event activates the plan and records the ids.
	body = sub("subscription.active", "active", false)
	if st, out := c.webhook("evt_1", body, sign("evt_1", body)); st != 200 || out["applied"] != true {
		t.Fatalf("signed event: %d %v", st, out)
	}
	got := mustUser(t, s, "a@b.co")
	if got.PlanStatus != "active" || got.CustomerID != "cus_1" || got.SubID != "sub_1" || got.PeriodEnd == nil ||
		got.PeriodEnd.UTC().Format(time.RFC3339) != "2026-10-09T10:00:00Z" || got.CancelAtPeriodEnd {
		t.Fatalf("plan after activation: %+v", got)
	}

	// The same webhook-id again is acknowledged and changes nothing, even if
	// its content differs: Polar redelivers, and a replay must not win.
	replay := sub("subscription.revoked", "canceled", true)
	if st, out := c.webhook("evt_1", replay, sign("evt_1", replay)); st != 200 || out["applied"] != false {
		t.Fatalf("replay: %d %v", st, out)
	}
	if got := mustUser(t, s, "a@b.co"); got.PlanStatus != "active" {
		t.Fatalf("a replayed id must not apply: %s", got.PlanStatus)
	}

	// Cancelling at period end keeps access until then; past_due keeps it too.
	body = sub("subscription.canceled", "active", true)
	c.webhook("evt_2", body, sign("evt_2", body))
	if got := mustUser(t, s, "a@b.co"); got.PlanStatus != "active" || !got.CancelAtPeriodEnd {
		t.Fatalf("cancel at period end: %+v", got)
	}
	body = sub("subscription.past_due", "past_due", false)
	c.webhook("evt_3", body, sign("evt_3", body))
	if got := mustUser(t, s, "a@b.co"); got.PlanStatus != "past_due" || !got.Entitled(time.Now()) {
		t.Fatalf("past_due keeps access: %+v", got)
	}

	// Revoked ends it. The customer is found by stored id when the event
	// carries no external id.
	rev := []byte(`{"type":"subscription.revoked","data":{"id":"sub_1","status":"canceled","cancel_at_period_end":false,"customer_id":"cus_1","customer":{"id":"cus_1","external_id":null}}}`)
	c.webhook("evt_4", rev, sign("evt_4", rev))
	if got := mustUser(t, s, "a@b.co"); got.PlanStatus != "canceled" || got.Entitled(time.Now()) {
		t.Fatalf("revoked subscription: %+v", got)
	}

	// An event for nobody we know, or of a kind we ignore, is still 200 so
	// Polar stops retrying it.
	stranger := []byte(`{"type":"subscription.active","data":{"id":"sub_9","status":"active","customer_id":"cus_9","customer":{"id":"cus_9","external_id":"999999"}}}`)
	if st, _ := c.webhook("evt_5", stranger, sign("evt_5", stranger)); st != 200 {
		t.Fatalf("unknown customer: %d", st)
	}
	other := []byte(`{"type":"order.paid","data":{"id":"ord_1"}}`)
	if st, _ := c.webhook("evt_6", other, sign("evt_6", other)); st != 200 {
		t.Fatalf("ignored type: %d", st)
	}
	// The webhook is exempt from the CSRF check, but only the webhook.
	if st, _ := c.post("/api/billing/checkout", nil, false); st != 403 {
		t.Fatalf("csrf still guards the rest: %d", st)
	}
}

// A subscription event that names no account is what an "I paid and nothing
// happened" report looks like from this side. It used to record the event id
// — so Polar stopped retrying — and apply nothing: no error, no log, no
// trace anywhere an operator would ever look.
func TestAnUnmatchedSubscriptionEventIsLoudAndRecorded(t *testing.T) {
	s, srv := testServer(t)
	s.Billing = billing.New("polar_oat_test", whsec, "prod_1", "")
	c := newClient(t, srv)
	ctx := context.Background()

	// Someone already holds this address here. Nothing verifies that they own
	// it: sign-up takes an email and a password and asks nobody.
	squatter, _ := s.DB.CreateUser(ctx, "paid@nowhere.co", auth.HashPassword("rightpassword"))

	// A real subscription started outside our checkout — a Polar payment
	// link, the Polar dashboard, a migrated customer — so there is no
	// external_id and the customer id is one we have never stored.
	body := []byte(`{"type":"subscription.active","data":{"id":"sub_9","status":"active",
		"current_period_end":"2126-10-09T10:00:00Z","customer_id":"cus_9",
		"customer":{"id":"cus_9","email":"paid@nowhere.co","external_id":null}}}`)
	st, out := c.webhook("evt_9", body, billing.Sign(whsec, "evt_9", time.Now(), body))
	if st != 200 || out["applied"] != false {
		t.Fatalf("unmatched event: %d %v", st, out)
	}

	// The trace: recorded where the admin page's billing list reads, and
	// recorded as unmatched with the customer id, not as an ordinary event
	// nobody would look at twice.
	events, err := s.DB.AdminBilling(ctx, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || !strings.Contains(events[0].Type, "UNMATCHED") || !strings.Contains(events[0].Type, "cus_9") {
		t.Fatalf("an unmatchable event must be visible for what it is: %+v", events)
	}

	// And it is not guessed at. Matching customer_email would have handed
	// this plan to the squatter, because users.email is a claim and not a
	// proof. If that ever changes, this line is what goes red.
	if got := mustUser(t, s, "paid@nowhere.co"); got.PlanStatus != "none" || got.ID != squatter.ID {
		t.Fatalf("a plan must never land on an account matched only by email: %+v", got)
	}
}

// Polar does not guarantee webhook delivery order, and retries a failed
// delivery up to ten times with exponential backoff — which reorders by
// construction: an `active` that errored and is retried lands after the
// `canceled` that was sent later and got through first. Applying whatever
// arrives resurrects a cancelled plan, and the account goes on being run and
// billed for. Idempotency does not help: the redelivery carries a real event
// id nothing has seen.
func TestAStaleRedeliveryCannotResurrectACancelledPlan(t *testing.T) {
	s, srv := testServer(t)
	s.Billing = billing.New("polar_oat_test", whsec, "prod_1", "")
	c := newClient(t, srv)
	ctx := context.Background()
	u, _ := s.DB.CreateUser(ctx, "a@b.co", "")

	// modified_at is the subscription object's own version stamp, so two
	// events about one subscription are directly comparable.
	sub := func(typ, status, modifiedAt string) []byte {
		return []byte(fmt.Sprintf(`{"type":%q,"data":{"id":"sub_1","status":%q,"modified_at":%q,
			"current_period_end":"2126-10-09T10:00:00Z","cancel_at_period_end":false,"customer_id":"cus_1",
			"customer":{"id":"cus_1","email":"a@b.co","external_id":"%d"}}}`, typ, status, modifiedAt, u.ID))
	}
	send := func(id string, body []byte) (int, map[string]any) {
		return c.webhook(id, body, billing.Sign(whsec, id, time.Now(), body))
	}

	body := sub("subscription.active", "active", "2026-09-01T10:00:00Z")
	if st, out := send("evt_a", body); st != 200 || out["applied"] != true {
		t.Fatalf("activation: %d %v", st, out)
	}
	body = sub("subscription.revoked", "canceled", "2026-09-10T10:00:00Z")
	if st, out := send("evt_b", body); st != 200 || out["applied"] != true {
		t.Fatalf("revocation: %d %v", st, out)
	}

	// Now the reordering: an update Polar emitted before the revocation,
	// arriving after it, under an id nothing has seen.
	stale := sub("subscription.updated", "active", "2026-09-05T10:00:00Z")
	st, out := send("evt_c", stale)
	if st != 200 || out["applied"] != false {
		t.Fatalf("a stale event must be acknowledged and applied to nothing: %d %v", st, out)
	}
	if got := mustUser(t, s, "a@b.co"); got.PlanStatus != "canceled" || got.Entitled(time.Now()) {
		t.Fatalf("a stale redelivery resurrected the plan: %+v", got)
	}

	// Ordering is not a freeze: an event newer than the last one still moves
	// the plan, which is how a customer who re-subscribes gets their plan.
	fresh := sub("subscription.active", "active", "2026-09-20T10:00:00Z")
	if st, out := send("evt_d", fresh); st != 200 || out["applied"] != true {
		t.Fatalf("a newer event must still apply: %d %v", st, out)
	}
	if got := mustUser(t, s, "a@b.co"); got.PlanStatus != "active" {
		t.Fatalf("plan after re-subscribing: %+v", got)
	}
}

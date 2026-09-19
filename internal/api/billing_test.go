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
	if got := mustUser(t, s, "a@b.co"); got.PlanStatus != "past_due" || !got.Paid() {
		t.Fatalf("past_due keeps access: %+v", got)
	}

	// Revoked ends it. The customer is found by stored id when the event
	// carries no external id.
	rev := []byte(`{"type":"subscription.revoked","data":{"id":"sub_1","status":"canceled","cancel_at_period_end":false,"customer_id":"cus_1","customer":{"id":"cus_1","external_id":null}}}`)
	c.webhook("evt_4", rev, sign("evt_4", rev))
	if got := mustUser(t, s, "a@b.co"); got.PlanStatus != "canceled" || got.Paid() {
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

// A customer who pays on a Wednesday must not wait for Monday: the first
// tracked run starts the moment the plan turns active. A renewal or any
// later active event starts nothing, and an account with no site has
// nothing to run.
func TestActivationStartsTheFirstRun(t *testing.T) {
	s, srv := testServer(t)
	s.Billing = billing.New("polar_oat_test", whsec, "prod_1", "")
	c := newClient(t, srv)
	ctx := context.Background()
	u, _ := s.DB.CreateUser(ctx, "a@b.co", "")
	site, err := s.DB.CreateSite(ctx, u.ID, "acme.com")
	if err != nil {
		t.Fatal(err)
	}
	bare, _ := s.DB.CreateUser(ctx, "nosite@b.co", "")

	sub := func(uid int64, subID string) []byte {
		return []byte(fmt.Sprintf(`{"type":"subscription.active","data":{"id":%q,"status":"active","customer_id":"cus_%d","customer":{"id":"cus_%d","external_id":"%d"},"product_id":"prod_1"}}`, subID, uid, uid, uid))
	}
	sign := func(id string, body []byte) string { return billing.Sign(whsec, id, time.Now(), body) }
	runs := func(siteID int64) (n int, kind string) {
		s.DB.QueryRow(ctx, `SELECT count(*), coalesce(min(kind), '') FROM runs WHERE site_id = $1`, siteID).Scan(&n, &kind)
		return
	}

	body := sub(u.ID, "sub_1")
	if st, _ := c.webhook("evt_a", body, sign("evt_a", body)); st != 200 {
		t.Fatalf("activate: %d", st)
	}
	if n, kind := runs(site.ID); n != 1 || kind != "first" {
		t.Fatalf("activation must start one first run: %d %q", n, kind)
	}
	// A later active event (a renewal) is not a new beginning.
	if st, _ := c.webhook("evt_b", body, sign("evt_b", body)); st != 200 {
		t.Fatalf("renewal: %d", st)
	}
	if n, _ := runs(site.ID); n != 1 {
		t.Fatalf("a renewal must not start a run: %d", n)
	}

	body = sub(bare.ID, "sub_2")
	c.webhook("evt_c", body, sign("evt_c", body))
	var total int
	s.DB.QueryRow(ctx, `SELECT count(*) FROM runs`).Scan(&total)
	if total != 1 {
		t.Fatalf("an account without a site has nothing to run: %d runs", total)
	}
}

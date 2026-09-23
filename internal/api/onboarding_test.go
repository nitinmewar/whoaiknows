package api

import (
	"context"
	"fmt"
	"testing"
	"time"

	"geo/internal/billing"
)

// runRows is every run a site has, for the tests whose whole subject is how
// many runs exist.
func runRows(t *testing.T, s *Server, siteID int64) []map[string]any {
	t.Helper()
	rows, err := s.DB.Query(context.Background(), `SELECT id, kind, status FROM runs WHERE site_id = $1 ORDER BY id`, siteID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []map[string]any
	for rows.Next() {
		var id int64
		var kind, status string
		if err := rows.Scan(&id, &kind, &status); err != nil {
			t.Fatal(err)
		}
		out = append(out, map[string]any{"id": id, "kind": kind, "status": status})
	}
	return out
}

// Step 4 of onboarding (spec/26 §3, spec/21 §5): approving the questions is
// what starts the first run. Before this the column existed and nothing wrote
// it, the endpoint did not exist, and a customer who had just paid waited for
// Monday.
func TestApprovingTheQuestionsStartsTheFirstRunOnce(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	ctx := context.Background()
	site, err := s.DB.SiteByUser(ctx, mustUser(t, s, "owner@b.co").ID)
	if err != nil {
		t.Fatal(err)
	}
	if site.OnboardedAt != nil {
		t.Fatal("a freshly claimed site has not been onboarded")
	}
	if n := len(runRows(t, s, site.ID)); n != 0 {
		t.Fatalf("claiming a rating starts no run, got %d", n)
	}

	st, out := c.post("/api/site/onboarding/done", nil, true)
	run, _ := out["run"].(map[string]any)
	if st != 201 || run == nil || run["kind"] != "first" || run["status"] != "pending" {
		t.Fatalf("approving the list starts the first run: %d %v", st, out)
	}
	rows := runRows(t, s, site.ID)
	if len(rows) != 1 || rows[0]["kind"] != "first" {
		t.Fatalf("exactly one run, of kind first: %v", rows)
	}
	// The run is queued, not just recorded: a row nobody works on is silence.
	job, err := s.DB.ClaimJob(ctx)
	if err != nil || job == nil || job.Kind != "weekly_run" || job.Payload.SiteID != site.ID {
		t.Fatalf("the first run is queued: %+v %v", job, err)
	}
	if site, _ := s.DB.SiteByUser(ctx, mustUser(t, s, "owner@b.co").ID); site.OnboardedAt == nil {
		t.Fatal("onboarding is recorded on the site")
	}

	// A second press is a no-op, not a second run: it hands back the run
	// already going so the page still lands on it.
	st, out = c.post("/api/site/onboarding/done", nil, true)
	run, _ = out["run"].(map[string]any)
	if st != 200 || run == nil || run["id"] != float64(rows[0]["id"].(int64)) {
		t.Fatalf("a second approval returns the run already going: %d %v", st, out)
	}
	if rows := runRows(t, s, site.ID); len(rows) != 1 {
		t.Fatalf("still one run: %v", rows)
	}
}

// The first run spends about a dollar of engine calls, so the endpoint that
// starts it is behind the live plan and not merely behind a session.
func TestApprovingTheQuestionsNeedsAPlanAndASite(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	noPlan(t, s, "owner@b.co")
	if st, _ := c.post("/api/site/onboarding/done", nil, true); st != 402 {
		t.Fatalf("without a plan: %d", st)
	}
	if st, _ := newClient(t, srv).post("/api/site/onboarding/done", nil, true); st != 401 {
		t.Fatalf("signed out: %d", st)
	}

	// Paid, no site yet: nothing to onboard, and no run.
	c2 := signedIn(t, s, srv, "nosite@b.co")
	activate(t, s, "nosite@b.co")
	if st, _ := c2.post("/api/site/onboarding/done", nil, true); st != 404 {
		t.Fatalf("no site: %d", st)
	}
}

// webhookFor delivers a Polar subscription event for one user.
func (c *client) subscription(t *testing.T, userID int64, eventID, status string) (int, map[string]any) {
	t.Helper()
	body := []byte(fmt.Sprintf(`{"type":"subscription.updated","timestamp":"2026-09-20T10:00:00Z","api_version":"2026-04","data":{
		"id":"sub_1","status":%q,"current_period_end":"2026-10-20T10:00:00Z","cancel_at_period_end":false,
		"customer_id":"cus_1","customer":{"id":"cus_1","email":"owner@b.co","external_id":"%d"},"product_id":"prod_1"}}`, status, userID))
	return c.webhook(eventID, body, billing.Sign(whsec, eventID, time.Now(), body))
}

// Spec/20 §2, amended by spec/21 §5: the plan turning active starts the first
// run, but only where the customer has approved the questions. Firing one on
// a site still in onboarding would answer questions a generator wrote and
// nobody agreed to — spec/19 §3.2's single biggest risk to the first hundred.
func TestTheActiveWebhookStartsARunOnlyForAnOnboardedSite(t *testing.T) {
	s, srv := testServer(t)
	s.Billing = billing.New("polar_oat_test", whsec, "prod_1", "")
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	ctx := context.Background()
	u := mustUser(t, s, "owner@b.co")
	site, err := s.DB.SiteByUser(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Not onboarded: the plan applies and nothing runs. The customer is sent
	// to the four steps instead.
	if st, out := c.subscription(t, u.ID, "evt_1", "active"); st != 200 || out["applied"] != true {
		t.Fatalf("the plan still applies: %d %v", st, out)
	}
	if rows := runRows(t, s, site.ID); len(rows) != 0 {
		t.Fatalf("an active webhook on a site without onboarded_at creates no run: %v", rows)
	}

	// Onboarded, and the plan turns active: the first run starts here rather
	// than on Monday.
	if _, err := s.DB.FinishOnboarding(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	if st, _ := c.subscription(t, u.ID, "evt_2", "active"); st != 200 {
		t.Fatalf("webhook: %d", st)
	}
	rows := runRows(t, s, site.ID)
	if len(rows) != 1 || rows[0]["kind"] != "first" || rows[0]["status"] != "pending" {
		t.Fatalf("the first run starts on active: %v", rows)
	}

	// A redelivery of the same event applies nothing and starts nothing.
	if st, out := c.subscription(t, u.ID, "evt_2", "active"); st != 200 || out["applied"] != false {
		t.Fatalf("a redelivery applies nothing: %d %v", st, out)
	}
	if rows := runRows(t, s, site.ID); len(rows) != 1 {
		t.Fatalf("and starts nothing: %v", rows)
	}

	// A different event that is not a transition into active starts nothing
	// either, whatever else it does.
	if st, _ := c.subscription(t, u.ID, "evt_3", "canceled"); st != 200 {
		t.Fatalf("cancel webhook: %d", st)
	}
	if rows := runRows(t, s, site.ID); len(rows) != 1 {
		t.Fatalf("cancelling starts no run: %v", rows)
	}
}

// The page a finished onboarding lands on polls one run, and while that run
// is pending it must carry what the run has learned so far — the live feed a
// free rating has had since spec/07 and a paying customer had not.
func TestOneRunCarriesItsLiveProgressAndBelongsToItsOwner(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	ctx := context.Background()
	site, err := s.DB.SiteByUser(ctx, mustUser(t, s, "owner@b.co").ID)
	if err != nil {
		t.Fatal(err)
	}
	id, err := s.DB.CreateRun(ctx, site.ID, "first")
	if err != nil {
		t.Fatal(err)
	}

	st, out := c.get(fmt.Sprintf("/api/site/runs/%d", id))
	run, _ := out["run"].(map[string]any)
	if st != 200 || run == nil || run["kind"] != "first" || run["status"] != "pending" || out["domain"] != "acme.com" {
		t.Fatalf("the run the page polls: %d %v", st, out)
	}
	if run["progress"] != nil {
		t.Fatalf("nothing learned yet, so no progress: %v", run)
	}

	if err := s.DB.SetRunProgress(ctx, id, []byte(`{"stage":"engines","queries":["best widgets"],"engines":["chatgpt"],"answers":[{"engine":"chatgpt","query":"best widgets","mentioned":true,"missing":false}]}`)); err != nil {
		t.Fatal(err)
	}
	_, out = c.get(fmt.Sprintf("/api/site/runs/%d", id))
	run, _ = out["run"].(map[string]any)
	p, _ := run["progress"].(map[string]any)
	if p == nil || p["stage"] != "engines" || len(p["answers"].([]any)) != 1 {
		t.Fatalf("a pending run carries its progress: %v", run)
	}

	// Finished: the report is the progress now, and the snapshot is gone.
	if err := s.DB.FinishRun(ctx, id, []byte(`{"Overall":{"Score":70}}`), 1, ""); err != nil {
		t.Fatal(err)
	}
	_, out = c.get(fmt.Sprintf("/api/site/runs/%d", id))
	run, _ = out["run"].(map[string]any)
	if run["progress"] != nil || run["score"] != float64(70) {
		t.Fatalf("a finished run is its score, not a feed: %v", run)
	}

	// Ownership is in the query: another account's run is not found, not
	// forbidden, because its existence is none of this account's business.
	stranger := signedIn(t, s, srv, "stranger@b.co")
	activate(t, s, "stranger@b.co")
	if st, _ := stranger.get(fmt.Sprintf("/api/site/runs/%d", id)); st != 404 {
		t.Fatalf("another account's run: %d", st)
	}
	if st, _ := newClient(t, srv).get(fmt.Sprintf("/api/site/runs/%d", id)); st != 401 {
		t.Fatalf("signed out: %d", st)
	}
}

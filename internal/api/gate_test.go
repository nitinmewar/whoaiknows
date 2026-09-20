package api

import (
	"context"
	"fmt"
	"testing"

	"geo/internal/rating"
)

// activate gives an account a live plan, the way the billing webhook does.
func activate(t *testing.T, s *Server, email string) {
	t.Helper()
	if _, err := s.DB.Exec(context.Background(),
		`UPDATE users SET plan_status = 'active' WHERE id = $1`, mustUser(t, s, email).ID); err != nil {
		t.Fatal(err)
	}
}

// A rewrite, an outreach draft and an audit each spend money the moment they
// are queued, so they belong to the plan and not to the session (spec/22 §0).
// Reading what is already paid for stays open to anyone signed in.
func TestSpendingPostsNeedAnActivePlan(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	site := siteOf(t, s, "owner@b.co")
	runWith(t, s, site.ID, rating.Rating{Domain: "acme.com", Opportunities: []rating.Opportunity{
		{URL: "https://reddit.com/r/widgets/1", Host: "reddit.com", Kind: "community", Answers: 3},
	}})

	posts := []struct {
		path string
		body any
		want int
	}{
		{"/api/site/rewrite", map[string]string{"url": "https://acme.com/pricing"}, 201},
		{"/api/site/outreach", map[string]string{"url": "https://reddit.com/r/widgets/1"}, 201},
		{"/api/site/audit", nil, 202},
	}
	// Every POST carries a valid CSRF token. 402 and not 403 is the point:
	// 403 is what the CSRF gate answers and what another account's report
	// answers, so an unpaid request is the one thing that is neither.
	for _, p := range posts {
		if st, out := c.post(p.path, p.body, true); st != 402 || out["error"] != "subscription required" {
			t.Fatalf("POST %s without a plan: %d %v", p.path, st, out)
		}
	}
	for _, path := range []string{"/api/site/drafts", "/api/site/audit", "/api/site/opportunities"} {
		if st, _ := c.get(path); st != 200 {
			t.Fatalf("GET %s without a plan: %d", path, st)
		}
	}

	activate(t, s, "owner@b.co")
	for _, p := range posts {
		if st, out := c.post(p.path, p.body, true); st != p.want {
			t.Fatalf("POST %s with a plan: %d %v", p.path, st, out)
		}
	}
}

// lastRun is the newest run row for a site, for the tests that need to ask
// for a report by id.
func lastRun(t *testing.T, s *Server, siteID int64) int64 {
	t.Helper()
	var id int64
	if err := s.DB.QueryRow(context.Background(),
		`SELECT id FROM runs WHERE site_id = $1 ORDER BY id DESC LIMIT 1`, siteID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// Entitlement is one decision with one answer. Before this it was five: the
// free rating's full report asked `PlanStatus != "none"` and answered 402,
// `s.active` asked `u.Paid()` and answered 403, and the scheduler asked a SQL
// literal. `PlanStatus != "none"` was the most permissive of the three, so a
// cancelled customer was refused every paid route in the product except that
// one report, which they kept for as long as the row lived.
func TestOneEntitlementDecisionWithOneStatusCode(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	ctx := context.Background()
	site := siteOf(t, s, "owner@b.co")
	runWith(t, s, site.ID, rating.Rating{Domain: "acme.com"})
	runID := lastRun(t, s, site.ID)
	slug := site.Slug

	// A customer who paid, then cancelled. The plan is over; every paid
	// surface has to say the same thing about that, including the one that
	// used to make an exception for itself.
	if _, err := s.DB.Exec(ctx, `UPDATE users SET plan_status = 'canceled' WHERE id = $1`, site.UserID); err != nil {
		t.Fatal(err)
	}
	gets := []string{
		"/api/r/" + slug + "/full",
		fmt.Sprintf("/api/site/runs/%d/full", runID),
		fmt.Sprintf("/api/site/runs/%d/results.csv", runID),
		"/api/site/history.csv",
	}
	for _, path := range gets {
		if st, _ := c.get(path); st != 402 {
			t.Fatalf("cancelled account GET %s: %d, want 402", path, st)
		}
	}
	if st, out := c.post("/api/site/runs", nil, true); st != 402 {
		t.Fatalf("cancelled account POST /api/site/runs: %d %v", st, out)
	}
	// /api/me carries the decision itself, so the browser never re-derives it.
	if _, out := c.get("/api/me"); out["user"].(map[string]any)["entitled"] != false {
		t.Fatalf("me must carry the decision: %v", out["user"])
	}

	// The same account, paying again: every one of them opens.
	activate(t, s, "owner@b.co")
	for _, path := range gets {
		if st, _ := c.get(path); st != 200 {
			t.Fatalf("paying account GET %s: %d", path, st)
		}
	}
	if _, out := c.get("/api/me"); out["user"].(map[string]any)["entitled"] != true {
		t.Fatalf("me must carry the decision: %v", out["user"])
	}
}

// The wiring for the rule above, end to end: a status alone is not a plan.
// An account left `active` by a webhook that never arrived is refused at the
// gate and dropped by the weekly scheduler, instead of being run and billed
// for every Monday until somebody notices.
func TestALapsedActivePlanIsRefusedAndNotScheduled(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	ctx := context.Background()
	site := siteOf(t, s, "owner@b.co")

	period := func(interval string) {
		t.Helper()
		if _, err := s.DB.Exec(ctx,
			`UPDATE users SET plan_status = 'active', period_end = now() - $2::interval WHERE id = $1`,
			site.UserID, interval); err != nil {
			t.Fatal(err)
		}
	}

	// Still `active`, and the period ended a month ago: nothing ever told us
	// it was over.
	period("30 days")
	if st, out := c.post("/api/site/runs", nil, true); st != 402 {
		t.Fatalf("a lapsed plan must not start a run: %d %v", st, out)
	}
	if _, out := c.get("/api/me"); out["user"].(map[string]any)["entitled"] != false {
		t.Fatalf("a lapsed plan is not entitled: %v", out["user"])
	}
	sites, err := s.DB.ActiveSites(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(sites) != 0 {
		t.Fatalf("the Monday enqueue must not pick up a lapsed plan: %+v", sites)
	}

	// The same row an hour past its period end is a customer whose renewal
	// webhook is merely in flight, and nothing is taken away.
	period("1 hour")
	if st, out := c.post("/api/site/runs", nil, true); st != 201 {
		t.Fatalf("a renewal in flight must not lock the customer out: %d %v", st, out)
	}
	if sites, err := s.DB.ActiveSites(ctx); err != nil || len(sites) != 1 {
		t.Fatalf("the enqueue keeps them: %+v %v", sites, err)
	}
}

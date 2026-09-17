package api

import (
	"context"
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
	// Every POST carries a valid CSRF token, so what is proven is the plan
	// gate and not the CSRF gate, which would answer 403 as well.
	for _, p := range posts {
		if st, out := c.post(p.path, p.body, true); st != 403 || out["error"] != "subscription required" {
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

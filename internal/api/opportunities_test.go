package api

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"geo/internal/auth"
	"geo/internal/rating"
	"geo/internal/score"
)

// oppRating is a stored run with n opportunities, ranked as the pipeline ranks
// them: most-cited first.
func oppRating(n int) rating.Rating {
	r := rating.Rating{Domain: "acme.com", Overall: score.Breakdown{Score: 40, ExternalShare: 0.8}}
	for i := range n {
		r.Opportunities = append(r.Opportunities, rating.Opportunity{
			URL: fmt.Sprintf("https://s%02d.example/p", i), Host: fmt.Sprintf("s%02d.example", i),
			Kind: "review", Answers: n - i, Queries: []string{"best crm"},
		})
	}
	return r
}

func oppURLs(t *testing.T, out map[string]any) []string {
	t.Helper()
	list, _ := out["opportunities"].([]any)
	var urls []string
	for _, x := range list {
		urls = append(urls, x.(map[string]any)["URL"].(string))
	}
	return urls
}

// The free rating shows the first three pages and says how many it is holding
// back; the plan shows the list (spec/22 §0, §4.1).
func TestPublicResultShowsThreeOpportunitiesAndTheLockedCount(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ctx := context.Background()
	slug, _, err := s.DB.CreateRating(ctx, "acme.com", "a@b.co", "ip", s.Limits)
	if err != nil {
		t.Fatal(err)
	}
	job, _ := s.DB.ClaimJob(ctx)
	raw, _ := json.Marshal(oppRating(7))
	if err := s.DB.FinishRating(ctx, job.Payload.RatingID, raw, 0.4, ""); err != nil {
		t.Fatal(err)
	}
	st, out := c.get("/api/r/" + slug)
	if st != 200 || out["opportunities_total"].(float64) != 7 {
		t.Fatalf("the locked count: %d %v", st, out["opportunities_total"])
	}
	rt := out["rating"].(map[string]any)
	shown := rt["Opportunities"].([]any)
	if len(shown) != 3 || shown[0].(map[string]any)["URL"] != "https://s00.example/p" {
		t.Fatalf("three, in rank order: %v", shown)
	}
	if rt["Overall"].(map[string]any)["ExternalShare"].(float64) != 0.8 {
		t.Fatalf("the customer's own number travels with the rating: %v", rt["Overall"])
	}
}

// The status a customer sets survives runs; won is ours to count, never theirs
// to claim (spec/22 §4.2).
func TestSiteOpportunitiesListAndStatus(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ctx := context.Background()
	slug := finishedRating(t, s, "acme.com", "owner@b.co")
	s.DB.CreateUser(ctx, "owner@b.co", auth.HashPassword("rightpassword"))
	c.post("/api/auth/login", map[string]string{"email": "owner@b.co", "password": "rightpassword"}, true)
	c.post("/api/site", map[string]string{"slug": slug}, true)
	site, _ := s.DB.SiteByUser(ctx, mustUser(t, s, "owner@b.co").ID)
	runWith(t, s, site.ID, oppRating(5))

	st, out := c.get("/api/site/opportunities")
	if st != 200 || len(oppURLs(t, out)) != 5 {
		t.Fatalf("the site list carries all of them: %d %v", st, out)
	}

	first := "https://s00.example/p"
	if st, _ := c.put("/api/site/opportunities", map[string]string{"url": first, "status": "won"}, true); st != 422 {
		t.Fatalf("won is counted, not clicked: %d", st)
	}
	if st, _ := c.put("/api/site/opportunities", map[string]string{"url": first, "status": "burned"}, true); st != 422 {
		t.Fatalf("an unknown status: %d", st)
	}
	if st, _ := c.put("/api/site/opportunities", map[string]string{"url": "https://nope.example/", "status": "skip"}, true); st != 404 {
		t.Fatalf("a URL that is not on the list: %d", st)
	}
	st, out = c.put("/api/site/opportunities", map[string]string{"url": first, "status": "contacted"}, true)
	if st != 200 {
		t.Fatalf("contacted: %d %v", st, out)
	}
	list, _ := out["opportunities"].([]any)
	if row := list[0].(map[string]any); row["Status"] != "contacted" || row["URL"] != first {
		t.Fatalf("the status comes back on the row: %v", row)
	}

	// A later run cites one other page. The contacted one stays on the list.
	next := rating.Rating{Domain: "acme.com", Opportunities: []rating.Opportunity{{URL: "https://other.example/p", Host: "other.example", Kind: "other", Answers: 1}}}
	runWith(t, s, site.ID, next)
	_, out = c.get("/api/site/opportunities")
	urls := oppURLs(t, out)
	if len(urls) != 2 || urls[0] != "https://other.example/p" || urls[1] != first {
		t.Fatalf("this week's page first, the contacted one still listed: %v", urls)
	}
}

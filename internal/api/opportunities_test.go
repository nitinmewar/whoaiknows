package api

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"geo/internal/auth"
	"geo/internal/db"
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
	slug, _, _, err := s.DB.CreateRating(ctx, db.RatingReq{Domain: "acme.com", Email: "a@b.co", IPHash: "ip"}, &s.Limits)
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

// The work a customer did on a page does not disappear in a week the engines
// happen not to cite it, and a page this run counted that the table has never
// seen reads new (spec/22 §4.2).
func TestMergeKeepsTheWorkedPagesThisRunNoLongerCites(t *testing.T) {
	run := []rating.Opportunity{{URL: "https://g2.com/x", Host: "g2.com", Kind: "review", Answers: 3}}
	if fresh := MergeOpportunities(run, nil); len(fresh) != 1 || fresh[0].Status != "new" || fresh[0].Answers != 3 {
		t.Fatalf("a page the table has never seen: %+v", fresh)
	}
	// This week's run cites neither stored page, and one the table has never seen.
	won := int64(9)
	list := MergeOpportunities(run, []db.OpportunityRow{
		{URL: "https://reddit.com/r/crm/1", Status: "contacted", UpdatedAt: time.Now()},
		{URL: "https://old.example/gone", Status: "skip"},
		{URL: "https://g2.com/x", Status: "won", WonRunID: &won},
	})
	if len(list) != 3 || list[0].URL != "https://g2.com/x" || list[0].Answers != 3 {
		t.Fatalf("this run's list comes first, ranked: %+v", list)
	}
	if list[0].Status != "won" || list[0].WonRunID == nil || *list[0].WonRunID != won {
		t.Fatalf("the stored status rides on this run's row: %+v", list[0])
	}
	rest := map[string]Opportunity{list[1].URL: list[1], list[2].URL: list[2]}
	kept := rest["https://reddit.com/r/crm/1"]
	if kept.Status != "contacted" || kept.Answers != 0 || kept.Host != "reddit.com" || kept.Kind != "community" || kept.UpdatedAt.IsZero() {
		t.Fatalf("a contacted page stays on the list at zero answers: %+v", kept)
	}
	if rest["https://old.example/gone"].Status != "skip" {
		t.Fatalf("a skipped page stays skipped: %+v", rest)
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
	activate(t, s, "owner@b.co")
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

// An old stored rating listed a rival's own page. Served now, neither the
// public page nor the site list carries it, even after the customer marked
// it contacted (spec/41 §1).
func TestStoredRivalOpportunitiesAreNeverServed(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ctx := context.Background()
	slug, _, _, err := s.DB.CreateRating(ctx, db.RatingReq{Domain: "acme.com", Email: "owner@b.co", IPHash: "ip"}, &s.Limits)
	if err != nil {
		t.Fatal(err)
	}
	job, _ := s.DB.ClaimJob(ctx)
	rt := rating.Rating{
		Domain: "acme.com", Queries: []string{"best crm"},
		Competitors: []rating.Competitor{{Name: "SSL.com", Mentions: 3}},
		Sources:     []rating.Source{{Host: "ssl.com", Count: 2}, {Host: "docs.ssl.com", Count: 1}, {Host: "g2.com", Count: 1}},
		Opportunities: []rating.Opportunity{
			{URL: "https://www.ssl.com/guide", Host: "ssl.com", Kind: "other", Answers: 2},
			{URL: "https://g2.com/x", Host: "g2.com", Kind: "review", Answers: 1},
		},
	}
	raw, _ := json.Marshal(rt)
	if err := s.DB.FinishRating(ctx, job.Payload.RatingID, raw, 0.4, ""); err != nil {
		t.Fatal(err)
	}
	_, out := c.get("/api/r/" + slug)
	for _, x := range out["rating"].(map[string]any)["Opportunities"].([]any) {
		if u := x.(map[string]any)["URL"]; u != "https://g2.com/x" {
			t.Fatalf("the public page served a rival's page: %v", u)
		}
	}

	s.DB.CreateUser(ctx, "owner@b.co", auth.HashPassword("rightpassword"))
	c.post("/api/auth/login", map[string]string{"email": "owner@b.co", "password": "rightpassword"}, true)
	c.post("/api/site", map[string]string{"slug": slug}, true)
	activate(t, s, "owner@b.co")
	site, _ := s.DB.SiteByUser(ctx, mustUser(t, s, "owner@b.co").ID)
	for _, u := range []string{"https://www.ssl.com/guide", "https://docs.ssl.com/old"} {
		if err := s.DB.UpsertOpportunityStatus(ctx, site.ID, u, "contacted"); err != nil {
			t.Fatal(err)
		}
	}
	st, out := c.get("/api/site/opportunities")
	if urls := oppURLs(t, out); st != 200 || len(urls) != 1 || urls[0] != "https://g2.com/x" {
		t.Fatalf("only g2.com is not a rival's page: %d %v", st, urls)
	}
}

// The free rating's rows come from the "Missing from you" view: no homepage,
// no reference page, no page already citing us (spec/41 §4).
func TestPublicOpportunitiesAreTheOnesMissingUs(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ctx := context.Background()
	slug, _, _, err := s.DB.CreateRating(ctx, db.RatingReq{Domain: "acme.com", Email: "a@b.co", IPHash: "ip"}, &s.Limits)
	if err != nil {
		t.Fatal(err)
	}
	job, _ := s.DB.ClaimJob(ctx)
	rt := oppRating(5)
	rt.Opportunities = append([]rating.Opportunity{
		{URL: "https://c2pa.org/", Host: "c2pa.org", Kind: "homepage", Answers: 9},
		{URL: "https://spec.c2pa.org/specifications/x.html", Host: "spec.c2pa.org", Kind: "reference", Answers: 8},
		{URL: "https://onit.example/p", Host: "onit.example", Kind: "listicle", Answers: 7, WithUs: 2},
	}, rt.Opportunities...)
	raw, _ := json.Marshal(rt)
	if err := s.DB.FinishRating(ctx, job.Payload.RatingID, raw, 0.4, ""); err != nil {
		t.Fatal(err)
	}
	_, out := c.get("/api/r/" + slug)
	shown := out["rating"].(map[string]any)["Opportunities"].([]any)
	if len(shown) != 3 || shown[0].(map[string]any)["URL"] != "https://s00.example/p" {
		t.Fatalf("three pages missing us, in rank order: %v", shown)
	}
	if out["opportunities_total"].(float64) != 5 {
		t.Fatalf("the held-back count is of the same view: %v", out["opportunities_total"])
	}
}

// A rating stored before spec 41 has no WithUs, and none is invented.
func TestAnOldStoredOpportunityCarriesNoWithUs(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ctx := context.Background()
	slug, _, _, err := s.DB.CreateRating(ctx, db.RatingReq{Domain: "acme.com", Email: "a@b.co", IPHash: "ip"}, &s.Limits)
	if err != nil {
		t.Fatal(err)
	}
	job, _ := s.DB.ClaimJob(ctx)
	raw := []byte(`{"Domain":"acme.com","Opportunities":[{"URL":"https://g2.com/x","Host":"g2.com","Kind":"review","Answers":3}]}`)
	if err := s.DB.FinishRating(ctx, job.Payload.RatingID, raw, 0.4, ""); err != nil {
		t.Fatal(err)
	}
	_, out := c.get("/api/r/" + slug)
	shown := out["rating"].(map[string]any)["Opportunities"].([]any)
	if len(shown) != 1 {
		t.Fatalf("the old row is served: %v", shown)
	}
	if _, has := shown[0].(map[string]any)["WithUs"]; has {
		t.Fatalf("no WithUs key on an old row: %v", shown[0])
	}
}

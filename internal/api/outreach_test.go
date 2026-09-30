package api

import (
	"context"
	"strings"
	"testing"

	"geo/internal/db"
	"geo/internal/rating"
)

func outreachSite(t *testing.T, s *Server, c *client) db.Site {
	t.Helper()
	ownerWithSite(t, s, c)
	activate(t, s, "owner@b.co") // outreach is the plan's, not the session's
	site, err := s.DB.SiteByUser(context.Background(), mustUser(t, s, "owner@b.co").ID)
	if err != nil {
		t.Fatal(err)
	}
	runWith(t, s, site.ID, rating.Rating{Domain: "acme.com", Opportunities: []rating.Opportunity{
		{URL: "https://reddit.com/r/widgets/1", Host: "reddit.com", Kind: "community",
			Answers: 3, Queries: []string{"best widget tool for one person"}, Competitors: []string{"TaskFlow"}},
		{URL: "https://g2.com/categories/widgets", Host: "g2.com", Kind: "review", Answers: 2},
	}})
	return site
}

func jobsOfKind(t *testing.T, s *Server, kind string) int {
	t.Helper()
	var n int
	if err := s.DB.QueryRow(context.Background(), "SELECT count(*) FROM jobs WHERE kind = $1", kind).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// The model is never pointed at a page of someone's choosing: a draft is only
// written for a page this site's last run actually put in front of them
// (spec/22 §4.3).
func TestOutreachOnlyForAPageTheLastRunCited(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	site := outreachSite(t, s, c)

	if st, out := c.post("/api/site/outreach", map[string]string{"url": "https://evil.example/x"}, true); st != 422 || out["field"] != "url" {
		t.Fatalf("a page the run never cited: %d %v", st, out)
	}
	if n := jobsOfKind(t, s, "outreach"); n != 0 {
		t.Fatalf("%d jobs queued for a refused page", n)
	}

	st, out := c.post("/api/site/outreach", map[string]string{"url": "https://reddit.com/r/widgets/1"}, true)
	if st != 201 || out["id"] == nil {
		t.Fatalf("a page on the list: %d %v", st, out)
	}
	if n := jobsOfKind(t, s, "outreach"); n != 1 {
		t.Fatalf("one job for one draft, got %d", n)
	}
	drafts, err := s.DB.Drafts(context.Background(), site.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(drafts) != 1 || drafts[0].Kind != "outreach" || drafts[0].Target != "https://reddit.com/r/widgets/1" {
		t.Fatalf("the drafts row: %+v", drafts)
	}
	if len(drafts[0].Body) != 0 {
		t.Fatalf("the body is the worker's to write: %s", drafts[0].Body)
	}
}

// A review site is a form to claim, so the checklist is written in Go and is
// on the draft before the response leaves.
func TestOutreachForAReviewSiteIsWrittenWithoutAJob(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	site := outreachSite(t, s, c)

	if st, out := c.post("/api/site/outreach", map[string]string{"url": "https://g2.com/categories/widgets"}, true); st != 201 {
		t.Fatalf("a review site: %d %v", st, out)
	}
	if n := jobsOfKind(t, s, "outreach"); n != 0 {
		t.Fatalf("a checklist needs no worker, got %d jobs", n)
	}
	drafts, err := s.DB.Drafts(context.Background(), site.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(drafts) != 1 || !strings.Contains(string(drafts[0].Body), "g2.com") {
		t.Fatalf("the checklist is stored with the draft: %+v", drafts)
	}
}

// The week's drafts are bounded by the plan, and the customer is told by how
// much and on which plan (spec/36 §1).
func TestOutreachIsLimitedPerWeekByPlan(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	site := outreachSite(t, s, c)
	setPlan(t, s, "owner@b.co", "indie")
	ctx := context.Background()
	if _, err := s.DB.Exec(ctx, `INSERT INTO drafts (site_id, kind, target)
		SELECT $1, 'outreach', 'https://reddit.com/r/widgets/1' FROM generate_series(1, 5)`, site.ID); err != nil {
		t.Fatal(err)
	}
	st, out := c.post("/api/site/outreach", map[string]string{"url": "https://reddit.com/r/widgets/1"}, true)
	if msg, _ := out["error"].(string); st != 429 || msg != "You have used all 5 outreach drafts this week on Indie." {
		t.Fatalf("the sixth on Indie: %d %v", st, out)
	}
	if n := jobsOfKind(t, s, "outreach"); n != 0 {
		t.Fatalf("%d jobs queued past the limit", n)
	}
	setPlan(t, s, "owner@b.co", "company")
	if st, out := c.post("/api/site/outreach", map[string]string{"url": "https://reddit.com/r/widgets/1"}, true); st != 201 {
		t.Fatalf("the sixth on Company: %d %v", st, out)
	}
}

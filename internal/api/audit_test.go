package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"geo/internal/crawl"
)

// The on-demand audit is a job, not a run: it spends cents on the customer's
// own server, it is capped at one a day, and nothing about it reaches the
// free rating (spec/22 §5).
func TestSiteAuditIsADailyJobAndNeverARun(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ctx := context.Background()
	ownerWithSite(t, s, c)
	activate(t, s, "owner@b.co") // an audit spends the customer's server, so it is the plan's
	site, _ := s.DB.SiteByUser(ctx, mustUser(t, s, "owner@b.co").ID)

	if st, _ := c.post("/api/site/audit", nil, false); st != 403 {
		t.Fatalf("a cookie-less POST is refused by the CSRF gate: %d", st)
	}
	if st, _ := c.post("/api/site/audit", nil, true); st != 202 {
		t.Fatalf("queueing the audit: %d", st)
	}
	var jobs, runs int
	s.DB.QueryRow(ctx, "SELECT count(*) FROM jobs WHERE kind = 'audit' AND done_at IS NULL").Scan(&jobs)
	s.DB.QueryRow(ctx, "SELECT count(*) FROM runs WHERE site_id = $1", site.ID).Scan(&runs)
	if jobs != 1 || runs != 0 {
		t.Fatalf("jobs=%d runs=%d, want one audit job and no run row", jobs, runs)
	}

	// Once the worker has looked, the next one waits a day.
	if err := s.DB.SetBotAudit(ctx, site.ID, []byte(`{"findings":[]}`)); err != nil {
		t.Fatal(err)
	}
	if st, out := c.post("/api/site/audit", nil, true); st != 429 || out["error"] == "" {
		t.Fatalf("a second audit inside a day: %d %v", st, out)
	}
}

// What the worker stores is what the customer reads back: the real findings
// of a real visit, not a summary written on the way through.
func TestSiteAuditReadsBackWhatTheCrawlersGot(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ctx := context.Background()
	ownerWithSite(t, s, c)
	site, _ := s.DB.SiteByUser(ctx, mustUser(t, s, "owner@b.co").ID)

	if _, out := c.get("/api/site/audit"); out["bot_audit"] != nil || out["bot_audit_at"] != nil {
		t.Fatalf("no audit yet: %v", out)
	}

	// A site that refuses GPTBot and serves everyone else, as the job sees it.
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/robots.txt":
			fmt.Fprint(w, "User-agent: *\nAllow: /\n")
		case r.URL.Path != "/":
			http.NotFound(w, r)
		case strings.Contains(r.Header.Get("User-Agent"), "GPTBot"):
			w.WriteHeader(http.StatusForbidden)
		default:
			fmt.Fprint(w, `<html><head><title>Acme</title></head><body><p>Acme Widgets makes widgets.</p></body></html>`)
		}
	}))
	defer fixture.Close()
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	cr.BotPace = time.Millisecond
	actx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	a, err := cr.BotAudit(actx, fixture.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(a)
	if err := s.DB.SetBotAudit(ctx, site.ID, raw); err != nil {
		t.Fatal(err)
	}

	st, out := c.get("/api/site/audit")
	if st != 200 || out["bot_audit_at"] == nil {
		t.Fatalf("reading the audit back: %d %v", st, out)
	}
	got, ok := out["bot_audit"].(map[string]any)
	if !ok {
		t.Fatalf("the stored audit is the payload: %v", out)
	}
	findings, _ := got["findings"].([]any)
	keys := map[string]bool{}
	for _, f := range findings {
		keys[f.(map[string]any)["key"].(string)] = true
	}
	if !keys["bot_blocked:GPTBot"] {
		t.Fatalf("the refused crawler is a finding: %v", findings)
	}
}

// Only a claimed site is ever fetched under a crawler's name, so the free
// rating carries no audit and its public page cannot show one.
func TestFreeRatingHasNoAudit(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	slug := finishedRating(t, s, "free.com", "someone@b.co")

	st, out := c.get("/api/r/" + slug)
	if st != 200 {
		t.Fatalf("public result: %d %v", st, out)
	}
	rt, _ := out["rating"].(map[string]any)
	if rt == nil {
		t.Fatalf("the public result carries the rating: %v", out)
	}
	if rt["BotAudit"] != nil {
		t.Fatalf("a free rating is never audited: %v", rt["BotAudit"])
	}
	// And the endpoint needs a session and a site of its own.
	if st, _ := c.post("/api/site/audit", nil, true); st != 401 && st != 404 {
		t.Fatalf("no session, no audit: %d", st)
	}
}

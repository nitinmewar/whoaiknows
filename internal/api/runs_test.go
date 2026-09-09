package api

import (
	"context"
	"testing"

	"geo/internal/auth"
)

func TestRunsListTheFreeRatingAndWeeklyRunsNewestFirst(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	ctx := context.Background()

	// The free rating the site was claimed from is run 1.
	st, out := c.get("/api/site/runs")
	if st != 200 {
		t.Fatalf("runs: %d %v", st, out)
	}
	runs := out["runs"].([]any)
	if len(runs) != 1 {
		t.Fatalf("expected the free rating alone, got %v", runs)
	}
	free := runs[0].(map[string]any)
	if free["kind"] != "free" || free["status"] != "done" || free["score"] != float64(63) || free["slug"] == "" || free["created_at"] == nil {
		t.Fatalf("free run view: %v", free)
	}

	// Weekly runs join it, newest first; a pending run has no score yet.
	site, err := s.DB.SiteByUser(ctx, mustUser(t, s, "owner@b.co").ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(ctx,
		`INSERT INTO runs (site_id, status, result, finished_at, created_at)
		 VALUES ($1, 'done', $2::jsonb, now(), now() + interval '1 hour')`,
		site.ID, `{"Overall":{"Score":70}}`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(ctx,
		`INSERT INTO runs (site_id, status, created_at) VALUES ($1, 'pending', now() + interval '2 hours')`, site.ID); err != nil {
		t.Fatal(err)
	}

	_, out = c.get("/api/site/runs")
	runs = out["runs"].([]any)
	if len(runs) != 3 {
		t.Fatalf("expected three runs, got %d: %v", len(runs), runs)
	}
	pending := runs[0].(map[string]any)
	done := runs[1].(map[string]any)
	if pending["kind"] != "weekly" || pending["status"] != "pending" || pending["score"] != nil {
		t.Fatalf("pending run first, unscored: %v", pending)
	}
	if done["kind"] != "weekly" || done["status"] != "done" || done["score"] != float64(70) || done["finished_at"] == nil {
		t.Fatalf("finished weekly run: %v", done)
	}
	if runs[2].(map[string]any)["kind"] != "free" {
		t.Fatalf("free rating last: %v", runs[2])
	}
}

func TestRunsNeedASiteAndASession(t *testing.T) {
	s, srv := testServer(t)
	anon := newClient(t, srv)
	if st, _ := anon.get("/api/site/runs"); st != 401 {
		t.Fatalf("anonymous: %d", st)
	}
	c := newClient(t, srv)
	s.DB.CreateUser(context.Background(), "a@b.co", auth.HashPassword("rightpassword"))
	c.post("/api/auth/login", map[string]string{"email": "a@b.co", "password": "rightpassword"}, true)
	if st, _ := c.get("/api/site/runs"); st != 404 {
		t.Fatalf("no site: %d", st)
	}
}

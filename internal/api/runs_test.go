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
	if _, err := s.DB.Exec(ctx,
		`INSERT INTO runs (site_id, status, error, finished_at, created_at) VALUES ($1, 'failed', 'crawl: no such host', now(), now() + interval '3 hours')`, site.ID); err != nil {
		t.Fatal(err)
	}

	_, out = c.get("/api/site/runs")
	runs = out["runs"].([]any)
	if len(runs) != 4 {
		t.Fatalf("expected four runs, got %d: %v", len(runs), runs)
	}
	// A customer must be able to see why a run failed.
	if failed := runs[0].(map[string]any); failed["status"] != "failed" || failed["error"] != "crawl: no such host" || failed["score"] != nil {
		t.Fatalf("failed run carries its reason: %v", failed)
	}
	pending := runs[1].(map[string]any)
	done := runs[2].(map[string]any)
	if pending["kind"] != "weekly" || pending["status"] != "pending" || pending["score"] != nil {
		t.Fatalf("pending run first, unscored: %v", pending)
	}
	if done["kind"] != "weekly" || done["status"] != "done" || done["score"] != float64(70) || done["finished_at"] == nil {
		t.Fatalf("finished weekly run: %v", done)
	}
	if runs[3].(map[string]any)["kind"] != "free" {
		t.Fatalf("free rating last: %v", runs[3])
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

func TestManualRunNeedsAPlanAndRunsOneAtATime(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	ctx := context.Background()

	// A run spends money, so the plan is checked on the server.
	if st, _ := c.post("/api/site/runs", nil, true); st != 403 {
		t.Fatalf("without a plan: %d", st)
	}
	u := mustUser(t, s, "owner@b.co")
	s.DB.Exec(ctx, `UPDATE users SET plan_status = 'active' WHERE id = $1`, u.ID)

	st, out := c.post("/api/site/runs", nil, true)
	if st != 201 || out["run"].(map[string]any)["status"] != "pending" {
		t.Fatalf("enqueue: %d %v", st, out)
	}
	if st, _ := c.post("/api/site/runs", nil, true); st != 409 {
		t.Fatalf("one run at a time: %d", st)
	}
	_, out = c.get("/api/site/runs")
	first := out["runs"].([]any)[0].(map[string]any)
	if first["kind"] != "weekly" || first["status"] != "pending" {
		t.Fatalf("the pending run heads the list: %v", first)
	}
}

func TestTrendIsOldestFirstWithEnginesPerFinishedRun(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	ctx := context.Background()
	site, err := s.DB.SiteByUser(ctx, mustUser(t, s, "owner@b.co").ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(ctx,
		`INSERT INTO runs (site_id, status, result, finished_at, created_at) VALUES ($1, 'done', $2::jsonb, now(), now() + interval '1 hour')`,
		site.ID, `{"Overall":{"Score":70},"PerEngine":[{"Engine":"chatgpt","Score":80},{"Engine":"gemini","Score":60}]}`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(ctx,
		`INSERT INTO runs (site_id, status, created_at) VALUES ($1, 'pending', now() + interval '2 hours')`, site.ID); err != nil {
		t.Fatal(err)
	}

	st, out := c.get("/api/site/trend")
	if st != 200 {
		t.Fatalf("trend: %d %v", st, out)
	}
	points := out["runs"].([]any)
	if len(points) != 2 {
		t.Fatalf("a pending run is not a point yet: %v", points)
	}
	free := points[0].(map[string]any)
	weekly := points[1].(map[string]any)
	if free["kind"] != "free" || free["score"] != float64(63) || free["at"] == nil {
		t.Fatalf("first point is the free rating: %v", free)
	}
	if weekly["kind"] != "weekly" || weekly["score"] != float64(70) || weekly["engines"].(map[string]any)["chatgpt"] != float64(80) {
		t.Fatalf("second point carries the per-engine scores: %v", weekly)
	}
}

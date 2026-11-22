package api

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"geo/internal/auth"
	"geo/internal/engine"
	"geo/internal/rating"
	"geo/internal/score"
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
	// Paying, with no site yet: the 404 has to be the handler's, not the gate's.
	activate(t, s, "a@b.co")
	if st, _ := c.get("/api/site/runs"); st != 404 {
		t.Fatalf("no site: %d", st)
	}
}

func TestManualRunNeedsAPlanAndRunsOneAtATime(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	ctx := context.Background()

	// A run spends money, so the plan is checked on the server: 402.
	noPlan(t, s, "owner@b.co")
	if st, _ := c.post("/api/site/runs", nil, true); st != 402 {
		t.Fatalf("without a plan: %d", st)
	}
	u := mustUser(t, s, "owner@b.co")
	s.DB.Exec(ctx, `UPDATE users SET plan_status = 'active' WHERE id = $1`, u.ID)

	st, out := c.post("/api/site/runs", nil, true)
	if st != 201 || out["run"].(map[string]any)["status"] != "pending" || out["run"].(map[string]any)["kind"] != "manual" {
		t.Fatalf("enqueue: %d %v", st, out)
	}
	if st, _ := c.post("/api/site/runs", nil, true); st != 409 {
		t.Fatalf("one run at a time: %d", st)
	}
	_, out = c.get("/api/site/runs")
	first := out["runs"].([]any)[0].(map[string]any)
	if first["kind"] != "manual" || first["status"] != "pending" {
		t.Fatalf("the pending run heads the list: %v", first)
	}

	// A second run within 24 hours would ask the same answers again, so it
	// is refused however the first one ended (spec/20, spec/35).
	site, _ := s.DB.SiteByUser(ctx, u.ID)
	s.DB.Exec(ctx, `UPDATE runs SET status = 'done' WHERE site_id = $1`, site.ID)
	st, out = c.post("/api/site/runs", nil, true)
	if st != 429 || !strings.Contains(out["error"].(string), "24 hours") || out["next_run_at"] == nil {
		t.Fatalf("a second run within 24 hours is refused with its time: %d %v", st, out)
	}

	// The Monday run is the plan's; the customer gets three a week on top.
	// The fourth is refused with the date of the next scheduled one.
	backdate(t, s, site.ID)
	if _, err := s.DB.CreateRun(ctx, site.ID, "weekly"); err != nil {
		t.Fatal(err)
	}
	s.DB.Exec(ctx, `UPDATE runs SET status = 'done' WHERE site_id = $1`, site.ID)
	for i := 0; i < 2; i++ {
		backdate(t, s, site.ID)
		if st, out := c.post("/api/site/runs", nil, true); st != 201 {
			t.Fatalf("manual run %d of the week: %d %v", i+2, st, out)
		}
		s.DB.Exec(ctx, `UPDATE runs SET status = 'done' WHERE site_id = $1`, site.ID)
	}
	backdate(t, s, site.ID)
	st, out = c.post("/api/site/runs", nil, true)
	if st != 429 || !strings.Contains(out["error"].(string), "a week") {
		t.Fatalf("the fourth manual run in a week is refused: %d %v", st, out)
	}
	// Runs older than a week do not count.
	s.DB.Exec(ctx, `UPDATE runs SET created_at = now() - interval '8 days' WHERE site_id = $1`, site.ID)
	if st, _ := c.post("/api/site/runs", nil, true); st != 201 {
		t.Fatalf("last week's runs are not this week's: %d", st)
	}
}

// The page shows when the next run may start, so the list and the refusal
// both carry next_run_at while a run is blocked and neither does once the
// 24 hours are up (spec/35 §1).
func TestNextRunAtIsTheLastRunPlusTwentyFourHours(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	ctx := context.Background()
	site, _ := s.DB.SiteByUser(ctx, mustUser(t, s, "owner@b.co").ID)

	if _, out := c.get("/api/site/runs"); out["next_run_at"] != nil {
		t.Fatalf("no runs yet, nothing to wait for: %v", out)
	}
	if _, err := s.DB.Exec(ctx,
		`INSERT INTO runs (site_id, kind, status, finished_at, created_at) VALUES ($1, 'manual', 'done', now(), now() - interval '23 hours')`, site.ID); err != nil {
		t.Fatal(err)
	}
	hourAhead := func(what string, v any) {
		t.Helper()
		str, _ := v.(string)
		at, err := time.Parse(time.RFC3339, str)
		if err != nil {
			t.Fatalf("%s next_run_at %q: %v", what, str, err)
		}
		if gap := time.Until(at); gap < 59*time.Minute || gap > 61*time.Minute {
			t.Fatalf("%s: next run should be an hour away, is %v", what, gap)
		}
	}
	_, out := c.get("/api/site/runs")
	hourAhead("list", out["next_run_at"])
	st, out := c.post("/api/site/runs", nil, true)
	if st != 429 {
		t.Fatalf("23 hours after the last run: %d %v", st, out)
	}
	hourAhead("refusal", out["next_run_at"])

	s.DB.Exec(ctx, `UPDATE runs SET created_at = now() - interval '25 hours' WHERE site_id = $1`, site.ID)
	if _, out := c.get("/api/site/runs"); out["next_run_at"] != nil {
		t.Fatalf("25 hours on, a run may start now: %v", out)
	}
	if st, out := c.post("/api/site/runs", nil, true); st != 201 {
		t.Fatalf("25 hours after the last run: %d %v", st, out)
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
		site.ID, `{"Overall":{"Score":70},"PerEngine":[{"Engine":"chatgpt","Score":80},{"Engine":"gemini","Score":60}],"Models":{"chatgpt":"openai/gpt-5.5","gemini":"google/gemini-3.5-flash-lite"}}`); err != nil {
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
	// The model behind each engine rides along, so the chart can mark the
	// run where one changed; a rating from before the field has none.
	if weekly["models"].(map[string]any)["chatgpt"] != "openai/gpt-5.5" {
		t.Fatalf("point carries the models: %v", weekly)
	}
	if m, ok := free["models"]; ok && m != nil && len(m.(map[string]any)) != 0 {
		t.Fatalf("an old rating has no models to report: %v", free)
	}
}

// The dashboard must render the newest tracked run. Before this it rendered
// the free rating the site was claimed from, for ever, so a weekly run
// changed nothing on screen.
func TestLatestIsTheNewestRunNotTheFirstRating(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ctx := context.Background()
	slug := finishedRating(t, s, "acme.com", "owner@b.co")
	s.DB.CreateUser(ctx, "owner@b.co", auth.HashPassword("rightpassword"))
	c.post("/api/auth/login", map[string]string{"email": "owner@b.co", "password": "rightpassword"}, true)
	c.post("/api/site", map[string]string{"slug": slug}, true)
	activate(t, s, "owner@b.co")
	u := mustUser(t, s, "owner@b.co")
	site, _ := s.DB.SiteByUser(ctx, u.ID)

	// With no tracked run, the claimed free rating stands in, with its slug.
	st, out := c.get("/api/site/latest")
	if st != 200 || out["kind"] != "free" || out["slug"] != slug || out["rating"] == nil {
		t.Fatalf("free rating: %d %v", st, out)
	}

	runID, err := s.DB.CreateRun(ctx, site.ID, "weekly")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(rating.Rating{
		Domain: "acme.com", Overall: score.Breakdown{Score: 71, Mentioned: 9, Attempted: 20},
		Answers: []engine.Answer{{Engine: "chatgpt", Query: "q", Text: "the paid detail"}},
		Pages:   []rating.PageNote{{URL: "https://big.example/roundup", Fetched: true, Title: "Roundup"}},
		CostUSD: 4.2,
	})
	if err := s.DB.FinishRun(ctx, runID, raw, 4.2, ""); err != nil {
		t.Fatal(err)
	}

	st, out = c.get("/api/site/latest")
	rt, _ := out["rating"].(map[string]any)
	if st != 200 || out["kind"] != "weekly" || rt == nil || rt["Overall"].(map[string]any)["Score"].(float64) != 71 {
		t.Fatalf("weekly run: %d %v", st, out)
	}
	// The summary is not the paid report: no answers, no cost of our own.
	if rt["Answers"] != nil || rt["CostUSD"] != nil && rt["CostUSD"].(float64) != 0 {
		t.Fatalf("latest must strip answers and cost: %v", rt)
	}
	// The read pages are the dashboard's, not the paid report's alone.
	if pages, _ := rt["Pages"].([]any); len(pages) != 1 {
		t.Fatalf("latest keeps the read pages: %v", rt["Pages"])
	}

	// The run's own full report needs a LIVE plan, where everything above
	// this line needs only a plan that once existed. That is the whole
	// difference between the dashboard and the report.
	path := "/api/site/runs/" + fmt.Sprint(int64(out["id"].(float64))) + "/full"
	noPlan(t, s, "owner@b.co")
	if st, _ := c.get(path); st != 402 {
		t.Fatalf("unpaid account: %d", st)
	}
	s.DB.Exec(ctx, `UPDATE users SET plan_status = 'active' WHERE id = $1`, u.ID)
	st, out = c.get(path)
	rt, _ = out["rating"].(map[string]any)
	if st != 200 || rt == nil || rt["Answers"] == nil {
		t.Fatalf("full run report: %d %v", st, out)
	}
	if st, _ := c.get("/api/site/runs/999999/full"); st != 404 {
		t.Fatalf("another site's run: %d", st)
	}
	// A stranger with a plan gets nothing, not even a 500.
	other := signedIn(t, s, srv, "stranger@b.co")
	s.DB.Exec(ctx, `UPDATE users SET plan_status = 'active' WHERE email = 'stranger@b.co'`)
	if st, _ := other.get(path); st != 404 {
		t.Fatalf("stranger: %d", st)
	}
	if st, _ := other.get("/api/site/latest"); st != 404 {
		t.Fatalf("stranger with no site: %d", st)
	}
}

// Share of voice per run is what makes the board worth opening again: the
// customer sees who gained on them and who turned up for the first time.
func TestShareTrendIsPercentPerRunWithEntrants(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ctx := context.Background()
	slug := finishedRating(t, s, "acme.com", "owner@b.co")
	s.DB.CreateUser(ctx, "owner@b.co", auth.HashPassword("rightpassword"))
	c.post("/api/auth/login", map[string]string{"email": "owner@b.co", "password": "rightpassword"}, true)
	c.post("/api/site", map[string]string{"slug": slug}, true)
	activate(t, s, "owner@b.co")
	site, _ := s.DB.SiteByUser(ctx, mustUser(t, s, "owner@b.co").ID)

	share := func(rows ...rating.SOVRow) []byte {
		raw, _ := json.Marshal(rating.Rating{Domain: "acme.com", ShareOfVoice: rows})
		return raw
	}
	first, err := s.DB.CreateRun(ctx, site.ID, "weekly")
	if err != nil {
		t.Fatal(err)
	}
	s.DB.FinishRun(ctx, first, share(
		rating.SOVRow{Brand: "Acme Widgets", Own: true, Total: 5},
		rating.SOVRow{Brand: "Widgetron", Total: 15},
	), 1, "")
	backdate(t, s, site.ID)
	second, _ := s.DB.CreateRun(ctx, site.ID, "weekly")
	// A bigger week: counts rise but Acme's share of them falls.
	s.DB.FinishRun(ctx, second, share(
		rating.SOVRow{Brand: "Acme Widgets", Own: true, Total: 8},
		rating.SOVRow{Brand: "Widgetron", Total: 24},
		rating.SOVRow{Brand: "Gizmo", Total: 8},
	), 1, "")

	st, out := c.get("/api/site/share")
	runs, _ := out["runs"].([]any)
	// Two points, not three: the claimed free rating carries no share of
	// voice, and a run with nothing to plot is left out rather than drawn
	// as a zero.
	if st != 200 || len(runs) != 2 {
		t.Fatalf("oldest first, runs with share only: %d %v", st, out)
	}
	// Percent, not counts: Acme was named more often and still lost ground.
	a := runs[0].(map[string]any)["share"].(map[string]any)
	b := runs[1].(map[string]any)["share"].(map[string]any)
	if a["Acme Widgets"].(float64) != 25 || b["Acme Widgets"].(float64) != 20 {
		t.Fatalf("share must be a percentage: %v then %v", a, b)
	}
	if b["Widgetron"].(float64) != 60 {
		t.Fatalf("widgetron: %v", b)
	}
	entered, _ := out["entered"].([]any)
	if len(entered) != 1 || entered[0] != "Gizmo" {
		t.Fatalf("a brand that was not there last week is news: %v", entered)
	}
	// A paying stranger, so the 404 is "you have no site", not "you have no plan".
	stranger := signedIn(t, s, srv, "stranger@b.co")
	activate(t, s, "stranger@b.co")
	if st, _ := stranger.get("/api/site/share"); st != 404 {
		t.Fatalf("a stranger has no share to read: %d", st)
	}
}

// The noise rule from spec/43 §3: a move is real when it is larger than two
// standard errors of the difference between the two rates.
func TestRealMoveIsTwoStandardErrors(t *testing.T) {
	cases := []struct {
		before, n1, now, n2 int
		want                bool
	}{
		{12, 50, 18, 50, false}, // the spec's worked example: 0.12 < 0.18
		{12, 50, 24, 50, true},  // 0.24 > 0.186
		{0, 50, 0, 50, false},   // no move at all
		// From nothing, the variance is the new side's alone: 0.1×0.9/50 =
		// 0.0018, two standard errors 0.085, and the move is 0.1. Five answers
		// out of fifty from zero is real.
		{0, 50, 5, 50, true},
		{10, 40, 15, 60, false}, // different n, the same rate: 25% both times
		{12, 0, 24, 50, false},  // a run with no answers compares with nothing
	}
	for _, c := range cases {
		if got := realMove(c.before, c.n1, c.now, c.n2); got != c.want {
			t.Errorf("%d/%d → %d/%d: real %v, want %v", c.before, c.n1, c.now, c.n2, got, c.want)
		}
	}
}

// Each point carries its answers and the answers naming each brand, and the
// response says which moves since the last run are real (spec/43 §3).
func TestShareTrendSaysWhichMovesAreReal(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	ctx := context.Background()
	site, _ := s.DB.SiteByUser(ctx, mustUser(t, s, "owner@b.co").ID)

	run := func(queries []string, rows ...rating.SOVRow) {
		t.Helper()
		backdate(t, s, site.ID)
		raw, _ := json.Marshal(rating.Rating{
			Domain: "acme.com", Queries: queries, ShareOfVoice: rows,
			Overall:   score.Breakdown{Attempted: 50},
			PerEngine: []rating.EngineScore{{Engine: "chatgpt", Breakdown: score.Breakdown{Attempted: 25}}, {Engine: "gemini", Breakdown: score.Breakdown{Attempted: 25}}},
		})
		id, err := s.DB.CreateRun(ctx, site.ID, "weekly")
		if err != nil {
			t.Fatal(err)
		}
		if err := s.DB.FinishRun(ctx, id, raw, 1, ""); err != nil {
			t.Fatal(err)
		}
	}
	qs := []string{"best crm", "cheap crm"}
	run(qs, rating.SOVRow{Brand: "Acme", Own: true, Total: 10}, rating.SOVRow{Brand: "Widgetron", Total: 12}, rating.SOVRow{Brand: "Gizmo", Total: 12})
	// The same prompts in another order: a set, not a list.
	run([]string{"cheap crm", "best crm"}, rating.SOVRow{Brand: "Acme", Own: true, Total: 10}, rating.SOVRow{Brand: "Widgetron", Total: 18},
		rating.SOVRow{Brand: "Gizmo", Total: 24}, rating.SOVRow{Brand: "Newco", Total: 3})

	_, out := c.get("/api/site/share")
	runs, _ := out["runs"].([]any)
	if len(runs) != 2 {
		t.Fatalf("runs: %v", out)
	}
	p := runs[1].(map[string]any)
	if p["answers"] != 50.0 || p["mentions"].(map[string]any)["Acme"] != 10.0 || p["mentions"].(map[string]any)["Gizmo"] != 24.0 {
		t.Fatalf("answers and mentions per point: %v", p)
	}
	if out["comparable"] != true {
		t.Fatalf("same prompts, same engines: %v", out)
	}
	ch, _ := out["change"].(map[string]any)
	get := func(b string) map[string]any { m, _ := ch[b].(map[string]any); return m }
	if w := get("Widgetron"); w["before"] != 12.0 || w["now"] != 18.0 || w["real"] != false {
		t.Fatalf("12 to 18 of 50 is noise: %v", ch)
	}
	if g := get("Gizmo"); g["real"] != true {
		t.Fatalf("12 to 24 of 50 is real: %v", ch)
	}
	if n := get("Newco"); n["new"] != true || n["before"] != 0.0 {
		t.Fatalf("a brand absent last run is new: %v", ch)
	}
	if a := get("Acme"); a == nil || a["real"] != false {
		t.Fatalf("our own brand is compared too: %v", ch)
	}

	// A different prompt set is not compared, whatever the counts did.
	run([]string{"best crm", "crm for agencies"}, rating.SOVRow{Brand: "Acme", Own: true, Total: 40}, rating.SOVRow{Brand: "Widgetron", Total: 2})
	_, out = c.get("/api/site/share")
	if ch, _ := out["change"].(map[string]any); out["comparable"] != false || len(ch) != 0 {
		t.Fatalf("different prompts: %v %v", out["comparable"], out["change"])
	}
}

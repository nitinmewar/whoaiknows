package db

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

// backdate moves a site's runs one day into the past, so a test can build
// several days of history without waiting for the one-run-a-day rule.
func backdate(t *testing.T, d *DB, siteID int64) {
	t.Helper()
	if _, err := d.Exec(context.Background(), `UPDATE runs SET created_at = created_at - interval '1 day' WHERE site_id = $1`, siteID); err != nil {
		t.Fatal(err)
	}
}

func TestRunLifecycle(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, err := d.CreateUser(ctx, "a@b.co", "hash")
	if err != nil {
		t.Fatal(err)
	}
	site, err := d.CreateSite(ctx, u.ID, "acme.com")
	if err != nil {
		t.Fatal(err)
	}

	// Creating a run records it as pending and queues the job that will do it.
	id, err := d.CreateRun(ctx, site.ID, "weekly")
	if err != nil || id == 0 {
		t.Fatalf("create run: %d %v", id, err)
	}
	if _, err := d.CreateRun(ctx, site.ID, "manual"); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("a second run while one is pending must be refused, got %v", err)
	}
	job, err := d.ClaimJob(ctx)
	if err != nil || job == nil || job.Kind != "weekly_run" || job.Payload.RunID != id || job.Payload.SiteID != site.ID {
		t.Fatalf("queued job: %+v %v", job, err)
	}

	// Finishing stores the result, the cost and the time, and frees the slot.
	if err := d.FinishRun(ctx, id, []byte(`{"Overall":{"Score":70}}`), 1.25, ""); err != nil {
		t.Fatal(err)
	}
	r, err := d.Run(ctx, id)
	if err != nil || r.Status != "done" || r.Kind != "weekly" || r.CostUSD != 1.25 || r.FinishedAt == nil || !strings.Contains(string(r.Result), "70") {
		t.Fatalf("finished run: %+v %v", r, err)
	}
	// A second run within 24 hours would sample the same answers, so it is
	// refused however the first one ended. A day later is fine.
	if _, err := d.CreateRun(ctx, site.ID, "manual"); !errors.Is(err, ErrTooSoon) {
		t.Fatalf("a second run within 24 hours must be refused, got %v", err)
	}
	backdate(t, d, site.ID)
	id2, err := d.CreateRun(ctx, site.ID, "manual")
	if err != nil {
		t.Fatalf("a new run the next day: %v", err)
	}
	if err := d.FinishRun(ctx, id2, nil, 0.1, "cost cap reached"); err != nil {
		t.Fatal(err)
	}
	runs, err := d.Runs(ctx, site.ID)
	if err != nil || len(runs) != 2 || runs[0].ID != id2 || runs[0].Status != "failed" || runs[0].Kind != "manual" || runs[1].ID != id {
		t.Fatalf("runs newest first with the failure recorded: %+v %v", runs, err)
	}
	// The weekly cap counts only what the customer started: the scheduled
	// run is the plan's, not one of their three.
	if n, err := d.ManualRunsSince(ctx, site.ID, time.Now().Add(-7*24*time.Hour)); err != nil || n != 1 {
		t.Fatalf("manual runs this week: %d %v", n, err)
	}
	if r2, _ := d.Run(ctx, id2); r2.Error != "cost cap reached" {
		t.Fatalf("failure reason kept: %+v", r2)
	}
}

func TestActiveSitesAreTheOnesToRunWeekly(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	for _, u := range []struct{ email, plan string }{{"paid@b.co", "active"}, {"lapsed@b.co", "canceled"}, {"trial@b.co", "none"}} {
		usr, err := d.CreateUser(ctx, u.email, "hash")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := d.CreateSite(ctx, usr.ID, strings.TrimSuffix(u.email, "@b.co")+".com"); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Exec(ctx, `UPDATE users SET plan_status = $2 WHERE id = $1`, usr.ID, u.plan); err != nil {
			t.Fatal(err)
		}
	}
	sites, err := d.ActiveSites(ctx)
	if err != nil || len(sites) != 1 || sites[0].Domain != "paid.com" {
		t.Fatalf("only the paying site runs: %+v %v", sites, err)
	}
}

// SpendToday is the number the daily cap reads before a tracked run spends
// anything: what finished runs cost since midnight UTC, across every site.
func TestSpendTodaySumsFinishedRunsAcrossSites(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, _ := d.CreateUser(ctx, "a@b.co", "hash")
	s1, _ := d.CreateSite(ctx, u.ID, "acme.com")
	u2, _ := d.CreateUser(ctx, "c@d.co", "hash")
	s2, _ := d.CreateSite(ctx, u2.ID, "gizmo.com")
	if n, err := d.SpendToday(ctx); err != nil || n != 0 {
		t.Fatalf("nothing spent yet: %v %v", n, err)
	}
	r1, _ := d.CreateRun(ctx, s1.ID, "weekly")
	d.FinishRun(ctx, r1, []byte(`{}`), 1.25, "")
	r2, _ := d.CreateRun(ctx, s2.ID, "weekly")
	d.FinishRun(ctx, r2, nil, 0.40, "cost cap")
	backdate(t, d, s1.ID)                      // created yesterday, finished today: still today's spend
	r3, _ := d.CreateRun(ctx, s1.ID, "manual") // pending: has not spent
	_ = r3
	n, err := d.SpendToday(ctx)
	if err != nil || n < 1.649 || n > 1.651 {
		t.Fatalf("done and failed runs both count, pending ones do not: %v %v", n, err)
	}
	// Yesterday's spend is yesterday's.
	d.Exec(ctx, `UPDATE runs SET finished_at = finished_at - interval '1 day' WHERE id = $1`, r1)
	if n, _ := d.SpendToday(ctx); n < 0.399 || n > 0.401 {
		t.Fatalf("only today counts: %v", n)
	}
}

// Finishing a run also stores what each engine cost and how it did, small
// enough for an admin view to read across every run without loading a
// quarter-megabyte result each. One SQL definition serves the write and
// the backfill of history, so the two can never disagree.
func TestFinishStoresPerEngineStats(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, _ := d.CreateUser(ctx, "a@b.co", "hash")
	site, _ := d.CreateSite(ctx, u.ID, "acme.com")
	id, _ := d.CreateRun(ctx, site.ID, "weekly")
	result := []byte(`{"Domain":"acme.com","Answers":[
		{"engine":"chatgpt","cost_usd":0.02,"searched":true},
		{"engine":"chatgpt","cost_usd":0.03,"searched":false},
		{"engine":"claude","cost_usd":0.07,"searched":true},
		{"engine":"aio","cost_usd":0,"err":"aio: SERPER_API_KEY not configured"}
	]}`)
	if err := d.FinishRun(ctx, id, result, 0.31, ""); err != nil {
		t.Fatal(err)
	}
	var raw []byte
	if err := d.QueryRow(ctx, `SELECT engines FROM runs WHERE id = $1`, id).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var got map[string]map[string]float64
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("%v: %s", err, raw)
	}
	want := map[string]map[string]float64{
		"chatgpt": {"usd": 0.05, "ok": 2, "missing": 0, "searched": 1},
		"claude":  {"usd": 0.07, "ok": 1, "missing": 0, "searched": 1},
		"aio":     {"usd": 0, "ok": 0, "missing": 1, "searched": 0},
		"llm":     {"usd": 0.19}, // the run's total less every answer: judge and writer
	}
	for eng, w := range want {
		for k, v := range w {
			if g := got[eng][k]; g < v-0.0001 || g > v+0.0001 {
				t.Fatalf("%s.%s = %v, want %v (all: %s)", eng, k, g, v, raw)
			}
		}
	}
	// A run that failed before it had answers records only what it cost, and
	// a stored rating whose Answers is JSON null (a Go nil slice) is not an
	// error either.
	backdate(t, d, site.ID)
	id2, _ := d.CreateRun(ctx, site.ID, "weekly")
	if err := d.FinishRun(ctx, id2, []byte(`{"Domain":"acme.com","Answers":null}`), 0, "crawl: boom"); err != nil {
		t.Fatal(err)
	}
	d.QueryRow(ctx, `SELECT engines FROM runs WHERE id = $1`, id2).Scan(&raw)
	got = nil
	json.Unmarshal(raw, &got)
	if len(got) != 1 || got["llm"]["usd"] != 0 {
		t.Fatalf("no answers, no engines: %s", raw)
	}
	// The free rating stores the same shape.
	slug, _, _, _ := d.CreateRating(ctx, RatingReq{Domain: "acme.com", Email: "a@b.co", IPHash: "iphash"}, &Limits{PerEmail: 5, PerIPPerDay: 5, DailyCap: 100})
	row, _ := d.Rating(ctx, slug)
	d.FinishRating(ctx, row.ID, result, 0.31, "")
	d.QueryRow(ctx, `SELECT engines FROM free_ratings WHERE id = $1`, row.ID).Scan(&raw)
	json.Unmarshal(raw, &got)
	if got["claude"]["usd"] < 0.069 || got["llm"]["usd"] < 0.189 {
		t.Fatalf("free rating engines: %s", raw)
	}
}

// A tracked run reports what it has learned while it is running, exactly as a
// free rating has since spec/07: same shape, same clearing rule. Without the
// column and SetRunProgress, a customer who had just paid for a run watched a
// blank page for ten minutes while an anonymous stranger watching a free
// rating saw every page and every answer land (spec/26 §3 step 4).
func TestARunReportsItsProgressAndForgetsItWhenItFinishes(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, err := d.CreateUser(ctx, "live@b.co", "hash")
	if err != nil {
		t.Fatal(err)
	}
	site, err := d.CreateSite(ctx, u.ID, "acme.com")
	if err != nil {
		t.Fatal(err)
	}
	id, err := d.CreateRun(ctx, site.ID, "first")
	if err != nil {
		t.Fatal(err)
	}
	if r, err := d.Run(ctx, id); err != nil || r.Kind != "first" || len(r.Progress) != 0 {
		t.Fatalf("a run starts with no progress: %+v %v", r, err)
	}

	snap := []byte(`{"stage":"engines","attempt":1,"pages":11}`)
	if err := d.SetRunProgress(ctx, id, snap); err != nil {
		t.Fatal(err)
	}
	// Through every reader: the single run the live page polls and the list
	// the Runs page draws, or the feed exists on one screen only.
	r, err := d.Run(ctx, id)
	if err != nil || !strings.Contains(string(r.Progress), `"engines"`) {
		t.Fatalf("Run drops the progress: %+v %v", r, err)
	}
	list, err := d.Runs(ctx, site.ID)
	if err != nil || len(list) != 1 || !strings.Contains(string(list[0].Progress), `"engines"`) {
		t.Fatalf("Runs drops the progress: %+v %v", list, err)
	}

	// Finishing clears it: a finished run's progress is its report.
	if err := d.FinishRun(ctx, id, []byte(`{"Overall":{"Score":70}}`), 1.25, ""); err != nil {
		t.Fatal(err)
	}
	if r, err := d.Run(ctx, id); err != nil || len(r.Progress) != 0 {
		t.Fatalf("a finished run keeps no progress: %+v %v", r, err)
	}
	// And a snapshot arriving late from a worker that has not noticed cannot
	// resurrect it: the write is for pending runs only.
	if err := d.SetRunProgress(ctx, id, snap); err != nil {
		t.Fatal(err)
	}
	if r, _ := d.Run(ctx, id); len(r.Progress) != 0 {
		t.Fatalf("a finished run must stay finished: %+v", r)
	}
}

// The gap is a rolling 24 hours, not a UTC calendar day (spec/35 §1): a run
// at 11:24 PM and a click at 1:29 AM the next day are two hours apart, and
// the next run is due exactly 24 hours after the last one started.
func TestTheNextRunIsDueTwentyFourHoursAfterTheLast(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, _ := d.CreateUser(ctx, "a@b.co", "hash")
	site, _ := d.CreateSite(ctx, u.ID, "acme.com")

	if next, err := d.NextRunAt(ctx, site.ID); err != nil || next != nil {
		t.Fatalf("a site with no runs may run now: %v %v", next, err)
	}
	id, err := d.CreateRun(ctx, site.ID, "manual")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.FinishRun(ctx, id, []byte(`{}`), 0, ""); err != nil {
		t.Fatal(err)
	}
	d.Exec(ctx, `UPDATE runs SET created_at = now() - interval '23 hours' WHERE id = $1`, id)
	if _, err := d.CreateRun(ctx, site.ID, "manual"); !errors.Is(err, ErrTooSoon) {
		t.Fatalf("23 hours after the last run is too soon, got %v", err)
	}
	next, err := d.NextRunAt(ctx, site.ID)
	if err != nil || next == nil {
		t.Fatalf("next run while blocked: %v %v", next, err)
	}
	if gap := time.Until(*next); gap < 59*time.Minute || gap > 61*time.Minute {
		t.Fatalf("next run should be an hour away, is %v", gap)
	}

	d.Exec(ctx, `UPDATE runs SET created_at = now() - interval '25 hours' WHERE id = $1`, id)
	if next, err := d.NextRunAt(ctx, site.ID); err != nil || next != nil {
		t.Fatalf("25 hours on, a run may start now: %v %v", next, err)
	}
	if _, err := d.CreateRun(ctx, site.ID, "manual"); err != nil {
		t.Fatalf("25 hours after the last run is allowed: %v", err)
	}
}

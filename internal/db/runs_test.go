package db

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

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
	id, err := d.CreateRun(ctx, site.ID)
	if err != nil || id == 0 {
		t.Fatalf("create run: %d %v", id, err)
	}
	if _, err := d.CreateRun(ctx, site.ID); !errors.Is(err, ErrDuplicate) {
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
	if err != nil || r.Status != "done" || r.CostUSD != 1.25 || r.FinishedAt == nil || !strings.Contains(string(r.Result), "70") {
		t.Fatalf("finished run: %+v %v", r, err)
	}
	id2, err := d.CreateRun(ctx, site.ID)
	if err != nil {
		t.Fatalf("a new run after the last finished: %v", err)
	}
	if err := d.FinishRun(ctx, id2, nil, 0.1, "cost cap reached"); err != nil {
		t.Fatal(err)
	}
	runs, err := d.Runs(ctx, site.ID)
	if err != nil || len(runs) != 2 || runs[0].ID != id2 || runs[0].Status != "failed" || runs[1].ID != id {
		t.Fatalf("runs newest first with the failure recorded: %+v %v", runs, err)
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
	r1, _ := d.CreateRun(ctx, s1.ID)
	d.FinishRun(ctx, r1, []byte(`{}`), 1.25, "")
	r2, _ := d.CreateRun(ctx, s2.ID)
	d.FinishRun(ctx, r2, nil, 0.40, "cost cap")
	r3, _ := d.CreateRun(ctx, s1.ID) // pending: has not spent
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
	id, _ := d.CreateRun(ctx, site.ID)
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
	id2, _ := d.CreateRun(ctx, site.ID)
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
	slug, _, _ := d.CreateRating(ctx, "acme.com", "a@b.co", "iphash", Limits{PerEmail: 5, PerIPPerDay: 5, DailyCap: 100})
	row, _ := d.Rating(ctx, slug)
	d.FinishRating(ctx, row.ID, result, 0.31, "")
	d.QueryRow(ctx, `SELECT engines FROM free_ratings WHERE id = $1`, row.ID).Scan(&raw)
	json.Unmarshal(raw, &got)
	if got["claude"]["usd"] < 0.069 || got["llm"]["usd"] < 0.189 {
		t.Fatalf("free rating engines: %s", raw)
	}
}

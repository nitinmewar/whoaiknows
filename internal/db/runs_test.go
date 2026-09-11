package db

import (
	"context"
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

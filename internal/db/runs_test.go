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

package db

import (
	"context"
	"testing"

	"geo/internal/rating"
)

func oppSite(t *testing.T, d *DB) (context.Context, int64) {
	t.Helper()
	ctx := context.Background()
	u, err := d.CreateUser(ctx, "o@x.com", "h")
	if err != nil {
		t.Fatal(err)
	}
	site, err := d.CreateSite(ctx, u.ID, "acme.com")
	if err != nil {
		t.Fatal(err)
	}
	return ctx, site.ID
}

func listed(t *testing.T, d *DB, siteID int64, run []rating.Opportunity, url string) Opportunity {
	t.Helper()
	list, err := d.ListOpportunities(context.Background(), siteID, run)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range list {
		if o.URL == url {
			return o
		}
	}
	return Opportunity{}
}

// Won is counted, not clicked: the run-end sweep marks the page the week it
// starts citing us, and records which run proved it (spec/22 §4.2).
func TestTheSweepWinsAnOpportunityAndTheCustomerCannot(t *testing.T) {
	d := testDB(t)
	ctx, siteID := oppSite(t, d)
	run := []rating.Opportunity{{URL: "https://g2.com/x", Host: "g2.com", Kind: "review", Answers: 2}}

	// A page nobody has touched reads as new.
	if o := listed(t, d, siteID, run, "https://g2.com/x"); o.Status != "new" || o.Answers != 2 {
		t.Fatalf("a fresh opportunity: %+v", o)
	}
	if err := d.UpsertOpportunityStatus(ctx, siteID, "https://g2.com/x", "contacted"); err != nil {
		t.Fatal(err)
	}
	// Won and anything off the list are the customer's to ask for and ours to refuse.
	for _, bad := range []string{"won", "", "WON", "deleted"} {
		if err := d.UpsertOpportunityStatus(ctx, siteID, "https://g2.com/x", bad); err == nil {
			t.Fatalf("status %q must be refused", bad)
		}
	}
	if o := listed(t, d, siteID, run, "https://g2.com/x"); o.Status != "contacted" {
		t.Fatalf("a refused status must not overwrite the real one: %+v", o)
	}

	runID := newRun(t, d, siteID)
	if err := d.MarkOpportunitiesWon(ctx, siteID, runID, []string{"https://g2.com/x"}); err != nil {
		t.Fatal(err)
	}
	o := listed(t, d, siteID, run, "https://g2.com/x")
	if o.Status != "won" || o.WonRunID == nil || *o.WonRunID != runID {
		t.Fatalf("the sweep names the run that proved it: %+v", o)
	}
	// A later run does not rewrite when the win happened.
	later := newRun(t, d, siteID)
	if err := d.MarkOpportunitiesWon(ctx, siteID, later, []string{"https://g2.com/x"}); err != nil {
		t.Fatal(err)
	}
	if got := listed(t, d, siteID, run, "https://g2.com/x"); *got.WonRunID != runID {
		t.Fatalf("the first win is the honest one: %+v", got)
	}
	if err := d.MarkOpportunitiesWon(ctx, siteID, later, nil); err != nil {
		t.Fatal(err)
	}
}

// The work a customer did on a page does not disappear in a week the engines
// happen not to cite it (spec/22 §4.2).
func TestStatusSurvivesARunThatNoLongerCitesTheURL(t *testing.T) {
	d := testDB(t)
	ctx, siteID := oppSite(t, d)
	if err := d.UpsertOpportunityStatus(ctx, siteID, "https://reddit.com/r/crm/1", "contacted"); err != nil {
		t.Fatal(err)
	}
	if err := d.UpsertOpportunityStatus(ctx, siteID, "https://old.example/gone", "skip"); err != nil {
		t.Fatal(err)
	}
	// This week's run cites neither, and one page the table has never seen.
	run := []rating.Opportunity{{URL: "https://g2.com/x", Host: "g2.com", Kind: "review", Answers: 3}}
	list, err := d.ListOpportunities(ctx, siteID, run)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 3 || list[0].URL != "https://g2.com/x" || list[0].Answers != 3 {
		t.Fatalf("this run's list comes first, ranked: %+v", list)
	}
	rest := map[string]Opportunity{list[1].URL: list[1], list[2].URL: list[2]}
	kept := rest["https://reddit.com/r/crm/1"]
	if kept.Status != "contacted" || kept.Answers != 0 || kept.Host != "reddit.com" || kept.Kind != "community" {
		t.Fatalf("a contacted page stays on the list at zero answers: %+v", kept)
	}
	if rest["https://old.example/gone"].Status != "skip" {
		t.Fatalf("a skipped page stays skipped: %+v", rest)
	}
}

func newRun(t *testing.T, d *DB, siteID int64) int64 {
	t.Helper()
	ctx := context.Background()
	id, err := d.CreateRun(ctx, siteID)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.FinishRun(ctx, id, []byte(`{}`), 0, ""); err != nil {
		t.Fatal(err)
	}
	return id
}

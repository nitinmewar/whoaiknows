package db

import (
	"context"
	"os/exec"
	"strings"
	"testing"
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

func storedOpp(t *testing.T, d *DB, siteID int64, url string) OpportunityRow {
	t.Helper()
	rows, err := d.OpportunityRows(context.Background(), siteID)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range rows {
		if o.URL == url {
			return o
		}
	}
	return OpportunityRow{}
}

// Won is counted, not clicked: the run-end sweep marks the page the week it
// starts citing us, and records which run proved it (spec/22 §4.2).
func TestTheSweepWinsAnOpportunityAndTheCustomerCannot(t *testing.T) {
	d := testDB(t)
	ctx, siteID := oppSite(t, d)

	// A page nobody has touched stores nothing; the run alone puts it on the list.
	if o := storedOpp(t, d, siteID, "https://g2.com/x"); o.URL != "" {
		t.Fatalf("an untouched opportunity: %+v", o)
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
	if o := storedOpp(t, d, siteID, "https://g2.com/x"); o.Status != "contacted" {
		t.Fatalf("a refused status must not overwrite the real one: %+v", o)
	}

	runID := newRun(t, d, siteID)
	if err := d.MarkOpportunitiesWon(ctx, siteID, runID, []string{"https://g2.com/x"}); err != nil {
		t.Fatal(err)
	}
	o := storedOpp(t, d, siteID, "https://g2.com/x")
	if o.Status != "won" || o.WonRunID == nil || *o.WonRunID != runID {
		t.Fatalf("the sweep names the run that proved it: %+v", o)
	}
	// A later run does not rewrite when the win happened.
	later := newRun(t, d, siteID)
	if err := d.MarkOpportunitiesWon(ctx, siteID, later, []string{"https://g2.com/x"}); err != nil {
		t.Fatal(err)
	}
	if got := storedOpp(t, d, siteID, "https://g2.com/x"); *got.WonRunID != runID {
		t.Fatalf("the first win is the honest one: %+v", got)
	}
	if err := d.MarkOpportunitiesWon(ctx, siteID, later, nil); err != nil {
		t.Fatal(err)
	}
}

// The work a customer did on a page is stored per page and comes back whatever
// this week's run cited; merging the two lists is the API's job (spec/22 §4.2).
func TestOpportunityRowsReturnEveryStoredStatus(t *testing.T) {
	d := testDB(t)
	ctx, siteID := oppSite(t, d)
	if err := d.UpsertOpportunityStatus(ctx, siteID, "https://reddit.com/r/crm/1", "contacted"); err != nil {
		t.Fatal(err)
	}
	if err := d.UpsertOpportunityStatus(ctx, siteID, "https://old.example/gone", "skip"); err != nil {
		t.Fatal(err)
	}
	rows, err := d.OpportunityRows(ctx, siteID)
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]OpportunityRow{}
	for _, o := range rows {
		by[o.URL] = o
	}
	if len(rows) != 2 || by["https://reddit.com/r/crm/1"].Status != "contacted" || by["https://old.example/gone"].Status != "skip" {
		t.Fatalf("every stored status comes back: %+v", rows)
	}
	if by["https://reddit.com/r/crm/1"].UpdatedAt.IsZero() {
		t.Fatalf("a row says when it was last touched: %+v", rows)
	}
}

// Storage must not know what a rating is: merging a run's blob with these rows
// belongs to the API, and importing geo/internal/rating here drags the whole
// pipeline in behind it.
func TestDBDoesNotImportTheRatingPackage(t *testing.T) {
	out, err := exec.Command("go", "list", "-f", `{{.Imports}} {{.TestImports}} {{.XTestImports}}`, "./").Output()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "geo/internal/rating") {
		t.Fatalf("internal/db must not import internal/rating: %s", out)
	}
}

func newRun(t *testing.T, d *DB, siteID int64) int64 {
	t.Helper()
	ctx := context.Background()
	// One run a day per site: push the earlier ones back so this is a new day.
	d.Exec(ctx, `UPDATE runs SET created_at = created_at - interval '1 day' WHERE site_id = $1`, siteID)
	id, err := d.CreateRun(ctx, siteID, "weekly")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.FinishRun(ctx, id, []byte(`{}`), 0, ""); err != nil {
		t.Fatal(err)
	}
	return id
}

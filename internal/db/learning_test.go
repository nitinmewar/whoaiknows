package db

import (
	"context"
	"strings"
	"testing"
)

func texts(qs []Query) string {
	var out []string
	for _, q := range qs {
		out = append(out, q.Text)
	}
	return strings.Join(out, "|")
}

func TestDeadQueriesRetireAfterTwoRunsAndRestoreOnReAdd(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, _ := d.CreateUser(ctx, "a@b.co", "h")
	site, _ := d.CreateSite(ctx, u.ID, "acme.com")
	if err := d.SetQueries(ctx, site.ID, []string{"best widgets", "how to oil a widget", "widgets for teams"}); err != nil {
		t.Fatal(err)
	}
	// Run 1: the how-to is dead. Nothing retires yet.
	retired, err := d.RecordQueryResults(ctx, site.ID, []string{"How to oil a widget"}, nil)
	if err != nil || len(retired) != 0 {
		t.Fatalf("one dead run retires nothing: %v %v", retired, err)
	}
	// Run 2: dead again, and "widgets for teams" dead for the first time.
	retired, err = d.RecordQueryResults(ctx, site.ID, []string{"how to oil a widget", "widgets for teams"}, nil)
	if err != nil || strings.Join(retired, "|") != "how to oil a widget" {
		t.Fatalf("dead twice running retires: %v %v", retired, err)
	}
	if qs, _ := d.Queries(ctx, site.ID); texts(qs) != "best widgets|widgets for teams" {
		t.Fatalf("retired queries leave the active list: %s", texts(qs))
	}
	rs, err := d.RetiredQueries(ctx, site.ID)
	if err != nil || len(rs) != 1 || rs[0].Text != "how to oil a widget" || !strings.Contains(rs[0].Reason, "2 runs") || rs[0].RetiredAt.IsZero() {
		t.Fatalf("retired list carries the reason and the date: %+v %v", rs, err)
	}
	// Run 3: "widgets for teams" recovers, so its count resets; a later dead run starts from zero.
	if _, err := d.RecordQueryResults(ctx, site.ID, nil, nil); err != nil {
		t.Fatal(err)
	}
	if retired, _ := d.RecordQueryResults(ctx, site.ID, []string{"widgets for teams"}, nil); len(retired) != 0 {
		t.Fatalf("a recovered query starts counting again from zero: %v", retired)
	}
	// Replacing the list keeps the retired row, and re-adding its text restores it.
	if err := d.SetQueries(ctx, site.ID, []string{"best widgets"}); err != nil {
		t.Fatal(err)
	}
	if rs, _ := d.RetiredQueries(ctx, site.ID); len(rs) != 1 {
		t.Fatalf("SetQueries must not delete retired rows: %+v", rs)
	}
	if err := d.SetQueries(ctx, site.ID, []string{"best widgets", "How To Oil A Widget"}); err != nil {
		t.Fatal(err)
	}
	qs, _ := d.Queries(ctx, site.ID)
	rs, _ = d.RetiredQueries(ctx, site.ID)
	if len(rs) != 0 || len(qs) != 2 || qs[1].Source != "user" {
		t.Fatalf("re-adding restores as the customer's own: active %+v retired %+v", qs, rs)
	}
	// Retired rows do not count against the active list a claim seeds.
	if qs, _ := d.Queries(ctx, site.ID); len(qs) != 2 {
		t.Fatalf("%+v", qs)
	}
}

// offRuns reads the counters the Query struct does not carry.
func offRuns(t *testing.T, d *DB, siteID int64, text string) (int, string) {
	t.Helper()
	var n int
	var note string
	if err := d.QueryRow(context.Background(), `SELECT off_runs, COALESCE(note, '') FROM queries WHERE site_id = $1 AND lower(text) = lower($2)`, siteID, text).Scan(&n, &note); err != nil {
		t.Fatal(err)
	}
	return n, note
}

func TestOffMarketQueriesRetireWhenGeneratedAndAreFlaggedWhenTheCustomers(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, _ := d.CreateUser(ctx, "a@b.co", "h")
	site, _ := d.CreateSite(ctx, u.ID, "acme.com")
	if err := d.SetQueries(ctx, site.ID, []string{"best widgets", "payroll for widget shops"}); err != nil {
		t.Fatal(err)
	}
	if err := d.AddQueries(ctx, site.ID, []string{"best payroll app", "widget rental near me"}); err != nil {
		t.Fatal(err)
	}
	off := func(text, why string) QueryLabel { return QueryLabel{Text: text, Off: true, Why: why} }
	core := func(text string) QueryLabel { return QueryLabel{Text: text} }

	// Run 1: both payroll rows off, the rental off once and then adjacent.
	retired, err := d.RecordQueryResults(ctx, site.ID, nil, []QueryLabel{
		core("best widgets"), off("Payroll For Widget Shops", "asks about payroll; the site sells widgets"),
		off(" best payroll app ", "asks about payroll; the site sells widgets"), off("widget rental near me", ""),
	})
	if err != nil || len(retired) != 0 {
		t.Fatalf("one off run retires nothing: %v %v", retired, err)
	}
	if n, _ := offRuns(t, d, site.ID, "best payroll app"); n != 1 {
		t.Fatalf("off counts up, matched like the dead list: %d", n)
	}
	// Run 2: payroll rows off again, the rental back in the market.
	retired, err = d.RecordQueryResults(ctx, site.ID, nil, []QueryLabel{
		core("best widgets"), off("payroll for widget shops", "asks about payroll; the site sells widgets"),
		off("best payroll app", "asks about payroll; the site sells widgets"), core("widget rental near me"),
	})
	if err != nil || strings.Join(retired, "|") != "best payroll app" {
		t.Fatalf("a generated row off twice retires, the customer's does not: %v %v", retired, err)
	}
	if n, _ := offRuns(t, d, site.ID, "widget rental near me"); n != 0 {
		t.Fatalf("a non-off label resets the count: %d", n)
	}
	rs, _ := d.RetiredQueries(ctx, site.ID)
	if len(rs) != 1 || rs[0].Reason != "off your market: asks about payroll; the site sells widgets" {
		t.Fatalf("the reason carries the why: %+v", rs)
	}
	qs, _ := d.Queries(ctx, site.ID)
	if texts(qs) != "best widgets|payroll for widget shops|widget rental near me" {
		t.Fatalf("the customer's row keeps running: %s", texts(qs))
	}
	if qs[1].Note != "looks off your market: asks about payroll; the site sells widgets" || qs[0].Note != "" {
		t.Fatalf("the customer's row carries the note: %+v", qs)
	}
	// A failed labeller changes nothing about fit.
	if _, err := d.RecordQueryResults(ctx, site.ID, nil, nil); err != nil {
		t.Fatal(err)
	}
	if n, note := offRuns(t, d, site.ID, "payroll for widget shops"); n != 2 || note == "" {
		t.Fatalf("nil labels leave off_runs and note alone: %d %q", n, note)
	}
	// Back in the market: the note and the count clear.
	if _, err := d.RecordQueryResults(ctx, site.ID, nil, []QueryLabel{core("payroll for widget shops")}); err != nil {
		t.Fatal(err)
	}
	if n, note := offRuns(t, d, site.ID, "payroll for widget shops"); n != 0 || note != "" {
		t.Fatalf("a core label clears the note: %d %q", n, note)
	}
	// An empty why falls back to a fixed clause.
	if _, err := d.RecordQueryResults(ctx, site.ID, nil, []QueryLabel{off("widget rental near me", "")}); err != nil {
		t.Fatal(err)
	}
	if retired, _ := d.RecordQueryResults(ctx, site.ID, nil, []QueryLabel{off("widget rental near me", "")}); len(retired) != 1 {
		t.Fatalf("off twice again retires: %v", retired)
	}
	rs, _ = d.RetiredQueries(ctx, site.ID)
	if rs[0].Reason != "off your market: not about what the site sells now" {
		t.Fatalf("empty why falls back: %+v", rs)
	}
	// Restore zeroes the count: re-adding a retired text starts it fresh.
	if err := d.AddQueries(ctx, site.ID, []string{"best payroll app"}); err != nil {
		t.Fatal(err)
	}
	if n, note := offRuns(t, d, site.ID, "best payroll app"); n != 0 || note != "" {
		t.Fatalf("restore zeroes off_runs and note: %d %q", n, note)
	}
	if _, err := d.Exec(ctx, `UPDATE queries SET off_runs = 2, note = 'x' WHERE site_id = $1 AND text = 'widget rental near me'`, site.ID); err != nil {
		t.Fatal(err)
	}
	if err := d.SetQueries(ctx, site.ID, []string{"best widgets", "widget rental near me"}); err != nil {
		t.Fatal(err)
	}
	if n, note := offRuns(t, d, site.ID, "widget rental near me"); n != 0 || note != "" {
		t.Fatalf("restore via SetQueries zeroes off_runs and note: %d %q", n, note)
	}
}

func TestADeadAdviceQueryRetiresWithTheAdviceReason(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, _ := d.CreateUser(ctx, "a@b.co", "h")
	site, _ := d.CreateSite(ctx, u.ID, "acme.com")
	if err := d.SetQueries(ctx, site.ID, []string{"how to oil a widget", "widgets for teams"}); err != nil {
		t.Fatal(err)
	}
	labels := []QueryLabel{{Text: "how to oil a widget", Advice: true}, {Text: "widgets for teams"}}
	dead := []string{"how to oil a widget", "widgets for teams"}
	for i := 0; i < 2; i++ {
		if _, err := d.RecordQueryResults(ctx, site.ID, dead, labels); err != nil {
			t.Fatal(err)
		}
	}
	rs, _ := d.RetiredQueries(ctx, site.ID)
	reasons := map[string]string{}
	for _, r := range rs {
		reasons[r.Text] = r.Reason
	}
	if reasons["how to oil a widget"] != "engines answer this with advice, not a shortlist (2 runs)" {
		t.Fatalf("advice reason: %+v", reasons)
	}
	if reasons["widgets for teams"] != "no engine recommended anyone for this in 2 runs" {
		t.Fatalf("a vendors query keeps the spec 09 reason: %+v", reasons)
	}
}

// A row the labels leave out (the plan cap trimmed the labeller's input)
// keeps its off count and note: absence is not a verdict.
func TestAnUnlabelledRowKeepsItsOffCountAndNote(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, _ := d.CreateUser(ctx, "a@b.co", "h")
	site, _ := d.CreateSite(ctx, u.ID, "acme.com")
	if err := d.SetQueries(ctx, site.ID, []string{"best widgets", "payroll for widget shops"}); err != nil {
		t.Fatal(err)
	}
	off := []QueryLabel{{Text: "best widgets"}, {Text: "payroll for widget shops", Off: true, Why: "asks about payroll"}}
	for i := 0; i < 2; i++ {
		if _, err := d.RecordQueryResults(ctx, site.ID, nil, off); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.RecordQueryResults(ctx, site.ID, nil, []QueryLabel{{Text: "best widgets"}}); err != nil {
		t.Fatal(err)
	}
	if n, note := offRuns(t, d, site.ID, "payroll for widget shops"); n != 2 || note != "looks off your market: asks about payroll" {
		t.Fatalf("an unlabelled row keeps its count and note: %d %q", n, note)
	}
}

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
	retired, err := d.RecordQueryResults(ctx, site.ID, []string{"How to oil a widget"})
	if err != nil || len(retired) != 0 {
		t.Fatalf("one dead run retires nothing: %v %v", retired, err)
	}
	// Run 2: dead again, and "widgets for teams" dead for the first time.
	retired, err = d.RecordQueryResults(ctx, site.ID, []string{"how to oil a widget", "widgets for teams"})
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
	if _, err := d.RecordQueryResults(ctx, site.ID, nil); err != nil {
		t.Fatal(err)
	}
	if retired, _ := d.RecordQueryResults(ctx, site.ID, []string{"widgets for teams"}); len(retired) != 0 {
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

package rating

import (
	"strings"
	"testing"
)

func TestLosingQueriesLeadTheFAQ(t *testing.T) {
	queries := []string{"best widgets", "widgets for teams", "cheap widgets", "widget vs gizmo"}
	diagnoses := []Diagnosis{{Query: "cheap widgets", Named: 0, Attempted: 4}, {Query: "widget vs gizmo", Named: 2, Attempted: 4}}

	got := losingFirst(queries, diagnoses)
	// The queries we lose come first, in the diagnosis order, then the rest in
	// their own order. Nothing is dropped and nothing is duplicated.
	if strings.Join(got, "|") != "cheap widgets|widget vs gizmo|best widgets|widgets for teams" {
		t.Fatalf("order: %v", got)
	}
	if strings.Join(losingFirst(queries, nil), "|") != strings.Join(queries, "|") {
		t.Fatalf("no diagnoses leaves the order alone: %v", losingFirst(queries, nil))
	}
	if got := losingFirst(queries, []Diagnosis{{Query: "not a tracked query"}}); len(got) != 4 {
		t.Fatalf("a diagnosis for an unknown query adds nothing: %v", got)
	}
}

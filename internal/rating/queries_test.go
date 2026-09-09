package rating

import (
	"strings"
	"testing"
)

func TestDedupeDropsParaphrasesKeepsIntents(t *testing.T) {
	got := Dedupe([]string{
		"best resume builder for job seekers",
		"top resume builder for job seekers", // same intent, best/top
		"resume builder for career changers",
		"resume builder for recent graduates",
		"Best Resume Builder For Job Seekers!", // exact after normalising
		"free resume builder",
	}, []string{"resume builder for a career changer"})
	want := "best resume builder for job seekers|resume builder for recent graduates|free resume builder"
	if strings.Join(got, "|") != want {
		t.Fatalf("got %v", got)
	}
	if got := Dedupe(nil, nil); len(got) != 0 {
		t.Fatalf("empty in, empty out: %v", got)
	}
}

func brands(engine, query string, bs ...string) Result {
	return Result{Engine: engine, Query: query, Brands: bs}
}

func TestDeadQueriesNeedEvidenceFromTheJudge(t *testing.T) {
	r := &Rating{Results: []Result{
		brands("chatgpt", "best widgets", "Acme", "Widgetron"),
		brands("gemini", "best widgets", "Widgetron"),
		brands("chatgpt", "how to oil a widget"),
		brands("gemini", "how to oil a widget"),
		{Engine: "chatgpt", Query: "widgets for teams", Missing: true},
		brands("gemini", "widgets for teams"),
		{Engine: "chatgpt", Query: "no answers at all", Missing: true},
		{Engine: "gemini", Query: "no answers at all", Missing: true},
	}}
	if got := strings.Join(DeadQueries(r), "|"); got != "how to oil a widget|widgets for teams" {
		t.Fatalf("dead: a query answered by at least one engine that named nobody: %q", got)
	}
	// A run where no answer names any brand is a judge failure, not ten dead queries.
	none := &Rating{Results: []Result{brands("chatgpt", "best widgets"), brands("chatgpt", "how to oil a widget")}}
	if got := DeadQueries(none); len(got) != 0 {
		t.Fatalf("no brands anywhere is no evidence: %v", got)
	}
	// The highest-signal queries are the ones most answers recommend on.
	if got := strings.Join(GoodQueries(r, 1), "|"); got != "best widgets" {
		t.Fatalf("good: %q", got)
	}
}

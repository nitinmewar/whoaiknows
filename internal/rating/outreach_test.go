package rating

import (
	"strings"
	"testing"

	"geo/internal/llm"
)

func outreachRating() *Rating {
	return &Rating{
		Profile: llm.Profile{Name: "Acme", Domain: "acme.com", Facts: "Acme charges $12 a month."},
		Opportunities: []Opportunity{
			{URL: "https://reddit.com/r/widgets/1", Host: "reddit.com", Kind: "community",
				Answers: 3, Queries: []string{"best widget tool for one person"}, Competitors: []string{"TaskFlow"}},
			{URL: "https://g2.com/categories/widgets", Host: "g2.com", Kind: "review",
				Answers: 2, Queries: []string{"widget tools for teams"}, Competitors: []string{"Gizmo"}},
		},
		Claims: []ClaimRow{
			{Query: "best widget tool for one person", Claim: "Acme is free", Correction: "Acme charges $12 a month"},
			{Query: "widget tools for teams", Claim: "Acme is US only", Correction: "Acme sells worldwide"},
		},
	}
}

// One opportunity is one brief: the questions that page was cited for, the
// rivals named beside it, and nothing belonging to the page next to it.
func TestOutreachBriefCarriesOnlyThisOpportunity(t *testing.T) {
	r := outreachRating()
	o, ok := FindOpportunity(r, "https://reddit.com/r/widgets/1")
	if !ok {
		t.Fatal("the opportunity is in the run")
	}
	b := OutreachBrief(r, o)
	if b.Kind != "community" || b.Host != "reddit.com" || b.Profile.Name != "Acme" {
		t.Fatalf("the page and the profile: %+v", b)
	}
	if len(b.Questions) != 1 || b.Questions[0] != "best widget tool for one person" {
		t.Fatalf("this page's questions: %v", b.Questions)
	}
	if len(b.Competitors) != 1 || b.Competitors[0] != "TaskFlow" {
		t.Fatalf("the rivals named beside it: %v", b.Competitors)
	}
	if len(b.Facts) != 1 || !strings.Contains(b.Facts[0], "$12 a month") {
		t.Fatalf("one fact per question, when the run has one: %v", b.Facts)
	}
	all := strings.Join(append(append([]string{}, b.Questions...), append(b.Competitors, b.Facts...)...), "|")
	for _, other := range []string{"teams", "Gizmo", "worldwide"} {
		if strings.Contains(all, other) {
			t.Fatalf("the other opportunity leaked %q into this brief: %s", other, all)
		}
	}

	if _, ok := FindOpportunity(r, "https://evil.example/x"); ok {
		t.Fatal("a page the run never cited is not an opportunity")
	}
}

// A run with nothing to add says nothing: the brief carries no facts rather
// than an invented one.
func TestOutreachBriefHasNoFactsWhenTheRunHasNone(t *testing.T) {
	r := outreachRating()
	r.Claims = nil
	o, _ := FindOpportunity(r, "https://g2.com/categories/widgets")
	if b := OutreachBrief(r, o); len(b.Facts) != 0 {
		t.Fatalf("no claims, no facts: %v", b.Facts)
	}
}

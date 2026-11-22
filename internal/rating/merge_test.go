package rating

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"strings"
	"testing"

	"geo/internal/llm"
	"geo/internal/match"
)

func TestMergeBrands(t *testing.T) {
	got := mergeBrands(map[string]int{"Plausible": 9, "Plausible Analytics": 7, "Matomo": 5, "Matomo Cloud": 1, "GA4": 2})
	if got["Plausible"] != 16 || got["Matomo"] != 6 || got["GA4"] != 2 || len(got) != 3 {
		t.Fatalf("%v", got)
	}
	if canonicalBrand("Plausible Analytics", got) != "Plausible" || canonicalBrand("Umami", got) != "Umami" {
		t.Fatal("canonical")
	}
}

func TestCompetitorHost(t *testing.T) {
	comps := []Competitor{{Name: "Matomo", Mentions: 3}, {Name: "Simple Analytics", Mentions: 2}, {Name: "GA4", Mentions: 1}}
	for h, want := range map[string]bool{"matomo.org": true, "matomo.com": true, "simpleanalytics.com": true, "simpleanalyticsapp.io": true, "reddit.com": false, "ga4.dev": false, "g2.com": false, "simple.com": false} {
		if got := competitorHost(h, comps); got != want {
			t.Errorf("%s: got %v want %v", h, got, want)
		}
	}
}

// The board is measurement a customer can act on, not every name the decider
// ever calls a competitor (spec/28).
func TestCapCompetitorsAt20(t *testing.T) {
	var cs []Competitor
	for i := range 25 {
		cs = append(cs, Competitor{Name: fmt.Sprintf("Brand%d", i), Mentions: 25 - i})
	}
	got := capCompetitors(cs)
	if len(got) != 20 {
		t.Fatalf("want 20, got %d", len(got))
	}
	if got[0].Name != "Brand0" {
		t.Fatalf("the cap must keep the front of the list, not cut it: %+v", got[0])
	}
	if len(capCompetitors(cs[:10])) != 10 {
		t.Fatal("a board under the cap must not be padded or trimmed")
	}
}

// Whether a brand counts as a competitor is a run-level mean, not a single
// answer's verdict: the same brand can read differently answer to answer,
// and a single noisy read used to be able to drop a real rival from the
// whole run (spec/28 revision).
func TestCompetitorsKeepsABrandWhoseMeanIsAtLeastHalf(t *testing.T) {
	m := match.New("Acme Widgets", "acme.com", nil)
	rs := []Result{
		{Brands: []string{"Zety"}, Decisions: llm.Decisions{Brands: map[string]map[string]float64{"Zety": {"alternative": 0.9}}}},
		{Brands: []string{"Zety"}, Decisions: llm.Decisions{Brands: map[string]map[string]float64{"Zety": {"alternative": 0.3}}}},
	}
	out := competitors(rs, m)
	if len(out) != 1 || out[0].Name != "Zety" || out[0].Mentions != 2 {
		t.Fatalf("mean 0.6 must keep Zety on the board: %+v", out)
	}
}

func TestCompetitorsDropsABrandBelowHalfAndLogsItOnce(t *testing.T) {
	m := match.New("Acme Widgets", "acme.com", nil)
	rs := []Result{
		{Brands: []string{"LinkedIn"}, Decisions: llm.Decisions{Brands: map[string]map[string]float64{"LinkedIn": {"helper": 0.8, "alternative": 0.2}}}},
		{Brands: []string{"LinkedIn"}, Decisions: llm.Decisions{Brands: map[string]map[string]float64{"LinkedIn": {"helper": 0.6, "alternative": 0.4}}}},
	}
	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)
	out := competitors(rs, m)
	if len(out) != 0 {
		t.Fatalf("mean 0.3 must drop LinkedIn from the board: %+v", out)
	}
	l := logs.String()
	if strings.Count(l, "\n") != 1 {
		t.Fatalf("want exactly one log line for the run, got %q", l)
	}
	if !strings.Contains(l, "LinkedIn") || !strings.Contains(l, "0.30") {
		t.Fatalf("the log line must name the dropped brand and its mean: %q", l)
	}
}

// No answer carrying a decision (the decider is off, or every call failed)
// means the board is exactly what it was before the decider existed.
func TestCompetitorsKeepsABrandWithNoDecisions(t *testing.T) {
	m := match.New("Acme Widgets", "acme.com", nil)
	rs := []Result{{Brands: []string{"Gizmo"}}}
	out := competitors(rs, m)
	if len(out) != 1 || out[0].Name != "Gizmo" {
		t.Fatalf("no decisions means the board is unchanged: %+v", out)
	}
}

func TestSOVMergesVariants(t *testing.T) {
	r, m := fixture()
	r.Results[3].Brands = []string{"Widgetron Inc", "Gizmo"}
	r.Competitors = competitors(r.Results, m)
	sov := shareOfVoice(r, m, nil)
	_ = match.New
	for _, row := range sov {
		if row.Brand == "Widgetron Inc" {
			t.Fatalf("variant not merged: %+v", sov)
		}
		if row.Brand == "Widgetron" && row.Total != 4 {
			t.Fatalf("merged total: %+v", row)
		}
	}
}

func competitorNamed(cs []Competitor, name string) Competitor {
	for _, c := range cs {
		if c.Name == name {
			return c
		}
	}
	return Competitor{}
}

// Where each rival wins and falls short is counted from the answers (spec/32).
func TestCompetitorsCountWhereEachRivalWinsAndFallsShort(t *testing.T) {
	r, m := fixture()
	j := func(ss []string) string { return strings.Join(ss, "|") }

	// Widgetron is named on the first two queries; only gemini's answers
	// there leave us out, one engine each, so query order breaks the tie.
	w := competitorNamed(r.Competitors, "Widgetron")
	if j(w.Wins) != "best widgets for teams|acme widgets vs widgetron" {
		t.Fatalf("widgetron wins: %q", w.Wins)
	}
	if j(w.Absent) != "cheap widgets" {
		t.Fatalf("widgetron absent: %q", w.Absent)
	}
	if j(w.Engines) != "chatgpt|gemini" {
		t.Fatalf("widgetron engines: %q", w.Engines)
	}

	// Two engines name Gizmo without us on "cheap widgets", one on "best
	// widgets for teams": more engines first.
	g := competitorNamed(r.Competitors, "Gizmo")
	if j(g.Wins) != "cheap widgets|best widgets for teams" || j(g.Absent) != "acme widgets vs widgetron" {
		t.Fatalf("gizmo: %+v", g)
	}

	// Named on every question: nothing to fall short on. The added answer
	// names us, so it is not a win.
	c, _ := citedFixture()
	if w := competitorNamed(c.Competitors, "Widgetron"); len(w.Absent) != 0 || len(w.Wins) != 2 {
		t.Fatalf("widgetron named everywhere: %+v", w)
	}

	// A name variant's win lands on the canonical name.
	r.Results[5].Brands = []string{"Gizmo", "Widgetron Analytics"}
	w = competitorNamed(competitors(r.Results, m), "Widgetron")
	if j(w.Wins) != "best widgets for teams|acme widgets vs widgetron|cheap widgets" || len(w.Absent) != 0 {
		t.Fatalf("variant win lost: %+v", w)
	}

	// Pinning keeps the counts; a tracked rival nobody named falls short everywhere.
	p := pinCompetitors(competitors(r.Results, m), []string{"widgetron", "Nobody"}, r.Queries)
	if len(p[0].Wins) != 3 || j(p[1].Absent) != j(r.Queries) || p[1].Wins != nil {
		t.Fatalf("pinned: %+v", p[:2])
	}
}

// A brand that is a domain owns that domain and its subdomains (spec/41 §1).
func TestCompetitorHostDomainBrands(t *testing.T) {
	comps := []Competitor{{Name: "SSL.com"}}
	for h, want := range map[string]bool{"ssl.com": true, "www.ssl.com": true, "app.ssl.com": true, "notssl.com": false, "ssl.co": false} {
		if got := competitorHost(h, comps); got != want {
			t.Errorf("%s: got %v want %v", h, got, want)
		}
	}
}

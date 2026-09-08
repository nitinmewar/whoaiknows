package rating

import (
	"testing"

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

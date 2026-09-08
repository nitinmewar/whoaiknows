package rating

import (
	"strings"
	"testing"

	"geo/internal/engine"
	"geo/internal/llm"
	"geo/internal/match"
	"geo/internal/score"
)

// fixture: 3 queries x 2 engines; chatgpt names us on q1,q3; gemini never does.
func fixture() (*Rating, *match.Matcher) {
	qs := []string{"best widgets for teams", "acme widgets vs widgetron", "cheap widgets"}
	r := &Rating{Domain: "acme.com", Profile: llm.Profile{Name: "Acme Widgets", What: "Widgets", Location: "Berlin"}, Queries: qs}
	m := match.New("Acme Widgets", "acme.com", nil)
	add := func(eng, q string, mentioned bool, pos int, brands []string, urls []string, claims []llm.Claim) {
		r.Answers = append(r.Answers, engine.Answer{Engine: eng, Query: q, CitedURLs: urls, Text: "x"})
		res := Result{Engine: eng, Query: q, Mentioned: mentioned, Position: pos, Brands: brands, Claims: claims}
		if mentioned {
			res.Accuracy = "ok"
		}
		if len(claims) > 0 {
			res.Accuracy = "partial"
		}
		r.Results = append(r.Results, res)
	}
	add("chatgpt", qs[0], true, 1, []string{"Acme Widgets", "Widgetron"}, []string{"https://acme.com/"}, nil)
	add("chatgpt", qs[1], true, 2, []string{"Widgetron", "Acme Widgets"}, []string{"https://widgetron.com/vs"}, []llm.Claim{{Claim: "Acme is in Munich", Correction: "Acme is in Berlin"}})
	add("chatgpt", qs[2], false, 0, []string{"Gizmo"}, []string{"https://reviews.example/cheap"}, nil)
	add("gemini", qs[0], false, 0, []string{"Widgetron", "Gizmo"}, []string{"https://reviews.example/best", "https://reddit.com/r/w"}, nil)
	add("gemini", qs[1], false, 0, []string{"Widgetron"}, []string{"https://widgetron.com/vs", "https://reviews.example/vs"}, nil)
	add("gemini", qs[2], false, 0, []string{"Gizmo"}, []string{"https://reviews.example/cheap"}, nil)
	r.Signals = score.Signals{EntityPage: true, AICrawlersAllowed: true}
	r.Overall = score.Compute(toScore(r.Results, ""), r.Signals)
	r.PerEngine = []EngineScore{{"chatgpt", score.Compute(toScore(r.Results, "chatgpt"), r.Signals)}, {"gemini", score.Compute(toScore(r.Results, "gemini"), r.Signals)}}
	r.Competitors = competitors(r.Results, m)
	r.Sources = sources(r.Answers, m)
	return r, m
}

func TestFixCandidatesHaveGainAndEvidence(t *testing.T) {
	r, m := fixture()
	fixes := fixCandidates(r, m)
	byCat := map[string]Fix{}
	for i, f := range fixes {
		if f.ID != i+1 {
			t.Fatalf("ids must be sequential after sort: %+v", fixes)
		}
		if i > 0 && fixes[i-1].EstGain < f.EstGain {
			t.Fatalf("not sorted by gain: %+v", fixes)
		}
		byCat[f.Category+"/"+f.Artifact] = f
	}
	if _, ok := byCat["technical/jsonld_org"]; !ok {
		t.Fatalf("missing jsonld fix: %+v", fixes)
	}
	if _, ok := byCat["technical/llms_txt"]; ok {
		t.Fatal("llms.txt must not be a fix: it carries no weight")
	}
	if f := byCat["technical/jsonld_org"]; f.EstGain != 2 {
		t.Fatalf("jsonld gain should be 2 points (2/15 of 15%%): %+v", f)
	}
	pres, ok := byCat["presence/"]
	if !ok || pres.Sources[0] != "reviews.example" || len(pres.Queries) != 3 || pres.EstGain < 20 {
		t.Fatalf("presence fix: %+v", pres)
	}
	faq, ok := byCat["content/faq_page"]
	if !ok || len(faq.Queries) != 1 || faq.Queries[0] != "cheap widgets" {
		t.Fatalf("faq fix should cover the query nobody names us for: %+v", faq)
	}
	cmp, ok := byCat["content/comparison"]
	if !ok || cmp.Displaces != "Widgetron" || len(cmp.Queries) != 1 {
		t.Fatalf("comparison fix: %+v", cmp)
	}
	acc, ok := byCat["accuracy/entity_page"]
	if !ok || acc.Queries[0] != "acme widgets vs widgetron" {
		t.Fatalf("accuracy fix: %+v", acc)
	}
	for _, f := range fixes {
		if f.EstGain == 0 {
			t.Fatalf("zero-gain fix must be dropped: %+v", f)
		}
	}
}

func TestDiagnosesAndSOVAndClaims(t *testing.T) {
	r, m := fixture()
	ds := diagnoses(r, m)
	if len(ds) != 3 || ds[0].Named != 1 || ds[0].Winners[0] != "Widgetron" || ds[0].Hosts[0] != "reviews.example" {
		t.Fatalf("%+v", ds)
	}
	if !strings.Contains(ds[2].Why, "Gizmo") {
		t.Fatalf("fallback why: %q", ds[2].Why)
	}
	sov := shareOfVoice(r, m)
	if !sov[0].Own || sov[0].Total != 2 || sov[0].ByEngine["chatgpt"] != 2 || sov[1].Brand != "Widgetron" || sov[1].Total != 4 {
		t.Fatalf("%+v", sov)
	}
	cs := claims(r)
	if len(cs) != 1 || cs[0].Engine != "chatgpt" || cs[0].Correction != "Acme is in Berlin" {
		t.Fatalf("%+v", cs)
	}
}

func TestApplyAnalysisKeepsFallbacks(t *testing.T) {
	r, m := fixture()
	r.Fixes = fixCandidates(r, m)
	r.Diagnoses = diagnoses(r, m)
	fallbackTitle := r.Fixes[1].Title
	applyAnalysis(r, llm.Analysis{
		Headline:  "You lose everything to Widgetron.",
		Diagnoses: []llm.Diagnosis{{Query: "Cheap Widgets", Why: "Gizmo owns it."}},
		Fixes:     []llm.FixCopy{{ID: 1, Title: "New title", Detail: "New detail"}},
		Sources:   []llm.SourceType{{Host: "reviews.example", Type: "review_site", Action: "Claim your listing."}},
	})
	if r.Headline == "" || r.Fixes[0].Title != "New title" || r.Fixes[1].Title != fallbackTitle {
		t.Fatalf("%+v", r.Fixes[:2])
	}
	if r.Diagnoses[2].Why != "Gizmo owns it." || !strings.Contains(r.Diagnoses[0].Why, "Named by") {
		t.Fatalf("%+v", r.Diagnoses)
	}
	var rv Source
	for _, s := range r.Sources {
		if s.Host == "reviews.example" {
			rv = s
		}
	}
	if rv.Type != "review_site" || rv.Action == "" {
		t.Fatalf("%+v", r.Sources)
	}
}

func TestArtifactsAndJSONLD(t *testing.T) {
	r, _ := fixture()
	r.Profile.Aliases = []string{"Acme"}
	arts := buildArtifacts(r, llm.Artifacts{LLMsTxt: "# Acme", EntityPage: "Acme Widgets is...", FAQ: []llm.FAQ{{Q: "q?", A: "a."}}, ComparisonOutline: "## x"})
	kinds := map[string]Artifact{}
	for _, a := range arts {
		kinds[a.Kind] = a
	}
	for _, k := range []string{"jsonld_org", "llms_txt", "entity_page", "faq_page", "jsonld_faq", "comparison"} {
		if _, ok := kinds[k]; !ok {
			t.Fatalf("missing artifact %s in %+v", k, arts)
		}
	}
	org := kinds["jsonld_org"].Content
	if err := ValidateJSONLD(org, "Organization", "name", "url", "description"); err != nil || !strings.Contains(org, `"addressLocality": "Berlin"`) || !strings.Contains(org, `"Acme"`) {
		t.Fatalf("%v\n%s", err, org)
	}
	if err := ValidateJSONLD(kinds["jsonld_faq"].Content, "FAQPage", "mainEntity"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateJSONLD(`{"@context":"https://schema.org","@type":"Organization","name":""}`, "Organization", "name"); err == nil {
		t.Fatal("empty name must fail")
	}
	if err := ValidateJSONLD(`{"@type":"Organization","name":"x"}`, "Organization", "name"); err == nil {
		t.Fatal("missing context must fail")
	}
	// LLM failure: only the Go-generated block remains.
	if arts := buildArtifacts(r, llm.Artifacts{}); len(arts) != 1 || arts[0].Kind != "jsonld_org" {
		t.Fatalf("%+v", arts)
	}
}

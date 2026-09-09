package rating

import (
	"fmt"
	"strings"
	"testing"

	"geo/internal/crawl"
	"geo/internal/engine"
	"geo/internal/llm"
	"geo/internal/match"
	"geo/internal/score"
)

// fixture: 3 queries x 2 engines; chatgpt names us on q1,q3; gemini never does.
func fixture() (*Rating, *match.Matcher) {
	qs := []string{"best widgets for teams", "acme widgets vs widgetron", "cheap widgets"}
	r := &Rating{Domain: "acme.com", Profile: llm.Profile{Name: "Acme Widgets", What: "Widgets", Location: "Berlin"}, Queries: qs,
		Detail: crawl.SignalDetail{Words: 12}}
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

// find returns the fix whose title contains sub, or the zero Fix.
func find(fixes []Fix, sub string) Fix {
	for _, f := range fixes {
		if strings.Contains(f.Title, sub) {
			return f
		}
	}
	return Fix{}
}

func TestSignalFixesCoverTheWeightedChecks(t *testing.T) {
	r, m := fixture()
	// fixture signals: EntityPage and AICrawlersAllowed only.
	fixes := fixCandidates(r, m)

	js := find(fixes, "HTML")
	if js.Category != "technical" || js.EstGain != 3 {
		t.Fatalf("server-rendered fix should be worth 3 points: %+v", js)
	}
	if !strings.Contains(js.Detail, "12 words") {
		t.Fatalf("detail should cite the measured word count: %q", js.Detail)
	}
	def := find(fixes, "one-sentence definition")
	if def.Category != "entity" || def.Artifact != "entity_page" || def.EstGain != 2 {
		t.Fatalf("definition fix: %+v", def)
	}
	if !strings.Contains(def.Detail, "Acme Widgets is") {
		t.Fatalf("detail should show the sentence to write: %q", def.Detail)
	}
	// The fixture has a query nobody names us for, so the FAQ fix absorbs the
	// missing question headings and quotable blocks: one page, one action.
	faq := find(fixes, "questions no engine names you for")
	if faq.Artifact != "faq_page" || !strings.Contains(faq.Detail, "100 to 170 words") {
		t.Fatalf("FAQ fix should carry the structure guidance: %+v", faq)
	}
	if find(fixes, "Add question headings").Title != "" {
		t.Fatal("the structure fix must not duplicate the FAQ fix")
	}
	// Structure missing but every query already named somewhere: it stands alone.
	r2, m2 := fixture()
	for i := range r2.Results {
		if r2.Results[i].Query == "cheap widgets" && r2.Results[i].Engine == "chatgpt" {
			r2.Results[i].Mentioned, r2.Results[i].Position, r2.Results[i].Accuracy = true, 1, "ok"
		}
	}
	r2.Overall = score.Compute(toScore(r2.Results, ""), r2.Signals)
	alone := find(fixCandidates(r2, m2), "Add question headings")
	if alone.Category != "content" || alone.Artifact != "faq_page" || alone.EstGain != 3 {
		t.Fatalf("standalone structure fix worth both weights: %+v", alone)
	}
	// Both content signals present: neither content fix mentions structure.
	r3, m3 := fixture()
	r3.Signals.QuestionHeadings, r3.Signals.CitableBlock = true, true
	r3.Overall = score.Compute(toScore(r3.Results, ""), r3.Signals)
	f3 := fixCandidates(r3, m3)
	if strings.Contains(find(f3, "questions no engine names you for").Detail, "100 to 170") || find(f3, "Add question headings").Title != "" {
		t.Fatalf("no structure guidance when the signals pass: %+v", f3)
	}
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
	faq := find(fixes, "questions no engine names you for")
	if len(faq.Queries) != 1 || faq.Queries[0] != "cheap widgets" {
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
	sov := shareOfVoice(r, m, nil)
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
	arts := buildArtifacts(r, llm.Artifacts{LLMsTxt: "# Acme", EntityPage: "Acme Widgets is...", FAQ: []llm.FAQ{{Q: "q?", A: "a."}}, ComparisonPage: "## x"})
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

// The analysis gets the passage that won the slot, and only for slots we
// lost: an answer that names us needs no explaining, and the budget bounds
// what a hundred-query run sends.
func TestAnalysisInputCarriesTheLosingPassage(t *testing.T) {
	won := "Acme Widgets is the one to use for teams in Berlin."
	lost := "For this I would use Widgetron, which ships in two days and is trusted by 400 factories. Others exist."
	r := &Rating{
		Queries: []string{"q1", "q2"},
		Answers: []engine.Answer{
			{Engine: "chatgpt", Query: "q1", Text: won, CitedURLs: []string{"https://acme.com/x"}},
			{Engine: "gemini", Query: "q1", Text: lost, CitedURLs: []string{"https://reviews.example/best?a=1"}},
			{Engine: "chatgpt", Query: "q2", Text: lost, CitedURLs: nil},
		},
		Results: []Result{
			{Engine: "chatgpt", Query: "q1", Mentioned: true, Brands: []string{"Acme Widgets"}},
			{Engine: "gemini", Query: "q1", Mentioned: false, Brands: []string{"Widgetron"}},
			{Engine: "chatgpt", Query: "q2", Mentioned: false, Brands: []string{"Widgetron"}},
		},
	}
	in := analysisInput(r, match.New("Acme Widgets", "acme.com", nil))
	if len(in.Queries) != 2 {
		t.Fatalf("queries: %+v", in.Queries)
	}
	q1 := in.Queries[0].Engines
	if q1[0].Excerpt != "" {
		t.Fatalf("an answer that names us needs no excerpt: %q", q1[0].Excerpt)
	}
	if !strings.Contains(q1[1].Excerpt, "trusted by 400 factories") {
		t.Fatalf("the losing passage must reach the analysis: %q", q1[1].Excerpt)
	}
	if len(q1[1].URLs) != 1 || q1[1].URLs[0] != "https://reviews.example/best?a=1" {
		t.Fatalf("the cited URL, not just the host: %+v", q1[1].URLs)
	}

	// The excerpt is a window around the winner, and the budget is a cap.
	long := strings.Repeat("filler words here. ", 200) + "Widgetron wins because it is cheap. " + strings.Repeat("more filler. ", 200)
	e := excerpt(long, []string{"Widgetron"}, 700)
	if len([]rune(e)) != 700 || !strings.Contains(e, "Widgetron wins because it is cheap") {
		t.Fatalf("window of %d runes: %q", len([]rune(e)), e)
	}
	if excerpt("", []string{"x"}, 700) != "" {
		t.Fatal("empty answer, empty excerpt")
	}
	big := &Rating{}
	for i := 0; i < maxExcerpts+5; i++ {
		q := fmt.Sprintf("q%d", i)
		big.Queries = append(big.Queries, q)
		big.Answers = append(big.Answers, engine.Answer{Engine: "chatgpt", Query: q, Text: lost})
		big.Results = append(big.Results, Result{Engine: "chatgpt", Query: q, Brands: []string{"Widgetron"}})
	}
	n := 0
	for _, qe := range analysisInput(big, match.New("Acme", "acme.com", nil)).Queries {
		for _, ee := range qe.Engines {
			if ee.Excerpt != "" {
				n++
			}
		}
	}
	if n != maxExcerpts {
		t.Fatalf("excerpt budget: %d", n)
	}
}

// A host is a fact; the page is where the work happens. Sources carry the
// pages the engines actually cited, and only well-formed links.
func TestSourcesCarryTheCitedPages(t *testing.T) {
	as := []engine.Answer{
		{CitedURLs: []string{"https://reviews.example/best-widgets", "https://reviews.example/best-widgets", "javascript:alert(1)", "https://reviews.example/guide"}},
		{CitedURLs: []string{"https://www.reviews.example/third", "https://reviews.example/fourth", "https://acme.com/about"}},
	}
	got := sources(as, match.New("Acme", "acme.com", nil))
	var reviews, own Source
	for _, s := range got {
		switch s.Host {
		case "reviews.example":
			reviews = s
		case "acme.com":
			own = s
		}
	}
	if reviews.Count != 5 {
		t.Fatalf("every citation counts: %+v", reviews)
	}
	if len(reviews.URLs) != maxSourceURLs || reviews.URLs[0] != "https://reviews.example/best-widgets" || reviews.URLs[2] != "https://www.reviews.example/third" {
		t.Fatalf("pages, deduplicated and capped: %v", reviews.URLs)
	}
	for _, u := range reviews.URLs {
		if !strings.HasPrefix(u, "https://") {
			t.Fatalf("only http(s) links reach the page: %q", u)
		}
	}
	if !own.Own || len(own.URLs) != 1 {
		t.Fatalf("our own pages are sources too: %+v", own)
	}
}

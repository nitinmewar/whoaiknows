package rating

import (
	"encoding/json"
	"fmt"
	"slices"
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
		// Rows carry Named and Cited like real rows do (CLAUDE.md): the fix rules read them.
		res := Result{Engine: eng, Query: q, Named: mentioned, Cited: m.Cited(urls), Position: pos, Brands: brands, Claims: claims}
		res.Mentioned = res.Named || res.Cited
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

// citedFixture is fixture with gemini's "cheap widgets" answer citing our
// site without naming us: the one answer own-site text can convert. Two
// rivals put us third, so being named at position 2 moves the score; the
// score does not count Named, only the position it brings.
func citedFixture() (*Rating, *match.Matcher) {
	r, m := fixture()
	i := 5
	r.Answers[i].CitedURLs = append(r.Answers[i].CitedURLs, "https://acme.com/cheap")
	r.Results[i].Brands = []string{"Gizmo", "Widgetron"}
	r.Results[i].Cited, r.Results[i].Mentioned = true, true
	r.Results[i].Position, r.Results[i].Accuracy = m.Position(r.Results[i].Brands), "ok"
	r.Overall = score.Compute(toScore(r.Results, ""), r.Signals)
	r.Sources = sources(r.Answers, m)
	r.Competitors = competitors(r.Results, m)
	return r, m
}

func byKey(fixes []Fix, key string) (Fix, bool) {
	for _, f := range fixes {
		if f.Key == key {
			return f, true
		}
	}
	return Fix{}, false
}

func TestOnSiteTextConvertsOnlyAnswersThatReadTheSite(t *testing.T) {
	// No engine read the site: the answers are an earn problem, not a FAQ one.
	r, m := fixture()
	r.Answers[0].CitedURLs, r.Results[0].Cited = nil, false
	fixes := fixCandidates(r, m)
	if f, ok := byKey(fixes, "faq"); ok {
		t.Fatalf("no answer read the site, so a FAQ converts nothing: %+v", f)
	}
	st, ok := byKey(fixes, "structure")
	if !ok || st.Converts != 0 || st.EstGain > 3 {
		t.Fatalf("unstructured site keeps only the structure signals: %+v", st)
	}
	if !strings.HasPrefix(fixes[0].Key, "presence:") || fixes[0].Converts != 4 {
		t.Fatalf("the presence fix should lead: %+v", fixes)
	}
	r.Signals.QuestionHeadings, r.Signals.CitableBlock = true, true
	r.Overall = score.Compute(toScore(r.Results, ""), r.Signals)
	for _, f := range fixCandidates(r, m) {
		if f.Key == "faq" || f.Key == "structure" {
			t.Fatalf("a structured site no engine reads gets no content fix: %+v", f)
		}
	}

	// One answer read the site and still did not name us: that one converts.
	r, m = citedFixture()
	faq, ok := byKey(fixCandidates(r, m), "faq")
	if !ok || faq.Converts != 1 || faq.EstGain <= 3 || !slices.Equal(faq.Queries, []string{"cheap widgets"}) {
		t.Fatalf("faq should convert the one cited-but-unnamed answer: %+v", faq)
	}
}

func TestNoTwoFixesShareAnArtifact(t *testing.T) {
	r1, m1 := fixture()
	r2, m2 := citedFixture()
	r3, m3 := fixture()
	r3.Signals.EntityPage = false
	r3.Overall = score.Compute(toScore(r3.Results, ""), r3.Signals)
	for n, fixes := range [][]Fix{fixCandidates(r1, m1), fixCandidates(r2, m2), fixCandidates(r3, m3)} {
		seen := map[string]string{}
		for _, f := range fixes {
			if f.Artifact == "" {
				continue
			}
			if k, dup := seen[f.Artifact]; dup {
				t.Fatalf("fixture %d: %s and %s both paste %s", n, k, f.Key, f.Artifact)
			}
			seen[f.Artifact] = f.Key
		}
	}
}

func TestTheWriterCannotRetitleAFix(t *testing.T) {
	r, m := fixture()
	r.Fixes = fixCandidates(r, m)
	title := r.Fixes[0].Title
	var a llm.Analysis
	if err := json.Unmarshal([]byte(`{"fixes":[{"id":1,"title":"Publish SoftwareApplication schema","detail":"New detail"}]}`), &a); err != nil {
		t.Fatal(err)
	}
	applyAnalysis(r, a)
	if r.Fixes[0].Title != title || r.Fixes[0].Detail != "New detail" {
		t.Fatalf("title must stay Go's, detail takes the copy: %+v", r.Fixes[0])
	}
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
	if def.Category != "entity" || def.Artifact != "" || def.EstGain != 2 {
		t.Fatalf("definition fix: %+v", def)
	}
	if !strings.Contains(def.Detail, "Acme Widgets is") {
		t.Fatalf("detail should show the sentence to write: %q", def.Detail)
	}
	// No answer in the fixture read our site without naming us, so no FAQ
	// converts anything and the structure fix stands alone.
	alone, ok := byKey(fixes, "structure")
	if !ok || alone.Category != "content" || alone.Artifact != "faq_page" || alone.EstGain != 3 {
		t.Fatalf("standalone structure fix worth both weights: %+v", alone)
	}
	// One answer read the site and did not name us, so the FAQ fix absorbs
	// the missing question headings and quotable blocks: one page, one action.
	r2, m2 := citedFixture()
	f2 := fixCandidates(r2, m2)
	faq, _ := byKey(f2, "faq")
	if faq.Artifact != "faq_page" || !strings.Contains(faq.Detail, "100 to 170 words") {
		t.Fatalf("FAQ fix should carry the structure guidance: %+v", faq)
	}
	if _, dup := byKey(f2, "structure"); dup {
		t.Fatal("the structure fix must not duplicate the FAQ fix")
	}
	// Both content signals present: neither content fix mentions structure.
	r3, m3 := citedFixture()
	r3.Signals.QuestionHeadings, r3.Signals.CitableBlock = true, true
	r3.Overall = score.Compute(toScore(r3.Results, ""), r3.Signals)
	f3 := fixCandidates(r3, m3)
	faq3, ok := byKey(f3, "faq")
	if _, dup := byKey(f3, "structure"); !ok || strings.Contains(faq3.Detail, "100 to 170") || dup {
		t.Fatalf("no structure guidance when the signals pass: %+v", f3)
	}
}

func TestFixCandidatesHaveGainAndEvidence(t *testing.T) {
	r, m := citedFixture()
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
	faq, _ := byKey(fixes, "faq")
	if len(faq.Queries) != 1 || faq.Queries[0] != "cheap widgets" {
		t.Fatalf("faq fix should cover the query whose answer read us and did not name us: %+v", faq)
	}
	cmp, ok := byCat["content/comparison"]
	if !ok || cmp.Displaces != "Widgetron" || len(cmp.Queries) != 1 {
		t.Fatalf("comparison fix: %+v", cmp)
	}
	acc, ok := byCat["accuracy/"]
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
		Fixes:     []llm.FixCopy{{ID: 1, Detail: "New detail"}},
		Sources:   []llm.SourceType{{Host: "reviews.example", Type: "review_site", Action: "Claim your listing."}},
	})
	if r.Headline == "" || r.Fixes[0].Detail != "New detail" || r.Fixes[1].Title != fallbackTitle {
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

// rivalNamed returns the rival with that name, or the zero Rival.
func rivalNamed(vs []Rival, name string) Rival {
	for _, v := range vs {
		if v.Name == name {
			return v
		}
	}
	return Rival{}
}

// The board is the head to head: how often each rival is named, where they
// take a prompt we are absent from, and where an assistant listed us both.
func TestRivalsCountTheHeadToHead(t *testing.T) {
	r, m := fixture()
	r.ShareOfVoice = shareOfVoice(r, m, nil)
	vs := rivals(r, nil)

	w := rivalNamed(vs, "Widgetron")
	if w.Mentions != 4 || w.Prompts != 2 || len(w.Takes) != 0 {
		t.Fatalf("widgetron: %+v", w)
	}
	// Both "vs" answers name the two of us; only the one that lists Widgetron
	// first is a win.
	if len(w.Both) != 2 || w.HeadWins != 1 {
		t.Fatalf("head to head: %+v", w)
	}
	if w.ByEngine["chatgpt"] != 2 || w.ByEngine["gemini"] != 2 {
		t.Fatalf("by engine: %+v", w.ByEngine)
	}
	if w.ByPrompt["best widgets for teams"] != 2 || w.ByPrompt["cheap widgets"] != 0 {
		t.Fatalf("by prompt: %+v", w.ByPrompt)
	}
	// Listed second once and first three times.
	if w.AvgRank != 1.25 {
		t.Fatalf("average rank: %v", w.AvgRank)
	}

	// Gizmo takes "cheap widgets", which no engine names us on, and is never
	// named in the same answer as us.
	g := rivalNamed(vs, "Gizmo")
	if g.Mentions != 3 || strings.Join(g.Takes, "|") != "cheap widgets" || len(g.Both) != 0 || g.HeadWins != 0 {
		t.Fatalf("gizmo: %+v", g)
	}

	// The board and the share-of-voice table must never disagree.
	for _, v := range vs {
		for _, row := range r.ShareOfVoice {
			if row.Brand == v.Name && row.Total != v.Mentions {
				t.Fatalf("%s: board says %d, share of voice says %d", v.Name, v.Mentions, row.Total)
			}
		}
		if v.Name == r.Profile.Name {
			t.Fatal("we are not our own rival")
		}
	}
}

// Position is zero when no engine named us, so it is only ever read on an
// answer that did. Reading it anyway credits a rival with first place on
// every answer we are absent from.
func TestRivalsNeverReadOurRankWhenWeAreAbsent(t *testing.T) {
	r, m := fixture()
	// A losing answer that happens to list us after the winner: still a loss,
	// because the matcher says we were not named.
	r.Results[3].Brands = []string{"Widgetron", "Acme Widgets"}
	r.ShareOfVoice = shareOfVoice(r, m, nil)
	w := rivalNamed(rivals(r, nil), "Widgetron")
	if len(w.Both) != 2 || w.HeadWins != 1 {
		t.Fatalf("an answer that does not name us is not a head to head: %+v", w)
	}
}

// A rival earns the board by being tracked or by beating us, and a tracked
// rival stays on it in a week nobody named them.
func TestRivalsQualifyByTrackedOrOutranking(t *testing.T) {
	r, m := fixture()
	tracked := []string{"Never Mentioned Ltd"}
	r.ShareOfVoice = shareOfVoice(r, m, tracked)
	vs := rivals(r, tracked)

	quiet := rivalNamed(vs, "Never Mentioned Ltd")
	if !quiet.Tracked || quiet.Mentions != 0 || quiet.ByEngine == nil {
		t.Fatalf("a tracked rival stays listed at zero: %+v", quiet)
	}
	if w := rivalNamed(vs, "Widgetron"); w.Tracked {
		t.Fatalf("untracked rivals are not marked tracked: %+v", w)
	}
	// Ordered by how often they are named.
	if len(vs) < 2 || vs[0].Name != "Widgetron" || vs[1].Name != "Gizmo" {
		t.Fatalf("order: %+v", vs)
	}
	// Nobody named less often than us earns a place unless tracked.
	r2, m2 := fixture()
	r2.Results[2].Mentioned, r2.Results[3].Mentioned, r2.Results[5].Mentioned = true, true, true
	r2.ShareOfVoice = shareOfVoice(r2, m2, nil)
	if g := rivalNamed(rivals(r2, nil), "Gizmo"); g.Name != "" {
		t.Fatalf("a brand named less often than us is not a rival: %+v", g)
	}
}

// The pages that drive a rival are the ones cited when they won and we were
// not there. Our own pages cannot appear: citing us makes us named.
func TestRivalSourcesComeFromTheAnswersThatSkipUs(t *testing.T) {
	r, m := fixture()
	r.ShareOfVoice = shareOfVoice(r, m, nil)
	w := rivalNamed(rivals(r, nil), "Widgetron")
	if len(w.Sources) == 0 || len(w.Sources) > maxRivalSources {
		t.Fatalf("sources: %+v", w.Sources)
	}
	if w.Sources[0].Host != "reviews.example" || w.Sources[0].Count != 2 {
		t.Fatalf("most cited first: %+v", w.Sources[0])
	}
	for _, s := range w.Sources {
		if s.Host == "acme.com" {
			t.Fatal("our own host cannot drive a rival")
		}
		if s.URL != "" && !strings.HasPrefix(s.URL, "https://") && !strings.HasPrefix(s.URL, "http://") {
			t.Fatalf("only http(s) pages are kept: %q", s.URL)
		}
	}
	// The rival's own site stays: that the engines read it is the evidence.
	if s := w.Sources[len(w.Sources)-1]; s.Host != "widgetron.com" && s.Host != "reddit.com" {
		t.Fatalf("unexpected host: %+v", s)
	}
}

// Effort and bucket are one lookup by fix key in Go (spec/21 §3, spec/22 §2).
// A key missing from it cannot ship: it would reach the customer as a guess,
// and with no bucket it would fall out of the Fixes page's four sections.
func TestEveryFixKeyHasAnEffortAndABucket(t *testing.T) {
	r, m := fixture()
	for _, f := range fixCandidates(r, m) {
		k, ok := kindOf(f.Key)
		if !ok || f.Effort != k.Effort || f.Bucket != k.Bucket {
			t.Fatalf("fix %q has no table entry (got %q/%q, ok=%v)", f.Key, f.Effort, f.Bucket, ok)
		}
	}
	if k, ok := kindOf("made-up"); ok || k.Effort != "M" || k.Bucket != "" {
		t.Fatalf("unknown key must fall back to M, no bucket, and say so: %+v %v", k, ok)
	}
	// Keys with a target match on the part before the colon, including the
	// ones only later PRs produce: the table knows them now so they cannot
	// ship bucketless.
	for key, want := range map[string]fixKind{
		"presence:g2.com":    {"L", "earn"},
		"rewrite:/pricing":   {"M", "refresh"},
		"bot_blocked:GPTBot": {"S", "technical"},
		"broken:3":           {"S", "technical"},
		"comparison":         {"L", "create"},
		"entity_page":        {"M", "create"},
	} {
		if k, ok := kindOf(key); !ok || k != want {
			t.Fatalf("%s: got %+v %v, want %+v", key, k, ok, want)
		}
	}
}

// Rank: the customer's own questions first, then evidence we can show, then
// the smallest job, and only then the modelled gain (spec/19 §2 Q3).
func TestRankFixesPutsRelevanceBeforeGain(t *testing.T) {
	fixes := []Fix{
		{Key: "presence:g2.com", Queries: []string{"generated"}, EstGain: 9, Effort: "L"},
		{Key: "faq", Queries: []string{"kept one"}, EstGain: 2, Effort: "M"},
		{Key: "jsonld", EstGain: 3, Effort: "S"},
		{Key: "comparison", Queries: []string{"kept two"}, EstGain: 7, Effort: "L"},
	}
	diags := []Diagnosis{{Query: "kept two", Pages: []string{"https://rival.example/vs"}}}
	got := rankFixes(fixes, []string{"kept one", "kept two"}, diags)
	var keys []string
	for i, f := range got {
		keys = append(keys, f.Key)
		if f.ID != i+1 {
			t.Fatalf("ids renumbered after rank: %+v", got)
		}
	}
	// comparison: relevant with a read page. faq: relevant, no page. Then the
	// two irrelevant ones by effort, S before L, whatever the gain.
	if want := "comparison faq jsonld presence:g2.com"; strings.Join(keys, " ") != want {
		t.Fatalf("order %v, want %s", keys, want)
	}
	// No customer list (a free rating): gain order stands.
	got = rankFixes(fixes, nil, nil)
	if got[0].Key != "presence:g2.com" || got[1].Key != "comparison" {
		t.Fatalf("without a list the gain order stands: %+v", got)
	}
}

// The writer model gets neither effort nor rank: it writes copy for
// Go-built candidates and cannot reorder them.
func TestWriterNeverSeesEffort(t *testing.T) {
	r, m := fixture()
	r.Fixes = fixCandidates(r, m)
	b, _ := json.Marshal(analysisInput(r, m).FixCandidates)
	if s := strings.ToLower(string(b)); strings.Contains(s, "effort") || strings.Contains(s, "rank") {
		t.Fatalf("writer input carries effort or rank: %s", b)
	}
}

// A site that never says who it is for gets a card telling it to say so.
// No score input measures it, so it survives the zero-gain drop the way the
// audit findings do, and sorts after every fix that can move the score
// (spec/24 §3).
func TestTheBuyerFixSurvivesTheZeroGainDrop(t *testing.T) {
	r, m := fixture()
	if f := find(fixCandidates(r, m), "who this is for"); f.Key != "" {
		t.Fatalf("a profile with no verdict on the buyer says nothing: %+v", f)
	}
	r.Profile.Buyer, r.Profile.BuyerStated = "engineers running their own hardware", "inferred"
	fixes := fixCandidates(r, m)
	i := slices.IndexFunc(fixes, func(f Fix) bool { return f.Key == "buyer" })
	if i < 0 {
		t.Fatalf("the buyer card was dropped for having no gain: %+v", fixes)
	}
	f := fixes[i]
	if f.EstGain != 0 || f.Category != "content" || f.Bucket != "refresh" || !strings.Contains(f.Detail, r.Profile.Buyer) {
		t.Fatalf("%+v", f)
	}
	if i != len(fixes)-1 {
		t.Fatalf("a fix with a measured gain comes first: %+v", fixes)
	}
	r.Profile.BuyerStated = "stated"
	if f := find(fixCandidates(r, m), "who this is for"); f.Key != "" {
		t.Fatalf("a site that says who it is for is not told to: %+v", f)
	}
}

// A rival's own site is not a page anyone gets listed on (spec/31 §1).
func TestRivalMarksCompetitorHostsNeverOwn(t *testing.T) {
	r := &Rating{
		Competitors: []Competitor{{Name: "Semrush"}},
		Sources: []Source{
			{Host: "semrush.com"},
			{Host: "blog.hubspot.com"},
			{Host: "acme.com", Own: true, Type: "competitor"},
			{Host: "rivalsite.io", Type: "competitor"},
		},
	}
	MarkRivals(r)
	want := map[string]bool{"semrush.com": true, "blog.hubspot.com": false, "acme.com": false, "rivalsite.io": true}
	for _, s := range r.Sources {
		if s.Rival != want[s.Host] {
			t.Errorf("%s: Rival = %v", s.Host, s.Rival)
		}
	}
}

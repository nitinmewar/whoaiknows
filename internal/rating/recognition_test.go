package rating

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"geo/internal/crawl"
	"geo/internal/engine"
	"geo/internal/llm"
	"geo/internal/match"
	"geo/internal/score"
)

// byName answers the branded question the way three different engines
// might: one knows the business, one has never heard of it, one describes
// an arcade game. Unbranded queries get a plain competitor answer.
type byName struct {
	name, reply string
	citesOwn    bool
}

func (e byName) Name() string { return e.name }
func (e byName) Ask(_ context.Context, q string, _ engine.Market) (engine.Answer, error) {
	text, urls := "Widgetron is the one to pick.", []string{"https://reviews.example/w"}
	if strings.Contains(q, "What is ") {
		text = e.reply
		if e.citesOwn {
			urls = []string{"https://acmewidgets.com/about"}
		}
	}
	return engine.Answer{Engine: e.name, Query: q, Text: text, CitedURLs: urls, RanAt: time.Now(), Searched: len(urls) > 0}, nil
}

// One branded question per engine, judged, and kept entirely apart from
// the score: the answers are not in Answers, the query is not in Queries,
// and no count the customer sees moves.
func TestRecognitionIsMeasuredApartFromTheScore(t *testing.T) {
	s := site()
	defer s.Close()
	or := router(t)
	defer or.Close()
	c := llm.New("k", "judge")
	c.BaseURL = or.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	engines := []engine.Engine{
		byName{"knows", "Acme Widgets is a Berlin widget maker for teams.", true},
		byName{"blank", "I have no information about a company called Acme Widgets.", false},
		byName{"wrong", "Acme Widgets was a 1990s arcade game.", false},
	}
	deps := Deps{Crawler: cr, LLM: c, Concurrency: 3, Engines: engines}
	opts := Options{BaseURL: s.URL, Queries: 2, Pages: 5, Fixed: []string{"one", "two"}}

	off, err := Run(context.Background(), deps, "acmewidgets.com", opts)
	if err != nil {
		t.Fatal(err)
	}
	var stages []string
	opts.Recognize = true
	opts.OnProgress = func(p Progress) { stages = append(stages, p.Stage) }
	on, err := Run(context.Background(), deps, "acmewidgets.com", opts)
	if err != nil {
		t.Fatal(err)
	}

	// Nothing the score is made of changed.
	if len(on.Answers) != len(off.Answers) || len(on.Queries) != len(off.Queries) || on.Overall != off.Overall ||
		len(on.ShareOfVoice) != len(off.ShareOfVoice) || len(on.Sources) != len(off.Sources) {
		t.Fatalf("recognition must not touch the score's inputs:\noff %+v\non  %+v", off.Overall, on.Overall)
	}
	for _, q := range on.Queries {
		if strings.HasPrefix(q, "What is ") {
			t.Fatalf("the branded question is never a tracked query: %v", on.Queries)
		}
	}
	if off.Recognition != nil {
		t.Fatalf("off by default: %+v", off.Recognition)
	}
	if len(on.Recognition) != 3 {
		t.Fatalf("one per engine: %+v", on.Recognition)
	}
	got := map[string]Recognition{}
	for _, x := range on.Recognition {
		got[x.Engine] = x
	}
	if got["knows"].Verdict != "known" || !got["knows"].Cited || !got["knows"].Searched || got["knows"].Summary == "" {
		t.Fatalf("known, and its own site was cited: %+v", got["knows"])
	}
	if got["blank"].Verdict != "unknown" || got["blank"].Cited {
		t.Fatalf("unknown: %+v", got["blank"])
	}
	if got["wrong"].Verdict != "confused" || got["wrong"].Cited || !strings.Contains(got["wrong"].Summary, "arcade") {
		t.Fatalf("confused, and the summary says with what: %+v", got["wrong"])
	}
	if q := got["knows"].Query; q != "What is Acme Widgets (acmewidgets.com) and what does it do?" {
		t.Fatalf("the question is built in Go from the name and the domain: %q", q)
	}
	if !strings.Contains(strings.Join(stages, " "), "recognize") {
		t.Fatalf("the live run names the stage: %v", stages)
	}
	// The stored rating carries it under Go field names, like the rest.
	raw, _ := json.Marshal(on)
	if !strings.Contains(string(raw), `"Recognition":[{"Engine"`) {
		t.Fatalf("serialised shape: %s", raw[:200])
	}
	// The headline sentence, from the same data.
	if h := RecognitionHeadline(on); h != "1 of 3 engines knows Acme Widgets by name. Wrong confuses it with an arcade game. Blank has never heard of it." {
		t.Fatalf("headline: %q", h)
	}
}

func TestRecognitionHeadlineReadsTheVerdicts(t *testing.T) {
	r := &Rating{Profile: llm.Profile{Name: "Acme"}}
	if h := RecognitionHeadline(r); h != "" {
		t.Fatalf("no check, no sentence: %q", h)
	}
	r.Recognition = []Recognition{
		{Engine: "chatgpt", Verdict: "known"}, {Engine: "gemini", Verdict: "known"}, {Engine: "claude", Verdict: "partial"},
		{Engine: "perplexity", Verdict: "known"}, {Engine: "aio", Verdict: "known"},
	}
	if h := RecognitionHeadline(r); h != "5 of 5 engines know Acme by name. Claude gets a detail wrong." {
		t.Fatalf("all known, one partial: %q", h)
	}
	r.Recognition = []Recognition{
		{Engine: "chatgpt", Verdict: "unknown"}, {Engine: "gemini", Verdict: "unknown"}, {Engine: "claude", Missing: true},
	}
	if h := RecognitionHeadline(r); h != "No engine knows Acme by name yet. ChatGPT and Gemini have never heard of it." {
		t.Fatalf("none: %q", h)
	}
	r.Recognition = []Recognition{{Engine: "chatgpt", Verdict: ""}, {Engine: "gemini", Verdict: ""}}
	if h := RecognitionHeadline(r); h != "The name check did not complete this run." {
		t.Fatalf("judge failed: %q", h)
	}
}

// An engine that does not know the business, or confuses it with something
// else, is a fix of its own: an entity problem, which no amount of content
// on the losing prompts addresses. It names the engines and is never dropped
// for a zero gain, since being known is not a score input.
func TestUnknownOrConfusedEnginesAreAFix(t *testing.T) {
	m := match.New("Acme Widgets", "acmewidgets.com", nil)
	r := &Rating{Profile: llm.Profile{Name: "Acme Widgets"}, Signals: score.Signals{EntityPage: true, Definition: true, JSONLD: true}}
	if fixes := fixCandidates(r, m); hasKey(fixes, "recognition") {
		t.Fatalf("no check, no fix: %+v", fixes)
	}
	r.Recognition = []Recognition{{Engine: "chatgpt", Verdict: "known"}, {Engine: "gemini", Verdict: "known"}}
	if fixes := fixCandidates(r, m); hasKey(fixes, "recognition") {
		t.Fatalf("every engine knows it: %+v", fixes)
	}
	r.Recognition = append(r.Recognition,
		Recognition{Engine: "claude", Verdict: "unknown"},
		Recognition{Engine: "perplexity", Verdict: "confused", Summary: "a 1990s arcade game"})
	fixes := fixCandidates(r, m)
	var f Fix
	for _, x := range fixes {
		if x.Key == "recognition" {
			f = x
		}
	}
	if f.Key == "" {
		t.Fatalf("kept even at zero gain: %+v", fixes)
	}
	if f.Category != "entity" || !strings.Contains(f.Detail, "Claude") || !strings.Contains(f.Detail, "Perplexity") || !strings.Contains(f.Detail, "arcade game") {
		t.Fatalf("names the engines and what one confused it with: %+v", f)
	}
}

func hasKey(fixes []Fix, key string) bool {
	for _, f := range fixes {
		if f.Key == key {
			return true
		}
	}
	return false
}

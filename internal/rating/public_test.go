package rating

import (
	"reflect"
	"strings"
	"testing"

	"geo/internal/engine"
	"geo/internal/llm"
)

// Rating is served to anyone holding a /r/{slug} link, minus what Public takes
// off. That is a deny list over a struct that is public by default, so every
// field added to Rating is visible on a public URL until somebody remembers —
// which is how the finished artifacts came to be served. This test is the
// remembering: it goes red on a new field, and the fix is to decide here.
func TestThePublicRatingIsADecisionPerField(t *testing.T) {
	decided := map[string]string{
		"Domain":        "public",
		"Profile":       "public without Aliases, which are the matcher's internals",
		"Queries":       "public: the questions are the demo",
		"Answers":       "STRIPPED: the answer texts are the paid report",
		"Scouts":        "public: empty on a free run",
		"Results":       "public: the counts the page is built from",
		"Overall":       "public: the score",
		"PerEngine":     "public: the per-engine strip",
		"Competitors":   "public: who is named instead",
		"Sources":       "public: the hosts engines read",
		"Headline":      "public: the verdict sentence",
		"Diagnoses":     "public: question, winners, hosts — the counts, not the fix",
		"Fixes":         "public without Detail and Artifact: title, effort and why only (spec/26 §2.5)",
		"Artifacts":     "STRIPPED: the finished JSON-LD, llms.txt, entity page, FAQ and comparison page",
		"Claims":        "public: what engines get wrong about the customer",
		"ShareOfVoice":  "public: the five rows",
		"Rivals":        "public: the rival who wins",
		"Races":         "public: never stored and not derived on /api/r/{slug}; it is Results and Rivals regrouped",
		"Opportunities": "public, truncated by the handler to three (spec/22 §0)",
		"Pages":         "public: nil on a free run, never read there",
		"BotAudit":      "public: nil on a free run, never audited there",
		"Models":        "public: the coverage line names them",
		"Signals":       "public: the site's own measured signals",
		"Detail":        "public: the signal detail behind those",
		"BlockedAIBots": "public: measured on the customer's own robots.txt",
		"CostUSD":       "STRIPPED: ours, not theirs",
		"Duration":      "public",
		"Stages":        "public: stage names, seconds and call counts, like Duration",
	}
	rt := reflect.TypeOf(Rating{})
	for i := range rt.NumField() {
		name := rt.Field(i).Name
		if _, ok := decided[name]; !ok {
			t.Errorf("Rating.%s is new and therefore already public: /api/r/{slug} serves this struct to anyone with the link. "+
				"Decide in rating.Public whether a visitor may see it, then record the decision here.", name)
		}
	}
	for name := range decided {
		if _, ok := rt.FieldByName(name); !ok {
			t.Errorf("Rating.%s is gone; drop it from the list", name)
		}
	}
}

func publicFixture() *Rating {
	r := &Rating{
		Domain:  "acme.com",
		Profile: llm.Profile{Name: "Acme Widgets", Aliases: []string{"acme"}},
		CostUSD: 1.25,
		Queries: []string{"best widgets for teams"},
		Results: []Result{{
			Engine: "chatgpt", Query: "best widgets for teams",
			Brands: []string{"Widgetron", "Gizmo"},
		}},
		Answers: []engine.Answer{{
			Engine: "chatgpt", Query: "best widgets for teams",
			Text:      "For teams buying in volume, Widgetron is the one most people land on: published pricing, a comparison table and a free tier. Gizmo is the cheaper option.",
			CitedURLs: []string{"https://acme.com/", "https://reviews.example/best-widgets"},
		}},
		Fixes: []Fix{{
			Key: "faq", Title: "Publish a pricing page at /pricing", Effort: "S", Bucket: "create",
			Detail:   "Write a pricing page listing every plan and its price, then add FAQPage JSON-LD to it.",
			Artifact: "jsonld_faq", EstGain: 6, Queries: []string{"best widgets for teams"},
		}},
		Artifacts: []Artifact{{Kind: "jsonld_faq", Title: "FAQ schema", Lang: "json", Content: `{"@type":"FAQPage"}`}},
	}
	return r
}

// The free page's move is a title, an effort chip and a why line. The fix
// itself — what to write and the artifact that implements it — is the thing
// the plan is paid for (spec/26 §2.5, §8).
func TestPublicLocksTheFixAndTheArtifacts(t *testing.T) {
	r := publicFixture()
	r.Public()

	if r.Artifacts != nil {
		t.Errorf("the artifacts are still on the public rating: %+v", r.Artifacts)
	}
	if r.Answers != nil {
		t.Errorf("the answer texts are still on the public rating: %+v", r.Answers)
	}
	if r.CostUSD != 0 || r.Profile.Aliases != nil {
		t.Errorf("cost %v and aliases %v must not leave the building", r.CostUSD, r.Profile.Aliases)
	}
	f := r.Fixes[0]
	if f.Detail != "" || f.Artifact != "" {
		t.Errorf("the fix is not locked: detail %q, artifact %q", f.Detail, f.Artifact)
	}
	// What the page still has to render with.
	if f.Title != "Publish a pricing page at /pricing" || f.Effort != "S" || f.EstGain != 6 {
		t.Errorf("the title, the effort and the counts must survive the lock: %+v", f)
	}
}

// The one question shown in full: cut from the answers before they go, since
// nothing downstream still has them.
func TestPublicQuotesOneLostQuestion(t *testing.T) {
	r := publicFixture()
	lost := r.Public()
	if lost == nil {
		t.Fatal("a run that lost a question with a named winner has one to quote")
	}
	if lost.Query != "best widgets for teams" || lost.Winner != "Widgetron" || lost.Engine != "chatgpt" {
		t.Errorf("wrong question or winner: %+v", lost)
	}
	if !strings.Contains(lost.Excerpt, "Widgetron") {
		t.Errorf("the passage must contain the winner the page marks: %q", lost.Excerpt)
	}
	if len([]rune(lost.Excerpt)) > publicExcerpt {
		t.Errorf("the passage is not bounded: %d runes", len([]rune(lost.Excerpt)))
	}
	// Our own page is not the answer to "who did the engine read instead".
	if lost.Page != "https://reviews.example/best-widgets" {
		t.Errorf("wrong cited page: %q", lost.Page)
	}
}

// An older rating stored without its answer texts has nothing to quote, and
// says so by being absent rather than by inventing a passage.
func TestPublicQuotesNothingWithoutAnswers(t *testing.T) {
	r := publicFixture()
	r.Answers = nil
	if lost := r.Public(); lost != nil {
		t.Errorf("no answers, no quote: %+v", lost)
	}
}

// A question we are named on is not a question we lose.
func TestPublicSkipsQuestionsWeAreNamedOn(t *testing.T) {
	r := publicFixture()
	r.Results[0].Mentioned = true
	if lost := r.Public(); lost != nil {
		t.Errorf("named there, so nothing is lost: %+v", lost)
	}
}

// A quote is engine text about a rival: the paid report, like the answers it
// is cut from (spec/43 §2).
func TestPublicDropsRivalQuotes(t *testing.T) {
	r := publicFixture()
	r.Rivals = []Rival{{Name: "Widgetron", Quotes: []Quote{{Engine: "chatgpt", Query: "q", Text: "Widgetron wins."}}}}
	r.Public()
	if r.Rivals[0].Quotes != nil || r.Rivals[0].Name != "Widgetron" {
		t.Fatalf("quotes left on the public rating: %+v", r.Rivals[0])
	}
}

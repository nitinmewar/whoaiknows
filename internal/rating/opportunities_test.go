package rating

import (
	"fmt"
	"testing"

	"geo/internal/engine"
	"geo/internal/llm"
	"geo/internal/match"
)

// oppFixture is a run of acme.com where the engines keep citing other people's
// pages while recommending a rival.
func oppFixture() (*Rating, *match.Matcher) {
	r := &Rating{Domain: "acme.com", Profile: llm.Profile{Name: "Acme Widgets"}}
	m := match.New("Acme Widgets", "acme.com", nil)
	add := func(eng, q string, mentioned bool, brands, urls []string) {
		r.Answers = append(r.Answers, engine.Answer{Engine: eng, Query: q, CitedURLs: urls, Text: "x"})
		r.Results = append(r.Results, Result{Engine: eng, Query: q, Mentioned: mentioned, Brands: brands})
		r.Queries = append(r.Queries, q)
	}
	rival := []string{"Widgetron"}
	add("chatgpt", "best crm", false, rival, []string{"https://g2.com/x", "https://www.reddit.com/r/crm/1"})
	add("gemini", "crm for teams", false, rival, []string{"https://g2.com/x", "https://youtube.com/watch?v=1"})
	// Cited in an answer that names us: not an opportunity.
	add("chatgpt", "acme widgets review", true, []string{"Acme Widgets", "Widgetron"}, []string{"https://capterra.com/acme"})
	// Our own subdomain is never somebody else's page.
	add("gemini", "cheap crm", false, rival, []string{"https://blog.acme.com/post", "https://ranked.example/best-crm-tools"})
	// No rival named: the judge returned nothing, so this answer counts for nobody.
	add("gemini", "crm pricing", false, nil, []string{"https://nobody.example/z"})
	// A rival is one the board recognises (spec/28): Widgetron is on it.
	r.Competitors = []Competitor{{Name: "Widgetron", Mentions: 4}}
	return r, m
}

func opp(os []Opportunity, url string) Opportunity {
	for _, o := range os {
		if o.URL == url {
			return o
		}
	}
	return Opportunity{}
}

func TestOpportunitiesArePagesCitedBesideARivalAndNotBesideUs(t *testing.T) {
	r, m := oppFixture()
	os := opportunities(r, m)

	g2 := opp(os, "https://g2.com/x")
	if g2.Answers != 2 || g2.Kind != "review" || g2.Host != "g2.com" {
		t.Fatalf("g2 is cited beside a rival on two questions: %+v", g2)
	}
	if len(g2.Queries) != 2 || len(g2.Engines) != 2 {
		t.Fatalf("the questions and engines behind the count: %+v", g2)
	}
	if len(g2.Competitors) != 1 || g2.Competitors[0] != "Widgetron" {
		t.Fatalf("the brands named in those answers: %+v", g2.Competitors)
	}
	if opp(os, "https://capterra.com/acme").URL != "" {
		t.Fatal("a page cited in an answer that names us is not an opportunity")
	}
	if opp(os, "https://blog.acme.com/post").URL != "" {
		t.Fatal("our own subdomain is never an opportunity")
	}
	if opp(os, "https://nobody.example/z").URL != "" {
		t.Fatal("an answer naming no rival yields no opportunity")
	}
	for url, want := range map[string]string{
		"https://www.reddit.com/r/crm/1":        "community",
		"https://youtube.com/watch?v=1":         "video",
		"https://ranked.example/best-crm-tools": "listicle",
	} {
		if got := opp(os, url).Kind; got != want {
			t.Errorf("%s: kind %q want %q", url, got, want)
		}
	}
}

// A rival's own site is not an opportunity: nobody gets listed on a
// competitor's page, the way the presence fixes already skip it (spec/28).
func TestOpportunitiesSkipACompetitorsOwnHost(t *testing.T) {
	r, m := oppFixture()
	r.Competitors = []Competitor{{Name: "Widgetron", Mentions: 4}}
	r.Answers[0].CitedURLs = append(r.Answers[0].CitedURLs, "https://widgetron.com/pricing")
	os := opportunities(r, m)
	if opp(os, "https://widgetron.com/pricing").URL != "" {
		t.Fatalf("a competitor's own host must never become an opportunity: %+v", os)
	}
	// The rest of that answer's citations are untouched.
	if opp(os, "https://g2.com/x").URL == "" {
		t.Fatal("only the competitor host is dropped, not the whole answer")
	}
}

// A rival is one the board recognises: a brand the judge extracted but the
// decider called a helper or a source (or that never cleared the mean bar)
// never made the board, so it must not be named as a reason to act on a page
// either (spec/28).
func TestOpportunitiesNameOnlyBoardBrands(t *testing.T) {
	r, m := oppFixture()
	// LinkedIn was extracted as a "brand" on this losing answer but never
	// made the board (a helper, per the decider, or otherwise filtered out).
	r.Results[0].Brands = append([]string{"LinkedIn"}, r.Results[0].Brands...)
	os := opportunities(r, m)
	g2 := opp(os, "https://g2.com/x")
	for _, name := range g2.Competitors {
		if name == "LinkedIn" {
			t.Fatalf("a brand off the board must not be named as a competitor: %+v", g2.Competitors)
		}
	}
	if len(g2.Competitors) != 1 || g2.Competitors[0] != "Widgetron" {
		t.Fatalf("the board brand is still named: %+v", g2.Competitors)
	}
}

// The rank is the count of citing answers, then the spread of questions, then
// the URL: no domain authority is claimed anywhere (spec/22 §4.1).
func TestOpportunitiesRankByAnswersThenQuestionsThenURLAndCapAt25(t *testing.T) {
	r := &Rating{Domain: "acme.com", Profile: llm.Profile{Name: "Acme Widgets"}, Competitors: []Competitor{{Name: "Widgetron"}}}
	m := match.New("Acme Widgets", "acme.com", nil)
	add := func(q, url string) {
		r.Answers = append(r.Answers, engine.Answer{Engine: "chatgpt", Query: q, CitedURLs: []string{url}})
		r.Results = append(r.Results, Result{Engine: "chatgpt", Query: q, Brands: []string{"Widgetron"}})
	}
	// Two answers each, but "spread" is cited on two different questions.
	add("q1", "https://spread.example/a")
	add("q2", "https://spread.example/a")
	add("q1", "https://narrow.example/a")
	add("q1", "https://narrow.example/a")
	add("q1", "https://one.example/b")
	add("q1", "https://one.example/a")
	// Thirty more single-answer pages, so the cap has something to cut.
	for i := range 30 {
		add("q1", fmt.Sprintf("https://zz%02d.example/", i))
	}
	os := opportunities(r, m)
	if len(os) != 25 {
		t.Fatalf("capped at 25, got %d", len(os))
	}
	want := []string{"https://spread.example/a", "https://narrow.example/a", "https://one.example/a", "https://one.example/b"}
	for i, u := range want {
		if os[i].URL != u {
			t.Fatalf("rank %d: %s want %s", i, os[i].URL, u)
		}
	}
}

// A read page's title decides the kind when the path says nothing (spec/22 §4.1).
func TestOpportunityKindReadsTheTitleWhenThePathIsSilent(t *testing.T) {
	r, m := oppFixture()
	r.Answers[0].CitedURLs = []string{"https://ranked.example/p/2931"}
	r.Pages = []PageNote{{URL: "https://ranked.example/p/2931", Title: "The 9 Best CRMs of 2026"}}
	if got := opp(opportunities(r, m), "https://ranked.example/p/2931").Kind; got != "listicle" {
		t.Fatalf("kind %q want listicle", got)
	}
	r.Pages[0].Title = "Our company blog"
	if got := opp(opportunities(r, m), "https://ranked.example/p/2931").Kind; got != "other" {
		t.Fatalf("kind %q want other", got)
	}
}

// Engine text is untrusted: a citation that is not a plain, sane http(s) URL
// never becomes a row a customer is asked to act on.
func TestOpportunitiesRejectUnusableCitations(t *testing.T) {
	r, m := oppFixture()
	r.Answers[0].CitedURLs = []string{"javascript:alert(1)", "https://x.example/" + string(make([]byte, 400)), "not a url"}
	for _, o := range opportunities(r, m) {
		if o.Host == "" || len(o.URL) > 300 {
			t.Fatalf("unusable citation became an opportunity: %+v", o)
		}
	}
}

// The won sweep's half that lives in Go: the pages this run's answers cite
// while naming us (spec/22 §4.2).
func TestCitedWithUsIsThePagesCitedInAnswersThatNameUs(t *testing.T) {
	r, _ := oppFixture()
	got := CitedWithUs(r)
	if !got["https://capterra.com/acme"] {
		t.Fatalf("a page cited beside us: %v", got)
	}
	if got["https://g2.com/x"] || len(got) != 1 {
		t.Fatalf("only answers that name us count: %v", got)
	}
}

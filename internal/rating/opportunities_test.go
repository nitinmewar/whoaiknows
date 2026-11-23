package rating

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"geo/internal/crawl"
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

func TestOpportunitiesRankEveryCitedPageAndCountTheOnesWithUs(t *testing.T) {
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
	if c := opp(os, "https://capterra.com/acme"); c.Answers != 1 || c.WithUs != 1 {
		t.Fatalf("a page cited in an answer that names us is ranked, and counted as with us: %+v", c)
	}
	if opp(os, "https://blog.acme.com/post").URL != "" {
		t.Fatal("our own subdomain is never an opportunity")
	}
	if n := opp(os, "https://nobody.example/z"); n.Answers != 1 || n.WithUs != 0 || len(n.Competitors) != 0 {
		t.Fatalf("every answer counts, whoever it names (spec/41 §2): %+v", n)
	}
	if g2.WithUs != 0 {
		t.Fatalf("no answer citing g2 named us: %+v", g2)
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
func TestOpportunitiesRankByAnswersThenQuestionsThenURLAndCapAt40(t *testing.T) {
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
	// Fifty more single-answer pages, so the cap has something to cut.
	for i := range 50 {
		add("q1", fmt.Sprintf("https://zz%02d.example/", i))
	}
	os := opportunities(r, m)
	if len(os) != 40 {
		t.Fatalf("capped at 40, got %d", len(os))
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

// The list and the Sources page never disagree: a host flagged Rival there,
// by the Go rule or by the model's competitor type, is no opportunity
// (spec/41 §1).
func TestOpportunitiesSkipEveryRivalSource(t *testing.T) {
	r, m := oppFixture()
	r.Competitors = append(r.Competitors, Competitor{Name: "SSL.com", Mentions: 2})
	r.Answers[0].CitedURLs = append(r.Answers[0].CitedURLs, "https://www.ssl.com/guide", "https://rivalsite.io/compare")
	r.Sources = sources(r.Answers, m)
	for i := range r.Sources {
		if r.Sources[i].Host == "rivalsite.io" {
			r.Sources[i].Type = "competitor"
		}
	}
	MarkRivals(r)
	os := opportunities(r, m)
	for _, u := range []string{"https://www.ssl.com/guide", "https://rivalsite.io/compare"} {
		if opp(os, u).URL != "" {
			t.Errorf("%s is a rival's own page: %+v", u, os)
		}
	}
	if opp(os, "https://g2.com/x").URL == "" {
		t.Fatal("only rival hosts are dropped")
	}
}

// A stored rating loses its rival rows without a re-run (spec/41 §1).
func TestMarkRivalsDropsRivalOpportunitiesFromAStoredRating(t *testing.T) {
	r := &Rating{
		Competitors: []Competitor{{Name: "SSL.com"}},
		Sources:     []Source{{Host: "ssl.com"}, {Host: "rivalsite.io", Type: "competitor"}, {Host: "g2.com"}},
		Opportunities: []Opportunity{
			{URL: "https://www.ssl.com/guide", Host: "ssl.com"},
			{URL: "https://g2.com/x", Host: "g2.com"},
			{URL: "https://rivalsite.io/compare", Host: "rivalsite.io"},
		},
	}
	MarkRivals(r)
	if len(r.Opportunities) != 1 || r.Opportunities[0].Host != "g2.com" {
		t.Fatalf("only g2.com is not a rival: %+v", r.Opportunities)
	}
}

// A rival's subdomains go with it: docs.digicert.com is DigiCert's page when
// the model labelled digicert.com a competitor (spec/41 §1).
func TestOpportunitiesSkipARivalsSubdomains(t *testing.T) {
	r, m := oppFixture()
	r.Answers[0].CitedURLs = append(r.Answers[0].CitedURLs, "https://digicert.com/", "https://docs.digicert.com/x")
	r.Sources = sources(r.Answers, m)
	for i := range r.Sources {
		if r.Sources[i].Host == "digicert.com" {
			r.Sources[i].Type = "competitor"
		}
	}
	MarkRivals(r)
	os := opportunities(r, m)
	if opp(os, "https://docs.digicert.com/x").URL != "" {
		t.Fatalf("a rival's subdomain is the rival's page: %+v", os)
	}
	if !IsRivalHost(r, "dev.digicert.com") || IsRivalHost(r, "com") || IsRivalHost(r, "g2.com") {
		t.Fatal("the parent walk stops at two labels and only claims the rival's tree")
	}
}

// Homepages and reference pages are found from the URL alone; a known host
// keeps its own kind (spec/41 §2).
func TestOpportunityKindsHomepageAndReference(t *testing.T) {
	for u, want := range map[string]string{
		"https://c2pa.org/":                                 "homepage",
		"https://c2pa.org":                                  "homepage",
		"https://spec.c2pa.org/specifications/x.html":       "reference",
		"https://acme.dev/docs/setup":                       "reference",
		"https://acme.dev/whitepaper.PDF":                   "reference",
		"https://en.wikipedia.org/wiki/Content_credentials": "reference",
		"https://aibuzz.blog/ai-watermarking-vs-metadata/":  "listicle",
		"https://www.reddit.com/":                           "community",
		"https://g2.com/":                                   "review",
		"https://acme.dev/specialists":                      "other",
	} {
		if got := Kind(u); got != want {
			t.Errorf("%s: Kind %q want %q", u, got, want)
		}
		r, m := oppFixture()
		r.Answers[0].CitedURLs = []string{u}
		if got := opp(opportunities(r, m), u).Kind; got != want {
			t.Errorf("%s: opportunity kind %q want %q", u, got, want)
		}
	}
}

// Only listicle and other hosts are looked at, at most 15, one homepage per
// host; a cited page already read with an advertise link is used instead of
// a fetch, and a community host is never flagged (spec/41 §3).
func TestAdvertiseLinksReadOneHomepagePerPlacementHost(t *testing.T) {
	r := &Rating{}
	for i := range 17 {
		h := fmt.Sprintf("site%02d.example", i)
		r.Opportunities = append(r.Opportunities, Opportunity{URL: "https://" + h + "/best-x", Host: h, Kind: "listicle", Answers: 20 - i})
	}
	r.Opportunities = append(r.Opportunities,
		Opportunity{URL: "https://site00.example/other-post", Host: "site00.example", Kind: "other", Answers: 1},
		Opportunity{URL: "https://www.reddit.com/r/x/1", Host: "reddit.com", Kind: "community", Answers: 30},
		Opportunity{URL: "https://g2.com/x", Host: "g2.com", Kind: "review", Answers: 25},
	)
	got := map[string]crawl.PageResult{
		"https://site01.example/best-x": {Page: crawl.Page{Advertise: "https://site01.example/advertise"}},
		"https://www.reddit.com/r/x/1":  {Page: crawl.Page{Advertise: "https://www.reddit.com/advertising"}},
	}
	var asked []string
	fetch := func(_ context.Context, urls []string) map[string]crawl.PageResult {
		asked = append(asked, urls...)
		out := map[string]crawl.PageResult{}
		for _, u := range urls {
			if u == "https://site00.example/" {
				out[u] = crawl.PageResult{Page: crawl.Page{Advertise: "https://site00.example/media-kit"}}
			}
		}
		return out
	}
	advertiseLinks(context.Background(), r, got, fetch)

	if len(asked) != 14 {
		t.Fatalf("15 hosts, one already read: 14 homepages, got %d: %v", len(asked), asked)
	}
	for _, u := range asked {
		if !strings.HasSuffix(u, ".example/") || u == "https://site01.example/" || u == "https://site15.example/" || u == "https://site16.example/" {
			t.Fatalf("a homepage of a top-15 placement host only: %s", u)
		}
	}
	want := map[string]string{
		"https://site00.example/best-x":     "https://site00.example/media-kit",
		"https://site00.example/other-post": "https://site00.example/media-kit",
		"https://site01.example/best-x":     "https://site01.example/advertise",
		"https://site02.example/best-x":     "",
		"https://www.reddit.com/r/x/1":      "",
		"https://g2.com/x":                  "",
	}
	for _, o := range r.Opportunities {
		if w, ok := want[o.URL]; ok && o.Advertise != w {
			t.Errorf("%s: Advertise %q want %q", o.URL, o.Advertise, w)
		}
	}
}

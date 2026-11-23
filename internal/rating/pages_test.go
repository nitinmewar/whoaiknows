package rating

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"geo/internal/crawl"
	"geo/internal/engine"
	"geo/internal/llm"
	"geo/internal/match"
)

func answer(engineName, query string, urls ...string) engine.Answer {
	return engine.Answer{Engine: engineName, Query: query, Text: "x", CitedURLs: urls, Searched: true}
}

// The pages worth reading are the ones the most answers lean on. Our own
// pages are never candidates: we know what they say.
func TestPageCandidatesAreTheMostCitedForeignURLs(t *testing.T) {
	m := match.New("Acme Widgets", "acmewidgets.com", nil)
	var as []engine.Answer
	for i := 0; i < 12; i++ {
		as = append(as, answer("chatgpt", fmt.Sprintf("q%d", i), "https://big.example/roundup"))
	}
	as = append(as,
		answer("gemini", "q0", "https://big.example/roundup", "https://mid.example/review"),
		answer("gemini", "q1", "https://mid.example/review", "https://acmewidgets.com/pricing"),
		answer("claude", "q1", "https://www.acmewidgets.com/"),
		answer("claude", "q2", "ftp://nope.example/x", "https://"+strings.Repeat("l", 300)+".example/"),
	)
	for i := 0; i < 12; i++ {
		as = append(as, answer("perplexity", fmt.Sprintf("q%d", i), fmt.Sprintf("https://tail%d.example/p", i)))
	}
	got := pageCandidates(as, m)
	if len(got) != maxPagesRead {
		t.Fatalf("capped at %d, got %d", maxPagesRead, len(got))
	}
	if got[0].URL != "https://big.example/roundup" || got[0].Count != 13 || got[0].Host != "big.example" {
		t.Fatalf("most cited first: %+v", got[0])
	}
	if len(got[0].Queries) != maxPageQueries {
		t.Fatalf("queries per page are capped at %d: %v", maxPageQueries, got[0].Queries)
	}
	if got[1].URL != "https://mid.example/review" || got[1].Count != 2 || len(got[1].Engines) != 1 {
		t.Fatalf("second: %+v", got[1])
	}
	for _, c := range got {
		if strings.Contains(c.URL, "acmewidgets.com") || strings.HasPrefix(c.URL, "ftp:") || len(c.URL) > 300 {
			t.Fatalf("own host and malformed URLs are never read: %s", c.URL)
		}
	}
}

// The facts are measured, never summarised: what the page contains and where
// each brand first appears, in the order an engine would read them.
func TestPageFactsAreMeasuredFromThePage(t *testing.T) {
	m := match.New("Acme Widgets", "acmewidgets.com", nil)
	p := crawl.Page{
		URL: "https://big.example/roundup", Title: "Best widgets 2026",
		Text: "Updated March 2026. We tested seven tools. Widgetron leads on price at $9 a month. " +
			"Gizmo is close behind. Acme Widgets is the pick for teams. Widgetron again.",
		Headings: []string{"Which widget should I buy?", "Pricing", "How do they compare?"},
		Tables:   2,
	}
	n := PageNote{URL: p.URL}
	pageFacts(&n, p, m, []string{"Widgetron", "Gizmo", "Nobody Named"})
	if n.Title != "Best widgets 2026" || n.Words != 28 || n.Tables != 2 || n.Year != "2026" || !n.Priced || n.Questions != 2 {
		t.Fatalf("facts: %+v", n)
	}
	if want := []string{"Widgetron", "Gizmo", "Acme Widgets"}; strings.Join(n.Brands, ",") != strings.Join(want, ",") {
		t.Fatalf("brands in first-appearance order, absent ones dropped: %v", n.Brands)
	}
	if !n.NamesUs || n.OurPlace != 3 {
		t.Fatalf("we are third on this page: %+v", n)
	}
	absent := PageNote{}
	pageFacts(&absent, crawl.Page{Text: "Widgetron and Gizmo, that is all. Costs 20 EUR."}, m, []string{"Widgetron", "Gizmo"})
	if absent.NamesUs || absent.OurPlace != 0 || absent.Year != "" || !absent.Priced {
		t.Fatalf("a page that skips us: %+v", absent)
	}
}

func TestMoveFollowsTheHostType(t *testing.T) {
	for typ, want := range map[string]string{
		"forum": "join", "review_site": "listing", "directory": "listing",
		"listicle": "pitch", "news": "pitch", "competitor": "beat", "docs": "beat", "other": "beat",
		"": "",
	} {
		if got := moveFor(typ); got != want {
			t.Fatalf("moveFor(%q) = %q, want %q", typ, got, want)
		}
	}
}

// A page read within the last month is reused with this run's counts, and
// is not fetched again: the stored ratings are the cache.
func TestKnownPagesAreReusedNotRefetched(t *testing.T) {
	var hits atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path == "/broken" {
			w.WriteHeader(500)
			return
		}
		if r.URL.Path == "/shell" {
			fmt.Fprint(w, `<html><head><title>App</title></head><body><div id="root"></div><script>render()</script></body></html>`)
			return
		}
		fmt.Fprintf(w, `<html><title>%s</title><body><p>Widgetron wins. Acme Widgets is second.</p><table></table></body></html>`, r.URL.Path)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	m := match.New("Acme Widgets", "acmewidgets.com", nil)

	as := []engine.Answer{
		answer("chatgpt", "q1", srv.URL+"/known"),
		answer("gemini", "q1", srv.URL+"/known", srv.URL+"/new"),
		answer("claude", "q2", srv.URL+"/broken"),
		answer("claude", "q3", srv.URL+"/shell"),
	}
	known := []PageNote{{
		URL: srv.URL + "/known", Host: "known.example", Count: 9, Fetched: true, Title: "old title",
		Tables: 4, What: "kept copy", ReadAt: time.Now().Add(-10 * 24 * time.Hour),
	}, {
		URL: srv.URL + "/new", Fetched: true, Title: "stale", ReadAt: time.Now().Add(-40 * 24 * time.Hour),
	}}
	r := &Rating{Answers: as, ShareOfVoice: []SOVRow{{Brand: "Widgetron", Total: 3}}}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cands := pageCandidates(as, m)
	fetched := fetchPages(ctx, cr, cands, known)
	notes := pageNotes(r, cands, fetched, known, m)

	byURL := map[string]PageNote{}
	for _, n := range notes {
		byURL[n.URL] = n
	}
	k := byURL[srv.URL+"/known"]
	if k.Count != 2 || k.Title != "old title" || k.Tables != 4 || k.What != "kept copy" || !k.Fetched {
		t.Fatalf("known within a month: counts refreshed, facts and copy kept: %+v", k)
	}
	n := byURL[srv.URL+"/new"]
	if n.Title != "/new" || n.Tables != 1 || n.OurPlace != 2 || n.ReadAt.Before(time.Now().Add(-time.Minute)) {
		t.Fatalf("a stale note is read again: %+v", n)
	}
	b := byURL[srv.URL+"/broken"]
	if b.Fetched || b.Count != 1 || len(b.Queries) != 1 || b.Reason == "" {
		t.Fatalf("an unreadable page keeps the facts from the answers and says why: %+v", b)
	}
	// A JavaScript shell has a title and no text: unreadable, and it says so.
	if sh := byURL[srv.URL+"/shell"]; sh.Fetched || !strings.Contains(sh.Reason, "JavaScript") {
		t.Fatalf("a shell is not a page to write up: %+v", sh)
	}
	// robots.txt (404 here) once, plus /new, /broken and /shell: the known page was never asked for.
	if got := hits.Load(); got != 4 {
		t.Fatalf("fetches: got %d, want 4 (robots, new, broken, shell)", got)
	}
}

// A losing query links to the read pages that were cited on it, not to every
// page on the same host.
func TestDiagnosesLinkTheReadPagesForTheirQuery(t *testing.T) {
	r := &Rating{
		Diagnoses: []Diagnosis{{Query: "q1", Hosts: []string{"big.example"}}, {Query: "q3", Hosts: []string{"big.example"}}},
		Pages: []PageNote{
			{URL: "https://big.example/a", Host: "big.example", Queries: []string{"q1", "q2"}, Fetched: true},
			{URL: "https://big.example/b", Host: "big.example", Queries: []string{"q2"}, Fetched: true},
			{URL: "https://big.example/c", Host: "big.example", Queries: []string{"q1"}, Fetched: false},
		},
	}
	linkPages(r)
	if got := strings.Join(r.Diagnoses[0].Pages, ","); got != "https://big.example/a" {
		t.Fatalf("q1 links the page read on q1 and not the unread one: %q", got)
	}
	if len(r.Diagnoses[1].Pages) != 0 {
		t.Fatalf("q3 was not cited on any read page: %v", r.Diagnoses[1].Pages)
	}
}

// The host type comes from the analysis, so the move lands with it.
func TestApplyAnalysisSetsPageTypeAndMove(t *testing.T) {
	r := &Rating{
		Sources: []Source{{Host: "reddit.com"}, {Host: "g2.com"}},
		Pages: []PageNote{
			{URL: "https://reddit.com/r/x", Host: "reddit.com"},
			{URL: "https://g2.com/p", Host: "g2.com"},
			{URL: "https://nobody.example/", Host: "nobody.example", Type: "listicle", Move: "pitch"},
		},
	}
	applyAnalysis(r, llm.Analysis{Sources: []llm.SourceType{
		{Host: "reddit.com", Type: "forum", Action: "answer"},
		{Host: "g2.com", Type: "review_site", Action: "finish"},
	}})
	if r.Pages[0].Type != "forum" || r.Pages[0].Move != "join" || r.Pages[1].Move != "listing" {
		t.Fatalf("type and move from the analysis: %+v", r.Pages[:2])
	}
	if r.Pages[2].Type != "listicle" || r.Pages[2].Move != "pitch" {
		t.Fatalf("a host the analysis did not name keeps what it had: %+v", r.Pages[2])
	}
}

// A tracked run reads pages; the free rating does not. The stage shows up in
// the live progress so a customer watching sees the read happen.
func TestRunReadsPagesOnlyWhenAsked(t *testing.T) {
	var hits atomic.Int32
	cited := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		fmt.Fprint(w, `<html><title>Roundup</title><body><p>Widgetron first, Acme Widgets second. $5.</p></body></html>`)
	}))
	defer cited.Close()
	s := site()
	defer s.Close()
	or := router(t)
	defer or.Close()
	c := llm.New("k", "judge")
	c.BaseURL = or.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	eng := citing{host: "nobody.example"}
	eng.url = cited.URL + "/best"
	deps := Deps{Crawler: cr, LLM: c, Concurrency: 2, Engines: []engine.Engine{eng}}

	r, err := Run(context.Background(), deps, "acmewidgets.com", Options{BaseURL: s.URL, Queries: 2, Pages: 5, Fixed: []string{"one", "two"}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Pages != nil || hits.Load() != 0 {
		t.Fatalf("the free rating reads nothing: pages=%v hits=%d", r.Pages, hits.Load())
	}

	var stages []string
	r, err = Run(context.Background(), deps, "acmewidgets.com", Options{
		BaseURL: s.URL, Queries: 2, Pages: 5, Fixed: []string{"one", "two"}, ReadPages: true,
		OnProgress: func(p Progress) { stages = append(stages, p.Stage) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Pages) != 1 || !r.Pages[0].Fetched || r.Pages[0].Title != "Roundup" || r.Pages[0].Count != 2 || r.Pages[0].OurPlace != 2 {
		t.Fatalf("one cited page, read: %+v", r.Pages)
	}
	if r.Pages[0].What == "" || !strings.Contains(r.Pages[0].Why, "prices") || r.Pages[0].Do == "" {
		t.Fatalf("the write-up lands on the page it is about: %+v", r.Pages[0])
	}
	if !strings.Contains(strings.Join(stages, " "), "pages") {
		t.Fatalf("the live run names the stage: %v", stages)
	}
	// robots.txt plus the page, then the listicle host's homepage for the
	// advertise flag (spec/41 §3), a second Pages call with its own robots.txt.
	if hits.Load() != 4 {
		t.Fatalf("fetches: %d", hits.Load())
	}
}

// A failed write-up leaves every page with its facts and no copy, and the
// run green. The attempt is still charged.
func TestRunSurvivesAFailedPageCall(t *testing.T) {
	cited := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><title>Roundup</title><body><p>Widgetron first. Acme Widgets second.</p></body></html>`)
	}))
	defer cited.Close()
	s := site()
	defer s.Close()
	base := router(t)
	defer base.Close()
	or := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if strings.Contains(string(raw), "read the winning pages") {
			fmt.Fprint(w, `{"choices":[{"message":{"content":"not json at all"}}],"usage":{"cost":0.02}}`)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(raw))
		httputil.NewSingleHostReverseProxy(mustURL(base.URL)).ServeHTTP(w, r)
	}))
	defer or.Close()
	c := llm.New("k", "judge")
	c.BaseURL = or.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	eng := citing{host: "nobody.example", url: cited.URL + "/best"}
	deps := Deps{Crawler: cr, LLM: c, Concurrency: 2, Engines: []engine.Engine{eng}}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	r, err := Run(ctx, deps, "acmewidgets.com", Options{BaseURL: s.URL, Queries: 2, Pages: 5, Fixed: []string{"one", "two"}, ReadPages: true})
	if err != nil {
		t.Fatalf("a failed page call must not fail the run: %v", err)
	}
	if len(r.Pages) != 1 || !r.Pages[0].Fetched || r.Pages[0].Title != "Roundup" || r.Pages[0].OurPlace != 2 {
		t.Fatalf("the facts stand without the copy: %+v", r.Pages)
	}
	if r.Pages[0].What != "" || r.Pages[0].Why != "" || r.Pages[0].Do != "" {
		t.Fatalf("no copy should have survived: %+v", r.Pages[0])
	}
	if r.CostUSD <= 0 {
		t.Fatal("the spend on a failed call is still spend")
	}
}

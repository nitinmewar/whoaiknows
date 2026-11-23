package crawl

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestNormalize(t *testing.T) {
	ok := map[string]string{
		"Example.com":                   "example.com",
		"https://www.example.com/path":  "www.example.com",
		"http://sub.example.co.uk:8080": "sub.example.co.uk",
		"  example.com  ":               "example.com",
	}
	for in, want := range ok {
		if got, err := Normalize(in); err != nil || got != want {
			t.Errorf("%q: got %q, %v", in, got, err)
		}
	}
	for _, bad := range []string{"", "localhost", "127.0.0.1", "[::1]", "exa mple.com", "-bad.com", "a.b" + strings.Repeat("c", 260), "javascript:alert(1)", "example"} {
		if got, err := Normalize(bad); err == nil {
			t.Errorf("%q: expected error, got %q", bad, got)
		}
	}
}

func TestBlockedIP(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "10.1.2.3", "172.16.5.5", "192.168.1.1", "169.254.169.254", "::1", "fc00::1", "fe80::1", "0.0.0.0", "100.64.0.1"} {
		if !blockedIP(net.ParseIP(ip)) {
			t.Errorf("%s should be blocked", ip)
		}
	}
	for _, ip := range []string{"93.184.216.34", "2606:2800:220:1:248:1893:25c8:1946", "8.8.8.8"} {
		if blockedIP(net.ParseIP(ip)) {
			t.Errorf("%s should be allowed", ip)
		}
	}
}

func TestSSRFDial(t *testing.T) {
	c := NewClient()
	_, err := c.http.Get("http://127.0.0.1:1/")
	if err == nil || !strings.Contains(err.Error(), "private") {
		t.Fatalf("expected private-address refusal, got %v", err)
	}
}

func testSite() *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><head><title>Acme Widgets</title><meta name="description" content="Widgets for teams">
<script type="application/ld+json">{"@context":"https://schema.org","@type":"Organization","name":"Acme Widgets"}</script>
<script>var x = "ignore me";</script></head>
<body><nav><a href="/about">About us</a> <a href="/pricing">Pricing</a> <a href="/secret">Secret</a> <a href="https://other.example/x">ext</a></nav>
<h1>Acme Widgets</h1><h2>What do we make?</h2><p>We make widgets in Berlin.</p><p>`+strings.Repeat("word ", 140)+`</p></body></html>`)
	})
	mux.HandleFunc("/about", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><title>About Acme</title><p>Founded 2020.</p></html>`)
	})
	mux.HandleFunc("/pricing", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><title>Pricing</title><p>From $10.</p></html>`)
	})
	mux.HandleFunc("/secret", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `<html><p>SECRET</p></html>`) })
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "User-agent: *\nDisallow: /secret\n\nUser-agent: GPTBot\nDisallow: /\n")
	})
	mux.HandleFunc("/llms.txt", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "# Acme Widgets\n> Widgets for teams\n") })
	mux.HandleFunc("/big", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(strings.Repeat("a", 3<<20))) })
	return httptest.NewServer(mux)
}

func TestCrawlSite(t *testing.T) {
	srv := testSite()
	defer srv.Close()
	c := NewClient()
	c.AllowPrivate = true
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	site, err := c.Site(ctx, srv.URL, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(site.Pages) != 3 {
		t.Fatalf("pages: got %d want 3 (home, about, pricing): %+v", len(site.Pages), site.Pages)
	}
	home := site.Pages[0]
	if home.Title != "Acme Widgets" || !strings.Contains(home.Text, "widgets in Berlin") || strings.Contains(home.Text, "ignore me") {
		t.Fatalf("home extract: %+v", home)
	}
	for _, p := range site.Pages {
		if strings.Contains(p.Text, "SECRET") {
			t.Fatal("robots-disallowed page was crawled")
		}
	}
	s := site.Signals
	if !s.JSONLD || !s.LLMsTxt || !s.EntityPage || s.AICrawlersAllowed {
		t.Fatalf("signals: %+v", s)
	}
	if !s.ServerRendered || !s.QuestionHeadings || !s.CitableBlock || site.Detail.QuestionHeading != "What do we make?" {
		t.Fatalf("content signals: %+v %+v", s, site.Detail)
	}
	if len(site.BlockedAIBots) != 1 || site.BlockedAIBots[0] != "GPTBot" {
		t.Fatalf("blocked bots: %v", site.BlockedAIBots)
	}
}

func TestBodyCap(t *testing.T) {
	srv := testSite()
	defer srv.Close()
	c := NewClient()
	c.AllowPrivate = true
	b, _, err := c.get(context.Background(), srv.URL+"/big")
	if err != nil {
		t.Fatal(err)
	}
	if len(b) > maxBody {
		t.Fatalf("body %d exceeds cap %d", len(b), maxBody)
	}
}

func TestRobots(t *testing.T) {
	if len(AIBots) < 5 || AIBots[1] != "OAI-SearchBot" {
		t.Fatalf("OAI-SearchBot must be checked: %v", AIBots)
	}
	r := parseRobots("User-agent: *\nDisallow: /private\nAllow: /\n\nUser-agent: ClaudeBot\nUser-agent: PerplexityBot\nDisallow: /\n")
	if r.allowed("*", "/private/x") || !r.allowed("*", "/public") {
		t.Fatal("wildcard rules")
	}
	if r.allowed("ClaudeBot", "/") || r.allowed("PerplexityBot", "/x") || !r.allowed("GPTBot", "/x") {
		t.Fatal("bot rules")
	}
}

func TestExtractHeadingsAndParagraphs(t *testing.T) {
	long := strings.Repeat("word ", 120)
	e := extract("https://x.example/", []byte(`<html><body><h1>Acme Widgets</h1><h2>How does Acme price widgets?</h2><p>`+long+`</p><h3>Team</h3><p>Short one.</p></body></html>`))
	if len(e.Headings) != 3 || e.Headings[1] != "How does Acme price widgets?" {
		t.Fatalf("headings: %v", e.Headings)
	}
	if len(e.Paragraphs) != 2 || words(e.Paragraphs[0]) != 120 {
		t.Fatalf("paragraphs: %d %d", len(e.Paragraphs), words(e.Paragraphs[0]))
	}
}

func TestExtractHTMLLang(t *testing.T) {
	if l := extract("https://x.example/", []byte(`<html lang=" pl-PL "><body><p>Cześć</p></body></html>`)).Lang; l != "pl-PL" {
		t.Fatalf("lang: %q", l)
	}
	if l := extract("https://x.example/", []byte(`<html><body><p>Hi</p></body></html>`)).Lang; l != "" {
		t.Fatalf("no lang: %q", l)
	}
}

func TestContentSignals(t *testing.T) {
	long := strings.Repeat("word ", 140)
	pages := []Page{
		{URL: "/", Text: strings.Repeat("hello ", 200), Headings: []string{"Welcome", "What is a widget?"}, Paragraphs: []string{"tiny", long}},
	}
	s, d := ContentSignals(pages)
	if !s.ServerRendered || d.Words != 200 {
		t.Fatalf("server rendered: %+v %+v", s, d)
	}
	if !s.QuestionHeadings || d.QuestionHeading != "What is a widget?" {
		t.Fatalf("question heading: %+v %+v", s, d)
	}
	if !s.CitableBlock || d.CitableWords != 140 {
		t.Fatalf("citable block: %+v %+v", s, d)
	}
	// A client-rendered shell: almost no text, no headings, no paragraphs.
	s, d = ContentSignals([]Page{{URL: "/", Text: "You need to enable JavaScript to run this app."}})
	if s.ServerRendered || s.QuestionHeadings || s.CitableBlock || d.Words != 9 {
		t.Fatalf("js shell: %+v %+v", s, d)
	}
	// Heading forms that count as questions, and ones that do not.
	for h, want := range map[string]bool{"How to choose a widget": true, "Why Acme": false, "Why buy from Acme": true, "Pricing": false, "Is it worth it?": true, "Our story": false, "Can I cancel anytime": true, "Who it's for": false, "How we work": false} {
		s, _ := ContentSignals([]Page{{Headings: []string{h}}})
		if s.QuestionHeadings != want {
			t.Errorf("%q: got %v want %v", h, s.QuestionHeadings, want)
		}
	}
	// Citable block bounds: 100 to 170 words.
	for n, want := range map[int]bool{99: false, 100: true, 170: true, 171: false} {
		s, _ := ContentSignals([]Page{{Paragraphs: []string{strings.Repeat("w ", n)}}})
		if s.CitableBlock != want {
			t.Errorf("%d words: got %v want %v", n, s.CitableBlock, want)
		}
	}
}

func TestHasDefinition(t *testing.T) {
	aliases := []string{"acme widgets", "acme"}
	cases := map[string]bool{
		"Acme Widgets is a Berlin maker of industrial widgets for small factories.":                           true,
		"Welcome! We love widgets. Acme is the shop for you.":                                                 true,
		"Widgets, widgets, widgets. Buy now. " + strings.Repeat("filler ", 60) + "Acme Widgets is a company.": false, // past the first 60 words
		"Our widgets are great and Acme sells them.":                                                          false, // no "is/are" definition
		"": false,
	}
	for text, want := range cases {
		if got := HasDefinition(text, aliases); got != want {
			t.Errorf("%.40q: got %v want %v", text, got, want)
		}
	}
}

// Page reads one cited page with every guard the site crawl has: the SSRF
// dial, the body cap, the timeout, and that host's robots.txt. A cited URL is
// untrusted input from an engine answer and gets nothing weaker.
func TestPageReadsOneCitedPage(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/best", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><head><title>Best widgets 2026</title></head><body>
<h2>Which widget should I buy?</h2><p>We tested seven. Acme Widgets costs $12 a month.</p>
<table><tr><td>Acme</td></tr></table><table><tr><td>Widgetron</td></tr></table>
<script>ignored()</script></body></html>`)
	})
	mux.HandleFunc("/hidden", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `<html><p>hidden</p></html>`) })
	mux.HandleFunc("/data.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"a":1}`)
	})
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "User-agent: *\nDisallow: /hidden\n")
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c := NewClient()
	c.AllowPrivate = true

	p, err := c.Page(context.Background(), srv.URL+"/best")
	if err != nil {
		t.Fatal(err)
	}
	if p.Title != "Best widgets 2026" || !strings.Contains(p.Text, "We tested seven") || strings.Contains(p.Text, "ignored") {
		t.Fatalf("title and visible text: %+v", p)
	}
	if p.Tables != 2 || len(p.Headings) != 1 {
		t.Fatalf("a comparison table is the most cited shape and must be counted: tables=%d headings=%v", p.Tables, p.Headings)
	}
	// The host's robots.txt is honoured for a single page too.
	if _, err := c.Page(context.Background(), srv.URL+"/hidden"); err == nil || !strings.Contains(err.Error(), "robots") {
		t.Fatalf("a disallowed path is refused, not read: %v", err)
	}
	// Not html: not a page to read.
	if _, err := c.Page(context.Background(), srv.URL+"/data.json"); err == nil {
		t.Fatal("json is not a page")
	}
	// The SSRF guard applies: a private address is refused before any fetch.
	private := NewClient()
	if _, err := private.Page(context.Background(), "http://127.0.0.1:1/x"); err == nil || !strings.Contains(err.Error(), "private") {
		t.Fatalf("private address must be refused: %v", err)
	}
	// Only http(s) is a page.
	if _, err := c.Page(context.Background(), "ftp://x.example/a"); err == nil {
		t.Fatal("non-http scheme refused")
	}
}

// A batch on one host asks for robots.txt once, not once per page.
func TestPagesFetchRobotsOncePerHost(t *testing.T) {
	var robots, pages int32
	mux := http.NewServeMux()
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&robots, 1)
		fmt.Fprint(w, "User-agent: *\nDisallow: /no\n")
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&pages, 1)
		fmt.Fprint(w, `<html><title>p</title></html>`)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c := NewClient()
	c.AllowPrivate = true
	got := c.Pages(context.Background(), []string{srv.URL + "/a", srv.URL + "/b", srv.URL + "/no", "mailto:x"})
	if got[srv.URL+"/a"].Err != nil || got[srv.URL+"/b"].Page.Title != "p" {
		t.Fatalf("pages read: %+v", got)
	}
	if got[srv.URL+"/no"].Err == nil || got["mailto:x"].Err == nil {
		t.Fatalf("disallowed and non-web entries carry an error: %+v", got)
	}
	if robots != 1 || pages != 2 {
		t.Fatalf("robots once, pages twice: robots=%d pages=%d", robots, pages)
	}
}

// The first same-site link whose path or text says the site sells space,
// absolute; another site's /advertise is not this site's (spec/41 §3).
func TestExtractAdvertiseLink(t *testing.T) {
	for _, c := range []struct{ html, want string }{
		{`<a href="https://ads.example/advertise">Ads</a><footer><a href="/media">Advertise with us</a> <a href="/advertise">x</a></footer>`, "https://www.blog.example/media"},
		{`<a href="https://other.example/advertise">Advertise</a><a href="mailto:ads@blog.example">Advertising</a>`, ""},
		{`<a href="https://shop.blog.example/sponsorship">Partners</a>`, "https://shop.blog.example/sponsorship"},
		{`<a href="/about">About</a><a href="/advertiser-terms">Terms</a>`, ""},
		{`<p>No links at all.</p>`, ""},
	} {
		if got := extract("https://www.blog.example/post", []byte("<html><body>"+c.html+"</body></html>")).Advertise; got != c.want {
			t.Errorf("%s: got %q want %q", c.html, got, c.want)
		}
	}
}

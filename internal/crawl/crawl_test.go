package crawl

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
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
<h1>Acme Widgets</h1><p>We make widgets in Berlin.</p></body></html>`)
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
	r := parseRobots("User-agent: *\nDisallow: /private\nAllow: /\n\nUser-agent: ClaudeBot\nUser-agent: PerplexityBot\nDisallow: /\n")
	if r.allowed("*", "/private/x") || !r.allowed("*", "/public") {
		t.Fatal("wildcard rules")
	}
	if r.allowed("ClaudeBot", "/") || r.allowed("PerplexityBot", "/x") || !r.allowed("GPTBot", "/x") {
		t.Fatal("bot rules")
	}
}

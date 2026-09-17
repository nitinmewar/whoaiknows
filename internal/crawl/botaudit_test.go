package crawl

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// fastPace removes the per-host wait so a test is not 160 seconds long.
func fastPace(t *testing.T) {
	old := botPace
	botPace = 0
	t.Cleanup(func() { botPace = old })
}

func auditClient() *Client {
	c := NewClient()
	c.AllowPrivate = true
	return c
}

func isBot(ua string) string {
	for _, b := range Bots {
		if b.UA == ua {
			return b.Name
		}
	}
	return ""
}

// A WAF that answers the bot and serves everyone else is the common failure:
// robots says yes, the edge says 403. The fix is a setting, not a file.
func TestBotAuditWAFRefusalNamesTheSettingNotRobots(t *testing.T) {
	fastPace(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "User-agent: *\nAllow: /\n")
	})
	mux.HandleFunc("/sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<urlset><url><loc>x</loc></url></urlset>`)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if isBot(r.Header.Get("User-Agent")) == "GPTBot" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		fmt.Fprint(w, "<html><title>home</title></html>")
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	a, err := auditClient().BotAudit(context.Background(), srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	f := finding(a, "bot_blocked:GPTBot")
	if f == nil {
		t.Fatalf("a 403 to GPTBot beside a 200 control is a block: %+v", a.Findings)
	}
	if f.Artifact != WAFFix {
		t.Fatalf("robots allows, so the artifact is the WAF sentence, not a robots.txt: %q", f.Artifact)
	}
	if strings.Contains(f.Artifact, "User-agent") {
		t.Fatalf("no robots.txt is offered when robots.txt is not the problem: %q", f.Artifact)
	}
	if len(f.Evidence) == 0 || !strings.Contains(f.Evidence[0], "403") {
		t.Fatalf("evidence carries the URL and the statuses: %v", f.Evidence)
	}
	if finding(a, "bot_blocked:ClaudeBot") != nil {
		t.Fatalf("only the refused bot is blocked: %+v", a.Findings)
	}
}

func TestBotAuditRobotsDisallowYieldsCorrectedFile(t *testing.T) {
	fastPace(t)
	const original = "# acme\nUser-agent: *\nDisallow: /admin\n\nUser-agent: ClaudeBot\nDisallow: /\n"
	mux := http.NewServeMux()
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, original) })
	mux.HandleFunc("/sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<urlset><url><loc>/</loc></url></urlset>`)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "<html><title>home</title></html>") })
	srv := httptest.NewServer(mux)
	defer srv.Close()

	a, err := auditClient().BotAudit(context.Background(), srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	f := finding(a, "bot_blocked:ClaudeBot")
	if f == nil {
		t.Fatalf("a robots disallow is a block: %+v", a.Findings)
	}
	for _, line := range strings.Split(strings.TrimSpace(original), "\n") {
		if !strings.Contains(f.Artifact, line) {
			t.Fatalf("the corrected file keeps every existing line, missing %q:\n%s", line, f.Artifact)
		}
	}
	if !strings.Contains(f.Artifact, "User-agent: ClaudeBot\nAllow: /") {
		t.Fatalf("the corrected file adds the allow block:\n%s", f.Artifact)
	}
	if rb := parseRobots(f.Artifact); !rb.allowed("ClaudeBot", "/") {
		t.Fatalf("the corrected file must parse back as allowing ClaudeBot:\n%s", f.Artifact)
	}
	if rb := parseRobots(f.Artifact); rb.allowed("*", "/admin") {
		t.Fatal("the correction must not open paths the customer closed")
	}
}

func TestBotAuditBrokenURLsAndOffSiteCitations(t *testing.T) {
	fastPace(t)
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("an off-site cited URL must not be audited: %s", r.URL.Path)
	}))
	defer other.Close()
	var srv *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "User-agent: *\nAllow: /\n") })
	mux.HandleFunc("/sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `<?xml version="1.0"?><urlset><url><loc>%s/gone</loc></url></urlset>`, srv.URL)
	})
	mux.HandleFunc("/gone", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNotFound) })
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "<html><title>home</title></html>") })
	srv = httptest.NewServer(mux)
	defer srv.Close()

	a, err := auditClient().BotAudit(context.Background(), srv.URL, []string{other.URL + "/elsewhere", "not a url"})
	if err != nil {
		t.Fatal(err)
	}
	f := finding(a, "broken:1")
	if f == nil {
		t.Fatalf("one URL dead to every UA is broken:1: %+v", a.Findings)
	}
	if len(f.Evidence) != 1 || !strings.Contains(f.Evidence[0], "/gone") {
		t.Fatalf("the evidence names the dead URL: %v", f.Evidence)
	}
	if !strings.Contains(f.Artifact, srv.URL+"/gone") {
		t.Fatalf("the artifact is the URL list: %q", f.Artifact)
	}
	for _, u := range a.URLs {
		if strings.HasPrefix(u, other.URL) {
			t.Fatalf("off-site URL audited: %v", a.URLs)
		}
	}
	if finding(a, "sitemap") != nil {
		t.Fatalf("a sitemap was served: %+v", a.Findings)
	}
}

func TestBotAuditNoSitemap(t *testing.T) {
	fastPace(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		fmt.Fprint(w, "<html><title>home</title></html>")
	}))
	defer srv.Close()

	a, err := auditClient().BotAudit(context.Background(), srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if finding(a, "sitemap") == nil {
		t.Fatalf("no /sitemap.xml and no robots Sitemap: is the sitemap finding: %+v", a.Findings)
	}
	if a.Sitemap != "" {
		t.Fatalf("no sitemap was found: %q", a.Sitemap)
	}
}

// One request per second per host, and robots.txt once (CLAUDE.md pattern).
func TestBotAuditPacesPerHostAndReadsRobotsOnce(t *testing.T) {
	if botPace != time.Second {
		t.Fatalf("the shipped pace is one request per second per host, got %v", botPace)
	}
	fastPace(t)
	botPace = 200 * time.Millisecond
	var mu sync.Mutex
	var at []time.Time
	robotsHits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		at = append(at, time.Now())
		if r.URL.Path == "/robots.txt" {
			robotsHits++
		}
		mu.Unlock()
		if r.Method != http.MethodGet {
			t.Errorf("HEAD is never used, WAF rules differ: %s", r.Method)
		}
		switch r.URL.Path {
		case "/robots.txt":
			fmt.Fprint(w, "User-agent: *\nAllow: /\n")
		case "/sitemap.xml":
			fmt.Fprint(w, `<urlset></urlset>`)
		default:
			fmt.Fprint(w, "<html><title>home</title></html>")
		}
	}))
	defer srv.Close()

	if _, err := auditClient().BotAudit(context.Background(), srv.URL, nil); err != nil {
		t.Fatal(err)
	}
	if robotsHits != 1 {
		t.Fatalf("robots.txt is fetched once per host, got %d", robotsHits)
	}
	if len(at) < len(Bots)+1 {
		t.Fatalf("every bot plus the control asks for the homepage: %d requests", len(at))
	}
	for i := 1; i < len(at); i++ {
		if d := at[i].Sub(at[i-1]); d < botPace {
			t.Fatalf("request %d came %v after the last, under the %v pace", i, d, botPace)
		}
	}
}

func TestBotAuditRequestCap(t *testing.T) {
	fastPace(t)
	var mu sync.Mutex
	hits := 0
	var srv *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("/sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<urlset>`)
		for i := range 500 {
			fmt.Fprintf(w, `<url><loc>%s/p%d</loc></url>`, srv.URL, i)
		}
		fmt.Fprint(w, `</urlset>`)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "<html><title>p</title></html>") })
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		mu.Unlock()
		mux.ServeHTTP(w, r)
	}))
	defer srv.Close()

	a, err := auditClient().BotAudit(context.Background(), srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if hits > maxAuditRequests || a.Requests > maxAuditRequests {
		t.Fatalf("a 500-entry sitemap must not cost more than %d requests: server saw %d, audit counted %d", maxAuditRequests, hits, a.Requests)
	}
	if len(a.URLs) > maxAuditURLs {
		t.Fatalf("at most %d URLs are audited, got %d", maxAuditURLs, len(a.URLs))
	}
	if hits < len(Bots) {
		t.Fatalf("the audit did run: %d requests", hits)
	}
}

// The audit is stored as jsonb on the site and read by the frontend, so the
// field names are part of the contract, not an implementation detail.
func TestBotAuditJSONFieldNames(t *testing.T) {
	b, err := json.Marshal(BotAudit{
		URLs:     []string{"https://acme.com/"},
		Results:  []BotResult{{Bot: "GPTBot", URL: "https://acme.com/", Allowed: true, Status: 200, Bytes: 12, Ms: 3}},
		Findings: []Finding{{Key: "sitemap", Evidence: []string{"none"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"at"`, `"urls"`, `"results"`, `"findings"`, `"requests"`, `"bot"`, `"allowed"`, `"status"`, `"bytes"`, `"ms"`, `"key"`, `"evidence"`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("missing %s in %s", want, b)
		}
	}
}

// SameSite is the gate on every URL a customer hands us for a rewrite: their
// own pages and subdomains pass, a lookalike host and a path that merely
// mentions them do not (spec/22 §3).
func TestSameSiteTakesSubdomainsAndRefusesLookalikes(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"https://www.acme.com/pricing", true},
		{"https://blog.acme.com/why-widgets", true},
		{"https://acme.com/", true},
		{"https://acme.com.evil.io/pricing", false},
		{"https://evil.io/acme.com", false},
		{"evil.io/acme.com", false},
		{"ftp://acme.com/pricing", false},
	}
	for _, c := range cases {
		if got := SameSite("acme.com", c.url); got != c.want {
			t.Errorf("SameSite(acme.com, %q) = %v, want %v", c.url, got, c.want)
		}
	}
}

func finding(a BotAudit, key string) *Finding {
	for i := range a.Findings {
		if a.Findings[i].Key == key {
			return &a.Findings[i]
		}
	}
	return nil
}

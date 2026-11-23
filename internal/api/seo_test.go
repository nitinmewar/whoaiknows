package api

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"geo/internal/crawl"
)

// A server with nothing behind it: none of these routes reads the database.
func seoServer() *Server { return &Server{BaseURL: "https://example.test"} }

func get(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	seoServer().Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func TestRobotsIsAFileAndNotTheApp(t *testing.T) {
	w := get(t, "/robots.txt")
	if w.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", w.Code)
	}
	// The bug this replaces: index.html served as text/html under a 200.
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Errorf("Content-Type %q, want text/plain", ct)
	}
	body := w.Body.String()
	if strings.Contains(body, "<!doctype html") || strings.Contains(body, "<html") {
		t.Fatal("robots.txt is serving the SPA shell")
	}
	if want := "Sitemap: https://example.test/sitemap.xml"; !strings.Contains(body, want) {
		t.Errorf("missing %q", want)
	}
	// The product audits a customer's site as these crawlers; it would be an
	// odd thing to do while saying nothing to them here.
	for _, bot := range crawl.Bots {
		if !strings.Contains(body, "User-agent: "+bot.Name) {
			t.Errorf("robots.txt never names %s, which the bot audit visits a site as", bot.Name)
		}
	}
}

// The footgun that makes a well-meant robots.txt an open door: a crawler obeys
// the single most specific group that names it and ignores `User-agent: *`
// entirely. Name GPTBot in a group of its own and every rule not repeated into
// that group stops applying to GPTBot. So: every group carries every rule.
func TestEveryRobotsGroupRepeatsEveryDisallow(t *testing.T) {
	body := get(t, "/robots.txt").Body.String()
	groups := 0
	for _, block := range strings.Split(body, "\n\n") {
		if !strings.Contains(block, "User-agent:") {
			continue
		}
		groups++
		for _, d := range disallowed {
			if !strings.Contains(block, "Disallow: "+d) {
				t.Errorf("a group naming %q does not disallow %s",
					strings.SplitN(block, "\n", 2)[0], d)
			}
		}
	}
	if groups < 2 {
		t.Fatalf("expected the wildcard group and the named one, found %d", groups)
	}
}

func TestSitemapIsXMLAndListsOnlyTheMarketingPages(t *testing.T) {
	w := get(t, "/sitemap.xml")
	if w.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/xml") {
		t.Errorf("Content-Type %q, want application/xml", ct)
	}
	body := w.Body.String()
	if len(featurePaths) != 4 {
		t.Fatalf("four feature pages, got %v", featurePaths)
	}
	for _, p := range append(sitemapPaths[:len(sitemapPaths):len(sitemapPaths)], featurePaths...) {
		if want := "<loc>https://example.test" + p + "</loc>"; !strings.Contains(body, want) {
			t.Errorf("missing %q", want)
		}
	}
	// The decision, pinned so it cannot be reversed by accident: rating pages
	// reach the sitemap only through GEO_FEATURED_RATINGS, an explicit opt-in
	// per slug (see TestFeaturedRatingsAreListedByOptInOnly). Anyone can ask
	// us to rate a domain they have nothing to do with, so a directory of
	// every rated domain is never published by default.
	if strings.Contains(body, "/r/") {
		t.Error("the sitemap lists rating pages without an opt-in")
	}
	// A single-use sign-in token is not a page.
	if strings.Contains(body, "/auth/") {
		t.Error("the sitemap lists an auth route")
	}
}

// A rating page enters the sitemap and llms.txt one slug at a time, by the
// owner's explicit opt-in (GEO_FEATURED_RATINGS). The env value is text, so
// it is validated by shape before it is written into an XML document: a slug
// that is not a slug is dropped, never escaped into place.
func TestFeaturedRatingsAreListedByOptInOnly(t *testing.T) {
	s := seoServer()
	s.Featured = []string{"acme-com-1a2b", "", "not a slug!", "<evil>"}
	serve := func(path string) string {
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		return w.Body.String()
	}
	sm := serve("/sitemap.xml")
	if want := "<loc>https://example.test/r/acme-com-1a2b</loc>"; !strings.Contains(sm, want) {
		t.Errorf("sitemap missing %q", want)
	}
	for _, bad := range []string{"not a slug", "evil", "<loc>https://example.test/r/</loc>"} {
		if strings.Contains(sm, bad) {
			t.Errorf("sitemap contains %q, which no one opted in by shape", bad)
		}
	}
	llms := serve("/llms.txt")
	for _, p := range featurePaths {
		if !strings.Contains(llms, "https://example.test"+p+"): ") {
			t.Errorf("llms.txt does not list %s with its line", p)
		}
	}
	if want := "https://example.test/r/acme-com-1a2b"; !strings.Contains(llms, want) {
		t.Errorf("llms.txt missing %q", want)
	}
	if strings.Contains(llms, "evil") {
		t.Error("llms.txt carries an unvalidated value")
	}
}

func TestAPathThatIsNoScreenSaysSoInTheStatus(t *testing.T) {
	for path, want := range map[string]int{
		"/":                                http.StatusOK,
		"/login":                           http.StatusOK,
		"/signup":                          http.StatusOK,
		"/privacy":                         http.StatusOK,
		"/terms":                           http.StatusOK,
		"/about":                           http.StatusOK,
		"/features/ai-competitor-analysis": http.StatusOK,
		"/features/nope":                   http.StatusNotFound,
		"/features":                        http.StatusNotFound,
		"/auth/magic":                      http.StatusOK,
		"/r/acme-com-1a2b":                 http.StatusOK,
		"/app":                             http.StatusOK,
		"/app/runs/12":                     http.StatusOK,
		"/nope":                            http.StatusNotFound,
		"/privacy-policy":                  http.StatusNotFound,
		// One page, one spelling: a trailing slash is redirected, and the
		// target then answers its own status (/r is no screen, so 404).
		"/r/":       http.StatusMovedPermanently,
		"/r/a/b/c":  http.StatusNotFound,
		"/api/nope": http.StatusNotFound,
	} {
		if got := get(t, path).Code; got != want {
			t.Errorf("%s answered %d, want %d", path, got, want)
		}
	}
	// /r/{slug}/full is a screen — it renders the paywall — so it is 200 here
	// and 401 from the API behind it.
	if got := get(t, "/r/acme-com-1a2b/full").Code; got != http.StatusOK {
		t.Errorf("/r/{slug}/full answered %d, want 200", got)
	}
}

// /privacy/ and /privacy were two URLs for one page: the slash spelling served
// the same 200 body, so an index could keep both and split the page's signals.
// Every path but the root loses its trailing slash with one permanent redirect,
// query intact, and the trimmed spelling then tells its own truth.
func TestATrailingSlashRedirectsToTheOneSpelling(t *testing.T) {
	for path, want := range map[string]string{
		"/privacy/":     "/privacy",
		"/terms/":       "/terms",
		"/app/":         "/app",
		"/privacy/?x=1": "/privacy?x=1",
	} {
		w := get(t, path)
		if w.Code != http.StatusMovedPermanently || w.Header().Get("Location") != want {
			t.Errorf("%s answered %d %q, want 301 %q", path, w.Code, w.Header().Get("Location"), want)
		}
	}
	if got := get(t, "/").Code; got != http.StatusOK {
		t.Errorf("/ answered %d, want 200", got)
	}
}

// clientRoute is App.tsx's public route table written a second time, in Go,
// because only the server can set a status code. This is the link between the
// copies — the same trick billing/mirror_test.go plays on plan.ts. A public
// route added to the app and not here would render perfectly and answer 404,
// which is the kind of thing nobody notices until a page stops being indexed.
func TestEveryPublicRouteTheAppKnowsAnswers200(t *testing.T) {
	const path = "../../frontend/src/title.ts"
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	at := strings.Index(src, "const PUBLIC: Record<string, string> = {")
	if at < 0 {
		t.Fatalf("%s no longer declares PUBLIC — this check has gone blind", path)
	}
	block := src[at : strings.Index(src[at:], "}")+at]
	paths := regexp.MustCompile(`'(/[\w/.-]*)'\s*:`).FindAllStringSubmatch(block, -1)
	if len(paths) == 0 {
		t.Fatalf("%s PUBLIC parsed to nothing — this check has gone blind", path)
	}
	for _, m := range paths {
		if !clientRoute(m[1]) {
			t.Errorf("%s is a public route in %s and clientRoute says it does not exist, so it answers 404", m[1], path)
		}
	}
}

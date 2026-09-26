package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"geo/internal/engine"
	"geo/internal/rating"
	"geo/internal/score"
)

// The marketing pages are prerendered at build time (spec/28): a crawler that
// runs no JavaScript — GPTBot, ClaudeBot, PerplexityBot — reads the words, not
// an empty div. Each page carries its own canonical, because every page used
// to declare the homepage as its canonical and tell Google it was the same
// page. /login stays the shell: it is a form, not a page to read.
func TestMarketingPagesCarryTheirText(t *testing.T) {
	for path, want := range map[string]string{
		"/":        "is your business in the answer",
		"/privacy": "Privacy",
		"/terms":   "Terms",
		"/about":   "Sidhanth",
	} {
		body := get(t, path).Body.String()
		if !strings.Contains(body, "<h1") || !strings.Contains(body, want) {
			t.Errorf("%s has no readable text (looked for %q)", path, want)
		}
		canon := regexp.MustCompile(`rel="canonical" href="https://[^"/]+` + regexp.QuoteMeta(strings.TrimSuffix(path, "/")) + `/?"`)
		if !canon.MatchString(body) {
			t.Errorf("%s does not declare its own canonical", path)
		}
		if strings.Contains(body, `<div id="root"></div>`) {
			t.Errorf("%s is the empty shell", path)
		}
	}
	if body := get(t, "/login").Body.String(); !strings.Contains(body, `<div id="root"></div>`) {
		t.Error("/login should be the shell")
	}
}

// Every prerendered page used to carry the homepage's description, og:title
// and og:url, so a shared /privacy unfurled as the homepage and Google was
// told the legal pages were duplicates of /. Each page's head is its own.
func TestEachMarketingPageOwnsItsHead(t *testing.T) {
	descRe := regexp.MustCompile(`<meta name="description" content="([^"]*)"`)
	home := descRe.FindStringSubmatch(get(t, "/").Body.String())
	if home == nil {
		t.Fatal("/ has no description")
	}
	for path, name := range map[string]string{"/privacy": "Privacy", "/terms": "Terms", "/about": "About"} {
		body := get(t, path).Body.String()
		if !regexp.MustCompile(`property="og:url" content="https://[^"/]+` + path + `"`).MatchString(body) {
			t.Errorf("%s does not carry its own og:url", path)
		}
		if !strings.Contains(body, `property="og:title" content="`+name) {
			t.Errorf("%s og:title does not name the page", path)
		}
		desc := descRe.FindStringSubmatch(body)
		if desc == nil || desc[1] == home[1] {
			t.Errorf("%s reuses the homepage description", path)
		}
	}
	// The og:image is 1200x630; the small-card declaration wasted it.
	for _, path := range []string{"/", "/privacy", "/terms"} {
		if !strings.Contains(get(t, path).Body.String(), `name="twitter:card" content="summary_large_image"`) {
			t.Errorf("%s twitter:card is not summary_large_image", path)
		}
	}
}

// A rating page is the one page on the site with a fact nobody else has, so
// Go renders it (spec/28 §2). Everything in it is already in the public JSON;
// nothing rating.Public strips may appear.
func TestARatingPageIsReadableWithoutJavaScript(t *testing.T) {
	s, srv := testServer(t)
	s.BaseURL = "https://example.test"
	ctx := context.Background()
	slug, _, err := s.DB.CreateRating(ctx, "acme.com", "a@b.co", "ip", s.Limits)
	if err != nil {
		t.Fatal(err)
	}
	page := func(path string) (int, string) {
		res, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}

	// Pending: nothing to say yet, and nothing for an index to keep.
	if _, body := page("/r/" + slug); !strings.Contains(body, `content="noindex"`) || !strings.Contains(body, "acme.com") {
		t.Fatalf("pending page: %.200q", body)
	}

	job, _ := s.DB.ClaimJob(ctx)
	rt := rating.Rating{Domain: "acme.com", Queries: []string{"best widgets"}, Headline: "Named in one answer of five.",
		Overall:     score.Breakdown{Score: 63, Attempted: 5, Mentioned: 1},
		PerEngine:   []rating.EngineScore{{Engine: "chatgpt", Breakdown: score.Breakdown{Attempted: 1, Mentioned: 1}}},
		Competitors: []rating.Competitor{{Name: "Globex", Mentions: 3}},
		Results:     []rating.Result{{Engine: "chatgpt", Query: "best widgets", Mentioned: true, Position: 2}},
		Answers:     []engine.Answer{{Engine: "chatgpt", Query: "best widgets", Text: "SECRET answer text", CitedURLs: []string{"https://x.example/"}}}}
	raw, _ := json.Marshal(rt)
	s.DB.FinishRating(ctx, job.Payload.RatingID, raw, 0.4, "")

	st, body := page("/r/" + slug)
	if st != 200 {
		t.Fatalf("status %d", st)
	}
	for _, want := range []string{"<h1", "acme.com", "63", "ChatGPT", "Globex", "best widgets", "Named in one answer",
		`rel="canonical" href="https://example.test/r/` + slug + `"`, "<title>acme.com"} {
		if !strings.Contains(body, want) {
			t.Errorf("rating page lacks %q", want)
		}
	}
	if strings.Contains(body, "SECRET") {
		t.Error("the answer text is the paid report and must not be rendered")
	}
	if strings.Contains(body, `content="noindex"`) {
		t.Error("a finished rating is indexable")
	}
	// The paid report stays a shell: it renders the paywall.
	if _, body := page("/r/" + slug + "/full"); !strings.Contains(body, `<div id="root"></div>`) {
		t.Error("/r/{slug}/full should be the shell")
	}
	// Customer and engine text is escaped, not trusted.
	slug2, _, _ := s.DB.CreateRating(ctx, "evil.example", "c@d.co", "ip2", s.Limits)
	job2, _ := s.DB.ClaimJob(ctx)
	raw2, _ := json.Marshal(rating.Rating{Domain: "evil.example", Headline: "<script>alert(1)</script>", Overall: score.Breakdown{Score: 1}})
	s.DB.FinishRating(ctx, job2.Payload.RatingID, raw2, 0, "")
	if _, body := page("/r/" + slug2); strings.Contains(body, "<script>alert") {
		t.Error("headline rendered unescaped")
	}
}

// A slug nobody was given is a missing page, not the homepage: it answered 200
// with the landing's title and "index, follow", a soft 404 on every guess.
func TestAnUnknownRatingIsA404(t *testing.T) {
	_, srv := testServer(t)
	res, err := http.Get(srv.URL + "/r/nobody-was-given-this")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("status %d, want 404", res.StatusCode)
	}
	if !strings.Contains(string(body), `<div id="root">`) {
		t.Error("the 404 must still be the app, so the reader sees the not-found screen")
	}
}

// The bare shell has no words in it, so it is never a page to index: every
// page meant for an index is prerendered or rendered in Go. /signup and
// /login were indexable copies of the homepage's head.
func TestTheBareShellIsNeverIndexed(t *testing.T) {
	for _, path := range []string{"/login", "/signup", "/auth/magic", "/app", "/r/acme-com-1a2b/full", "/nope"} {
		if body := get(t, path).Body.String(); !strings.Contains(body, `<meta name="robots" content="noindex" />`) {
			t.Errorf("%s is the shell without noindex", path)
		}
	}
	for _, path := range []string{"/", "/privacy", "/terms", "/about"} {
		if body := get(t, path).Body.String(); strings.Contains(body, "noindex") {
			t.Errorf("%s is a marketing page and must stay indexable", path)
		}
	}
}

func TestLlmsTxtIsAFile(t *testing.T) {
	w := get(t, "/llms.txt")
	if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/plain") {
		t.Fatalf("%d %s", w.Code, w.Header().Get("Content-Type"))
	}
	if body := w.Body.String(); !strings.HasPrefix(body, "# Who AI Knows") || !strings.Contains(body, "https://example.test/") {
		t.Errorf("llms.txt: %.200q", body)
	}
}

// engineLabel is api.ts's table written a second time; an engine asked that
// this file cannot name would render as its id on a public page.
func TestEveryEngineHasALabel(t *testing.T) {
	for _, e := range engine.Names {
		if engineLabel[e] == "" {
			t.Errorf("engine %q has no label", e)
		}
	}
}

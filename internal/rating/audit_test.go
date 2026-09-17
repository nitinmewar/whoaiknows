package rating

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"geo/internal/crawl"
	"geo/internal/engine"
	"geo/internal/llm"
	"geo/internal/score"
)

// auditFixture is what a claimed site's run carries: one bot refused at the
// edge, one disallowed in robots.txt, two dead pages and no sitemap.
func auditFixture() *crawl.BotAudit {
	return &crawl.BotAudit{
		At:   time.Now().UTC(),
		URLs: []string{"https://acme.com/"},
		Findings: []crawl.Finding{
			{Key: "bot_blocked:GPTBot", Evidence: []string{"https://acme.com/: 403 as GPTBot, 200 as our crawler"}, Artifact: crawl.WAFFix},
			{Key: "bot_blocked:ClaudeBot", Evidence: []string{"https://acme.com/: robots.txt disallows ClaudeBot"}, Artifact: "User-agent: ClaudeBot\nAllow: /\n"},
			{Key: "broken:2", Evidence: []string{"https://acme.com/a: 404 to every crawler"}, Artifact: "https://acme.com/a\nhttps://acme.com/b"},
			{Key: "sitemap", Evidence: []string{"no sitemap at /sitemap.xml and none named in robots.txt"}},
		},
	}
}

// The audit's findings are fixes like any other: the same keys, the technical
// bucket, effort S, and the thing the customer pastes (spec/22 §5).
func TestAuditFindingsBecomeTechnicalFixes(t *testing.T) {
	r, m := fixture()
	r.BotAudit = auditFixture()
	fixes := fixCandidates(r, m)
	byKey := map[string]Fix{}
	for _, f := range fixes {
		byKey[f.Key] = f
	}
	for _, k := range []string{"bot_blocked:GPTBot", "bot_blocked:ClaudeBot", "broken:2", "sitemap"} {
		f, ok := byKey[k]
		if !ok {
			t.Fatalf("audit finding %q never became a fix: %+v", k, fixes)
		}
		if f.Category != "technical" || f.Bucket != "technical" || f.Effort != "S" {
			t.Fatalf("%s: category %q bucket %q effort %q", k, f.Category, f.Bucket, f.Effort)
		}
		if f.Title == "" || f.Detail == "" {
			t.Fatalf("%s must carry copy written in Go: %+v", k, f)
		}
		if f.EstGain != 0 {
			t.Fatalf("the audit is not a score input, so it cannot claim a gain: %+v", f)
		}
	}
	// The artifact is whatever the finding carries: the edge setting when
	// robots allows the bot, the corrected file when it does not, the dead
	// URLs for a broken page, and nothing at all for a missing sitemap.
	if a := byKey["bot_blocked:GPTBot"].Artifact; a != crawl.WAFFix {
		t.Fatalf("a WAF refusal names the setting, not a robots.txt: %q", a)
	}
	if a := byKey["bot_blocked:ClaudeBot"].Artifact; !strings.Contains(a, "Allow: /") {
		t.Fatalf("a robots disallow ships the corrected file: %q", a)
	}
	if a := byKey["broken:2"].Artifact; !strings.Contains(a, "https://acme.com/a") {
		t.Fatalf("a broken finding ships the URL list: %q", a)
	}
	if a := byKey["sitemap"].Artifact; a != "" {
		t.Fatalf("there is nothing to paste for a missing sitemap: %q", a)
	}
}

// Twin of the score tests: the audit is counted beside the score, never
// inside it. Every finding on and every finding off must give the same
// points, so nobody can slip a crawler block into the weights.
func TestAuditFindingsAreCountedBesideTheScoreNotInsideIt(t *testing.T) {
	r, m := fixture()
	clean := fixCandidates(r, m)
	before := score.Compute(toScore(r.Results, ""), r.Signals)

	r.BotAudit = auditFixture()
	withAudit := fixCandidates(r, m)
	if got := score.Compute(toScore(r.Results, ""), r.Signals); got.Score != before.Score {
		t.Fatalf("the audit must not move the score: %d vs %d", got.Score, before.Score)
	}
	gains := map[string]int{}
	for _, f := range clean {
		gains[f.Key] = f.EstGain
	}
	for _, f := range withAudit {
		if fromAudit(f.Key) {
			if f.EstGain != 0 {
				t.Fatalf("audit fix %q claims %d points", f.Key, f.EstGain)
			}
			continue
		}
		if g, ok := gains[f.Key]; !ok || g != f.EstGain {
			t.Fatalf("fix %q moved from %d to %d when the audit arrived", f.Key, g, f.EstGain)
		}
	}
	// The findings are still on the list: a zero gain is not a reason to drop
	// a crawler that cannot fetch the site.
	for _, k := range []string{"bot_blocked:GPTBot", "broken:2", "sitemap"} {
		found := false
		for _, f := range withAudit {
			found = found || f.Key == k
		}
		if !found {
			t.Fatalf("%q was dropped by the zero-gain filter: %+v", k, withAudit)
		}
	}
}

// botSite is a fixture that answers GPTBot with a 403 until it is opened, and
// counts what each User-Agent asked for.
type botSite struct {
	*httptest.Server
	mu     sync.Mutex
	hits   map[string]int
	closed bool
}

func newBotSite(t *testing.T) *botSite {
	b := &botSite{hits: map[string]int{}, closed: true}
	b.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ua := r.Header.Get("User-Agent")
		b.mu.Lock()
		for _, bot := range crawl.Bots {
			if strings.Contains(ua, bot.Name) {
				b.hits[bot.Name]++
			}
		}
		blocked := b.closed
		b.mu.Unlock()
		switch {
		case r.URL.Path == "/robots.txt":
			fmt.Fprint(w, "User-agent: *\nAllow: /\n")
		case r.URL.Path != "/":
			http.NotFound(w, r)
		case blocked && strings.Contains(ua, "GPTBot"):
			w.WriteHeader(http.StatusForbidden)
		default:
			fmt.Fprint(w, `<html><head><title>Acme</title></head><body><p>Acme Widgets is a Berlin widget maker for teams.</p></body></html>`)
		}
	}))
	t.Cleanup(b.Close)
	return b
}

func (b *botSite) open() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.closed = false
}

func (b *botSite) hit(bot string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.hits[bot]
}

// The audit keys are crawl-derived like any other (spec/21 §4.1): verifying
// them is visiting the site as the crawlers again and asking whether the key
// is still there. One audit covers every audit key on the list.
func TestVerifyReAuditsOnceForEveryAuditKey(t *testing.T) {
	srv := newBotSite(t)
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	cr.BotPace = time.Millisecond
	keys := []string{"bot_blocked:GPTBot", "broken:1", "sitemap", "jsonld"}

	got, err := Verify(context.Background(), cr, "acme.com", "Acme Widgets", keys, srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if v := got["bot_blocked:GPTBot"]; v.Verified || v.Unverifiable || !strings.Contains(v.Note, "403") {
		t.Fatalf("while the bot is refused the note is the evidence: %+v", v)
	}
	// The fixture serves no sitemap, so that key is still open; the broken
	// pages are gone, so that one passes.
	if v := got["sitemap"]; v.Verified || v.Note == "" {
		t.Fatalf("no sitemap yet: %+v", v)
	}
	if v := got["broken:1"]; !v.Verified {
		t.Fatalf("nothing is broken any more: %+v", v)
	}
	// Three audit keys, one visit: the audit is per site, not per key.
	if n := srv.hit("GPTBot"); n != 1 {
		t.Fatalf("GPTBot was asked %d times, want one audit of one page", n)
	}

	srv.open()
	if got, err = Verify(context.Background(), cr, "acme.com", "Acme Widgets", keys, srv.URL, nil); err != nil {
		t.Fatal(err)
	}
	if v := got["bot_blocked:GPTBot"]; !v.Verified || v.Note != "" {
		t.Fatalf("the bot gets the page now: %+v", v)
	}
	if n := srv.hit("GPTBot"); n != 2 {
		t.Fatalf("the second verification is one more audit, not %d requests", n)
	}
}

// A tracked run carries the audit the worker took just before it started:
// stored on the run, and its findings ranked with every other fix. A free
// rating passes no audit and so has none.
func TestRunCarriesTheAuditAndItsFindings(t *testing.T) {
	s := site()
	defer s.Close()
	or := router(t)
	defer or.Close()
	c := llm.New("k", "judge")
	c.BaseURL = or.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	deps := Deps{Crawler: cr, LLM: c, Concurrency: 4,
		Engines: []engine.Engine{engine.NewLLM("chatgpt", "gpt/model", c)}}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	free, err := Run(ctx, deps, "acmewidgets.com", Options{BaseURL: s.URL, Queries: 3, Pages: 5})
	if err != nil {
		t.Fatal(err)
	}
	if free.BotAudit != nil {
		t.Fatalf("a run given no audit stores none: %+v", free.BotAudit)
	}

	tracked, err := Run(ctx, deps, "acmewidgets.com", Options{BaseURL: s.URL, Queries: 3, Pages: 5, BotAudit: auditFixture()})
	if err != nil {
		t.Fatal(err)
	}
	if tracked.BotAudit == nil || len(tracked.BotAudit.Findings) != 4 {
		t.Fatalf("the audit rides the run: %+v", tracked.BotAudit)
	}
	keys := map[string]Fix{}
	for _, f := range tracked.Fixes {
		keys[f.Key] = f
	}
	for _, k := range []string{"bot_blocked:GPTBot", "broken:2", "sitemap"} {
		if f, ok := keys[k]; !ok || f.Bucket != "technical" {
			t.Fatalf("%q is not a ranked fix on the run: %+v", k, tracked.Fixes)
		}
	}
	if free.Overall.Score != tracked.Overall.Score {
		t.Fatalf("the audit moved the score: %d vs %d", tracked.Overall.Score, free.Overall.Score)
	}
}

// A verification with no audit key never fetches the site under a crawler's
// name: a verify-only job for a JSON-LD fix is not an audit.
func TestVerifyDoesNotAuditWithoutAnAuditKey(t *testing.T) {
	srv := newBotSite(t)
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	cr.BotPace = time.Millisecond
	if _, err := Verify(context.Background(), cr, "acme.com", "Acme Widgets", []string{"jsonld", "definition"}, srv.URL, nil); err != nil {
		t.Fatal(err)
	}
	for _, b := range crawl.Bots {
		if n := srv.hit(b.Name); n != 0 {
			t.Fatalf("%s was impersonated %d times for a fix the crawl already answers", b.Name, n)
		}
	}
}

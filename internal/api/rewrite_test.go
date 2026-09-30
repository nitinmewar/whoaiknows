package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"geo/internal/crawl"
	"geo/internal/db"
	"geo/internal/llm"
	"geo/internal/rating"
	"geo/internal/score"
)

// customerPages is the site a rewrite is asked for: one page with words on
// it, one JavaScript shell with a title and nothing to read.
func customerPages() *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/pricing", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><head><title>Pricing</title></head><body><h1>Pricing</h1>
			<p>Acme Widgets charges twelve dollars a month and ships widgets to teams in berlin.</p></body></html>`)
	})
	mux.HandleFunc("/shell", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><head><title>Pricing</title></head><body><div id="root"></div><script>render()</script></body></html>`)
	})
	return httptest.NewServer(mux)
}

// rewriteRouter fakes OpenRouter for the one call a rewrite makes and records
// every request, so a draft that must not reach a model can prove it did not.
func rewriteRouter(t *testing.T, calls *[]string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Messages []llm.Msg }
		json.NewDecoder(r.Body).Decode(&body)
		var sent strings.Builder
		for _, m := range body.Messages {
			sent.WriteString(m.Content)
		}
		*calls = append(*calls, sent.String())
		reply, _ := json.Marshal(map[string]any{
			"passages": []map[string]any{{
				"question": "what does it cost",
				"heading":  "What Acme Widgets costs",
				"text":     "Acme Widgets charges twelve dollars a month for teams in berlin. " + strings.TrimSpace(strings.Repeat("widgets ", 45)) + ".",
			}},
			"faq":   []map[string]any{{"q": "How much does Acme Widgets cost?", "a": "Acme Widgets charges twelve dollars a month."}},
			"notes": []string{"the page does not give a refund policy"},
		})
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}],"usage":{"cost":0.02}}`, reply)
	}))
}

// rewriteDeps is the worker's half of the job: the crawler and the model.
func rewriteDeps(t *testing.T, or *httptest.Server) rating.Deps {
	lc := llm.New("k", "judge")
	lc.BaseURL = or.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	return rating.Deps{Crawler: cr, LLM: lc}
}

func siteOf(t *testing.T, s *Server, email string) db.Site {
	t.Helper()
	site, err := s.DB.SiteByUser(context.Background(), mustUser(t, s, email).ID)
	if err != nil {
		t.Fatal(err)
	}
	return site
}

// A rewrite is asked for on one of the customer's own pages, runs once, and
// comes back as a draft the fixes list offers as work to publish (spec/22 §3).
func TestRewriteDraftIsMadeListedAndBecomesAFix(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	activate(t, s, "owner@b.co") // a rewrite is a model call, so it is the plan's
	ctx := context.Background()
	site := siteOf(t, s, "owner@b.co")
	runWith(t, s, site.ID, rating.Rating{
		Profile:   llm.Profile{Name: "Acme Widgets", What: "widgets for teams"},
		Overall:   score.Breakdown{Score: 30, Attempted: 4},
		Queries:   []string{"best widgets"},
		Fixes:     []rating.Fix{{ID: 1, Key: "faq", Queries: []string{"what does it cost"}}},
		Diagnoses: []rating.Diagnosis{{Query: "what does it cost", Why: "Perplexity only names Widgetron, citing reviews.example."}},
	})

	// A URL off the site is refused before anything is stored or spent.
	for _, bad := range []string{"https://evil.io/acme.com", "https://acme.com.evil.io/pricing", "acme.com/pricing"} {
		if st, out := c.post("/api/site/rewrite", map[string]string{"url": bad}, true); st != 422 || out["field"] != "url" {
			t.Fatalf("%s: %d %v", bad, st, out)
		}
	}
	st, out := c.post("/api/site/rewrite", map[string]string{"url": "https://acme.com/pricing", "fix_key": "faq"}, true)
	id, _ := out["id"].(float64)
	if st != 201 || id == 0 {
		t.Fatalf("rewrite: %d %v", st, out)
	}
	var jobs int
	s.DB.QueryRow(ctx, `SELECT count(*) FROM jobs WHERE kind = 'rewrite' AND payload->>'draft_id' = $1`,
		fmt.Sprint(int64(id))).Scan(&jobs)
	if jobs != 1 {
		t.Fatalf("rewrite jobs queued: %d", jobs)
	}

	// The worker's half: fetch the page, brief the model from the last run,
	// store what came back.
	pages := customerPages()
	defer pages.Close()
	var calls []string
	or := rewriteRouter(t, &calls)
	defer or.Close()
	deps := rewriteDeps(t, or)
	last, ok, err := s.latestRating(ctx, site)
	if err != nil || !ok {
		t.Fatalf("latest: %v %v", ok, err)
	}
	draft, err := rating.Rewrite(ctx, deps, rating.RewriteInput{
		URL: pages.URL + "/pricing", FixKey: "faq", Last: &last, Queries: []string{"best widgets"}})
	if err != nil || draft.Error != "" {
		t.Fatalf("rewrite: %v %q", err, draft.Error)
	}
	// The brief is built in Go from the run: the fix's own question, what won
	// it, and the page's text.
	if len(calls) != 1 || !strings.Contains(calls[0], "what does it cost") ||
		!strings.Contains(calls[0], "Perplexity only names Widgetron") ||
		!strings.Contains(calls[0], "charges twelve dollars a month") {
		t.Fatalf("brief: %d calls, %.400q", len(calls), strings.Join(calls, "|"))
	}
	body, _ := json.Marshal(draft.Out)
	if err := s.DB.FinishDraft(ctx, int64(id), body, draft.Out.CostUSD, ""); err != nil {
		t.Fatal(err)
	}

	_, out = c.get("/api/site/drafts")
	list, _ := out["drafts"].([]any)
	if len(list) != 1 {
		t.Fatalf("drafts: %v", out)
	}
	row := list[0].(map[string]any)
	if row["kind"] != "rewrite" || row["target"] != "https://acme.com/pricing" || row["fix_key"] != "faq" ||
		row["error"] != nil || row["cost_usd"].(float64) != 0.02 {
		t.Fatalf("draft row: %v", row)
	}
	got := row["body"].(map[string]any)
	if len(got["faq"].([]any)) != 1 || len(got["passages"].([]any)) != 1 {
		t.Fatalf("draft body: %v", got)
	}
	// The single draft carries what the model was shown and the FAQ's markup,
	// both built in Go: the page renders them, it never rebuilds them.
	st, one := c.get(fmt.Sprintf("/api/site/drafts/%d", int64(id)))
	only, _ := one["draft"].(map[string]any)
	if st != 200 || only["id"].(float64) != id {
		t.Fatalf("one draft: %d %v", st, one)
	}
	if text, _ := only["body"].(map[string]any)["page_text"].(string); !strings.Contains(text, "charges twelve dollars a month") {
		t.Fatalf("the page text the writer saw: %.200q", text)
	}
	ld, _ := only["faq_jsonld"].(string)
	if err := rating.ValidateJSONLD(ld, "FAQPage", "mainEntity"); err != nil || !strings.Contains(ld, "How much does Acme Widgets cost?") {
		t.Fatalf("faq json-ld: %v %.300q", err, ld)
	}
	// A draft with no FAQ has no markup to offer, so the field is absent
	// rather than an empty FAQPage.
	_, out = c.post("/api/site/rewrite", map[string]string{"url": "https://acme.com/about"}, true)
	noFAQ := int64(out["id"].(float64))
	plain, _ := json.Marshal(llm.RewriteOut{Passages: []llm.Passage{{Heading: "About Acme"}}, PageText: "Acme Widgets is a widget maker."})
	if err := s.DB.FinishDraft(ctx, noFAQ, plain, 0, ""); err != nil {
		t.Fatal(err)
	}
	if _, one := c.get(fmt.Sprintf("/api/site/drafts/%d", noFAQ)); one["draft"].(map[string]any)["faq_jsonld"] != nil {
		t.Fatalf("faq json-ld with no faq: %v", one["draft"])
	}
	// A paying stranger, so the 404 is about whose draft it is.
	stranger := signedIn(t, s, srv, "stranger@b.co")
	activate(t, s, "stranger@b.co")
	if st, _ := stranger.get(fmt.Sprintf("/api/site/drafts/%d", int64(id))); st != 404 {
		t.Fatalf("another account read the draft: %d", st)
	}

	// The draft is work the customer has not done yet, so it joins the fixes
	// as a candidate and leaves when they mark it done.
	_, out = c.get("/api/site/fixes")
	cand := candidate(out, "rewrite:acme.com/pricing")
	if cand == nil || cand["Bucket"] != "refresh" || cand["Effort"] != "M" || cand["Artifact"] != fmt.Sprint(int64(id)) {
		t.Fatalf("rewrite candidate: %v", out["candidates"])
	}
	if st, out := c.post("/api/site/fixes/done", map[string]string{"key": "rewrite:acme.com/pricing"}, true); st != 200 {
		t.Fatalf("mark the rewrite done: %d %v", st, out)
	}
	_, out = c.get("/api/site/fixes")
	if candidate(out, "rewrite:acme.com/pricing") != nil {
		t.Fatalf("a rewrite marked done is not still a candidate: %v", out["candidates"])
	}

	// A subdomain is the customer's to rewrite too, so its key carries its
	// host: the same path on another host is its own fix, and the one just
	// marked done does not cover it.
	_, out = c.post("/api/site/rewrite", map[string]string{"url": "https://blog.acme.com/pricing"}, true)
	sub := int64(out["id"].(float64))
	if err := s.DB.FinishDraft(ctx, sub, body, 0, ""); err != nil {
		t.Fatal(err)
	}
	_, out = c.get("/api/site/fixes")
	if cand := candidate(out, "rewrite:blog.acme.com/pricing"); cand == nil || cand["Artifact"] != fmt.Sprint(sub) {
		t.Fatalf("subdomain rewrite candidate: %v", out["candidates"])
	}

	// A page with a title and no readable text is a JavaScript shell: the
	// draft says so and no model is asked.
	calls = nil
	shell, err := rating.Rewrite(ctx, deps, rating.RewriteInput{URL: pages.URL + "/shell", Last: &last})
	if err != nil || shell.Error != "we could not read this page" || len(calls) != 0 {
		t.Fatalf("javascript shell: %v %q calls=%d", err, shell.Error, len(calls))
	}
	_, out = c.post("/api/site/rewrite", map[string]string{"url": "https://acme.com/shell"}, true)
	failed := int64(out["id"].(float64))
	if err := s.DB.FinishDraft(ctx, failed, nil, 0, shell.Error); err != nil {
		t.Fatal(err)
	}
	_, out = c.get("/api/site/drafts")
	list, _ = out["drafts"].([]any)
	if row := list[0].(map[string]any); row["error"] != "we could not read this page" || row["body"] != nil {
		t.Fatalf("failed draft: %v", row)
	}
	_, out = c.get("/api/site/fixes")
	if candidate(out, "rewrite:acme.com/shell") != nil {
		t.Fatalf("a draft with no body is not a fix: %v", out["candidates"])
	}
}

// Rewrites cost a model call each, so a site gets the plan's number per week
// and the refusal names the plan and the number (spec/36 §1).
func TestRewritesAreCappedPerWeekByPlan(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	setPlan(t, s, "owner@b.co", "indie")
	post := func() (int, map[string]any) {
		return c.post("/api/site/rewrite", map[string]string{"url": "https://acme.com/pricing"}, true)
	}
	for i := range 3 {
		if st, out := post(); st != 201 {
			t.Fatalf("rewrite %d: %d %v", i, st, out)
		}
	}
	st, out := post()
	if msg, _ := out["error"].(string); st != 429 || msg != "You have used all 3 rewrites this week on Indie." {
		t.Fatalf("the fourth on Indie: %d %v", st, out)
	}
	setPlan(t, s, "owner@b.co", "company")
	if st, out := post(); st != 201 {
		t.Fatalf("the fourth on Company: %d %v", st, out)
	}
}

// candidate finds one fix candidate by key in a fixes payload.
func candidate(out map[string]any, key string) map[string]any {
	for _, x := range out["candidates"].([]any) {
		if f, _ := x.(map[string]any); f["Key"] == key {
			return f
		}
	}
	return nil
}

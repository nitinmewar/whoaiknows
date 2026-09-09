package llm

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

// TestLiveArtifactLengths calls the real model to check that the generated FAQ
// and entity page satisfy the signals they are the fix for. Costs a few cents.
// Run with: GEO_LIVE=1 go test ./internal/llm -run Live -v
func TestLiveArtifactLengths(t *testing.T) {
	key := os.Getenv("OPENROUTER_API_KEY")
	if os.Getenv("GEO_LIVE") != "1" || key == "" {
		t.Skip("set GEO_LIVE=1 and OPENROUTER_API_KEY to run the live artifact check")
	}
	c := New(key, env("GEO_JUDGE_MODEL", "openai/gpt-5.4-mini"))
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	p := Profile{
		Domain: "usefathom.com", Name: "Fathom Analytics", Aliases: []string{"Fathom"},
		What:     "Privacy-first website analytics without cookies",
		Category: "web analytics", Location: "Victoria, Canada",
		Facts: "Fathom Analytics is a privacy-first website analytics tool. It is cookie-free, GDPR compliant and keeps data forever. It is based in Victoria, Canada and is independently owned.",
	}
	queries := []string{
		"best privacy-first web analytics", "web analytics for small teams", "cookie-free website analytics",
		"is Fathom Analytics worth it", "Fathom Analytics alternatives", "GDPR compliant analytics tools",
		"analytics without consent banners", "simple website analytics for startups", "Fathom vs Plausible",
		"best Google Analytics alternative",
	}
	a, err := c.WriteArtifacts(ctx, p, []PageRef{{URL: "https://usefathom.com/", Title: "Fathom Analytics"}}, queries, []string{"Plausible", "Matomo"}, p.Facts)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.FAQ) != len(queries) {
		t.Errorf("FAQ has %d entries, want one per query (%d)", len(a.FAQ), len(queries))
	}
	short := 0
	for _, f := range a.FAQ {
		n := len(strings.Fields(f.A))
		t.Logf("%3d words | %s", n, f.Q)
		if n < 100 || n > 170 {
			short++
		}
		if !strings.HasSuffix(strings.TrimSpace(f.Q), "?") {
			t.Errorf("question must end in a question mark: %q", f.Q)
		}
	}
	// Every answer is a fix the customer publishes; most must be citable length.
	if short > len(a.FAQ)/4 {
		t.Errorf("%d of %d answers fall outside the 100 to 170 word citable range", short, len(a.FAQ))
	}
	var longest int
	for _, para := range strings.Split(a.EntityPage, "\n\n") {
		if n := len(strings.Fields(para)); n > longest {
			longest = n
		}
	}
	t.Logf("entity page longest paragraph: %d words", longest)
	if longest < 100 {
		t.Errorf("entity page needs a citable opening paragraph of at least 100 words, longest is %d", longest)
	}
	if !strings.Contains(strings.ToLower(a.EntityPage[:min(len(a.EntityPage), 200)]), "fathom analytics is") {
		t.Errorf("entity page must open with a definition: %.100q", a.EntityPage)
	}
}

// TestLiveQueriesForAResumeBuilder calls the real model for the case that
// produced "is GoResume worth it" and "resume builder for small teams".
// Run with: GEO_LIVE=1 go test ./internal/llm -run LiveQueries -v
func TestLiveQueriesForAResumeBuilder(t *testing.T) {
	key := os.Getenv("OPENROUTER_API_KEY")
	if os.Getenv("GEO_LIVE") != "1" || key == "" {
		t.Skip("set GEO_LIVE=1 and OPENROUTER_API_KEY to run the live query check")
	}
	c := New(key, env("GEO_JUDGE_MODEL", "openai/gpt-5.4-mini"))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	p := Profile{
		Domain: "goresume.com", Name: "GoResume", Aliases: []string{"Go Resume"},
		What: "An online resume builder with ATS-friendly templates and cover letters", Audience: "job seekers writing their own resume",
		Category: "resume builder", Location: "global", Competitors: []string{"Zety", "Resume.io"},
	}
	qs, err := c.Queries(ctx, p, 10, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range qs {
		t.Log(q)
		lq := strings.ToLower(q)
		for _, bad := range []string{"goresume", "go resume", "for teams", "for small teams", "enterprise"} {
			if strings.Contains(lq, bad) {
				t.Errorf("query %q contains %q", q, bad)
			}
		}
	}
	if len(qs) != 10 {
		t.Errorf("got %d queries", len(qs))
	}
}

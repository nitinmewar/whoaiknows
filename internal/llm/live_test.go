package llm

import (
	"context"
	"log"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"geo/internal/crawl"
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
	if len(a.FAQ) == 0 {
		t.Errorf("FAQ has no entries")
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

// TestLiveHirePal is the case from spec 11: conversational prompts and a
// FAQ that answers only what the site can, for a startup hiring platform.
// Run with: GEO_LIVE=1 go test ./internal/llm -run LiveHirePal -v
func TestLiveHirePal(t *testing.T) {
	key := os.Getenv("OPENROUTER_API_KEY")
	if os.Getenv("GEO_LIVE") != "1" || key == "" {
		t.Skip("set GEO_LIVE=1 and OPENROUTER_API_KEY to run the live check")
	}
	c := New(key, env("GEO_JUDGE_MODEL", "openai/gpt-5.4-mini"))
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	p := Profile{
		Domain: "hirepal.ai", Name: "HirePal",
		What:     "A startup hiring platform in India with AI-powered resume screening and recruitment services",
		Audience: "founders and recruiters at Indian startups hiring their first teams, and job seekers who want startup roles",
		Category: "startup hiring platform", Location: "India", Competitors: []string{"Cutshort", "Wellfound"},
		Facts: "HirePal is a startup hiring platform based in India that connects startups with talent. It provides AI-powered resume screening and recruitment services. For recruiters, HirePal handles sourcing, screening and initial matching, and can outsource technical and initial interviews. Recruiters see a candidate's skills, experience, personality, cultural alignment and professional references. Candidates are pre-screened for startup environments. For job seekers, HirePal matches them with startup jobs by profile, skills and preferences, drafts personalised resumes with AI, and can auto-apply.",
	}
	qs, err := c.Queries(ctx, p, 10, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range qs {
		t.Log("prompt:", q)
		if n := len(strings.Fields(q)); n < 8 || strings.Contains(strings.ToLower(q), "hirepal") {
			t.Errorf("not a conversational unbranded prompt: %q", q)
		}
	}
	a, err := c.WriteArtifacts(ctx, p, []PageRef{{URL: "https://hirepal.ai/", Title: "HirePal"}}, qs, p.Competitors, p.Facts)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range a.FAQ {
		t.Logf("FAQ: %s (%d words)\n%s", f.Q, len(strings.Fields(f.A)), f.A)
		if faqLeak.MatchString(f.A) || strings.HasPrefix(strings.ToLower(f.Q), "what is the best") {
			t.Errorf("bad entry: %q", f.Q)
		}
	}
	for _, g := range a.Gaps {
		t.Logf("gap: %s -> %s", g.Q, g.Missing)
	}
	if len(a.FAQ) < 3 {
		t.Errorf("only %d FAQ entries", len(a.FAQ))
	}
}

// wrongMarket is the two markets the fanout.sh run wandered into, matched
// whole: "tutorials" is a word its own buyer uses, "tutoring" is not.
var wrongMarket = regexp.MustCompile(`(?i)\b(robot|robots|robotics|tutor|tutors|tutoring|mentor|mentors|mentoring)\b`)

// TestLiveBuyerFanout is the case spec 24 exists for: a site whose meta
// description is a topic list ("AI research, systems, ML math, inference,
// and open robotics"), which the extractor paraphrased and the generator
// then covered topic by topic, two of them in the wrong market. It crawls
// the real site, so it also proves the prominence ordering on real HTML.
// Run with: GEO_LIVE=1 go test ./internal/llm -run TestLiveBuyerFanout -v
func TestLiveBuyerFanout(t *testing.T) {
	key := os.Getenv("OPENROUTER_API_KEY")
	if os.Getenv("GEO_LIVE") != "1" || key == "" {
		t.Skip("set GEO_LIVE=1 and OPENROUTER_API_KEY to run the live buyer check")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	site, err := crawl.NewClient().Site(ctx, "https://fanout.sh", 10)
	if err != nil {
		t.Fatal(err)
	}
	c := New(key, env("GEO_JUDGE_MODEL", "openai/gpt-5.4-mini"))
	p, err := c.Profile(ctx, site)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("pages crawled: %d", len(site.Pages))
	t.Logf("offer:      %s", p.Offer)
	t.Logf("buyer:      %s (%s)", p.Buyer, p.BuyerStated)
	t.Logf("moment:     %s", p.Moment)
	t.Logf("core:       %v", p.Core)
	t.Logf("peripheral: %v", p.Peripheral)
	for _, topic := range p.Core {
		if strings.Contains(strings.ToLower(topic), "robot") {
			t.Errorf("robotics is mentioned on the site, not what it sells: %q", topic)
		}
	}
	person := false
	for _, w := range []string{"engineer", "developer", "practitioner", "researcher"} {
		person = person || strings.Contains(strings.ToLower(p.Buyer), w)
	}
	if !person {
		t.Errorf("the buyer is a person in a situation, not a topic: %q", p.Buyer)
	}
	if p.BuyerStated != "inferred" {
		t.Errorf("the site never says who it is for, so the buyer is ours: %q", p.BuyerStated)
	}
	// The shape filter's tally (what each label dropped) is logged by Queries;
	// route the log through the test so it lands beside the queries.
	var tally strings.Builder
	log.SetOutput(&tally)
	qs, err := c.Queries(ctx, p, 10, nil, nil)
	log.SetOutput(os.Stderr)
	t.Log(strings.TrimSpace(tally.String()))
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range qs {
		t.Log("query:", q)
		if w := wrongMarket.FindString(q); w != "" {
			t.Errorf("query %q is in the wrong market (%q)", q, w)
		}
	}
	if len(qs) != 10 {
		t.Errorf("got %d queries", len(qs))
	}
}

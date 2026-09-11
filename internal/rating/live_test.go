package rating

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"geo/internal/crawl"
	"geo/internal/engine"
	"geo/internal/llm"
	"geo/internal/match"
)

// TestLiveAnalysisFromStoredRating re-analyses a stored rating with the
// current evidence and prompt, so a change to either can be read as prose
// before it ships. Costs a few cents.
// Run with: GEO_LIVE=1 GEO_RATING_JSON=/tmp/rating.json go test ./internal/rating -run LiveAnalysis -v
func TestLiveAnalysisFromStoredRating(t *testing.T) {
	path, key := os.Getenv("GEO_RATING_JSON"), os.Getenv("OPENROUTER_API_KEY")
	if os.Getenv("GEO_LIVE") != "1" || path == "" || key == "" {
		t.Skip("set GEO_LIVE=1, GEO_RATING_JSON and OPENROUTER_API_KEY")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var r Rating
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	c := llm.New(key, env("GEO_JUDGE_MODEL", "openai/gpt-5.4-mini"))
	c.WriterModel = env("GEO_WRITER_MODEL", "anthropic/claude-sonnet-5")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	m := match.New(r.Profile.Name, r.Domain, r.Profile.Aliases)
	a, err := c.Analyze(ctx, r.Profile, analysisInput(&r, m))
	if err != nil {
		t.Fatal(err)
	}
	t.Log("headline:", a.Headline)
	for _, d := range a.Diagnoses {
		t.Logf("%s\n    %s", d.Query, d.Why)
	}
	for _, f := range a.Fixes {
		t.Logf("fix %d %s\n    %s", f.ID, f.Title, f.Detail)
	}
	t.Logf("cost $%.4f", a.CostUSD)
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// TestLiveRivals writes the competitor board's copy for a stored rating with
// the real model, so it can be read before it ships. Costs a few cents.
// Run with: GEO_LIVE=1 GEO_RATING_JSON=/tmp/rating.json go test ./internal/rating -run LiveRivals -v
func TestLiveRivals(t *testing.T) {
	path, key := os.Getenv("GEO_RATING_JSON"), os.Getenv("OPENROUTER_API_KEY")
	if os.Getenv("GEO_LIVE") != "1" || path == "" || key == "" {
		t.Skip("set GEO_LIVE=1, GEO_RATING_JSON and OPENROUTER_API_KEY")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var r Rating
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	// Ratings stored before the board existed carry no rivals; rebuild them.
	if len(r.Rivals) == 0 {
		var tracked []string
		for i, c := range r.Competitors {
			if i == 5 {
				break
			}
			tracked = append(tracked, c.Name)
		}
		r.ShareOfVoice = shareOfVoice(&r, match.New(r.Profile.Name, r.Domain, r.Profile.Aliases), tracked)
		r.Rivals = rivals(&r, tracked)
	}
	c := llm.New(key, env("GEO_JUDGE_MODEL", "openai/gpt-5.4-mini"))
	c.WriterModel = env("GEO_WRITER_MODEL", "anthropic/claude-sonnet-5")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	notes, cost, err := c.Rivals(ctx, r.Profile, rivalEvidence(&r), r.Overall.Mentioned, r.Overall.Attempted)
	if err != nil {
		t.Fatal(err)
	}
	applyRivalNotes(&r, notes)
	for _, v := range r.Rivals {
		if v.Credited == "" && v.Edge == "" {
			continue
		}
		t.Logf("%s  named %d, rank %.2f, takes %d prompts, together on %d",
			v.Name, v.Mentions, v.AvgRank, len(v.Takes), len(v.Both))
		t.Logf("    credited: %s", v.Credited)
		t.Logf("    edge:     %s", v.Edge)
		t.Logf("    move:     %s", v.Move)
	}
	t.Logf("cost $%.4f", cost)
}

// TestLiveEngineCost measures every engine two ways on the run's own queries,
// as configured today and as the free-tier candidate, and prints cost and
// agreement so a default changes on evidence and not on taste. About $2.
//
//	GEO_LIVE=1 GEO_RATING_JSON=/tmp/rating85.json go test ./internal/rating -run LiveEngineCost -v
func TestLiveEngineCost(t *testing.T) {
	path, key := os.Getenv("GEO_RATING_JSON"), os.Getenv("OPENROUTER_API_KEY")
	if os.Getenv("GEO_LIVE") != "1" || path == "" || key == "" {
		t.Skip("set GEO_LIVE=1, GEO_RATING_JSON and OPENROUTER_API_KEY")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var r Rating
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	c := llm.New(key, env("GEO_JUDGE_MODEL", "openai/gpt-5.4-mini"))
	m := match.New(r.Profile.Name, r.Domain, r.Profile.Aliases)
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Minute)
	defer cancel()

	type setting struct {
		label, model string
		tn           engine.Tuning
	}
	today := engine.Tuning{MaxTokens: 1500}
	cases := []struct {
		name string
		a, b setting
	}{
		{"chatgpt", setting{"gpt-5.4, 1500", "openai/gpt-5.4", today}, setting{"gpt-5.6-luna (free tier), 1500", "openai/gpt-5.6-luna", today}},
		{"claude", setting{"sonnet-5, 1500", "anthropic/claude-sonnet-5", today}, setting{"sonnet-5, one search, 1500 (rejected)", "anthropic/claude-sonnet-5", engine.Tuning{MaxTokens: 1500, MaxSearches: 1}}},
		{"gemini", setting{"flash-lite, 1500", "google/gemini-3.5-flash-lite", today}, setting{"flash-lite, low context, 1500 (rejected)", "google/gemini-3.5-flash-lite", engine.Tuning{MaxTokens: 1500, SearchContext: "low"}}},
		{"perplexity", setting{"sonar, 1500", "perplexity/sonar", today}, setting{"sonar, 700 (rejected)", "perplexity/sonar", engine.Tuning{MaxTokens: 700}}},
	}
	type outcome struct {
		cost, words, cites, brands float64
		searched, missing, cut     int
		mentioned                  []bool
		first                      []string
	}
	measure := func(name string, s setting) outcome {
		e := engine.NewLLM(name, s.model, c)
		e.Tuning = s.tn
		as := engine.Run(ctx, []engine.Engine{e}, r.Queries, 4, engine.Market{})
		var o outcome
		var texts []string
		for _, a := range as {
			if a.Err != "" {
				o.missing++
				texts = append(texts, "")
				continue
			}
			o.cost += a.CostUSD
			o.words += float64(len(strings.Fields(a.Text)))
			o.cites += float64(len(a.CitedURLs))
			// An answer that stops without closing punctuation hit the cap.
			if t := strings.TrimSpace(a.Text); t != "" && !strings.ContainsAny(t[len(t)-1:], ".!?)\"*`:") {
				o.cut++
			}
			if a.Searched {
				o.searched++
			}
			texts = append(texts, a.Text)
		}
		js, jc, err := c.Judge(ctx, r.Profile, texts)
		o.cost += jc
		if err != nil {
			t.Logf("%s %s: judge: %v", name, s.label, err)
		}
		for i, a := range as {
			o.mentioned = append(o.mentioned, a.Err == "" && m.Mentioned(a.Text, a.CitedURLs))
			first := ""
			if err == nil && i < len(js) {
				o.brands += float64(len(js[i].Brands))
				if len(js[i].Brands) > 0 {
					first = brandKey(js[i].Brands[0])
				}
			}
			o.first = append(o.first, first)
		}
		n := float64(len(as) - o.missing)
		if n > 0 {
			o.words, o.cites, o.brands = o.words/n, o.cites/n, o.brands/n
		}
		return o
	}
	var total float64
	only := os.Getenv("GEO_SPIKE_ENGINE")
	for _, cs := range cases {
		if only != "" && cs.name != only {
			continue
		}
		a, b := measure(cs.name, cs.a), measure(cs.name, cs.b)
		n := len(r.Queries)
		sameM, sameF := 0, 0
		for i := range r.Queries {
			if a.mentioned[i] == b.mentioned[i] {
				sameM++
			}
			if a.first[i] == b.first[i] {
				sameF++
			}
		}
		total += a.cost + b.cost
		t.Logf("%-10s A %-40s $%.4f/answer  %4.0f words  %4.1f cites  %3.1f brands  cut %d  searched %d/%d  named %d", cs.name, cs.a.label, a.cost/float64(n), a.words, a.cites, a.brands, a.cut, a.searched, n, count(a.mentioned))
		t.Logf("%-10s B %-40s $%.4f/answer  %4.0f words  %4.1f cites  %3.1f brands  cut %d  searched %d/%d  named %d", cs.name, cs.b.label, b.cost/float64(n), b.words, b.cites, b.brands, b.cut, b.searched, n, count(b.mentioned))
		t.Logf("%-10s   agreement: mention %d/%d, first brand %d/%d; B costs %.0f%% of A", cs.name, sameM, n, sameF, n, 100*b.cost/a.cost)
	}
	t.Logf("spike cost $%.2f", total)
}

func count(bs []bool) int {
	n := 0
	for _, b := range bs {
		if b {
			n++
		}
	}
	return n
}

// LivePages reads the most-cited pages of a stored rating for real and
// writes them up, so the prompt is judged on real pages before it ships:
//
//	GEO_LIVE=1 GEO_RATING_JSON=/tmp/rating.json go test ./internal/rating -run LivePages -v
func TestLivePages(t *testing.T) {
	path, key := os.Getenv("GEO_RATING_JSON"), os.Getenv("OPENROUTER_API_KEY")
	if os.Getenv("GEO_LIVE") != "1" || path == "" || key == "" {
		t.Skip("set GEO_LIVE=1, GEO_RATING_JSON and OPENROUTER_API_KEY")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var r Rating
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	m := match.New(r.Profile.Name, r.Domain, r.Profile.Aliases)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	cands := pageCandidates(r.Answers, m)
	got := fetchPages(ctx, crawl.NewClient(), cands, nil)
	r.Pages = pageNotes(&r, cands, got, nil, m)
	// The stored analysis already typed the hosts; carry the type and move.
	types := map[string]string{}
	for _, s := range r.Sources {
		types[s.Host] = s.Type
	}
	for i := range r.Pages {
		r.Pages[i].Type = types[r.Pages[i].Host]
		r.Pages[i].Move = moveFor(r.Pages[i].Type)
	}
	c := llm.New(key, env("GEO_JUDGE_MODEL", "openai/gpt-5.4-mini"))
	c.WriterModel = env("GEO_WRITER_MODEL", "anthropic/claude-sonnet-5")
	notes, cost, err := c.Pages(ctx, r.Profile, pageEvidence(&r))
	if err != nil {
		t.Fatal(err)
	}
	applyPageNotes(&r, notes)
	for _, p := range r.Pages {
		t.Logf("%s  cited %d  %s", p.URL, p.Count, p.Type)
		if !p.Fetched {
			t.Logf("    not read: %s", p.Reason)
			continue
		}
		t.Logf("    %d words, %d tables, year %q, priced %v, %d question headings; brands %v; us #%d",
			p.Words, p.Tables, p.Year, p.Priced, p.Questions, p.Brands, p.OurPlace)
		t.Logf("    move %s | what: %s", p.Move, p.What)
		t.Logf("    why: %s", p.Why)
		t.Logf("    do:  %s", p.Do)
	}
	t.Logf("cost $%.3f for %d pages", cost, len(notes))
	// GEO_RATING_OUT writes the enriched rating back, to seed a dev database.
	if out := os.Getenv("GEO_RATING_OUT"); out != "" {
		b, _ := json.Marshal(r)
		if err := os.WriteFile(out, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

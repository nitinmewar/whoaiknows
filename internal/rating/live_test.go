package rating

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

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

package rating

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"geo/internal/crawl"
	"geo/internal/engine"
	"geo/internal/llm"
	"geo/internal/match"
)

// scoutRun runs the pipeline with two scouts, answering them with the text
// given. The tracked answers are the same either way, so anything that moves
// between two calls moved because a scout reached it.
func scoutPipeline(t *testing.T, text string, o Options) *Rating {
	t.Helper()
	s := site()
	defer s.Close()
	or := router(t, func(string) string { return text })
	defer or.Close()
	c := llm.New("k", "judge")
	c.BaseURL = or.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	deps := Deps{
		// Concurrency 1: with 3 tracked queries fitting inside a higher
		// per-engine cap (spec/27), none would ever be dispatched after the
		// cost cap trips, and TestScoutsAreSkippedFirstAtTheCostCap needs at
		// least one skipped tracked answer to prove the cap was hit.
		Crawler: cr, LLM: c, Concurrency: 1,
		Engines: []engine.Engine{engine.NewLLM("chatgpt", "gpt/model", c), engine.NewLLM("perplexity", "perp/model", c)},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	o.BaseURL, o.Queries, o.Pages, o.Scouts = s.URL, 3, 5, 2
	r, err := Run(ctx, deps, "acmewidgets.com", o)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Twin of the score tests: scouts are counted beside the ruler, never inside
// it. Every scout naming us and no scout naming anyone must give the same
// score, the same per-engine scores, the same share of voice and the same
// fixes, so nobody can quietly let a scout move the measurement (spec/25 §2).
func TestScoutsAreCountedBesideTheScoreNotInsideIt(t *testing.T) {
	everywhere := scoutPipeline(t, "Acme Widgets first, then Widgetron, for this one.", Options{})
	nowhere := scoutPipeline(t, "Widgetron is the leader. Nobody else matters.", Options{})

	if len(everywhere.Scouts) != 2 || len(nowhere.Scouts) != 2 {
		t.Fatalf("both runs scout two questions: %+v / %+v", everywhere.Scouts, nowhere.Scouts)
	}
	// The flip really happened: named on both engines, then on neither.
	if everywhere.Scouts[0].Named != 2 || nowhere.Scouts[0].Named != 0 {
		t.Fatalf("named %d then %d", everywhere.Scouts[0].Named, nowhere.Scouts[0].Named)
	}
	for _, c := range []struct {
		what string
		a, b any
	}{
		{"Overall", everywhere.Overall, nowhere.Overall},
		{"PerEngine", everywhere.PerEngine, nowhere.PerEngine},
		{"ShareOfVoice", everywhere.ShareOfVoice, nowhere.ShareOfVoice},
		{"Fixes", everywhere.Fixes, nowhere.Fixes},
	} {
		if x, y := mustJSON(t, c.a), mustJSON(t, c.b); x != y {
			t.Fatalf("a scout moved %s:\n%s\n%s", c.what, x, y)
		}
	}
	// Scouts are nowhere near the ruler, and the full report carries their
	// answers flagged.
	for _, res := range everywhere.Results {
		if res.Query == "scout one" || res.Query == "scout two" {
			t.Fatalf("a scout reached Results: %+v", res)
		}
	}
	flagged := 0
	for _, a := range everywhere.Answers {
		if a.Scout {
			flagged++
		}
	}
	if flagged != 4 {
		t.Fatalf("two scouts on two engines are flagged in the full report, got %d", flagged)
	}
}

// The cost cap drops scouts first: the ruler is paid for before anything
// beside it, and a run that only lost its scouts is not a failed run.
func TestScoutsAreSkippedFirstAtTheCostCap(t *testing.T) {
	r := scoutPipeline(t, "Acme Widgets first.", Options{MaxUSD: 0.001})
	if len(r.Scouts) != 0 {
		t.Fatalf("no money left, no scouts: %+v", r.Scouts)
	}
	for _, a := range r.Answers {
		if a.Scout {
			t.Fatalf("a scout was asked past the cap: %+v", a)
		}
	}
	if !BudgetHit(r) {
		t.Fatal("the tracked answers hit the cap, which is what fails the run")
	}
	// A scout skipped at the cap is not a failed run; a tracked answer is.
	only := &Rating{Answers: []engine.Answer{{Engine: "chatgpt", Scout: true, Err: engine.BudgetExceeded}}}
	if BudgetHit(only) {
		t.Fatal("losing a scout to the cap must not fail the run")
	}
}

// Brands is the crowd, not a directory: the rivals most engines named, five
// at most, us never among them.
func TestScoutBrandsAreCappedAtFive(t *testing.T) {
	m := match.New("Acme Widgets", "acme.com", nil)
	var as []engine.Answer
	var brands [][]string
	// Seven rivals, each named by a different number of engines, plus us.
	for i, names := range [][]string{
		{"Acme Widgets", "R1", "R2", "R3", "R4", "R5", "R6", "R7"},
		{"R1", "R2", "R3", "R4", "R5", "R6"},
		{"R1", "R2", "R3", "R4", "R5"},
	} {
		as = append(as, engine.Answer{Engine: []string{"chatgpt", "gemini", "claude"}[i], Query: "q", Text: names[0], Searched: true})
		brands = append(brands, names)
	}
	as = append(as, engine.Answer{Engine: "aio", Query: "q", Err: "boom"})
	brands = append(brands, nil)

	got := scoutRows([]string{"q"}, as, brands, m)
	if len(got) != 1 {
		t.Fatalf("one row per question: %+v", got)
	}
	s := got[0]
	if len(s.Brands) != 5 {
		t.Fatalf("five rivals at most: %v", s.Brands)
	}
	if s.Brands[0] != "R1" || s.Brands[4] != "R5" {
		t.Fatalf("most engines first: %v", s.Brands)
	}
	if s.Engines != 3 || s.Rivals != 3 || s.Searched != 3 {
		t.Fatalf("a failed answer counts for nothing: %+v", s)
	}
	if s.Named != 1 {
		t.Fatalf("one engine named us: %+v", s)
	}
}

package rating

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"geo/internal/crawl"
	"geo/internal/engine"
	"geo/internal/llm"
)

// The live page shows what the pipeline has learned so far. Each stage must
// arrive in order, know what it should, not know what it should not yet, and
// the mention ticks that land during the engines stage must be the ones the
// final result has.
func TestRunReportsProgressAsItLearns(t *testing.T) {
	s := site()
	defer s.Close()
	or := router(t)
	defer or.Close()
	c := llm.New("k", "judge")
	c.BaseURL = or.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	deps := Deps{
		Crawler: cr, LLM: c, Concurrency: 4,
		Engines: []engine.Engine{engine.NewLLM("chatgpt", "gpt/model", c), engine.NewLLM("perplexity", "perp/model", c)},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	var mu sync.Mutex
	var snaps []Progress
	r, err := Run(ctx, deps, "acmewidgets.com", Options{BaseURL: s.URL, Queries: 3, Pages: 5, OnProgress: func(p Progress) {
		mu.Lock()
		defer mu.Unlock()
		p.Answers = append([]Cell(nil), p.Answers...) // the pipeline keeps appending to its own slice
		snaps = append(snaps, p)
	}})
	if err != nil {
		t.Fatal(err)
	}

	var stages []string
	first, last := map[string]Progress{}, map[string]Progress{}
	for _, p := range snaps {
		if _, ok := first[p.Stage]; !ok {
			first[p.Stage] = p
			stages = append(stages, p.Stage)
		}
		last[p.Stage] = p
	}
	if got := strings.Join(stages, ">"); got != "crawl>profile>queries>engines>judge>analyze" {
		t.Fatalf("stages: %s", got)
	}
	if p := first["profile"]; p.Pages < 1 || p.Signals == nil || p.Name != "" {
		t.Fatalf("after the crawl the page count and signals are known, the name is not: %+v", p)
	}
	if p := first["queries"]; p.Name != "Acme Widgets" || p.What == "" || len(p.Queries) != 0 {
		t.Fatalf("after the profile the business is known, the queries are not: %+v", p)
	}
	if p := first["engines"]; len(p.Queries) != 3 || strings.Join(p.Engines, ",") != "chatgpt,perplexity" || len(p.Answers) != 0 {
		t.Fatalf("the engines stage opens with the grid empty: %+v", p)
	}
	cells := last["engines"].Answers
	if len(cells) != 6 {
		t.Fatalf("one cell per engine and query: %d", len(cells))
	}
	want := map[string]bool{}
	for _, res := range r.Results {
		want[res.Engine+"|"+res.Query] = res.Mentioned
	}
	for _, cell := range cells {
		if cell.Missing || cell.Mentioned != want[cell.Engine+"|"+cell.Query] {
			t.Fatalf("live cell disagrees with the result: %+v", cell)
		}
	}
	// Answer text is the paid report; the public poll must never carry it.
	raw, _ := json.Marshal(snaps)
	if strings.Contains(string(raw), "Widgetron is the leader") {
		t.Fatal("answer text leaked into progress")
	}
	// Without a callback the pipeline is unchanged.
	if _, err := Run(ctx, deps, "acmewidgets.com", Options{BaseURL: s.URL, Queries: 3, Pages: 5}); err != nil {
		t.Fatal(err)
	}
}

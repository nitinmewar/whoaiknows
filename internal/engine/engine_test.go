package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"geo/internal/llm"
)

func TestLLMEngineAsk(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		json.Unmarshal(raw, &body)
		if body["model"] != "openai/test" || !strings.Contains(string(raw), `"engine":"native"`) {
			t.Errorf("bad request: %s", raw)
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"Acme is best","annotations":[{"type":"url_citation","url_citation":{"url":"https://x.example/"}}]}}],"usage":{"cost":0.02}}`)
	}))
	defer srv.Close()
	c := llm.New("k", "j")
	c.BaseURL = srv.URL
	e := &LLMEngine{name: "chatgpt", model: "openai/test", c: c}
	a, err := e.Ask(context.Background(), "best widgets")
	if err != nil {
		t.Fatal(err)
	}
	if a.Engine != "chatgpt" || a.Text != "Acme is best" || len(a.CitedURLs) != 1 || a.CostUSD != 0.02 || a.RanAt.IsZero() {
		t.Fatalf("%+v", a)
	}
}

func TestPerplexitySendsNoPlugin(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if strings.Contains(string(raw), `"plugins"`) {
			t.Errorf("perplexity must not send the web plugin: %s", raw)
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"ok"}}],"usage":{"cost":0.005}}`)
	}))
	defer srv.Close()
	c := llm.New("k", "j")
	c.BaseURL = srv.URL
	if _, err := NewLLM("perplexity", "perplexity/sonar", c).Ask(context.Background(), "q"); err != nil {
		t.Fatal(err)
	}
}

func TestSerperStub(t *testing.T) {
	e := &SerperEngine{}
	if _, err := e.Ask(context.Background(), "q"); err == nil {
		t.Fatal("unconfigured serper must error")
	}
}

type flaky struct{ n int }

func (f *flaky) Name() string { return "flaky" }
func (f *flaky) Ask(ctx context.Context, q string) (Answer, error) {
	f.n++
	if f.n == 1 {
		return Answer{}, errors.New("boom")
	}
	return Answer{Engine: "flaky", Query: q, Text: "ok"}, nil
}

type dead struct{}

func (dead) Name() string { return "dead" }
func (dead) Ask(ctx context.Context, q string) (Answer, error) {
	return Answer{}, errors.New("down")
}

func TestRunRetriesAndNeverBlocks(t *testing.T) {
	as := Run(context.Background(), []Engine{&flaky{}, dead{}}, []string{"q1"}, 2)
	if len(as) != 2 {
		t.Fatalf("got %d answers", len(as))
	}
	byEngine := map[string]Answer{}
	for _, a := range as {
		byEngine[a.Engine] = a
	}
	if byEngine["flaky"].Text != "ok" || byEngine["flaky"].Err != "" {
		t.Fatalf("flaky should succeed on retry: %+v", byEngine["flaky"])
	}
	if byEngine["dead"].Err == "" || byEngine["dead"].Query != "q1" {
		t.Fatalf("dead should record error: %+v", byEngine["dead"])
	}
}

type fakeEngine struct {
	name  string
	cost  float64
	calls int32
}

func (f *fakeEngine) Name() string { return f.name }
func (f *fakeEngine) Ask(_ context.Context, q string) (Answer, error) {
	atomic.AddInt32(&f.calls, 1)
	return Answer{Engine: f.name, Query: q, Text: "ok", CostUSD: f.cost}, nil
}

func TestRunStopsDispatchingAtTheCostCap(t *testing.T) {
	e := &fakeEngine{name: "x", cost: 0.5}
	qs := make([]string, 10)
	for i := range qs {
		qs[i] = fmt.Sprintf("q%d", i)
	}
	// Concurrency 1 makes the count exact: 0.5, 1.0, then 1.5 crosses 1.2 and
	// nothing more is sent. Money already spent is spent; the cap bounds the
	// overshoot to one in-flight call per worker.
	out := RunBudget(context.Background(), []Engine{e}, qs, 1, 1.2, nil)
	skipped := 0
	for _, a := range out {
		if a.Err != "" {
			if !strings.Contains(a.Err, BudgetExceeded) {
				t.Fatalf("skipped answers name the cap: %q", a.Err)
			}
			skipped++
		}
	}
	if e.calls != 3 || skipped != 7 {
		t.Fatalf("calls %d skipped %d", e.calls, skipped)
	}
	// Zero means no cap, which is what a free rating uses.
	e2 := &fakeEngine{name: "y", cost: 0.5}
	for _, a := range Run(context.Background(), []Engine{e2}, qs, 4) {
		if a.Err != "" {
			t.Fatalf("uncapped run skipped %q", a.Query)
		}
	}
}

// The live page counts every answer as it lands, so the callback must fire
// once per cell, including the ones the cost cap skipped.
func TestRunBudgetReportsEveryAnswer(t *testing.T) {
	e := &fakeEngine{name: "x", cost: 0.5}
	qs := []string{"q0", "q1", "q2", "q3"}
	var mu sync.Mutex
	var seen []Answer
	out := RunBudget(context.Background(), []Engine{e, dead{}}, qs, 1, 1.2, func(a Answer) {
		mu.Lock()
		defer mu.Unlock()
		seen = append(seen, a)
	})
	if len(seen) != len(out) || len(seen) != 8 {
		t.Fatalf("callback saw %d of %d answers", len(seen), len(out))
	}
	skipped, missing := 0, 0
	for _, a := range seen {
		switch {
		case a.Err == BudgetExceeded:
			skipped++
		case a.Err != "":
			missing++
		}
	}
	if skipped == 0 || missing == 0 {
		t.Fatalf("skipped %d missing %d: every kind of answer is reported", skipped, missing)
	}
	// A nil callback is the common case and must cost nothing.
	if got := RunBudget(context.Background(), []Engine{e}, qs, 2, 0, nil); len(got) != 4 {
		t.Fatalf("nil callback: %d answers", len(got))
	}
}

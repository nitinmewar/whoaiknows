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
	"time"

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
	a, err := e.Ask(context.Background(), "best widgets", Market{})
	if err != nil {
		t.Fatal(err)
	}
	if a.Engine != "chatgpt" || a.Text != "Acme is best" || len(a.CitedURLs) != 1 || a.CostUSD != 0.02 || a.RanAt.IsZero() {
		t.Fatalf("%+v", a)
	}
	// The model is pinned on every answer, so a trend can say when it changed.
	if a.Model != "openai/test" {
		t.Fatalf("model not recorded: %q", a.Model)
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
	if _, err := NewLLM("perplexity", "perplexity/sonar", c).Ask(context.Background(), "q", Market{}); err != nil {
		t.Fatal(err)
	}
}

func TestSerperStub(t *testing.T) {
	e := &SerperEngine{}
	if _, err := e.Ask(context.Background(), "q", Market{}); err == nil {
		t.Fatal("unconfigured serper must error")
	}
}

type flaky struct{ n int }

func (f *flaky) Name() string { return "flaky" }
func (f *flaky) Ask(ctx context.Context, q string, _ Market) (Answer, error) {
	f.n++
	if f.n == 1 {
		return Answer{}, errors.New("boom")
	}
	return Answer{Engine: "flaky", Query: q, Text: "ok"}, nil
}

type dead struct{}

func (dead) Name() string { return "dead" }
func (dead) Ask(ctx context.Context, q string, _ Market) (Answer, error) {
	return Answer{}, errors.New("down")
}

func TestRunRetriesAndNeverBlocks(t *testing.T) {
	as := Run(context.Background(), []Engine{&flaky{}, dead{}}, []string{"q1"}, 2, Market{})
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
func (f *fakeEngine) Ask(_ context.Context, q string, _ Market) (Answer, error) {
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
	out := RunBudget(context.Background(), []Engine{e}, qs, 1, 1.2, Market{}, nil)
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
	for _, a := range Run(context.Background(), []Engine{e2}, qs, 4, Market{}) {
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
	out := RunBudget(context.Background(), []Engine{e, dead{}}, qs, 1, 1.2, Market{}, func(a Answer) {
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
	if got := RunBudget(context.Background(), []Engine{e}, qs, 2, 0, Market{}, nil); len(got) != 4 {
		t.Fatalf("nil callback: %d answers", len(got))
	}
}

// blockingEngine holds every call on a channel the test controls, and counts
// how many are in flight at once, so a test can prove the exact concurrency
// reached without racing on timing.
type blockingEngine struct {
	name     string
	cost     float64
	release  chan struct{}
	inflight int32
	maxSeen  int32
}

func (e *blockingEngine) Name() string { return e.name }
func (e *blockingEngine) Ask(_ context.Context, q string, _ Market) (Answer, error) {
	n := atomic.AddInt32(&e.inflight, 1)
	for {
		old := atomic.LoadInt32(&e.maxSeen)
		if n <= old || atomic.CompareAndSwapInt32(&e.maxSeen, old, n) {
			break
		}
	}
	<-e.release
	atomic.AddInt32(&e.inflight, -1)
	return Answer{Engine: e.name, Query: q, CostUSD: e.cost}, nil
}

func waitForInflight(t *testing.T, e *blockingEngine, n int32) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for atomic.LoadInt32(&e.inflight) != n {
		if time.Now().After(deadline) {
			t.Fatalf("%s never reached %d in flight, stuck at %d", e.name, n, atomic.LoadInt32(&e.inflight))
		}
		time.Sleep(time.Millisecond)
	}
}

// Concurrency is the cap per engine, not shared across them: two engines with
// concurrency N must each independently reach N in flight, which a single
// shared semaphore of size N could never do for both at once (spec/27).
func TestRunBudgetConcurrencyIsPerEngine(t *testing.T) {
	const n = 3
	e1 := &blockingEngine{name: "e1", release: make(chan struct{})}
	e2 := &blockingEngine{name: "e2", release: make(chan struct{})}
	qs := make([]string, 5)
	for i := range qs {
		qs[i] = fmt.Sprintf("q%d", i)
	}
	done := make(chan []Answer, 1)
	go func() {
		done <- RunBudget(context.Background(), []Engine{e1, e2}, qs, n, 0, Market{}, nil)
	}()

	waitForInflight(t, e1, n)
	waitForInflight(t, e2, n)
	close(e1.release)
	close(e2.release)
	<-done

	if e1.maxSeen != n || e2.maxSeen != n {
		t.Fatalf("concurrency must be capped per engine at %d, not shared: e1 max %d, e2 max %d", n, e1.maxSeen, e2.maxSeen)
	}
}

// The dollar cap stays global: it is spend shared across every engine, not a
// budget each engine gets on its own, so once it is reached dispatch stops on
// every engine, not just the one that happened to spend it. Both engines'
// first call is held until both are dispatched, so each one's own single
// call already spends the whole cap: the second call on every engine is then
// skipped, whichever order the two engines finish in.
func TestRunBudgetDollarCapIsGlobalAcrossEngines(t *testing.T) {
	e1 := &blockingEngine{name: "e1", cost: 1, release: make(chan struct{})}
	e2 := &blockingEngine{name: "e2", cost: 1, release: make(chan struct{})}
	qs := []string{"q0", "q1"}
	done := make(chan []Answer, 1)
	go func() {
		done <- RunBudget(context.Background(), []Engine{e1, e2}, qs, 1, 1, Market{}, nil)
	}()

	waitForInflight(t, e1, 1)
	waitForInflight(t, e2, 1)
	close(e1.release)
	close(e2.release)
	out := <-done

	skipped := map[string]int{}
	for _, a := range out {
		if a.Err == BudgetExceeded {
			skipped[a.Engine]++
		}
	}
	if skipped["e1"] != 1 || skipped["e2"] != 1 {
		t.Fatalf("a global cap must stop dispatch on both engines, not just one: %v", skipped)
	}
}

// A market is where the buyer is and what they read in. It reaches the model
// as a system message naming the ISO codes, and Perplexity, which documents a
// location parameter, gets that too.
func TestMarketReachesTheModelAsCodesAndALocation(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body = map[string]any{}
		json.Unmarshal(raw, &body)
		fmt.Fprint(w, `{"choices":[{"message":{"content":"ok"}}],"usage":{"cost":0.01}}`)
	}))
	defer srv.Close()
	c := llm.New("k", "j")
	c.BaseURL = srv.URL

	system := func() string {
		msgs, _ := body["messages"].([]any)
		if len(msgs) == 0 {
			return ""
		}
		first, _ := msgs[0].(map[string]any)
		if first["role"] != "system" {
			return ""
		}
		s, _ := first["content"].(string)
		return s
	}

	// The zero value is what every run did before markets existed: no extra
	// message, no location, the engine's own default.
	if _, err := NewLLM("chatgpt", "openai/test", c).Ask(context.Background(), "q", Market{}); err != nil {
		t.Fatal(err)
	}
	if system() != "" {
		t.Fatalf("no market must add no system message: %v", body["messages"])
	}
	if wso, _ := body["web_search_options"].(map[string]any); wso["user_location"] != nil {
		t.Fatalf("no market must send no location: %v", body["web_search_options"])
	}

	if _, err := NewLLM("chatgpt", "openai/test", c).Ask(context.Background(), "q", Market{Country: "IN", Language: "hi"}); err != nil {
		t.Fatal(err)
	}
	if s := system(); !strings.Contains(s, "IN") || !strings.Contains(s, "hi") {
		t.Fatalf("system message must carry both codes: %q", s)
	}
	// A country with no language says nothing about what to reply in.
	if _, err := NewLLM("chatgpt", "openai/test", c).Ask(context.Background(), "q", Market{Country: "DE"}); err != nil {
		t.Fatal(err)
	}
	if s := system(); !strings.Contains(s, "DE") || strings.Contains(s, "639-1") {
		t.Fatalf("country only: %q", s)
	}

	// Perplexity documents user_location, so it gets it as well as the message.
	if _, err := NewLLM("perplexity", "perplexity/sonar", c).Ask(context.Background(), "q", Market{Country: "IN"}); err != nil {
		t.Fatal(err)
	}
	opts, _ := body["web_search_options"].(map[string]any)
	loc, _ := opts["user_location"].(map[string]any)
	if loc["country"] != "IN" {
		t.Fatalf("perplexity location: %v", body["web_search_options"])
	}
	// A non-Perplexity model gets no location field: it is not in the
	// OpenRouter contract and an unknown field can be rejected.
	if _, err := NewLLM("chatgpt", "openai/test", c).Ask(context.Background(), "q", Market{Country: "IN"}); err != nil {
		t.Fatal(err)
	}
	if wso, _ := body["web_search_options"].(map[string]any); wso["user_location"] != nil {
		t.Fatalf("only perplexity carries a location: %v", body["web_search_options"])
	}
}

func TestSerperAsksGoogleInTheRightCountryAndLanguage(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body = map[string]any{}
		json.Unmarshal(raw, &body)
		fmt.Fprint(w, `{"aiOverview":{"textBlocks":[{"snippet":"ok"}]}}`)
	}))
	defer srv.Close()
	e := &SerperEngine{key: "k", http: srv.Client(), url: srv.URL}

	if _, err := e.Ask(context.Background(), "q", Market{}); err != nil {
		t.Fatal(err)
	}
	if body["gl"] != "us" || body["hl"] != "en" {
		t.Fatalf("no market keeps today's defaults: %v", body)
	}
	if _, err := e.Ask(context.Background(), "q", Market{Country: "IN", Language: "hi"}); err != nil {
		t.Fatal(err)
	}
	// Serper wants a lowercase country code where the ISO standard is upper.
	if body["gl"] != "in" || body["hl"] != "hi" {
		t.Fatalf("market must reach Google: %v", body)
	}
}

type marketSpy struct {
	mu   sync.Mutex
	seen []Market
}

func (m *marketSpy) Name() string { return "spy" }
func (m *marketSpy) Ask(_ context.Context, q string, mk Market) (Answer, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seen = append(m.seen, mk)
	return Answer{Engine: "spy", Query: q, Text: "ok"}, nil
}

func TestRunHandsTheMarketToEveryEngine(t *testing.T) {
	spy := &marketSpy{}
	want := Market{Country: "IN", Language: "hi"}
	RunBudget(context.Background(), []Engine{spy}, []string{"q1", "q2"}, 2, 0, want, nil)
	if len(spy.seen) != 2 {
		t.Fatalf("got %d calls", len(spy.seen))
	}
	for _, got := range spy.seen {
		if got != want {
			t.Fatalf("every ask carries the market: %+v", got)
		}
	}
}

// An answer with no citations from an engine that searches the web answered
// from memory, which measures the model's training data and not visibility.
// The flag is the proxy; a Google AI Overview is the search itself.
func TestSearchedIsInferredFromCitations(t *testing.T) {
	var cite bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if cite {
			fmt.Fprint(w, `{"choices":[{"message":{"content":"Acme","annotations":[{"type":"url_citation","url_citation":{"url":"https://x.example/"}}]}}],"usage":{"cost":0.01}}`)
			return
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"Acme, from memory."}}],"usage":{"cost":0.01}}`)
	}))
	defer srv.Close()
	c := llm.New("k", "j")
	c.BaseURL = srv.URL
	e := NewLLM("chatgpt", "openai/test", c)

	cite = true
	a, err := e.Ask(context.Background(), "q", Market{})
	if err != nil || !a.Searched {
		t.Fatalf("an answer with citations searched: %+v %v", a, err)
	}
	cite = false
	a, err = e.Ask(context.Background(), "q", Market{})
	if err != nil || a.Searched {
		t.Fatalf("an answer without citations did not: %+v %v", a, err)
	}

	serper := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"aiOverview":{"textBlocks":[{"snippet":"ok"}]}}`)
	}))
	defer serper.Close()
	se := &SerperEngine{key: "k", http: serper.Client(), url: serper.URL}
	if a, err := se.Ask(context.Background(), "q", Market{}); err != nil || !a.Searched || a.Model != "serper/aio" {
		t.Fatalf("an AI Overview is the search, and names its source: %+v %v", a, err)
	}
}

// The answer budget and the search size are the two cost knobs an engine
// has, and both are env config. Absent, the request carries neither field,
// so a provider that rejects an unknown option is never sent one.
func TestTuningReachesTheRequest(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&got)
		fmt.Fprint(w, `{"choices":[{"message":{"content":"ok"}}],"usage":{"cost":0.01}}`)
	}))
	defer srv.Close()
	c := llm.New("k", "j")
	c.BaseURL = srv.URL

	e := NewLLM("chatgpt", "openai/test", c)
	e.Tuning = Tuning{MaxTokens: 700, SearchContext: "low", MaxResults: 3, MaxSearches: 1}
	if _, err := e.Ask(context.Background(), "q", Market{}); err != nil {
		t.Fatal(err)
	}
	if got["max_tokens"].(float64) != 700 {
		t.Fatalf("max_tokens: %v", got["max_tokens"])
	}
	wso, _ := got["web_search_options"].(map[string]any)
	if wso["search_context_size"] != "low" {
		t.Fatalf("search_context_size: %v", got["web_search_options"])
	}
	plugins, _ := got["plugins"].([]any)
	if p, _ := plugins[0].(map[string]any); p["max_results"].(float64) != 3 || p["max_uses"].(float64) != 1 || p["engine"] != "native" {
		t.Fatalf("plugin max_results and max_uses beside the native engine: %v", got["plugins"])
	}

	// Defaults, measured in spec/01: 1500 tokens, since 700 cut most answers
	// mid-sentence, and no search knobs at all: the provider's own search is
	// what a free user gets, and every cap narrowed it.
	got = nil
	for _, name := range []string{"chatgpt", "claude"} {
		plain := NewLLM(name, "x/test", c)
		if _, err := plain.Ask(context.Background(), "q", Market{}); err != nil {
			t.Fatal(err)
		}
		if got["max_tokens"].(float64) != 1500 {
			t.Fatalf("%s default budget: %v", name, got["max_tokens"])
		}
		if _, ok := got["web_search_options"]; ok {
			t.Fatalf("%s sends no search options by default: %v", name, got["web_search_options"])
		}
		if p, _ := got["plugins"].([]any)[0].(map[string]any); p["max_results"] != nil || p["max_uses"] != nil {
			t.Fatalf("%s sends no result or search cap by default: %v", name, p)
		}
	}
}

// The free rating asks every engine but Claude, whose answers are half the
// run's engine spend and are hidden behind no lock the free page could show
// (spec/01 §cost, amended 2026-09-30). GEO_FREE_ENGINES overrides the list.
func TestFreeEnginesLeaveClaudeOut(t *testing.T) {
	c := llm.New("k", "judge")
	t.Setenv("GEO_FREE_ENGINES", "")
	var names []string
	for _, e := range Free(c, "") {
		names = append(names, e.Name())
	}
	if strings.Join(names, ",") != "chatgpt,gemini,perplexity,aio" {
		t.Fatalf("free engines = %v", names)
	}
	if len(Default(c, "")) != len(Names) {
		t.Fatalf("a paid run still asks every engine, got %d", len(Default(c, "")))
	}
	t.Setenv("GEO_FREE_ENGINES", "perplexity,claude")
	names = names[:0]
	for _, e := range Free(c, "") {
		names = append(names, e.Name())
	}
	if strings.Join(names, ",") != "perplexity,claude" {
		t.Fatalf("GEO_FREE_ENGINES not honoured: %v", names)
	}
}

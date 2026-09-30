// Package engine asks AI engines a query and returns a uniform Answer.
package engine

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"geo/internal/llm"
)

type Answer struct {
	Engine    string    `json:"engine"`
	Query     string    `json:"query"`
	Text      string    `json:"text"`
	CitedURLs []string  `json:"cited_urls"`
	RanAt     time.Time `json:"ran_at"`
	CostUSD   float64   `json:"cost_usd"`
	Err       string    `json:"err,omitempty"` // non-empty means missing result
	// Searched says the engine read the web for this answer. We cannot see
	// the search itself; the proxy is citations, and an answer without any
	// from a searching engine came from memory. See spec/15.
	Searched bool `json:"searched"`
	// Model is what actually answered, so a trend can say when it changed.
	// When the model changes the line breaks, like a core update.
	Model string `json:"model"`
	// Scout marks an answer to a question asked beside the tracked list and
	// never counted in the score (spec/25 §2).
	Scout bool `json:"scout,omitempty"`
}

// Market is where the buyer is and what they read in: ISO 3166-1 alpha-2 and
// ISO 639-1. The zero value is the engine's own default, which is what every
// run did before markets existed.
type Market struct{ Country, Language string }

// System is the market as an instruction, empty when there is no market. The
// models read ISO codes, so there is no country-name table to keep current.
func (m Market) System() string {
	if m.Country == "" {
		return ""
	}
	s := "The user is in the country with ISO 3166-1 alpha-2 code " + m.Country +
		". Answer as you would for someone there: what is available, priced and used locally."
	if m.Language != "" {
		s += " Reply in the language with ISO 639-1 code " + m.Language + "."
	}
	return s
}

type Engine interface {
	Name() string
	Ask(ctx context.Context, query string, m Market) (Answer, error)
}

// LLMEngine is any OpenRouter model with the provider's native web search.
type LLMEngine struct {
	name, model string
	c           *llm.Client
	Tuning      Tuning
}

// Tuning is the two cost knobs an answer has: how long it may be, and how
// much of the web is put in front of the model. The recommendation sits in
// the first few hundred tokens; the rest is spend. Measured in spec/01.
type Tuning struct {
	MaxTokens     int
	SearchContext string // low|medium|high, for providers that size their own search
	MaxResults    int    // plugin result count; zero sends nothing
	MaxSearches   int    // native searches per answer; Anthropic honours it, OpenAI does not
}

// maxSearches is a per-engine search cap, off by default. Anthropic honours
// it and one search cuts a Claude answer by a third, but it also halves the
// pages Claude reads, which is not what a free Claude user gets; measured
// and rejected in spec/01. Env: GEO_MAX_SEARCHES_<ENGINE>.
var maxSearches = map[string]int{
	"claude": envInt("GEO_MAX_SEARCHES_CLAUDE", 0),
}

// tuningFor reads the knobs from env so a cost change is a deploy, not a
// release: GEO_ANSWER_TOKENS, GEO_SEARCH_CONTEXT, GEO_SEARCH_RESULTS, and
// the per-engine search cap. The defaults are what spec/01 measured as
// faithful: 1500 tokens, because 700 cut most answers mid-sentence and
// dropped the brands they listed, and the provider's own search size.
func tuningFor(name string) Tuning {
	t := Tuning{MaxTokens: 1500, SearchContext: env("GEO_SEARCH_CONTEXT", ""), MaxSearches: maxSearches[name]}
	if n, err := strconv.Atoi(env("GEO_ANSWER_TOKENS", "")); err == nil && n > 0 {
		t.MaxTokens = n
	}
	if n, err := strconv.Atoi(env("GEO_SEARCH_RESULTS", "")); err == nil && n > 0 {
		t.MaxResults = n
	}
	return t
}

func envInt(k string, def int) int {
	if n, err := strconv.Atoi(os.Getenv(k)); err == nil && n > 0 {
		return n
	}
	return def
}

// Perplexity's Sonar models always search and reject the explicit plugin flag.
func (e *LLMEngine) needsPlugin() bool { return !strings.HasPrefix(e.model, "perplexity/") }

func (e *LLMEngine) Name() string { return e.name }

func (e *LLMEngine) Ask(ctx context.Context, q string, m Market) (Answer, error) {
	msgs := []llm.Msg{{Role: "user", Content: q}}
	if sys := m.System(); sys != "" {
		msgs = append([]llm.Msg{{Role: "system", Content: sys}}, msgs...)
	}
	tn := e.Tuning
	if tn.MaxTokens == 0 {
		tn = tuningFor(e.name)
	}
	o := llm.Opts{WebSearch: e.needsPlugin(), MaxTokens: tn.MaxTokens, SearchContext: tn.SearchContext, MaxResults: tn.MaxResults, MaxSearches: tn.MaxSearches}
	// Perplexity documents a location filter; the others do not, and an
	// unknown field is a 400 waiting to happen. The system message above is
	// the lever that works everywhere.
	if !e.needsPlugin() {
		o.Country = m.Country
	}
	res, err := e.c.Chat(ctx, e.model, msgs, o)
	if err != nil {
		return Answer{}, err
	}
	return Answer{Engine: e.name, Query: q, Text: res.Text, CitedURLs: res.Citations, RanAt: time.Now().UTC(), CostUSD: res.CostUSD,
		Searched: len(res.Citations) > 0, Model: e.model}, nil
}

// Models are the per-engine OpenRouter slugs, overridable by env.
var Models = map[string]string{
	"chatgpt":    env("GEO_MODEL_CHATGPT", "openai/gpt-5.6-luna"),
	"gemini":     env("GEO_MODEL_GEMINI", "google/gemini-3.5-flash-lite"),
	"perplexity": env("GEO_MODEL_PERPLEXITY", "perplexity/sonar"),
	"claude":     env("GEO_MODEL_CLAUDE", "anthropic/claude-sonnet-5"),
	// Grok was here, defined but off by default, from 2026-09 to 2026-09-21.
	// It is gone by the author's decision, and gone rather than merely off:
	// a model nothing asks for is a model nobody re-measures, and the product
	// spent months selling "six AI assistants" on the landing while
	// engine.Default ran five (spec/21 → "Fix the hero or turn Grok on").
	// Meta AI, DeepSeek and Microsoft Copilot are absent for a different and
	// unchanged reason: their OpenRouter models have no native search (Copilot
	// has no model at all), and an answer produced with a third-party search
	// bolted on is not what those products tell real users.
}

// Names is the engine list, and the only one. The app mirrors it —
// TestTheEngineListMatchesTheApp reads frontend/src/api.ts and fails if the
// two disagree — because the page that says how many assistants we ask had
// nothing linking it to the list that gets asked.
var Names = []string{"chatgpt", "gemini", "perplexity", "aio", "claude"}

// FreeNames is what a free rating asks. Claude is left out: its answers were
// $0.68 of the $1.41 a free run spent on engines; the free page loses one
// engine column and paid runs keep all five (spec/01, amended 2026-09-30).
var FreeNames = []string{"chatgpt", "gemini", "perplexity", "aio"}

// Default returns the engines a run asks. GEO_ENGINES overrides the list.
//
// A name with no model behind it used to be dropped without a word, which is
// how a typo in GEO_ENGINES buys a quieter run at the same price. It says so
// now, once per boot — and it will say so the day Grok's removal reaches a
// deployment whose GEO_ENGINES still lists it, which is the point.
func Default(c *llm.Client, serperKey string) []Engine {
	return build(Names, "GEO_ENGINES", c, serperKey)
}

// Free returns the engines a free rating asks. GEO_FREE_ENGINES overrides.
func Free(c *llm.Client, serperKey string) []Engine {
	return build(FreeNames, "GEO_FREE_ENGINES", c, serperKey)
}

func build(names []string, envKey string, c *llm.Client, serperKey string) []Engine {
	if v := os.Getenv(envKey); v != "" {
		names = splitComma(v)
	}
	var out []Engine
	for _, n := range names {
		if n == "aio" {
			out = append(out, &SerperEngine{key: serperKey, http: c.HTTP})
			continue
		}
		m, ok := Models[n]
		if !ok {
			log.Printf("warning: %s names %q, which has no model; it is not being asked", envKey, n)
			continue
		}
		out = append(out, &LLMEngine{name: n, model: m, c: c})
	}
	return out
}

// BudgetExceeded is the error recorded on answers that were never asked
// because the run reached its cost cap.
const BudgetExceeded = "skipped: run cost cap reached"

// Run asks every engine every query with bounded concurrency. Each failure is
// retried once, then recorded as a missing result. It never blocks on one engine.
func Run(ctx context.Context, engines []Engine, queries []string, concurrency int, m Market) []Answer {
	return RunBudget(ctx, engines, queries, concurrency, 0, m, nil)
}

// RunBudget is Run with a cap in dollars; zero means no cap. concurrency is
// the cap per engine, not shared across them, so five engines run up to five
// times concurrency calls together and one slow engine cannot hold up the
// others' slots (spec/27). Dispatch stops once the money already spent
// reaches the cap, so the overshoot is bounded by one in-flight call per
// worker. The answers not asked are recorded as skipped rather than left
// missing, so the run can be failed with the reason.
//
// each, when set, sees every answer the moment it is decided, skipped ones
// included, so a live page can fill its grid. It is called from the worker
// goroutines concurrently; the caller serialises its own state.
func RunBudget(ctx context.Context, engines []Engine, queries []string, concurrency int, maxUSD float64, m Market, each func(Answer)) []Answer {
	type job struct {
		e Engine
		q string
	}
	var jobs []job
	sems := make(map[Engine]chan struct{}, len(engines))
	for _, e := range engines {
		sems[e] = make(chan struct{}, concurrency)
		for _, q := range queries {
			jobs = append(jobs, job{e, q})
		}
	}
	out := make([]Answer, len(jobs))
	record := func(i int, a Answer) {
		out[i] = a
		if each != nil {
			each(a)
		}
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	spent := 0.0
	for i, j := range jobs {
		wg.Add(1)
		go func(i int, j job) {
			defer wg.Done()
			sem := sems[j.e]
			sem <- struct{}{}
			defer func() { <-sem }()
			mu.Lock()
			over := maxUSD > 0 && spent >= maxUSD
			mu.Unlock()
			if over {
				record(i, Answer{Engine: j.e.Name(), Query: j.q, RanAt: time.Now().UTC(), Err: BudgetExceeded})
				return
			}
			a, err := j.e.Ask(ctx, j.q, m)
			if err != nil {
				a, err = j.e.Ask(ctx, j.q, m)
			}
			if err != nil {
				a = Answer{Engine: j.e.Name(), Query: j.q, RanAt: time.Now().UTC(), Err: err.Error()}
			}
			mu.Lock()
			spent += a.CostUSD
			mu.Unlock()
			record(i, a)
		}(i, j)
	}
	wg.Wait()
	return out
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func splitComma(s string) []string {
	var out []string
	for _, p := range splitTrim(s) {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// NewLLM builds an OpenRouter-backed engine; used by the CLI's single-query command and tests.
func NewLLM(name, model string, c *llm.Client) *LLMEngine {
	return &LLMEngine{name: name, model: model, c: c}
}

func NewSerper(key string, h *http.Client) *SerperEngine { return &SerperEngine{key: key, http: h} }

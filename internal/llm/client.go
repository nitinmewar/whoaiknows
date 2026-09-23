// Package llm is a minimal OpenRouter chat client plus the three prompts the
// product needs: site profile, buyer queries, answer judging.
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

const maxResponse = 2 << 20

type Client struct {
	HTTP    *http.Client
	BaseURL string
	key     string
	// JudgeModel does the bulk work nobody reads: profile extraction and
	// judging, hundreds of calls a run, so it is the cheap one.
	JudgeModel string
	// WriterModel writes what the customer reads: the prompts we track, the
	// analysis, the fixes and the artifacts. Five calls a run, and the whole
	// product is those five. Empty falls back to JudgeModel.
	WriterModel string
	// DeciderModel labels typed questions instead of writing prose: Jev,
	// TypeSafe's System One model, a probability per option in ~300ms for a
	// few hundredths of a cent (spec/28). Empty means no decider, and every
	// caller keeps the behaviour it had before this existed.
	DeciderModel string
}

// writer is the model for customer-facing text.
func (c *Client) writer() string {
	if c.WriterModel != "" {
		return c.WriterModel
	}
	return c.JudgeModel
}

func New(key, judgeModel string) *Client {
	return &Client{HTTP: &http.Client{Timeout: 90 * time.Second}, BaseURL: "https://openrouter.ai/api/v1", key: key, JudgeModel: judgeModel}
}

type Msg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Opts struct {
	WebSearch bool
	JSON      bool
	MaxTokens int
	// SearchContext and MaxResults bound how much of the web lands in the
	// prompt: "low|medium|high" for providers that size their own search,
	// a result count for the plugin. Zero values send nothing.
	SearchContext string
	MaxResults    int
	MaxSearches   int // native searches per answer, where the provider honours it
	// Country is an ISO 3166-1 alpha-2 code sent as a search location. Only
	// Perplexity documents it; callers send it for nothing else.
	Country string
}

type Resp struct {
	Text      string
	Citations []string
	CostUSD   float64
}

type plugin struct {
	ID         string `json:"id"`
	Engine     string `json:"engine,omitempty"`
	MaxResults int    `json:"max_results,omitempty"`
	MaxUses    int    `json:"max_uses,omitempty"`
}

type chatReq struct {
	Model            string          `json:"model"`
	Messages         []Msg           `json:"messages"`
	Plugins          []plugin        `json:"plugins,omitempty"`
	WebSearchOptions map[string]any  `json:"web_search_options,omitempty"`
	ResponseFormat   map[string]any  `json:"response_format,omitempty"`
	Reasoning        *reasoningOpt   `json:"reasoning,omitempty"`
	MaxTokens        int             `json:"max_tokens,omitempty"`
	Usage            map[string]bool `json:"usage"`
}

type reasoningOpt struct {
	Enabled bool `json:"enabled"`
}

// reasoningHeadroom is the extra budget given to a model that refuses to
// stop thinking, so its thoughts and its answer both fit.
const reasoningHeadroom = 8000

type chatResp struct {
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Content     string `json:"content"`
			Annotations []struct {
				Type        string `json:"type"`
				URLCitation struct {
					URL   string `json:"url"`
					Title string `json:"title"`
				} `json:"url_citation"`
			} `json:"annotations"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		Cost float64 `json:"cost"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Chat calls OpenRouter once, retrying a single time after a short pause on
// transport errors, 429 and 5xx. Anything else is the caller's problem.
func (c *Client) Chat(ctx context.Context, model string, msgs []Msg, o Opts) (Resp, error) {
	res, err := c.chat(ctx, model, msgs, o)
	if err != nil && retryable(err) {
		select {
		case <-ctx.Done():
			return Resp{}, ctx.Err()
		case <-time.After(2 * time.Second):
		}
		res, err = c.chat(ctx, model, msgs, o)
	}
	return res, err
}

type httpStatusError struct{ code int }

func (e httpStatusError) Error() string { return fmt.Sprintf("status %d", e.code) }

// retryable: transport failures and 429/5xx. API-level errors (bad model,
// no native search) and our own context expiry are final.
func retryable(err error) bool {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	var se httpStatusError
	if errors.As(err, &se) {
		return se.code == 429 || se.code >= 500
	}
	var ue *url.Error
	return errors.As(err, &ue)
}

func (c *Client) chat(ctx context.Context, model string, msgs []Msg, o Opts) (Resp, error) {
	req := chatReq{Model: model, Messages: msgs, MaxTokens: o.MaxTokens, Usage: map[string]bool{"include": true}}
	if o.WebSearch {
		// Explicit native engine: never let OpenRouter fall back to a third-party
		// search, or the answer would not be what the engine tells real users.
		req.Plugins = []plugin{{ID: "web", Engine: "native", MaxResults: o.MaxResults, MaxUses: o.MaxSearches}}
	}
	if o.Country != "" || o.SearchContext != "" {
		req.WebSearchOptions = map[string]any{}
		if o.Country != "" {
			req.WebSearchOptions["user_location"] = map[string]any{"country": o.Country}
		}
		if o.SearchContext != "" {
			req.WebSearchOptions["search_context_size"] = o.SearchContext
		}
	}
	if o.JSON {
		req.ResponseFormat = map[string]any{"type": "json_object"}
		// A reasoning model can spend the entire token budget thinking and
		// return an empty answer: Claude Sonnet 5 burned all 6000 tokens of
		// an analysis call on thoughts. JSON tasks turn thinking off, so
		// MaxTokens means the reply, which is what every caller assumes.
		req.Reasoning = &reasoningOpt{}
	}
	raw, status, err := c.send(ctx, req)
	// Some models refuse to turn thinking off. Ask again with room for both.
	if status == http.StatusBadRequest && req.Reasoning != nil && strings.Contains(strings.ToLower(string(raw)), "reasoning is mandatory") {
		req.Reasoning, req.MaxTokens = nil, o.MaxTokens+reasoningHeadroom
		raw, status, err = c.send(ctx, req)
	}
	if err != nil {
		return Resp{}, fmt.Errorf("openrouter %s: %w", model, err) // wraps *url.Error
	}
	if status != http.StatusOK {
		return Resp{}, fmt.Errorf("openrouter %s: %w", model, httpStatusError{status})
	}
	var cr chatResp
	if err := json.Unmarshal(raw, &cr); err != nil {
		return Resp{}, fmt.Errorf("openrouter %s: bad json: %w", model, err)
	}
	if cr.Error != nil {
		return Resp{}, fmt.Errorf("openrouter %s: %s", model, cr.Error.Message)
	}
	if len(cr.Choices) == 0 {
		return Resp{}, errors.New("openrouter: no choices")
	}
	// A reply cut off by the token budget still parses as JSON, with fewer
	// items than asked for; surface it instead of silently shipping a short one.
	if cr.Choices[0].FinishReason == "length" {
		log.Printf("openrouter %s: reply hit the %d token cap and was truncated", model, o.MaxTokens)
	}
	out := Resp{Text: cr.Choices[0].Message.Content, CostUSD: cr.Usage.Cost}
	seen := map[string]bool{}
	for _, a := range cr.Choices[0].Message.Annotations {
		if a.Type != "url_citation" {
			continue
		}
		if u := NormalizeCitation(a.URLCitation.URL, a.URLCitation.Title); u != "" && !seen[u] {
			seen[u] = true
			out.Citations = append(out.Citations, u)
		}
	}
	return out, nil
}

// NormalizeCitation dedupes tracking noise and unwraps Gemini grounding
// redirects, whose real host is only present in the annotation title.
func NormalizeCitation(raw, title string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return ""
	}
	if strings.HasSuffix(u.Host, "vertexaisearch.cloud.google.com") {
		t := strings.ToLower(strings.TrimSpace(title))
		if t == "" || strings.ContainsAny(t, " /") || !strings.Contains(t, ".") {
			return ""
		}
		return "https://" + t + "/"
	}
	q := u.Query()
	for k := range q {
		if strings.HasPrefix(k, "utm_") {
			q.Del(k)
		}
	}
	u.RawQuery = q.Encode()
	u.Fragment = ""
	return u.String()
}

// jsonTask runs a JSON-producing prompt on the judge model. jsonTaskOn names
// the model instead. Both retry once on unparseable output; maxTokens must fit
// the whole reply, since a model that cannot fit its answer silently returns a
// shorter one rather than failing.
func (c *Client) jsonTask(ctx context.Context, system, user string, v any, cost *float64, maxTokens int) error {
	return c.jsonTaskOn(ctx, c.JudgeModel, system, user, v, cost, maxTokens)
}

func (c *Client) jsonTaskOn(ctx context.Context, model, system, user string, v any, cost *float64, maxTokens int) error {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		res, err := c.Chat(ctx, model, []Msg{{"system", system}, {"user", user}}, Opts{JSON: true, MaxTokens: maxTokens})
		if err != nil {
			return err
		}
		*cost += res.CostUSD
		if err := json.Unmarshal([]byte(stripFence(res.Text)), v); err == nil {
			return nil
		} else {
			lastErr = err
		}
	}
	return fmt.Errorf("llm: invalid json after retry: %w", lastErr)
}

// send posts one request and returns the body and status; the caller decides
// what a status means.
func (c *Client) send(ctx context.Context, req chatReq) ([]byte, int, error) {
	body, _ := json.Marshal(req)
	hr, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, 0, err
	}
	hr.Header.Set("Authorization", "Bearer "+c.key)
	hr.Header.Set("Content-Type", "application/json")
	res, err := c.HTTP.Do(hr)
	if err != nil {
		return nil, 0, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxResponse))
	return raw, res.StatusCode, err
}

// ErrNoDecider means DeciderModel is empty: the caller keeps the behaviour
// it had before Decide existed.
var ErrNoDecider = errors.New("llm: no decider model configured")

// decideMaxResponse bounds a systemone reply: a few hundred bytes in
// practice, generous headroom kept anyway since nothing here parses a
// response of unbounded size.
const decideMaxResponse = 64 << 10

// Question is one thing Decide asks about. Criteria is a map[string]string
// of option to description for "choice", a []string of levels for "score",
// and nil for "noul".
type Question struct {
	Type         string `json:"type"` // choice|noul|score
	Instructions string `json:"instructions"`
	Criteria     any    `json:"criteria,omitempty"`
}

// Answer is what the decider said about one Question: Choice (+
// Probabilities, Confidence) for "choice", Noul for "noul", Score (+
// Probabilities, Confidence) for "score".
type Answer struct {
	Type          string             `json:"type"`
	Choice        string             `json:"choice,omitempty"`
	Probabilities map[string]float64 `json:"probabilities,omitempty"`
	Confidence    float64            `json:"confidence,omitempty"`
	Noul          float64            `json:"noul,omitempty"`
	Score         float64            `json:"score,omitempty"`
}

type decideReq struct {
	Model     string              `json:"model"`
	State     any                 `json:"state"`
	Questions map[string]Question `json:"questions"`
}

type decideResp struct {
	Answers map[string]Answer `json:"answers"`
	Usage   struct {
		Cost float64 `json:"cost"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Decide posts state and typed questions to the decider (Jev) and returns
// its answers and cost. One retry with backoff on 429/5xx, a 15s timeout per
// attempt, no SDK (spec/28).
func (c *Client) Decide(ctx context.Context, state any, questions map[string]Question) (map[string]Answer, float64, error) {
	if c.DeciderModel == "" {
		return nil, 0, ErrNoDecider
	}
	req := decideReq{Model: c.DeciderModel, State: state, Questions: questions}
	dr, err := c.decideOnce(ctx, req)
	if err != nil && retryable(err) {
		select {
		case <-ctx.Done():
			return nil, 0, ctx.Err()
		case <-time.After(2 * time.Second):
		}
		dr, err = c.decideOnce(ctx, req)
	}
	if err != nil {
		return nil, 0, err
	}
	return dr.Answers, dr.Usage.Cost, nil
}

func (c *Client) decideOnce(ctx context.Context, req decideReq) (decideResp, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	body, err := json.Marshal(req)
	if err != nil {
		return decideResp{}, err
	}
	hr, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/systemone", bytes.NewReader(body))
	if err != nil {
		return decideResp{}, err
	}
	hr.Header.Set("Authorization", "Bearer "+c.key)
	hr.Header.Set("Content-Type", "application/json")
	res, err := c.HTTP.Do(hr)
	if err != nil {
		return decideResp{}, fmt.Errorf("openrouter systemone: %w", err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, decideMaxResponse))
	if err != nil {
		return decideResp{}, err
	}
	if res.StatusCode != http.StatusOK {
		return decideResp{}, fmt.Errorf("openrouter systemone: %w", httpStatusError{res.StatusCode})
	}
	var dr decideResp
	if err := json.Unmarshal(raw, &dr); err != nil {
		return decideResp{}, fmt.Errorf("openrouter systemone: bad json: %w", err)
	}
	if dr.Error != nil {
		return decideResp{}, fmt.Errorf("openrouter systemone: %s", dr.Error.Message)
	}
	return dr, nil
}

func stripFence(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(strings.TrimPrefix(s, "```json"), "```")
		s = strings.TrimSuffix(strings.TrimSpace(s), "```")
	}
	return strings.TrimSpace(s)
}

func capStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	// Back off to a rune boundary: a split rune is invalid UTF-8, which
	// Postgres refuses in a text column.
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

func capList(ss []string, n, each int) []string {
	out := ss[:0:0]
	for _, s := range ss {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, capStr(s, each))
		}
		if len(out) == n {
			break
		}
	}
	return out
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// KeyUsage is OpenRouter's own meter for this key: what it has spent, by
// day, week and month, and what remains. Beside our own sum it is how a
// gap between what we recorded and what we were billed shows the same day.
type KeyUsage struct {
	LimitRemaining *float64 `json:"limit_remaining"` // nil when the key is unlimited
	Usage          float64  `json:"usage"`
	UsageDaily     float64  `json:"usage_daily"`
	UsageWeekly    float64  `json:"usage_weekly"`
	UsageMonthly   float64  `json:"usage_monthly"`
}

// Key reads the meter. Best effort for a dashboard: the caller shows a blank
// rather than failing the page when this fails.
func (c *Client) Key(ctx context.Context) (KeyUsage, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/key", nil)
	if err != nil {
		return KeyUsage{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	res, err := c.HTTP.Do(req)
	if err != nil {
		return KeyUsage{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return KeyUsage{}, fmt.Errorf("openrouter key: status %d", res.StatusCode)
	}
	var out struct {
		Data KeyUsage `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<16)).Decode(&out); err != nil {
		return KeyUsage{}, err
	}
	return out.Data, nil
}

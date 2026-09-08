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
)

const maxResponse = 2 << 20

type Client struct {
	HTTP       *http.Client
	BaseURL    string
	key        string
	JudgeModel string // cheap model for profile, queries and judging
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
}

type Resp struct {
	Text      string
	Citations []string
	CostUSD   float64
}

type plugin struct {
	ID     string `json:"id"`
	Engine string `json:"engine,omitempty"`
}

type chatReq struct {
	Model          string          `json:"model"`
	Messages       []Msg           `json:"messages"`
	Plugins        []plugin        `json:"plugins,omitempty"`
	ResponseFormat map[string]any  `json:"response_format,omitempty"`
	MaxTokens      int             `json:"max_tokens,omitempty"`
	Usage          map[string]bool `json:"usage"`
}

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
		req.Plugins = []plugin{{ID: "web", Engine: "native"}}
	}
	if o.JSON {
		req.ResponseFormat = map[string]any{"type": "json_object"}
	}
	body, _ := json.Marshal(req)
	hr, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return Resp{}, err
	}
	hr.Header.Set("Authorization", "Bearer "+c.key)
	hr.Header.Set("Content-Type", "application/json")
	res, err := c.HTTP.Do(hr)
	if err != nil {
		return Resp{}, fmt.Errorf("openrouter %s: %w", model, err) // wraps *url.Error
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxResponse))
	if err != nil {
		return Resp{}, err
	}
	if res.StatusCode != 200 {
		return Resp{}, fmt.Errorf("openrouter %s: %w", model, httpStatusError{res.StatusCode})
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

// jsonTask runs a JSON-producing prompt on the judge model, retrying once on
// unparseable output. maxTokens must fit the whole reply: a model that cannot
// fit its answer silently returns a shorter one rather than failing.
func (c *Client) jsonTask(ctx context.Context, system, user string, v any, cost *float64, maxTokens int) error {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		res, err := c.Chat(ctx, c.JudgeModel, []Msg{{"system", system}, {"user", user}}, Opts{JSON: true, MaxTokens: maxTokens})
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

func stripFence(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(strings.TrimPrefix(s, "```json"), "```")
		s = strings.TrimSuffix(strings.TrimSpace(s), "```")
	}
	return strings.TrimSpace(s)
}

func capStr(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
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

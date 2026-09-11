package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// SerperEngine reads Google's AI Overview block via Serper. Without a key it
// reports every query as missing, which the score treats as not attempted.
type SerperEngine struct {
	key  string
	http *http.Client
	url  string // tests point this at a stub; empty means Serper itself
}

func (e *SerperEngine) endpoint() string {
	if e.url != "" {
		return e.url
	}
	return "https://google.serper.dev/search"
}

func (e *SerperEngine) Name() string { return "aio" }

func (e *SerperEngine) Ask(ctx context.Context, q string, m Market) (Answer, error) {
	if e.key == "" {
		return Answer{}, errors.New("aio: SERPER_API_KEY not configured")
	}
	// Serper takes a lowercase country where the ISO standard is upper.
	gl, hl := "us", "en"
	if m.Country != "" {
		gl = strings.ToLower(m.Country)
	}
	if m.Language != "" {
		hl = m.Language
	}
	body, _ := json.Marshal(map[string]any{"q": q, "gl": gl, "hl": hl})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.endpoint(), bytes.NewReader(body))
	if err != nil {
		return Answer{}, err
	}
	req.Header.Set("X-API-KEY", e.key)
	req.Header.Set("Content-Type", "application/json")
	res, err := e.http.Do(req)
	if err != nil {
		return Answer{}, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return Answer{}, err
	}
	if res.StatusCode != 200 {
		return Answer{}, fmt.Errorf("serper: status %d", res.StatusCode)
	}
	// ponytail: field shape unverified until a key exists; adjust after first real call.
	var sr struct {
		AIOverview struct {
			TextBlocks []struct {
				Snippet string `json:"snippet"`
			} `json:"textBlocks"`
			References []struct {
				Link string `json:"link"`
			} `json:"references"`
		} `json:"aiOverview"`
	}
	if err := json.Unmarshal(raw, &sr); err != nil {
		return Answer{}, err
	}
	// An AI Overview is a search result by definition.
	a := Answer{Engine: "aio", Query: q, RanAt: time.Now().UTC(), CostUSD: 0.001, Searched: true, Model: "serper/aio"}
	var parts []string
	for _, t := range sr.AIOverview.TextBlocks {
		parts = append(parts, t.Snippet)
	}
	a.Text = strings.Join(parts, "\n")
	for _, r := range sr.AIOverview.References {
		a.CitedURLs = append(a.CitedURLs, r.Link)
	}
	return a, nil
}

func splitTrim(s string) []string {
	parts := strings.Split(s, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

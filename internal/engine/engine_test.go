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

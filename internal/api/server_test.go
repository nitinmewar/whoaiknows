package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"geo/internal/db"
	"geo/internal/engine"
	"geo/internal/rating"
	"geo/internal/score"
)

func testServer(t *testing.T) (*Server, *httptest.Server) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://geo:geo@localhost:5433/geo"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Skipf("postgres not available: %v", err)
	}
	// free_ratings is referenced by sites, so a plain TRUNCATE fails; ignoring
	// that error once leaked jobs between tests and cost an afternoon.
	if _, err := d.Exec(ctx, "TRUNCATE free_ratings, jobs, users, magic_links, stripe_events CASCADE"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	s := &Server{DB: d, Limits: db.Limits{PerEmail: 3, PerIPPerDay: 5, DailyCap: 50}, HashSalt: "test"}
	srv := httptest.NewServer(s.Handler())
	t.Cleanup(srv.Close)
	return s, srv
}

type client struct {
	t   *testing.T
	url string
	tok string
}

func newClient(t *testing.T, srv *httptest.Server) *client {
	res, err := http.Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Cookies()) != 1 || res.Cookies()[0].Name != "csrf" || res.Cookies()[0].HttpOnly {
		t.Fatalf("csrf cookie must be set and readable by the SPA: %v", res.Cookies())
	}
	if res.Header.Get("Content-Security-Policy") == "" || res.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("security headers missing")
	}
	return &client{t, srv.URL, res.Cookies()[0].Value}
}

func (c *client) post(path string, body any, withToken bool) (int, map[string]any) {
	raw, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", c.url+path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "csrf", Value: c.tok})
	if withToken {
		req.Header.Set("X-CSRF-Token", c.tok)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	var out map[string]any
	json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func (c *client) get(path string) (int, map[string]any) {
	res, err := http.Get(c.url + path)
	if err != nil {
		c.t.Fatal(err)
	}
	var out map[string]any
	json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func TestRateFlow(t *testing.T) {
	_, srv := testServer(t)
	c := newClient(t, srv)
	good := map[string]string{"domain": "Example.com", "email": "Me@Example.org"}

	if st, _ := c.post("/api/rate", good, false); st != 403 {
		t.Fatalf("missing csrf header: %d", st)
	}
	if st, out := c.post("/api/rate", map[string]string{"domain": "localhost", "email": "a@b.co"}, true); st != 422 || out["field"] != "domain" {
		t.Fatalf("bad domain: %d %v", st, out)
	}
	if st, out := c.post("/api/rate", map[string]string{"domain": "example.com", "email": "nope"}, true); st != 422 || out["field"] != "email" {
		t.Fatalf("bad email: %d %v", st, out)
	}
	st, out := c.post("/api/rate", good, true)
	slug, _ := out["slug"].(string)
	if st != 201 || !strings.HasPrefix(slug, "example-com-") || out["existing"] != false {
		t.Fatalf("good: %d %v", st, out)
	}
	if st, out2 := c.post("/api/rate", good, true); st != 201 || out2["slug"] != slug || out2["existing"] != true {
		t.Fatalf("dup domain: %d %v", st, out2)
	}
	if st, out := c.get("/api/r/" + slug); st != 200 || out["status"] != "pending" || out["rating"] != nil {
		t.Fatalf("pending: %d %v", st, out)
	}
	if st, _ := c.get("/api/r/nope"); st != 404 {
		t.Fatalf("not found: %d", st)
	}
}

func TestResultPayloadAndSPAFallback(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ctx := context.Background()
	slug, _, err := s.DB.CreateRating(ctx, "acme.com", "a@b.co", "ip", s.Limits)
	if err != nil {
		t.Fatal(err)
	}
	job, _ := s.DB.ClaimJob(ctx)
	rt := rating.Rating{Domain: "acme.com", Queries: []string{"best widgets"}, Overall: score.Breakdown{Score: 63}, CostUSD: 0.4,
		Results: []rating.Result{{Engine: "chatgpt", Query: "best widgets", Mentioned: true, Position: 2}},
		Answers: []engine.Answer{{Engine: "chatgpt", Query: "best widgets", Text: "Acme is great", CitedURLs: []string{"https://x.example/"}}}}
	raw, _ := json.Marshal(rt)
	s.DB.FinishRating(ctx, job.Payload.RatingID, raw, 0.4, "")

	st, out := c.get("/api/r/" + slug)
	if st != 200 || out["status"] != "done" {
		t.Fatalf("%d %v", st, out)
	}
	r := out["rating"].(map[string]any)
	if r["Overall"].(map[string]any)["Score"].(float64) != 63 || r["Domain"] != "acme.com" {
		t.Fatalf("rating payload: %v", r)
	}
	if r["Answers"] != nil || r["CostUSD"].(float64) != 0 {
		t.Fatalf("answers and cost must be stripped: %v %v", r["Answers"], r["CostUSD"])
	}
	if _, has := out["email"]; has {
		t.Fatal("email must never be in the public payload")
	}
	// The full report keeps answers and citations.
	st, full := c.get("/api/r/" + slug + "/full")
	fr := full["rating"].(map[string]any)
	if st != 200 || fr["Answers"] == nil || fr["Answers"].([]any)[0].(map[string]any)["text"] != "Acme is great" {
		t.Fatalf("full report: %d %v", st, fr["Answers"])
	}
	if st, _ := c.get("/api/r/nope/full"); st != 404 {
		t.Fatalf("full 404: %d", st)
	}
	// Client routes fall back to the SPA shell; API 404s stay JSON.
	res, _ := http.Get(srv.URL + "/r/" + slug)
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 || !strings.Contains(strings.ToLower(string(body)), "<!doctype html") {
		t.Fatalf("spa fallback: %d %.80q", res.StatusCode, body)
	}
	if res, _ := http.Get(srv.URL + "/api/nothing"); res.StatusCode != 404 {
		t.Fatalf("api 404: %d", res.StatusCode)
	}
}

func TestValidEmail(t *testing.T) {
	for _, bad := range []string{"", "a@b", "Name <a@b.co>", "a b@c.io", strings.Repeat("a", 250) + "@b.co"} {
		if _, ok := validEmail(bad); ok {
			t.Errorf("%q accepted", bad)
		}
	}
	if e, ok := validEmail(" Me@Example.org "); !ok || e != "me@example.org" {
		t.Errorf("got %q %v", e, ok)
	}
}

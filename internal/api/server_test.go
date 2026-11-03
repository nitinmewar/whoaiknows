package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"geo/internal/db"
	"geo/internal/engine"
	"geo/internal/mail"
	"geo/internal/rating"
	"geo/internal/score"
)

func testServer(t *testing.T) (*Server, *httptest.Server) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://geo:geo@localhost:5433/geo_test"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Skipf("postgres not available: %v", err)
	}
	// free_ratings is referenced by sites, so a plain TRUNCATE fails; ignoring
	// that error once leaked jobs between tests and cost an afternoon.
	if _, err := d.Exec(ctx, "TRUNCATE free_ratings, jobs, users, magic_links, billing_events, sites, mail_optouts CASCADE"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	// An unconfigured mailer logs instead of sending; newInbox swaps in a fake.
	s := &Server{DB: d, Mail: mail.New("", ""), Limits: db.Limits{PerEmail: 3, PerIPPerDay: 5, DailyCap: 50}, HashSalt: "test", FreeRating: true}
	srv := httptest.NewServer(s.Handler())
	t.Cleanup(srv.Close)
	return s, srv
}

type client struct {
	t    *testing.T
	url  string
	tok  string
	http *http.Client
	jar  []*http.Cookie
}

func newClient(t *testing.T, srv *httptest.Server) *client {
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	hc := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := hc.Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Cookies()) != 1 || res.Cookies()[0].Name != "csrf" || res.Cookies()[0].HttpOnly {
		t.Fatalf("csrf cookie must be set and readable by the SPA: %v", res.Cookies())
	}
	if res.Header.Get("Content-Security-Policy") == "" || res.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("security headers missing")
	}
	// The analytics SDK POSTs to this host, and a CSP nobody asserts is how the
	// blocked font CDN reached production.
	if csp := res.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "connect-src 'self' https://api.openpanel.dev;") {
		t.Fatalf("connect-src must allow the analytics host: %q", csp)
	}
	// Favicons come through /api/icon on this origin, so no third-party image
	// host belongs here: one reappearing means a browser is asking an icon
	// service about the hosts on a page again (icon.go).
	if csp := res.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "img-src 'self' data:;") {
		t.Fatalf("img-src must stay first-party: %q", csp)
	}
	u, _ := url.Parse(srv.URL)
	return &client{t: t, url: srv.URL, tok: res.Cookies()[0].Value, http: hc, jar: jar.Cookies(u)}
}

func (c *client) do(req *http.Request) (int, map[string]any) {
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	u, _ := url.Parse(c.url)
	c.jar = c.http.Jar.Cookies(u)
	// Cookies with MaxAge<0 are dropped by the jar, but the response still
	// carries them; tests assert on flags, so record what was actually sent.
	for _, ck := range res.Cookies() {
		if ck.MaxAge >= 0 {
			c.jar = append(c.jar, ck)
		}
	}
	var out map[string]any
	json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func (c *client) post(path string, body any, withToken bool) (int, map[string]any) {
	raw, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", c.url+path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	if withToken {
		req.Header.Set("X-CSRF-Token", c.tok)
	}
	return c.do(req)
}

func (c *client) put(path string, body any, withToken bool) (int, map[string]any) {
	raw, _ := json.Marshal(body)
	req, _ := http.NewRequest("PUT", c.url+path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	if withToken {
		req.Header.Set("X-CSRF-Token", c.tok)
	}
	return c.do(req)
}

// bearer sends an API token instead of a session cookie, and never a CSRF
// token: the point of the token is that neither is needed.
func (c *client) bearer(method, path, token string) (int, map[string]any) {
	req, _ := http.NewRequest(method, c.url+path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	// The CSRF token of this cookie-less client, so a write gets past the
	// CSRF gate and is judged by the token rule rather than by that gate.
	req.Header.Set("X-CSRF-Token", c.tok)
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func (c *client) del(path string, withToken bool) (int, map[string]any) {
	req, _ := http.NewRequest("DELETE", c.url+path, nil)
	if withToken {
		req.Header.Set("X-CSRF-Token", c.tok)
	}
	return c.do(req)
}

func (c *client) get(path string) (int, map[string]any) {
	req, _ := http.NewRequest("GET", c.url+path, nil)
	return c.do(req)
}

func TestRateFlow(t *testing.T) {
	s, srv := testServer(t)
	in := newInbox(t, s)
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
	if st != 201 || !strings.HasPrefix(slug, "example-com-") || out["confirm"] != true {
		t.Fatalf("good: %d %v", st, out)
	}
	// Asking again before the link is opened sends a fresh link to the same rating.
	if st, out2 := c.post("/api/rate", good, true); st != 201 || out2["slug"] != slug || out2["confirm"] != true || in.count() != 2 {
		t.Fatalf("dup domain: %d %v, emails %d", st, out2, in.count())
	}
	_, token := in.confirmLink(t)
	if st, _ := c.post("/api/rate/confirm", map[string]string{"token": token}, true); st != 200 {
		t.Fatalf("confirm: %d", st)
	}
	if st, out2 := c.post("/api/rate", good, true); st != 201 || out2["slug"] != slug || out2["existing"] != true || out2["confirm"] != nil || in.count() != 2 {
		t.Fatalf("dup of a confirmed rating: %d %v, emails %d", st, out2, in.count())
	}
	if st, out := c.get("/api/r/" + slug); st != 200 || out["status"] != "pending" || out["rating"] != nil {
		t.Fatalf("pending: %d %v", st, out)
	}
	if st, _ := c.get("/api/r/nope"); st != 404 {
		t.Fatalf("not found: %d", st)
	}
	// A stated market is checked by shape and carried to the worker.
	for _, m := range []struct{ country, lang, field string }{
		{"pl", "", "country"}, {"PL", "PL", "language"}, {"", "pl", "language"},
	} {
		body := map[string]string{"domain": "bandi.pl", "email": "m@b.co", "country": m.country, "language": m.lang}
		if st, out := c.post("/api/rate", body, true); st != 422 || out["field"] != m.field {
			t.Fatalf("market %q/%q: %d %v", m.country, m.lang, st, out)
		}
	}
	if st, out := c.post("/api/rate", map[string]string{"domain": "bandi.pl", "email": "m@b.co", "country": "PL", "language": "pl"}, true); st != 201 {
		t.Fatalf("stated market: %d %v", st, out)
	}
	_, token = in.confirmLink(t)
	if st, _ := c.post("/api/rate/confirm", map[string]string{"token": token}, true); st != 200 {
		t.Fatalf("confirm bandi.pl: %d", st)
	}
	for {
		j, err := s.DB.ClaimJob(context.Background())
		if err != nil || j == nil {
			t.Fatalf("no job for bandi.pl: %v", err)
		}
		if j.Payload.Domain == "bandi.pl" {
			if j.Payload.Country != "PL" || j.Payload.Language != "pl" {
				t.Fatalf("payload market: %+v", j.Payload)
			}
			break
		}
	}
	// The landing posts document.referrer; it is stored, cut to 300 characters.
	long := "https://news.ycombinator.com/" + strings.Repeat("a", 371)
	st, out = c.post("/api/rate", map[string]string{"domain": "ref.com", "email": "r@b.co", "referrer": long}, true)
	if st != 201 {
		t.Fatalf("with referrer: %d %v", st, out)
	}
	var ref string
	s.DB.QueryRow(context.Background(), `SELECT referrer FROM free_ratings WHERE domain = 'ref.com'`).Scan(&ref)
	if ref != long[:300] {
		t.Fatalf("referrer stored as %d chars", len(ref))
	}
}

func TestResultPayloadAndSPAFallback(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ctx := context.Background()
	slug, _, _, err := s.DB.CreateRating(ctx, db.RatingReq{Domain: "acme.com", Email: "a@b.co", IPHash: "ip"}, &s.Limits)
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
	// The full report is the paid one, so it needs a session; the gate itself
	// is covered in TestFullReportGate.
	if st, _ := c.get("/api/r/" + slug + "/full"); st != 401 {
		t.Fatalf("anonymous full report: %d", st)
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

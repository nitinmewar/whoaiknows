package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"geo/internal/auth"
	"geo/internal/db"
	"geo/internal/llm"
)

// The admin view is for the people running the service. Anyone else, signed
// in or not, gets 404, so the route's existence is never confirmed.
func TestAdminIsInvisibleToEveryoneElse(t *testing.T) {
	s, srv := testServer(t)
	s.AdminEmails = []string{"boss@whoaiknows.com"}
	ctx := context.Background()
	anon := newClient(t, srv)
	if st, _ := anon.get("/api/admin/overview"); st != 404 {
		t.Fatalf("anonymous: %d", st)
	}
	c := newClient(t, srv)
	s.DB.CreateUser(ctx, "owner@b.co", auth.HashPassword("rightpassword"))
	c.post("/api/auth/login", map[string]string{"email": "owner@b.co", "password": "rightpassword"}, true)
	if st, _ := c.get("/api/admin/overview"); st != 404 {
		t.Fatalf("a customer: %d", st)
	}
	if _, out := c.get("/api/me"); out["user"].(map[string]any)["admin"] != false {
		t.Fatalf("a customer is not told about admin: %v", out["user"])
	}
	a := newClient(t, srv)
	s.DB.CreateUser(ctx, "boss@whoaiknows.com", auth.HashPassword("rightpassword"))
	a.post("/api/auth/login", map[string]string{"email": "boss@whoaiknows.com", "password": "rightpassword"}, true)
	if st, _ := a.get("/api/admin/overview"); st != 200 {
		t.Fatalf("the admin: %d", st)
	}
	if _, out := a.get("/api/me"); out["user"].(map[string]any)["admin"] != true {
		t.Fatalf("the admin sees the nav item: %v", out["user"])
	}
}

// One JSON carries everything the morning glance needs: who is paying,
// what is stuck, what each engine cost, per user and per day, and
// OpenRouter's own meter beside our sum. Nothing here loads a full result.
func TestAdminOverviewAggregatesAcrossUsersAndEngines(t *testing.T) {
	s, srv := testServer(t)
	s.AdminEmails = []string{"boss@whoaiknows.com"}
	ctx := context.Background()

	// OpenRouter's meter, stubbed.
	meter := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/key" || r.Header.Get("Authorization") != "Bearer k" {
			w.WriteHeader(404)
			return
		}
		fmt.Fprint(w, `{"data":{"limit_remaining":42.5,"usage":77.17,"usage_daily":1.7,"usage_weekly":10,"usage_monthly":77.17}}`)
	}))
	defer meter.Close()
	s.LLM = llm.New("k", "j")
	s.LLM.BaseURL = meter.URL

	// One paying customer with three runs, and a free rating nobody claimed.
	// The rating is made first: the fixture claims the oldest job, and a
	// run's job would be older.
	c := newClient(t, srv)
	ownerWithSite(t, s, c) // owner@b.co, acme.com, one free rating at $0.40
	finishedRating(t, s, "gizmo.com", "free@b.co")
	u := mustUser(t, s, "owner@b.co")
	s.DB.Exec(ctx, `UPDATE users SET plan_status = 'active' WHERE id = $1`, u.ID)
	site, _ := s.DB.SiteByUser(ctx, u.ID)
	result := func(score int) []byte {
		raw, _ := json.Marshal(map[string]any{
			"Domain": "acme.com", "Overall": map[string]any{"Score": score, "Mentioned": 3, "Attempted": 20},
			"Answers": []map[string]any{
				{"engine": "chatgpt", "cost_usd": 0.02, "searched": true},
				{"engine": "claude", "cost_usd": 0.07, "searched": true},
				{"engine": "aio", "cost_usd": 0, "err": "no key"},
			},
		})
		return raw
	}
	r1, _ := s.DB.CreateRun(ctx, site.ID, "weekly")
	s.DB.FinishRun(ctx, r1, result(40), 0.30, "")
	backdate(t, s, site.ID)
	r2, _ := s.DB.CreateRun(ctx, site.ID, "weekly")
	s.DB.FinishRun(ctx, r2, nil, 0, "crawl: boom")
	backdate(t, s, site.ID)
	r3, _ := s.DB.CreateRun(ctx, site.ID, "manual") // pending
	_ = r3
	// The worker would have finished every job but the pending run's.
	s.DB.Exec(ctx, `UPDATE jobs SET done_at = now() WHERE kind = 'free_rating' OR payload->>'run_id' IN ($1, $2)`, fmt.Sprint(r1), fmt.Sprint(r2))
	s.DB.RecordBillingEvent(ctx, "evt_1", "subscription.active")

	a := newClient(t, srv)
	s.DB.CreateUser(ctx, "boss@whoaiknows.com", auth.HashPassword("rightpassword"))
	a.post("/api/auth/login", map[string]string{"email": "boss@whoaiknows.com", "password": "rightpassword"}, true)
	st, out := a.get("/api/admin/overview?days=30")
	if st != 200 {
		t.Fatalf("overview: %d %v", st, out)
	}

	now := out["now"].(map[string]any)
	if now["paying"].(float64) != 1 || now["sites"].(float64) != 1 || now["pending_jobs"].(float64) != 1 ||
		now["failed_runs_24h"].(float64) != 1 || now["free_today"].(float64) != 2 || now["free_cap"].(float64) != 50 {
		t.Fatalf("now: %v", now)
	}
	if m := now["openrouter"].(map[string]any); m["limit_remaining"].(float64) != 42.5 || m["usage_monthly"].(float64) != 77.17 {
		t.Fatalf("the meter: %v", now["openrouter"])
	}
	// Our own sum for the month, beside the meter: $0.30 + $0.40 + $0.40.
	if got := now["spent_month"].(float64); got < 1.09 || got > 1.11 {
		t.Fatalf("spent_month: %v", got)
	}

	// Per engine over the period: the run's answers, and the free ratings
	// (which the fixture stores with no answers, so only llm).
	engines := out["engines"].([]any)
	byName := map[string]map[string]any{}
	for _, e := range engines {
		e := e.(map[string]any)
		byName[e["engine"].(string)] = e
	}
	if byName["claude"]["usd"].(float64) != 0.07 || byName["claude"]["ok"].(float64) != 1 || byName["aio"]["missing"].(float64) != 1 {
		t.Fatalf("engines: %v", engines)
	}
	if llmRow := byName["llm"]; llmRow["usd"].(float64) < 1.0 {
		t.Fatalf("llm carries the judge and writer spend of every run and rating: %v", llmRow)
	}

	// Per day: one day, engine lines split tracked and free.
	spend := out["spend"].([]any)
	if len(spend) == 0 {
		t.Fatalf("spend: %v", out["spend"])
	}
	day := spend[len(spend)-1].(map[string]any)
	if day["tracked"].(map[string]any)["claude"].(float64) != 0.07 || day["free"].(map[string]any)["llm"].(float64) < 0.79 {
		t.Fatalf("day: %v", day)
	}

	// Per user, sorted by spend in the period: the paying customer first.
	users := out["users"].([]any)
	first := users[0].(map[string]any)
	if first["email"] != "owner@b.co" || first["plan"] != "active" || first["domain"] != "acme.com" ||
		first["runs"].(float64) != 3 || first["spend"].(float64) < 0.69 || first["last_score"].(float64) != 40 {
		t.Fatalf("first user: %v", first)
	}
	if len(users) != 2 {
		t.Fatalf("every account is a row, the admin too: %v", users)
	}

	// Recent runs across sites, newest first, with the raw error for the admin.
	runs := out["runs"].([]any)
	if len(runs) != 3 || runs[0].(map[string]any)["status"] != "pending" || runs[1].(map[string]any)["error"] != "crawl: boom" {
		t.Fatalf("runs: %v", runs)
	}
	free := out["free"].(map[string]any)
	if free["count"].(float64) != 2 || free["claimed"].(float64) != 1 {
		t.Fatalf("free ratings and how many became sites: %v", free)
	}
	if b := out["billing"].([]any); len(b) != 1 || b[0].(map[string]any)["type"] != "subscription.active" {
		t.Fatalf("billing: %v", out["billing"])
	}

	// days is clamped; the meter failing is a null, not a 500.
	if st, out := a.get("/api/admin/overview?days=900"); st != 200 || out["days"].(float64) != 90 {
		t.Fatalf("clamp: %d %v", st, out["days"])
	}
	s.LLM.BaseURL = "http://127.0.0.1:1"
	if st, out := a.get("/api/admin/overview"); st != 200 || out["now"].(map[string]any)["openrouter"] != nil {
		t.Fatalf("meter down: %d %v", st, out["now"])
	}
}

// The owner rates a lead's domain from the admin page: no limits, the
// owner's email on the row, no lead mail, and the same link on a second ask.
func TestAdminRateADomain(t *testing.T) {
	s, srv := testServer(t)
	s.AdminEmails = []string{"boss@whoaiknows.com"}
	s.Limits = db.Limits{PerEmail: 1, PerIPPerDay: 1, DailyCap: 1}
	ctx := context.Background()
	c := newClient(t, srv)
	s.DB.CreateUser(ctx, "owner@b.co", auth.HashPassword("rightpassword"))
	c.post("/api/auth/login", map[string]string{"email": "owner@b.co", "password": "rightpassword"}, true)
	if st, _ := c.post("/api/admin/rate", map[string]string{"domain": "lead.com"}, true); st != 404 {
		t.Fatalf("a customer: %d", st)
	}
	a := newClient(t, srv)
	s.DB.CreateUser(ctx, "boss@whoaiknows.com", auth.HashPassword("rightpassword"))
	a.post("/api/auth/login", map[string]string{"email": "boss@whoaiknows.com", "password": "rightpassword"}, true)
	if st, _ := a.post("/api/admin/rate", map[string]string{"domain": "lead.com"}, false); st != 403 {
		t.Fatalf("no csrf: %d", st)
	}
	if st, out := a.post("/api/admin/rate", map[string]string{"domain": "lead.com", "country": "pl"}, true); st != 422 || out["field"] != "country" {
		t.Fatalf("bad market: %d %v", st, out)
	}
	if st, out := a.post("/api/admin/rate", map[string]string{"domain": "localhost"}, true); st != 422 || out["field"] != "domain" {
		t.Fatalf("bad domain: %d %v", st, out)
	}
	var slug string
	for _, d := range []string{"lead.com", "two.com", "three.com", "four.com"} {
		st, out := a.post("/api/admin/rate", map[string]string{"domain": d, "country": "PL", "language": "pl"}, true)
		if st != 201 || out["existing"] != false {
			t.Fatalf("%s: %d %v", d, st, out)
		}
		if d == "lead.com" {
			slug, _ = out["slug"].(string)
		}
	}
	row, err := s.DB.Rating(ctx, slug)
	if err != nil || row.Email != "boss@whoaiknows.com" || row.Source != "outreach" {
		t.Fatalf("row: %+v %v", row, err)
	}
	if st, out := a.post("/api/admin/rate", map[string]string{"domain": "lead.com"}, true); st != 201 || out["slug"] != slug || out["existing"] != true {
		t.Fatalf("again: %d %v", st, out)
	}
}

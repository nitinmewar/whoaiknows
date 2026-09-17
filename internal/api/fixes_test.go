package api

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"geo/internal/auth"
	"geo/internal/rating"
	"geo/internal/score"
)

// backdate moves a site's runs one day into the past, so a test can build
// several days of history without waiting for the one-run-a-day rule.
func backdate(t *testing.T, s *Server, siteID int64) {
	t.Helper()
	if _, err := s.DB.Exec(context.Background(), `UPDATE runs SET created_at = created_at - interval '1 day' WHERE site_id = $1`, siteID); err != nil {
		t.Fatal(err)
	}
}

func runWith(t *testing.T, s *Server, siteID int64, r rating.Rating) {
	t.Helper()
	ctx := context.Background()
	backdate(t, s, siteID)
	id, err := s.DB.CreateRun(ctx, siteID, "weekly")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(r)
	if err := s.DB.FinishRun(ctx, id, raw, 1, ""); err != nil {
		t.Fatal(err)
	}
}

func named(q string, yes bool) rating.Result {
	return rating.Result{Engine: "chatgpt", Query: q, Mentioned: yes}
}

// Marking a fix done freezes what the numbers looked like then, so later runs
// can show whether the work moved them. Without this the customer has no
// reason to believe any of it worked.
func TestFixesDoneKeepTheirBaselineAndShowTheMove(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ctx := context.Background()
	slug := finishedRating(t, s, "acme.com", "owner@b.co")
	s.DB.CreateUser(ctx, "owner@b.co", auth.HashPassword("rightpassword"))
	c.post("/api/auth/login", map[string]string{"email": "owner@b.co", "password": "rightpassword"}, true)
	c.post("/api/site", map[string]string{"slug": slug}, true)
	site, _ := s.DB.SiteByUser(ctx, mustUser(t, s, "owner@b.co").ID)

	before := rating.Rating{
		Overall: score.Breakdown{Score: 26, Mentioned: 2, Attempted: 8},
		Fixes:   []rating.Fix{{ID: 1, Key: "faq", Category: "content", Queries: []string{"q1", "q2"}}},
		Results: []rating.Result{named("q1", false), named("q2", false)},
	}
	runWith(t, s, site.ID, before)

	if st, out := c.post("/api/site/fixes/done", map[string]string{"key": "nonesuch"}, true); st != 422 || out["field"] != "key" {
		t.Fatalf("a fix that is not in the run: %d %v", st, out)
	}
	// A rating from before fixes had keys carries none; an empty key must not
	// match all of them and pin one baseline to every fix in the run.
	if st, _ := c.post("/api/site/fixes/done", map[string]string{"key": ""}, true); st != 422 {
		t.Fatalf("empty key: %d", st)
	}
	st, out := c.post("/api/site/fixes/done", map[string]string{"key": "faq"}, true)
	fixes, _ := out["fixes"].([]any)
	if st != 200 || len(fixes) != 1 {
		t.Fatalf("mark done: %d %v", st, out)
	}
	base, _ := fixes[0].(map[string]any)["baseline"].(map[string]any)
	if base["named"].(float64) != 0 || base["score"].(float64) != 26 || len(base["queries"].([]any)) != 2 {
		t.Fatalf("baseline: %v", base)
	}

	// A later run names both prompts. The baseline stays where it was; the
	// move is the difference.
	after := before
	after.Overall = score.Breakdown{Score: 41, Mentioned: 6, Attempted: 8}
	after.Results = []rating.Result{named("q1", true), named("q2", true)}
	runWith(t, s, site.ID, after)

	_, out = c.get("/api/site/fixes")
	fixes, _ = out["fixes"].([]any)
	row, _ := fixes[0].(map[string]any)
	base, _ = row["baseline"].(map[string]any)
	now, _ := row["now"].(map[string]any)
	if base["named"].(float64) != 0 || base["score"].(float64) != 26 {
		t.Fatalf("the baseline must not move: %v", base)
	}
	if now["named"].(float64) != 2 || now["score"].(float64) != 41 {
		t.Fatalf("now: %v", now)
	}

	// Pressing the button again is not a way to reset the comparison.
	c.post("/api/site/fixes/done", map[string]string{"key": "faq"}, true)
	_, out = c.get("/api/site/fixes")
	fixes, _ = out["fixes"].([]any)
	base, _ = fixes[0].(map[string]any)["baseline"].(map[string]any)
	if base["score"].(float64) != 26 {
		t.Fatalf("re-marking must keep the first baseline: %v", base)
	}

	req, _ := http.NewRequest("DELETE", c.url+"/api/site/fixes/done/faq", nil)
	req.Header.Set("X-CSRF-Token", c.tok)
	st, out = c.do(req)
	fixes, _ = out["fixes"].([]any)
	if st != 200 || len(fixes) != 0 {
		t.Fatalf("unmark: %d %v", st, out)
	}
	// Another account cannot mark or read anything of this site's.
	other := signedIn(t, s, srv, "stranger@b.co")
	if st, _ := other.post("/api/site/fixes/done", map[string]string{"key": "faq"}, true); st != 404 {
		t.Fatalf("stranger: %d", st)
	}
}

package api

import (
	"context"
	"encoding/json"
	"testing"

	"geo/internal/auth"
	"geo/internal/rating"
)

// The result poll carries the live snapshot while the run is pending and
// drops it once the rating is there; the account that started the run sees
// it on offer before it finishes.
func TestResultCarriesProgressWhilePending(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ctx := context.Background()
	in := newInbox(t, s)
	_, out := c.post("/api/rate", map[string]string{"domain": "acme.com", "email": "a@b.co"}, true)
	slug, _ := out["slug"].(string)
	_, token := in.confirmLink(t)
	c.post("/api/rate/confirm", map[string]string{"token": token}, true)
	job, _ := s.DB.ClaimJob(ctx)

	if _, out := c.get("/api/r/" + slug); out["status"] != "pending" || out["progress"] != nil {
		t.Fatalf("before the worker writes anything: %v", out)
	}
	p, _ := json.Marshal(rating.Progress{Stage: "engines", Name: "Acme", Queries: []string{"best widgets"},
		Answers: []rating.Cell{{Engine: "chatgpt", Query: "best widgets", Mentioned: true}}})
	if err := s.DB.SetProgress(ctx, job.Payload.RatingID, p); err != nil {
		t.Fatal(err)
	}
	_, out = c.get("/api/r/" + slug)
	prog, _ := out["progress"].(map[string]any)
	answers, _ := prog["answers"].([]any)
	if out["status"] != "pending" || prog["stage"] != "engines" || prog["name"] != "Acme" || len(answers) != 1 {
		t.Fatalf("progress: %v", out)
	}

	s.DB.CreateUser(ctx, "a@b.co", auth.HashPassword("rightpassword"))
	c.post("/api/auth/login", map[string]string{"email": "a@b.co", "password": "rightpassword"}, true)
	_, me := c.get("/api/me")
	claimable, _ := me["claimable"].(map[string]any)
	if claimable == nil || claimable["slug"] != slug || claimable["status"] != "pending" {
		t.Fatalf("the account sees the run it started: %v", me)
	}

	raw, _ := json.Marshal(rating.Rating{Domain: "acme.com"})
	s.DB.FinishRating(ctx, job.Payload.RatingID, raw, 0.4, "")
	if _, out := c.get("/api/r/" + slug); out["status"] != "done" || out["progress"] != nil || out["rating"] == nil {
		t.Fatalf("finished: %v", out)
	}
}

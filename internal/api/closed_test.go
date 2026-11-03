package api

import "testing"

// The public free rating is closed (spec/40 §5): both halves of the flow
// answer 410 with the same sentence, and nothing is written, so a visitor
// holding an old confirmation link cannot start a run either.
func TestTheFreeRatingIsClosed(t *testing.T) {
	s, srv := testServer(t)
	s.FreeRating = false
	c := newClient(t, srv)
	want := "The free rating has closed. Plans start at $29 a month."
	if st, out := c.post("/api/rate", map[string]string{"domain": "acme.com", "email": "a@b.co"}, true); st != 410 || out["error"] != want {
		t.Fatalf("rate: %d %v", st, out)
	}
	if st, out := c.post("/api/rate/confirm", map[string]string{"token": "anything"}, true); st != 410 || out["error"] != want {
		t.Fatalf("confirm: %d %v", st, out)
	}
	if n := jobs(t, s); n != 0 {
		t.Fatalf("closed rating queued %d jobs", n)
	}
}

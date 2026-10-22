package api

import (
	"context"
	"regexp"
	"strings"
	"testing"
)

var confirmRe = regexp.MustCompile(`/r/([a-z0-9-]+)\?confirm=([A-Za-z0-9_-]+)`)

// confirmLink returns the slug and token from the last email.
func (in *inbox) confirmLink(t *testing.T) (slug, token string) {
	t.Helper()
	in.mu.Lock()
	defer in.mu.Unlock()
	if len(in.sent) == 0 {
		t.Fatal("no email sent")
	}
	text, _ := in.sent[len(in.sent)-1]["text"].(string)
	m := confirmRe.FindStringSubmatch(text)
	if m == nil {
		t.Fatalf("no confirm link in the email: %q", text)
	}
	return m[1], m[2]
}

func jobs(t *testing.T, s *Server) int {
	t.Helper()
	var n int
	if err := s.DB.QueryRow(context.Background(), "SELECT count(*) FROM jobs").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// spec/38: the form mails a link, and only opening it starts the rating.
func TestRateMailsALinkThatStartsTheRating(t *testing.T) {
	s, srv := testServer(t)
	in := newInbox(t, s)
	s.BaseURL = "https://wk.test"
	c := newClient(t, srv)

	st, out := c.post("/api/rate", map[string]string{"domain": "acme.com", "email": "a@b.co"}, true)
	slug, _ := out["slug"].(string)
	if st != 201 || slug == "" || out["confirm"] != true {
		t.Fatalf("rate: %d %v", st, out)
	}
	if in.count() != 1 || jobs(t, s) != 0 {
		t.Fatalf("emails %d, jobs %d", in.count(), jobs(t, s))
	}
	if subj := in.sent[0]["subject"]; subj != "Start your AI rating for acme.com" {
		t.Fatalf("subject %q", subj)
	}
	if text, _ := in.sent[0]["text"].(string); !strings.Contains(text, "https://wk.test/r/"+slug+"?confirm=") {
		t.Fatalf("link: %q", text)
	}
	linkSlug, token := in.confirmLink(t)
	if linkSlug != slug {
		t.Fatalf("link slug %s, want %s", linkSlug, slug)
	}

	// Before the link is opened the public row says so and nothing more.
	if st, out := c.get("/api/r/" + slug); st != 200 || out["status"] != "unconfirmed" || out["rating"] != nil || out["progress"] != nil {
		t.Fatalf("unconfirmed: %d %v", st, out)
	}

	if st, _ := c.post("/api/rate/confirm", map[string]string{"token": token}, false); st != 403 {
		t.Fatalf("confirm without csrf: %d", st)
	}
	if st, out := c.post("/api/rate/confirm", map[string]string{"token": token}, true); st != 200 || out["slug"] != slug {
		t.Fatalf("confirm: %d %v", st, out)
	}
	if _, out := c.get("/api/r/" + slug); out["status"] != "pending" || jobs(t, s) != 1 {
		t.Fatalf("after confirm: %v, jobs %d", out, jobs(t, s))
	}
	// A second click lands on the same rating and spends nothing.
	if st, out := c.post("/api/rate/confirm", map[string]string{"token": token}, true); st != 200 || out["slug"] != slug || jobs(t, s) != 1 {
		t.Fatalf("second click: %d %v, jobs %d", st, out, jobs(t, s))
	}
	if st, out := c.post("/api/rate/confirm", map[string]string{"token": "nope"}, true); st != 410 || out["error"] != "That link has expired. Enter your website again for a new one." {
		t.Fatalf("bad token: %d %v", st, out)
	}

	// Over the daily cap the link is refused and the row waits.
	s.Limits.DailyCap = 1
	if st, out := c.post("/api/rate", map[string]string{"domain": "other.com", "email": "c@d.co"}, true); st != 201 || out["confirm"] != true {
		t.Fatalf("second rate: %d %v", st, out)
	}
	_, token2 := in.confirmLink(t)
	if st, out := c.post("/api/rate/confirm", map[string]string{"token": token2}, true); st != 429 || out["error"] == nil {
		t.Fatalf("over the cap: %d %v", st, out)
	}
	if jobs(t, s) != 1 {
		t.Fatalf("jobs %d after a capped confirm", jobs(t, s))
	}
}

// A resubmit the mail limiter refuses must leave the link already in the
// inbox working: rotating the token first and refusing after killed it.
func TestARefusedResubmitKeepsTheLinkInTheInbox(t *testing.T) {
	s, srv := testServer(t)
	in := newInbox(t, s)
	c := newClient(t, srv)
	req := map[string]string{"domain": "acme.com", "email": "a@b.co"}
	for i := range 3 {
		if st, out := c.post("/api/rate", req, true); st != 201 {
			t.Fatalf("submit %d: %d %v", i, st, out)
		}
	}
	_, token := in.confirmLink(t)
	if st, _ := c.post("/api/rate", req, true); st != 429 {
		t.Fatalf("fourth submit in the window: %d", st)
	}
	if st, out := c.post("/api/rate/confirm", map[string]string{"token": token}, true); st != 200 {
		t.Fatalf("the last mailed link stopped working: %d %v", st, out)
	}
}

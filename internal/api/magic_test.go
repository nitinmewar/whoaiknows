package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"geo/internal/mail"
)

// inbox is a fake Resend that captures what would have been sent.
type inbox struct {
	mu   sync.Mutex
	sent []map[string]any
	srv  *httptest.Server
}

func newInbox(t *testing.T, s *Server) *inbox {
	in := &inbox{}
	in.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		json.Unmarshal(raw, &body)
		in.mu.Lock()
		in.sent = append(in.sent, body)
		in.mu.Unlock()
		w.Write([]byte(`{"id":"1"}`))
	}))
	t.Cleanup(in.srv.Close)
	s.Mail = mail.New("re_test", "Who AI Knows <hello@whoaiknows.com>")
	s.Mail.BaseURL = in.srv.URL
	return in
}

var linkRe = regexp.MustCompile(`/auth/magic\?token=([A-Za-z0-9_-]+)`)

// token returns the token from the last email, or "" if nothing was sent.
func (in *inbox) token(t *testing.T) string {
	in.mu.Lock()
	defer in.mu.Unlock()
	if len(in.sent) == 0 {
		return ""
	}
	text, _ := in.sent[len(in.sent)-1]["text"].(string)
	m := linkRe.FindStringSubmatch(text)
	if m == nil {
		t.Fatalf("no sign-in link in the email: %q", text)
	}
	return m[1]
}

func (in *inbox) count() int {
	in.mu.Lock()
	defer in.mu.Unlock()
	return len(in.sent)
}

func TestMagicLinkSignsInAndCreatesTheAccount(t *testing.T) {
	s, srv := testServer(t)
	in := newInbox(t, s)
	c := newClient(t, srv)

	st, _ := c.post("/api/auth/magic", map[string]string{"email": "New@Example.org", "next": "/app?claim=abc"}, true)
	if st != 200 {
		t.Fatalf("request: %d", st)
	}
	if in.count() != 1 {
		t.Fatalf("emails sent: %d", in.count())
	}
	if to, _ := in.sent[0]["to"].([]any); to[0] != "new@example.org" {
		t.Fatalf("sent to %v", in.sent[0]["to"])
	}
	// No account exists yet: the link both signs up and signs in.
	if _, err := s.DB.UserByEmail(context.Background(), "new@example.org"); err == nil {
		t.Fatal("the account must not exist before the link is used")
	}

	token := in.token(t)
	st, out := c.post("/api/auth/magic/verify", map[string]string{"token": token}, true)
	if st != 200 || out["next"] != "/app?claim=abc" {
		t.Fatalf("verify: %d %v", st, out)
	}
	u, err := s.DB.UserByEmail(context.Background(), "new@example.org")
	if err != nil || u.PasswordHash != "" {
		t.Fatalf("account created without a password: %+v %v", u, err)
	}
	if st, out := c.get("/api/me"); st != 200 || out["user"].(map[string]any)["email"] != "new@example.org" {
		t.Fatalf("signed in: %d %v", st, out)
	}
	// A link works once.
	if st, _ := c.post("/api/auth/magic/verify", map[string]string{"token": token}, true); st != 401 {
		t.Fatalf("reused link: %d", st)
	}
	if st, _ := c.post("/api/auth/magic/verify", map[string]string{"token": "made-up"}, true); st != 401 {
		t.Fatalf("unknown token: %d", st)
	}
}

func TestMagicLinkDoesNotRevealWhoHasAnAccount(t *testing.T) {
	s, srv := testServer(t)
	in := newInbox(t, s)
	c := newClient(t, srv)
	s.DB.CreateUser(context.Background(), "known@b.co", "hash")

	for _, email := range []string{"known@b.co", "stranger@b.co"} {
		if st, out := c.post("/api/auth/magic", map[string]string{"email": email}, true); st != 200 || len(out) != 0 {
			t.Fatalf("%s: %d %v", email, st, out)
		}
	}
	if in.count() != 2 {
		t.Fatalf("both addresses should receive a link, sent %d", in.count())
	}
	// An invalid address is the one case that answers differently.
	if st, out := c.post("/api/auth/magic", map[string]string{"email": "nope"}, true); st != 422 || out["field"] != "email" {
		t.Fatalf("invalid address: %d %v", st, out)
	}
}

func TestMagicLinkRateLimitAndRedirectSafety(t *testing.T) {
	s, srv := testServer(t)
	in := newInbox(t, s)
	c := newClient(t, srv)

	for i := 0; i < 3; i++ {
		if st, _ := c.post("/api/auth/magic", map[string]string{"email": "a@b.co"}, true); st != 200 {
			t.Fatalf("attempt %d: %d", i+1, st)
		}
	}
	if st, _ := c.post("/api/auth/magic", map[string]string{"email": "a@b.co"}, true); st != 429 {
		t.Fatal("the fourth link in 15 minutes must be refused")
	}
	if in.count() != 3 {
		t.Fatalf("a refused request must not send mail: %d", in.count())
	}

	// An open redirect would let the link land on somebody else's site. A fresh
	// address each time, since three links per address is the limit above.
	for i, next := range []string{"https://evil.example/x", "//evil.example", "app", ""} {
		c2 := newClient(t, srv)
		email := fmt.Sprintf("redirect%d@b.co", i)
		if st, _ := c2.post("/api/auth/magic", map[string]string{"email": email, "next": next}, true); st != 200 {
			t.Fatalf("next %q: %d", next, st)
		}
		st, out := c2.post("/api/auth/magic/verify", map[string]string{"token": in.token(t)}, true)
		if st != 200 || out["next"] != "/app" {
			t.Fatalf("next %q must fall back to /app, got %d %v", next, st, out)
		}
	}
}

func TestMagicLinkEmailContainsTheAbsoluteURL(t *testing.T) {
	s, srv := testServer(t)
	s.BaseURL = "https://whoaiknows.com"
	in := newInbox(t, s)
	c := newClient(t, srv)

	c.post("/api/auth/magic", map[string]string{"email": "a@b.co"}, true)
	text, _ := in.sent[0]["text"].(string)
	if !strings.Contains(text, "https://whoaiknows.com/auth/magic?token=") {
		t.Fatalf("email must carry an absolute link: %q", text)
	}
	if subject, _ := in.sent[0]["subject"].(string); subject == "" {
		t.Fatal("email needs a subject")
	}
}

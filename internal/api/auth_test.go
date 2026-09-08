package api

import (
	"context"
	"net/http"
	"testing"

	"geo/internal/auth"
)

func TestSignupCreatesAnAccountAndSession(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)

	if st, out := c.post("/api/auth/signup", map[string]string{"email": "not-an-email", "password": "longenough"}, true); st != 422 || out["field"] != "email" {
		t.Fatalf("bad email: %d %v", st, out)
	}
	if st, out := c.post("/api/auth/signup", map[string]string{"email": "a@b.co", "password": "short"}, true); st != 422 || out["field"] != "password" {
		t.Fatalf("short password: %d %v", st, out)
	}
	if st, _ := c.post("/api/auth/signup", map[string]string{"email": "a@b.co", "password": "longenough"}, false); st != 403 {
		t.Fatalf("signup without the CSRF header must be refused: %d", st)
	}

	st, _ := c.post("/api/auth/signup", map[string]string{"email": "A@B.co ", "password": "longenough"}, true)
	if st != 201 {
		t.Fatalf("signup: %d", st)
	}
	// The session cookie must not be readable by scripts.
	var sid *http.Cookie
	for _, ck := range c.jar {
		if ck.Name == sessionCookie {
			sid = ck
		}
	}
	if sid == nil || !sid.HttpOnly || sid.Value == "" {
		t.Fatalf("session cookie: %+v", sid)
	}
	// The email is normalized on the way in.
	u, err := s.DB.UserByEmail(context.Background(), "a@b.co")
	if err != nil || u.PasswordHash == "" {
		t.Fatalf("stored user: %+v %v", u, err)
	}
	if u.PasswordHash == "longenough" {
		t.Fatal("the password must be hashed")
	}
	if st, out := c.get("/api/me"); st != 200 || out["user"].(map[string]any)["email"] != "a@b.co" {
		t.Fatalf("me: %d %v", st, out)
	}
	if st, out := c.post("/api/auth/signup", map[string]string{"email": "a@b.co", "password": "longenough"}, true); st != 409 || out["field"] != "email" {
		t.Fatalf("duplicate signup: %d %v", st, out)
	}
}

func TestLoginLogoutAndPassword(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	s.DB.CreateUser(context.Background(), "a@b.co", auth.HashPassword("rightpassword"))

	if st, _ := c.get("/api/me"); st != 401 {
		t.Fatalf("anonymous me: %d", st)
	}
	for _, bad := range []map[string]string{
		{"email": "a@b.co", "password": "wrongpassword"},
		{"email": "nobody@b.co", "password": "rightpassword"},
	} {
		st, out := c.post("/api/auth/login", bad, true)
		if st != 401 || out["error"] != "Wrong email or password." {
			t.Fatalf("%v: %d %v", bad, st, out)
		}
	}
	if st, _ := c.post("/api/auth/login", map[string]string{"email": "a@b.co", "password": "rightpassword"}, true); st != 200 {
		t.Fatalf("login: %d", st)
	}
	if st, out := c.get("/api/me"); st != 200 || out["user"].(map[string]any)["has_password"] != true {
		t.Fatalf("me after login: %d %v", st, out)
	}

	if st, _ := c.post("/api/auth/password", map[string]string{"password": "brandnewpassword"}, true); st != 204 {
		t.Fatalf("set password: %d", st)
	}
	if st, _ := c.post("/api/auth/logout", map[string]string{}, true); st != 204 {
		t.Fatalf("logout: %d", st)
	}
	if st, _ := c.get("/api/me"); st != 401 {
		t.Fatalf("me after logout: %d", st)
	}
	// The old password is gone and the new one works.
	if st, _ := c.post("/api/auth/login", map[string]string{"email": "a@b.co", "password": "rightpassword"}, true); st != 401 {
		t.Fatalf("old password must stop working: %d", st)
	}
	if st, _ := c.post("/api/auth/login", map[string]string{"email": "a@b.co", "password": "brandnewpassword"}, true); st != 200 {
		t.Fatalf("new password: %d", st)
	}
}

func TestLoginIsRateLimitedPerEmail(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	s.DB.CreateUser(context.Background(), "a@b.co", auth.HashPassword("rightpassword"))

	for i := 0; i < 5; i++ {
		if st, _ := c.post("/api/auth/login", map[string]string{"email": "a@b.co", "password": "guess"}, true); st != 401 {
			t.Fatalf("attempt %d: %d", i+1, st)
		}
	}
	// The sixth attempt is refused even though the password is now correct.
	if st, _ := c.post("/api/auth/login", map[string]string{"email": "a@b.co", "password": "rightpassword"}, true); st != 429 {
		t.Fatalf("want 429 after five failures, got %d", st)
	}
	// A different account is unaffected by that address being under attack.
	s.DB.CreateUser(context.Background(), "other@b.co", auth.HashPassword("rightpassword"))
	if st, _ := c.post("/api/auth/login", map[string]string{"email": "other@b.co", "password": "rightpassword"}, true); st != 200 {
		t.Fatalf("other account: %d", st)
	}
}

func TestSessionsWithoutAPasswordAreRejected(t *testing.T) {
	// A magic-link user has no password; login must never accept an empty one.
	s, srv := testServer(t)
	c := newClient(t, srv)
	s.DB.EnsureUser(context.Background(), "magic@b.co")
	for _, pw := range []string{"", "anything"} {
		if st, _ := c.post("/api/auth/login", map[string]string{"email": "magic@b.co", "password": pw}, true); st != 401 {
			t.Fatalf("password %q against a passwordless account: %d", pw, st)
		}
	}
}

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

// The read-only API token is withdrawn: the product does not sell an API to
// businesses or to the public (author's decision, 2026-09-21). This is the
// removal pinned, because a credential surface is the kind of thing that
// comes back by accident — a handler restored from a branch, a middleware
// copied from another service — and an unreachable one is worse than a
// documented one.
//
// What it pins is not "the route 404s" but "the Authorization header is read
// nowhere": the bug the old bearer path actually shipped was that `s.admin`
// called `s.user`, which fell through to the token on a GET, so an admin's
// own export token returned every customer's email, plan and spend. The admin
// route is in the list below for that reason.
func TestThereIsNoAPITokenAndBearerOpensNothing(t *testing.T) {
	s, srv := testServer(t)
	s.AdminEmails = []string{"boss@whoaiknows.com"}
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	ctx := context.Background()
	u := mustUser(t, s, "owner@b.co")
	s.DB.Exec(ctx, `UPDATE users SET plan_status = 'active' WHERE id = $1`, u.ID)

	// Minting is gone: /api/token now answers exactly what any path with no
	// handler answers. That is 405 and not 404, because the SPA's `GET /`
	// pattern matches every path and ServeMux reports a method mismatch
	// before a miss — so the comparison is against a path that certainly
	// does not exist, rather than against a number.
	gone, _ := c.post("/api/nosuchthing", nil, true)
	for _, call := range []struct {
		what string
		do   func() (int, map[string]any)
	}{
		{"POST /api/token", func() (int, map[string]any) { return c.post("/api/token", nil, true) }},
		{"DELETE /api/token", func() (int, map[string]any) { return c.del("/api/token", true) }},
	} {
		st, out := call.do()
		if st != gone {
			t.Fatalf("%s answered %d; a route that does not exist answers %d", call.what, st, gone)
		}
		if out["token"] != nil {
			t.Fatalf("%s returned a token: %v", call.what, out)
		}
	}
	// And the account view no longer carries the flag the page read.
	if _, out := c.get("/api/me"); out["user"].(map[string]any)["has_api_token"] != nil {
		t.Fatalf("has_api_token must not be sent: %v", out["user"])
	}

	// A bearer header on a cookie-less client is anonymous everywhere — on
	// the account's own reads, and on the admin view that a token once
	// opened. Any value: there is no longer a store to check it against, so
	// the only correct answer is "this header is not a credential".
	bare := newClient(t, srv)
	for _, path := range []string{"/api/me", "/api/site/latest", "/api/site/history.csv", "/api/admin/overview"} {
		if st, _ := bare.bearer("GET", path, "wak_anything"); st == 200 {
			t.Fatalf("GET %s answered 200 to a bearer token", path)
		}
	}
}

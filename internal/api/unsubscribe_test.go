package api

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"geo/internal/mail"
)

// The link in a lead mail opts out exactly the address it was made for, and
// a guessed or altered link does nothing.
func TestUnsubscribeNeedsTheRightToken(t *testing.T) {
	s, srv := testServer(t)
	s.HashSalt = "salt"
	c := newClient(t, srv)
	ctx := context.Background()
	get := func(path string) (int, string) {
		res, err := c.http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		raw, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(raw)
	}
	optedOut := func() int {
		var n int
		s.DB.QueryRow(ctx, "SELECT count(*) FROM mail_optouts WHERE email = 'lead@x.co'").Scan(&n)
		return n
	}

	if st, _ := get("/unsubscribe?e=lead%40x.co&t=wrong"); st != 400 || optedOut() != 0 {
		t.Fatalf("a wrong token must opt nobody out: %d %d", st, optedOut())
	}
	other := mail.UnsubscribeToken("salt", "other@x.co")
	if st, _ := get("/unsubscribe?e=lead%40x.co&t=" + other); st != 400 || optedOut() != 0 {
		t.Fatalf("another address's token must not open this one: %d", st)
	}

	link := strings.TrimPrefix(mail.UnsubscribeURL(srv.URL, "salt", "lead@x.co"), srv.URL)
	st, body := get(link)
	if st != 200 || !strings.Contains(body, "lead@x.co") || optedOut() != 1 {
		t.Fatalf("the right link opts out and says so: %d %q %d", st, body, optedOut())
	}
	if st, _ := get(link); st != 200 || optedOut() != 1 {
		t.Fatalf("clicking twice is fine: %d %d", st, optedOut())
	}
}

// RFC 8058 one-click: a mail provider POSTs the List-Unsubscribe URL with no
// cookie and no CSRF token. The HMAC token is the authorization there, so
// that one method and path skips the CSRF gate; nothing else does.
func TestOneClickUnsubscribeNeedsNoCookieButTheRightToken(t *testing.T) {
	s, srv := testServer(t)
	s.HashSalt = "salt"
	ctx := context.Background()
	post := func(path string) int {
		res, err := http.Post(srv.URL+path, "application/x-www-form-urlencoded", strings.NewReader("List-Unsubscribe=One-Click"))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	optedOut := func() int {
		var n int
		s.DB.QueryRow(ctx, "SELECT count(*) FROM mail_optouts WHERE email = 'lead@x.co'").Scan(&n)
		return n
	}

	if st := post("/unsubscribe?e=lead%40x.co&t=wrong"); st != 400 || optedOut() != 0 {
		t.Fatalf("a wrong token opts nobody out: %d %d", st, optedOut())
	}
	if st := post("/unsubscribe?e=lead%40x.co"); st != 400 || optedOut() != 0 {
		t.Fatalf("a missing token opts nobody out: %d %d", st, optedOut())
	}
	link := strings.TrimPrefix(mail.UnsubscribeURL(srv.URL, "salt", "lead@x.co"), srv.URL)
	if st := post(link); st != 200 || optedOut() != 1 {
		t.Fatalf("one click opts out: %d %d", st, optedOut())
	}
	if st := post(link); st != 200 || optedOut() != 1 {
		t.Fatalf("posting twice is fine: %d %d", st, optedOut())
	}
	if st := post("/api/rate"); st != 403 {
		t.Fatalf("every other cookie-less POST is still refused by the CSRF gate: %d", st)
	}
}

package api

import (
	"context"
	"io"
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

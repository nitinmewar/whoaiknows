package mail

import (
	"context"
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

// The HTML part and the one-click unsubscribe headers ride along only when
// the message has them: a sign-in link is not a list mail.
func TestSendCarriesHTMLAndUnsubscribeOnlyWhenSet(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = nil
		json.NewDecoder(r.Body).Decode(&got)
		w.Write([]byte(`{"id":"abc"}`))
	}))
	defer srv.Close()
	m := New("re_key", "a@b.co")
	m.BaseURL = srv.URL
	ctx := context.Background()

	u := "https://w/unsubscribe?e=a%2Bb%40x.co&t=b"
	if err := m.Send(ctx, "you@example.org", Message{Subject: "s", Text: "t", HTML: "<p>t</p>", Unsubscribe: u}); err != nil {
		t.Fatal(err)
	}
	h, _ := got["headers"].(map[string]any)
	if got["text"] != "t" || got["html"] != "<p>t</p>" || h["List-Unsubscribe"] != "<"+u+">" || h["List-Unsubscribe-Post"] != "List-Unsubscribe=One-Click" {
		t.Fatalf("body %v", got)
	}

	if err := m.Send(ctx, "you@example.org", Message{Subject: "s", Text: "t"}); err != nil {
		t.Fatal(err)
	}
	if _, has := got["html"]; has {
		t.Fatalf("no html key without an HTML part: %v", got)
	}
	if _, has := got["headers"]; has {
		t.Fatalf("no unsubscribe headers without an unsubscribe link: %v", got)
	}
}

var (
	textURL = regexp.MustCompile(`https?://\S+`)
	hrefRe  = regexp.MustCompile(`href="([^"]*)"`)
)

// The two account mails keep their text byte for byte, and the HTML part
// offers every link the text does.
func TestAccountMailsKeepTheirTextAndCarryTheLink(t *testing.T) {
	link := "https://w/auth/magic?token=abc_-1"
	start := "https://w/r/acme-com-1?confirm=xyz"
	for _, c := range []struct {
		msg           Message
		subject, text string
	}{
		{SignIn(link), "Your sign-in link for Who AI Knows",
			"Sign in to Who AI Knows.\n\nhttps://w/auth/magic?token=abc_-1\n\nThe link works once and expires in 15 minutes.\nIf you did not ask for it, you can ignore this email.\n"},
		{StartRating("acme.com", start), "Start your AI rating for acme.com",
			"Open this link to start your free rating of acme.com:\n\nhttps://w/r/acme-com-1?confirm=xyz\n\nIt works for one hour. The rating takes about a minute once it starts.\nIf you did not ask for this, ignore this email and nothing will run.\n"},
	} {
		if c.msg.Subject != c.subject || c.msg.Text != c.text || c.msg.Unsubscribe != "" {
			t.Fatalf("got %q %q", c.msg.Subject, c.msg.Text)
		}
		hrefs := map[string]bool{}
		for _, m := range hrefRe.FindAllStringSubmatch(c.msg.HTML, -1) {
			hrefs[html.UnescapeString(m[1])] = true
		}
		for _, u := range textURL.FindAllString(c.msg.Text, -1) {
			if !hrefs[u] {
				t.Fatalf("%s: %s missing from the HTML part:\n%s", c.subject, u, c.msg.HTML)
			}
		}
	}
	if h := StartRating(`"><img src=x>`, start).HTML; strings.Contains(h, "<img") {
		t.Fatalf("the domain is escaped:\n%s", h)
	}
}

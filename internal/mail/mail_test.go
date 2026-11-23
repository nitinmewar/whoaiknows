package mail

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSend(t *testing.T) {
	var got map[string]any
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		raw, _ := io.ReadAll(r.Body)
		json.Unmarshal(raw, &got)
		w.WriteHeader(200)
		w.Write([]byte(`{"id":"abc"}`))
	}))
	defer srv.Close()

	m := New("re_key", "Who AI Knows <hello@whoaiknows.com>")
	m.BaseURL = srv.URL
	if err := m.Send(context.Background(), "you@example.org", Message{Subject: "Your sign-in link", Text: "Click here"}); err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer re_key" {
		t.Fatalf("auth header %q", auth)
	}
	if got["from"] != "Who AI Knows <hello@whoaiknows.com>" || got["subject"] != "Your sign-in link" || got["text"] != "Click here" {
		t.Fatalf("body %v", got)
	}
	to, _ := got["to"].([]any)
	if len(to) != 1 || to[0] != "you@example.org" {
		t.Fatalf("to %v", got["to"])
	}
}

func TestSendReportsFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(422)
		w.Write([]byte(`{"message":"domain not verified"}`))
	}))
	defer srv.Close()
	m := New("re_key", "a@b.co")
	m.BaseURL = srv.URL
	err := m.Send(context.Background(), "you@example.org", Message{Subject: "s", Text: "t"})
	if err == nil || !strings.Contains(err.Error(), "422") {
		t.Fatalf("want the status in the error, got %v", err)
	}
}

func TestSendWithoutKeyLogsInsteadOfFailing(t *testing.T) {
	// Local development has no Resend key; sign-in must still work, with the
	// link on stdout instead of in an inbox.
	m := New("", "a@b.co")
	m.BaseURL = "http://127.0.0.1:1" // would refuse the connection if used
	if err := m.Send(context.Background(), "you@example.org", Message{Subject: "s", Text: "t"}); err != nil {
		t.Fatal(err)
	}
	if m.Configured() {
		t.Fatal("a mailer without a key is not configured")
	}
}

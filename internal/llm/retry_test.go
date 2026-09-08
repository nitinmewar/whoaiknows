package llm

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestChatRetriesOnceOnTransientFailure(t *testing.T) {
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&n, 1) == 1 {
			w.WriteHeader(502)
			return
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"ok"}}],"usage":{"cost":0.01}}`)
	}))
	defer srv.Close()
	c := New("k", "j")
	c.BaseURL = srv.URL
	res, err := c.Chat(context.Background(), "m", []Msg{{"user", "q"}}, Opts{})
	if err != nil || res.Text != "ok" || n != 2 {
		t.Fatalf("%v %+v calls=%d", err, res, n)
	}
}

func TestChatDoesNotRetryAPIErrors(t *testing.T) {
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&n, 1)
		w.WriteHeader(404)
	}))
	defer srv.Close()
	c := New("k", "j")
	c.BaseURL = srv.URL
	if _, err := c.Chat(context.Background(), "m", []Msg{{"user", "q"}}, Opts{}); err == nil || n != 1 {
		t.Fatalf("404 must not retry: %v calls=%d", err, n)
	}
}

func TestChatRetriesOnConnectionDrop(t *testing.T) {
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&n, 1) == 1 {
			conn, _, _ := w.(http.Hijacker).Hijack()
			conn.Close() // client sees a transport error, not an HTTP status
			return
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"ok"}}],"usage":{"cost":0.01}}`)
	}))
	defer srv.Close()
	c := New("k", "j")
	c.BaseURL = srv.URL
	res, err := c.Chat(context.Background(), "m", []Msg{{"user", "q"}}, Opts{})
	if err != nil || res.Text != "ok" || n != 2 {
		t.Fatalf("%v %+v calls=%d", err, res, n)
	}
}

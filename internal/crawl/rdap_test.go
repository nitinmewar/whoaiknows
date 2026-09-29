package crawl

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func rdapClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c := NewClient()
	c.AllowPrivate = true
	c.rdap = srv.URL + "/domain/"
	return c
}

func TestRegisteredReadsTheRegistrationEvent(t *testing.T) {
	var path, accept string
	c := rdapClient(t, func(w http.ResponseWriter, r *http.Request) {
		path, accept = r.URL.Path, r.Header.Get("Accept")
		fmt.Fprint(w, `{"events":[{"eventAction":"last changed","eventDate":"2026-09-25T00:00:00Z"},{"eventAction":"registration","eventDate":"2026-09-21T10:00:00Z"}]}`)
	})
	if got := c.Registered(t.Context(), "blog.whoaiknows.com"); got != "2026-09-21" {
		t.Fatalf("got %q", got)
	}
	if path != "/domain/whoaiknows.com" || accept != "application/rdap+json" {
		t.Fatalf("asked %q with Accept %q", path, accept)
	}
}

func TestRegisteredIsEmptyOnAnyFailure(t *testing.T) {
	cases := map[string]http.HandlerFunc{
		"404": func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) },
		"no event": func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{"events":[{"eventAction":"expiration","eventDate":"2027-01-01T00:00:00Z"}]}`)
		},
		"bad date": func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{"events":[{"eventAction":"registration","eventDate":"<script>"}]}`)
		},
		"not json":      func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `<html>`) },
		"redirect loop": func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, r.URL.Path, http.StatusFound) },
	}
	for name, h := range cases {
		if got := rdapClient(t, h).Registered(t.Context(), "example.com"); got != "" {
			t.Errorf("%s: got %q", name, got)
		}
	}
}

func TestRegisteredFollowsARedirect(t *testing.T) {
	c := rdapClient(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/registry/") {
			http.Redirect(w, r, "/registry"+r.URL.Path, http.StatusFound)
			return
		}
		fmt.Fprint(w, `{"events":[{"eventAction":"registration","eventDate":"2011-03-02T00:00:00Z"}]}`)
	})
	if got := c.Registered(t.Context(), "example.com"); got != "2011-03-02" {
		t.Fatalf("got %q", got)
	}
}

func TestRegisteredSkipsWhatHasNoRegistrableDomain(t *testing.T) {
	var hits atomic.Int32
	c := rdapClient(t, func(w http.ResponseWriter, r *http.Request) { hits.Add(1) })
	for _, host := range []string{"localhost", "127.0.0.1", ""} {
		if got := c.Registered(t.Context(), host); got != "" {
			t.Errorf("%q: got %q", host, got)
		}
	}
	if hits.Load() != 0 {
		t.Fatalf("asked the registry %d times", hits.Load())
	}
}

func TestRegisteredGivesUpAtItsTimeout(t *testing.T) {
	defer func(d time.Duration) { rdapTimeout = d }(rdapTimeout)
	rdapTimeout = 100 * time.Millisecond
	c := rdapClient(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
		}
	})
	start := time.Now()
	if got := c.Registered(t.Context(), "example.com"); got != "" {
		t.Fatalf("got %q", got)
	}
	if d := time.Since(start); d > time.Second {
		t.Fatalf("waited %v", d)
	}
}

func TestRegisteredStopsReadingAtTheCap(t *testing.T) {
	const total = 32 << 20
	var written atomic.Int64
	done := make(chan struct{})
	c := rdapClient(t, func(w http.ResponseWriter, r *http.Request) {
		defer close(done)
		// The registration event sits past the cap, so reading to the end would find it.
		fmt.Fprint(w, `{"pad":"`)
		chunk := []byte(strings.Repeat("x", 32<<10))
		for written.Load() < total {
			n, err := w.Write(chunk)
			written.Add(int64(n))
			if err != nil {
				return
			}
		}
		fmt.Fprint(w, `","events":[{"eventAction":"registration","eventDate":"2026-09-21T10:00:00Z"}]}`)
	})
	if got := c.Registered(t.Context(), "example.com"); got != "" {
		t.Fatalf("read past the cap: got %q", got)
	}
	<-done
	if written.Load() >= total {
		t.Fatalf("the whole %d-byte body was sent", total)
	}
}

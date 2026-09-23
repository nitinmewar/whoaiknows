package api

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// The reason this endpoint exists: the icon service answers a host that has
// no icon with a 404 AND a placeholder image, and a browser draws the image.
// Ours must answer a bodiless 404 so the <img> fails and the monogram draws.
func TestAMissingIconIsA404NotThePlaceholder(t *testing.T) {
	var asked atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		w.Header().Set("Content-Type", "image/png")
		switch r.URL.Path {
		case "/real.example.ico":
			w.Write([]byte("\x89PNG real"))
		case "/vector.example.ico":
			// An SVG from our origin is a document that can carry script.
			w.Header().Set("Content-Type", "image/svg+xml")
			w.Write([]byte("<svg/>"))
		default:
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte("\x89PNG grey placeholder"))
		}
	}))
	defer upstream.Close()
	old := iconSource
	iconSource = upstream.URL + "/"
	iconCache.m = map[string]iconEntry{}
	defer func() { iconSource = old; iconCache.m = map[string]iconEntry{} }()

	srv := httptest.NewServer((&Server{HashSalt: "test"}).Handler())
	defer srv.Close()
	get := func(host string) *http.Response {
		t.Helper()
		res, err := http.Get(srv.URL + "/api/icon/" + host)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { res.Body.Close() })
		return res
	}

	if res := get("real.example"); res.StatusCode != 200 || res.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("a real icon must be served: %d %q", res.StatusCode, res.Header.Get("Content-Type"))
	}
	for _, host := range []string{"none.example", "vector.example"} {
		res := get(host)
		if res.StatusCode != 404 || res.Header.Get("Content-Type") == "image/png" {
			t.Fatalf("%s: want a 404 the browser cannot draw, got %d %q", host, res.StatusCode, res.Header.Get("Content-Type"))
		}
	}

	// Both answers are remembered: asking again costs no outbound request.
	before := asked.Load()
	get("real.example")
	get("none.example")
	if asked.Load() != before {
		t.Fatalf("cached hosts were fetched again: %d -> %d", before, asked.Load())
	}

	// The host is typed by anyone and lands in an outbound URL, so anything
	// that is not a plain DNS name is refused before a request is made.
	for _, bad := range []string{"localhost", "127.0.0.1", "a..example", "evil.example%2F..%2Fx", "-bad.example", "x.example:8080"} {
		if res := get(bad); res.StatusCode != 404 {
			t.Fatalf("%q must be refused, got %d", bad, res.StatusCode)
		}
	}
	if asked.Load() != before {
		t.Fatalf("a refused host still reached the icon service")
	}
}

package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLimiterAllowsUpToMaxPerWindow(t *testing.T) {
	l := newLimiter(3, time.Minute)
	for i := 0; i < 3; i++ {
		if !l.allow("a") {
			t.Fatalf("attempt %d should be allowed", i+1)
		}
	}
	if l.allow("a") {
		t.Fatal("the fourth attempt must be refused")
	}
	// Limits are per key.
	if !l.allow("b") {
		t.Fatal("a different key has its own budget")
	}
}

func TestLimiterForgetsOldAttempts(t *testing.T) {
	l := newLimiter(2, 50*time.Millisecond)
	l.allow("a")
	l.allow("a")
	if l.allow("a") {
		t.Fatal("should be refused while the window is full")
	}
	time.Sleep(60 * time.Millisecond)
	if !l.allow("a") {
		t.Fatal("the window has passed, so the attempt is allowed again")
	}
}

func TestLimiterDoesNotGrowWithoutBound(t *testing.T) {
	// One key per attacker IP would otherwise be an unbounded map.
	l := newLimiter(1, 20*time.Millisecond)
	for i := 0; i < sweepAt+10; i++ {
		l.allow(string(rune(i)))
	}
	time.Sleep(30 * time.Millisecond)
	l.allow("trigger")
	if n := l.size(); n > sweepAt {
		t.Fatalf("map holds %d keys after the window passed", n)
	}
}

// X-Forwarded-For is APPENDED to by each proxy, so the leftmost entry is
// whatever the client typed and the rightmost is what the closest proxy
// actually saw. hashIP took the leftmost, which made every per-IP limit in
// the product — free ratings, sign-ups, logins, magic links — one header
// away from unlimited.
func TestTheRateLimitKeyIsNotAttackerControlled(t *testing.T) {
	s := &Server{HashSalt: "test", TrustedProxies: 1}
	key := func(xff string) string {
		r := httptest.NewRequest("POST", "/api/rate", nil)
		r.RemoteAddr = "10.0.0.7:4000" // the proxy we talk to
		if xff != "" {
			r.Header.Set("X-Forwarded-For", xff)
		}
		return s.hashIP(r)
	}

	// One client, two lies about who they are. The proxy appended the address
	// it really saw, so both are the same bucket.
	real1 := key("1.1.1.1, 203.0.113.9")
	if real1 != key("9.9.9.9, 203.0.113.9") || real1 != key("a, b, c, 203.0.113.9") {
		t.Fatal("a prepended X-Forwarded-For entry must not change the key")
	}
	// A genuinely different client still gets its own bucket, or the limit
	// would be global and useless.
	if real1 == key("1.1.1.1, 203.0.113.10") {
		t.Fatal("two different clients must not share a bucket")
	}
	// A single entry is the client, not a bypass: with one proxy that always
	// appends, one entry means the client sent no header of their own. An
	// attacker cannot produce this case — anything they send makes the header
	// two entries long and the last one is still the proxy's.
	if key("203.0.113.9") != real1 {
		t.Fatal("one trusted proxy, one entry: that entry is the client")
	}
	// No header at all did not come through the chain, so it falls back to
	// RemoteAddr rather than to an empty key everyone would share.
	empty := &Server{HashSalt: "test", TrustedProxies: 1}
	noHeader := httptest.NewRequest("POST", "/api/rate", nil)
	noHeader.RemoteAddr = "10.0.0.7:4000"
	viaProxy := httptest.NewRequest("POST", "/api/rate", nil)
	viaProxy.RemoteAddr = "10.0.0.7:4000"
	viaProxy.Header.Set("X-Forwarded-For", "203.0.113.9")
	if empty.hashIP(noHeader) == empty.hashIP(viaProxy) {
		t.Fatal("a missing header must fall back to RemoteAddr, not to an empty key")
	}

	// Trusting nothing ignores the header completely: the default, and the
	// answer that cannot be forged.
	off := &Server{HashSalt: "test"}
	bare := httptest.NewRequest("POST", "/api/rate", nil)
	bare.RemoteAddr = "10.0.0.7:4000"
	spoofed := httptest.NewRequest("POST", "/api/rate", nil)
	spoofed.RemoteAddr = "10.0.0.7:4000"
	spoofed.Header.Set("X-Forwarded-For", "1.1.1.1, 203.0.113.9")
	if off.hashIP(bare) != off.hashIP(spoofed) {
		t.Fatal("with no trusted proxies the header must be ignored")
	}
}

// The money version of the rule above: the per-IP free-rating limit is what
// stands between one actor and the whole daily cap of six-engine runs, and it
// is only as good as its key.
func TestSpoofedForwardedForCannotBuyExtraFreeRatings(t *testing.T) {
	s, srv := testServer(t)
	s.TrustedProxies = 1 // Railway's edge: one hop (README, Deploy)
	c := newClient(t, srv)

	// s.Limits.PerIPPerDay is 5 in tests. Six attempts, each claiming a
	// different client in the entry the attacker controls, each with its own
	// email and domain so neither the per-email nor the duplicate rule is
	// what answers.
	limited := 0
	for i := range 6 {
		req, _ := http.NewRequest("POST", srv.URL+"/api/rate",
			strings.NewReader(fmt.Sprintf(`{"domain":"site%d.example","email":"a%d@b.co"}`, i, i)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-CSRF-Token", c.tok)
		// The spoof, and behind it the address the proxy actually appended.
		req.Header.Set("X-Forwarded-For", fmt.Sprintf("10.9.9.%d, 203.0.113.9", i))
		st, out := c.do(req)
		if st == 429 {
			limited++
			if out["error"] == nil {
				t.Fatalf("a refusal says why: %v", out)
			}
		}
	}
	if limited == 0 {
		t.Fatal("rotating the leftmost X-Forwarded-For entry bought unlimited free ratings")
	}
}

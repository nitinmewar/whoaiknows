package api

import (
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

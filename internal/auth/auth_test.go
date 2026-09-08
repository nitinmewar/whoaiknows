package auth

import (
	"strings"
	"testing"
)

func TestPasswordRoundTrip(t *testing.T) {
	phc := HashPassword("correct horse battery staple")
	if !strings.HasPrefix(phc, "$argon2id$v=19$m=") || strings.Count(phc, "$") != 5 {
		t.Fatalf("not a PHC argon2id string: %q", phc)
	}
	if !CheckPassword("correct horse battery staple", phc) {
		t.Fatal("correct password must verify")
	}
	for _, wrong := range []string{"", "correct horse battery stapl", "Correct horse battery staple", "x"} {
		if CheckPassword(wrong, phc) {
			t.Errorf("%q must not verify", wrong)
		}
	}
	// The salt is random, so the same password hashes differently every time.
	if HashPassword("same") == HashPassword("same") {
		t.Fatal("hashes must be salted")
	}
}

func TestCheckPasswordRejectsJunk(t *testing.T) {
	// A malformed or empty stored hash must never verify, and must not panic:
	// users created by magic link have no password at all.
	for _, phc := range []string{
		"", "not-a-hash", "$argon2id$v=19$m=47104,t=1,p=1$bad",
		"$argon2i$v=19$m=47104,t=1,p=1$c2FsdHNhbHRzYWx0c2E$aGFzaA",
		"$argon2id$v=19$m=x,t=1,p=1$c2FsdHNhbHRzYWx0c2E$aGFzaA",
		"$argon2id$v=19$m=47104,t=1,p=1$!!!$aGFzaA",
	} {
		if CheckPassword("anything", phc) {
			t.Errorf("%q must not verify", phc)
		}
	}
}

func TestNewToken(t *testing.T) {
	raw, hash := NewToken()
	if len(raw) < 40 {
		t.Fatalf("token too short to guess: %d chars", len(raw))
	}
	if strings.ContainsAny(raw, "+/=") {
		t.Fatalf("token must be URL safe: %q", raw)
	}
	if len(hash) != 64 || hash == raw {
		t.Fatalf("hash should be a sha256 hex digest: %q", hash)
	}
	if Hash(raw) != hash {
		t.Fatal("Hash must reproduce the stored digest")
	}
	raw2, hash2 := NewToken()
	if raw == raw2 || hash == hash2 {
		t.Fatal("tokens must be unique")
	}
}

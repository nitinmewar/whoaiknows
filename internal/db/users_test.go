package db

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestUsersAndPasswords(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()

	u, err := d.CreateUser(ctx, "a@b.co", "hash1")
	if err != nil || u.ID == 0 || u.Email != "a@b.co" || u.PlanStatus != "none" {
		t.Fatalf("%+v %v", u, err)
	}
	if _, err := d.CreateUser(ctx, "a@b.co", "hash2"); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("duplicate email must be reported as such, got %v", err)
	}
	got, err := d.UserByEmail(ctx, "a@b.co")
	if err != nil || got.ID != u.ID || got.PasswordHash != "hash1" {
		t.Fatalf("%+v %v", got, err)
	}
	if _, err := d.UserByEmail(ctx, "nobody@b.co"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if err := d.SetPassword(ctx, u.ID, "hash3"); err != nil {
		t.Fatal(err)
	}
	if got, _ := d.UserByEmail(ctx, "a@b.co"); got.PasswordHash != "hash3" {
		t.Fatalf("password not updated: %q", got.PasswordHash)
	}

	// A magic-link user has no password at all; the empty hash must round-trip.
	m, err := d.EnsureUser(ctx, "new@b.co")
	if err != nil || m.ID == 0 || m.PasswordHash != "" {
		t.Fatalf("%+v %v", m, err)
	}
	again, err := d.EnsureUser(ctx, "new@b.co")
	if err != nil || again.ID != m.ID {
		t.Fatalf("EnsureUser must be idempotent: %+v %+v %v", m, again, err)
	}
}

func TestSessions(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, _ := d.CreateUser(ctx, "a@b.co", "h")

	if err := d.CreateSession(ctx, u.ID, "hash-live", 30*24*time.Hour); err != nil {
		t.Fatal(err)
	}
	got, err := d.UserBySession(ctx, "hash-live")
	if err != nil || got.ID != u.ID || got.Email != "a@b.co" {
		t.Fatalf("%+v %v", got, err)
	}
	if _, err := d.UserBySession(ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown session: %v", err)
	}
	// An expired session is as good as no session.
	if err := d.CreateSession(ctx, u.ID, "hash-old", -time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := d.UserBySession(ctx, "hash-old"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired session must not authenticate: %v", err)
	}
	if err := d.DeleteSession(ctx, "hash-live"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.UserBySession(ctx, "hash-live"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted session: %v", err)
	}
	// Purging clears the expired row and leaves live ones alone.
	d.CreateSession(ctx, u.ID, "hash-keep", time.Hour)
	if err := d.PurgeExpired(ctx); err != nil {
		t.Fatal(err)
	}
	var n int
	d.QueryRow(ctx, "SELECT count(*) FROM sessions").Scan(&n)
	if n != 1 {
		t.Fatalf("purge left %d sessions, want 1", n)
	}
}

func TestMagicLinks(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()

	if err := d.CreateMagicLink(ctx, "a@b.co", "/app?claim=x", "mh1", 15*time.Minute); err != nil {
		t.Fatal(err)
	}
	email, next, err := d.ConsumeMagicLink(ctx, "mh1")
	if err != nil || email != "a@b.co" || next != "/app?claim=x" {
		t.Fatalf("%q %q %v", email, next, err)
	}
	// Single use: the second attempt must fail even though the row still exists.
	if _, _, err := d.ConsumeMagicLink(ctx, "mh1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a link must work once: %v", err)
	}
	if err := d.CreateMagicLink(ctx, "a@b.co", "/app", "mh2", -time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, _, err := d.ConsumeMagicLink(ctx, "mh2"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired link: %v", err)
	}
	if _, _, err := d.ConsumeMagicLink(ctx, "unknown"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown link: %v", err)
	}
	// The count backs the per-email rate limit.
	n, err := d.MagicLinkCount(ctx, "a@b.co", 15*time.Minute)
	if err != nil || n != 2 {
		t.Fatalf("count %d %v", n, err)
	}
	if n, _ := d.MagicLinkCount(ctx, "other@b.co", 15*time.Minute); n != 0 {
		t.Fatalf("count is per email, got %d", n)
	}
}

// One API token per account: creating another replaces it, which is how a
// token is rotated, and the old one stops working the moment it does.
func TestAPITokenIsOnePerAccountAndReplacedNotAdded(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, err := d.CreateUser(ctx, "api@b.co", "")
	if err != nil {
		t.Fatal(err)
	}
	if has, err := d.HasAPIToken(ctx, u.ID); err != nil || has {
		t.Fatalf("a new account has no token: %v %v", has, err)
	}
	if err := d.SetAPIToken(ctx, u.ID, "hash-one"); err != nil {
		t.Fatal(err)
	}
	got, err := d.UserByAPIToken(ctx, "hash-one")
	if err != nil || got.ID != u.ID {
		t.Fatalf("lookup by token: %+v %v", got, err)
	}
	if has, _ := d.HasAPIToken(ctx, u.ID); !has {
		t.Fatal("HasAPIToken must see the token it just stored")
	}

	// Rotation: the second token works and the first is gone, so a leaked
	// token is revoked by creating a new one.
	if err := d.SetAPIToken(ctx, u.ID, "hash-two"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.UserByAPIToken(ctx, "hash-one"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("the replaced token must stop working: %v", err)
	}
	if got, err := d.UserByAPIToken(ctx, "hash-two"); err != nil || got.ID != u.ID {
		t.Fatalf("the new token works: %+v %v", got, err)
	}

	// A lookup records the use, so a customer can see the token is live.
	var used *time.Time
	if err := d.QueryRow(ctx, `SELECT last_used_at FROM api_tokens WHERE user_id = $1`, u.ID).Scan(&used); err != nil {
		t.Fatal(err)
	}
	if used == nil {
		t.Fatal("a successful lookup stamps last_used_at")
	}

	if err := d.DeleteAPIToken(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := d.UserByAPIToken(ctx, "hash-two"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a revoked token is gone: %v", err)
	}
	if has, _ := d.HasAPIToken(ctx, u.ID); has {
		t.Fatal("HasAPIToken is false after revoking")
	}
}

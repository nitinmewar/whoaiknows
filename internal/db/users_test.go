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

package db

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"
)

func testDB(t *testing.T) *DB {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://geo:geo@localhost:5433/geo"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	d, err := Open(ctx, url)
	if err != nil {
		t.Skipf("postgres not available: %v", err)
	}
	if _, err := d.Exec(ctx, "TRUNCATE free_ratings, jobs"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	return d
}

func TestCreateRatingLimits(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	lim := Limits{PerEmail: 2, PerIPPerDay: 3, DailyCap: 4}

	slug, existing, err := d.CreateRating(ctx, "acme.com", "a@x.com", "ip1", lim)
	if err != nil || existing || slug == "" {
		t.Fatal(slug, existing, err)
	}
	// Same domain within 30 days returns the existing rating instead of a new one.
	slug2, existing, err := d.CreateRating(ctx, "acme.com", "b@x.com", "ip2", lim)
	if err != nil || !existing || slug2 != slug {
		t.Fatal(slug2, existing, err)
	}
	// Exactly one job was enqueued.
	var n int
	d.QueryRow(ctx, "SELECT count(*) FROM jobs").Scan(&n)
	if n != 1 {
		t.Fatalf("jobs = %d", n)
	}
	// Per email.
	if _, _, err := d.CreateRating(ctx, "two.com", "a@x.com", "ip1", lim); err != nil {
		t.Fatal(err)
	}
	var lim1 *ErrLimited
	if _, _, err := d.CreateRating(ctx, "three.com", "a@x.com", "ip9", lim); !errors.As(err, &lim1) || lim1.Reason != "email" {
		t.Fatalf("want email limit, got %v", err)
	}
	// Per IP.
	if _, _, err := d.CreateRating(ctx, "three.com", "c@x.com", "ip1", lim); err != nil {
		t.Fatal(err)
	}
	if _, _, err := d.CreateRating(ctx, "four.com", "d@x.com", "ip1", lim); !errors.As(err, &lim1) || lim1.Reason != "ip" {
		t.Fatalf("want ip limit, got %v", err)
	}
	// Global daily cap (3 created so far, cap 4).
	if _, _, err := d.CreateRating(ctx, "four.com", "d@x.com", "ip5", lim); err != nil {
		t.Fatal(err)
	}
	if _, _, err := d.CreateRating(ctx, "five.com", "e@x.com", "ip6", lim); !errors.As(err, &lim1) || lim1.Reason != "daily" {
		t.Fatalf("want daily cap, got %v", err)
	}
}

func TestJobClaimFinish(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	lim := Limits{PerEmail: 9, PerIPPerDay: 9, DailyCap: 9}
	slug, _, err := d.CreateRating(ctx, "acme.com", "a@x.com", "ip1", lim)
	if err != nil {
		t.Fatal(err)
	}
	j, err := d.ClaimJob(ctx)
	if err != nil || j == nil || j.Kind != "free_rating" {
		t.Fatalf("claim: %+v %v", j, err)
	}
	if j2, _ := d.ClaimJob(ctx); j2 != nil {
		t.Fatal("job claimed twice")
	}
	if err := d.FinishJob(ctx, j.ID, errors.New("boom")); err != nil {
		t.Fatal(err)
	}
	// Failed job is retried later, not now.
	if j3, _ := d.ClaimJob(ctx); j3 != nil {
		t.Fatal("failed job should be delayed")
	}
	d.Exec(ctx, "UPDATE jobs SET run_after = now()")
	j4, _ := d.ClaimJob(ctx)
	if j4 == nil || j4.Attempts != 2 {
		t.Fatalf("retry: %+v", j4)
	}
	if err := d.FinishJob(ctx, j4.ID, nil); err != nil {
		t.Fatal(err)
	}
	if j5, _ := d.ClaimJob(ctx); j5 != nil {
		t.Fatal("done job re-claimed")
	}

	if err := d.FinishRating(ctx, j.Payload.RatingID, []byte(`{"Domain":"acme.com"}`), 0.42, ""); err != nil {
		t.Fatal(err)
	}
	row, err := d.Rating(ctx, slug)
	if err != nil || row.Status != "done" || string(row.Result) != `{"Domain": "acme.com"}` {
		t.Fatalf("%+v %v", row, err)
	}
	if _, err := d.Rating(ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want not found, got %v", err)
	}
}

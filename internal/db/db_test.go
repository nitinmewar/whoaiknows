package db

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"
)

func dsn() string {
	if url := os.Getenv("DATABASE_URL"); url != "" {
		return url
	}
	return "postgres://geo:geo@localhost:5433/geo_test"
}

func testDB(t *testing.T) *DB {
	url := dsn()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	d, err := Open(ctx, url)
	if err != nil {
		t.Skipf("postgres not available: %v", err)
	}
	// free_ratings is referenced by sites, so a plain TRUNCATE fails; ignoring
	// that error once leaked jobs between tests and cost an afternoon.
	if _, err := d.Exec(ctx, "TRUNCATE free_ratings, jobs, users, magic_links, billing_events, sites, mail_optouts CASCADE"); err != nil {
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

func TestMigrationsApplyInOrder(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	var names []string
	rows, err := d.Query(ctx, "SELECT name FROM schema_migrations ORDER BY name")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var n string
		rows.Scan(&n)
		names = append(names, n)
	}
	if len(names) < 2 || names[0] != "001_init.sql" || names[1] != "002_accounts.sql" {
		t.Fatalf("migrations applied: %v", names)
	}
	// Re-opening must not reapply anything.
	d2, err := Open(ctx, dsn())
	if err != nil {
		t.Fatal(err)
	}
	defer d2.Close()
	var n int
	d2.QueryRow(ctx, "SELECT count(*) FROM schema_migrations").Scan(&n)
	if n != len(names) {
		t.Fatalf("migrations reapplied: %d then %d", len(names), n)
	}
	// One pending run per site is a database guarantee, not a caller promise.
	var uid, sid int64
	d.QueryRow(ctx, "INSERT INTO users (email) VALUES ('a@b.co') RETURNING id").Scan(&uid)
	d.QueryRow(ctx, "INSERT INTO sites (user_id, domain) VALUES ($1, 'a.com') RETURNING id", uid).Scan(&sid)
	if _, err := d.Exec(ctx, "INSERT INTO runs (site_id) VALUES ($1)", sid); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Exec(ctx, "INSERT INTO runs (site_id) VALUES ($1)", sid); err == nil {
		t.Fatal("a second pending run must be rejected")
	}
}

// A lock is honoured while the worker refreshes it and abandoned when nobody
// does. Jobs outlive LockTTL on purpose (a tracked run takes far longer), so
// what keeps a rolling deploy's second worker off a live job is the
// heartbeat, not the window.
func TestAHeartbeatHoldsTheLockAndSilenceReleasesIt(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	if _, _, err := d.CreateRating(ctx, "acme.com", "a@x.com", "ip1", Limits{PerEmail: 9, PerIPPerDay: 9, DailyCap: 9}); err != nil {
		t.Fatal(err)
	}
	j, err := d.ClaimJob(ctx)
	if err != nil || j == nil {
		t.Fatalf("claim: %+v %v", j, err)
	}
	if j2, _ := d.ClaimJob(ctx); j2 != nil {
		t.Fatal("a fresh lock was claimed twice")
	}

	stale := func() {
		t.Helper()
		if _, err := d.Exec(ctx, "UPDATE jobs SET locked_at = now() - make_interval(secs => $1) WHERE id = $2",
			(LockTTL + time.Minute).Seconds(), j.ID); err != nil {
			t.Fatal(err)
		}
	}
	// Nobody refreshed it: the worker is presumed dead and the job is retried.
	stale()
	if j2, err := d.ClaimJob(ctx); err != nil || j2 == nil || j2.ID != j.ID {
		t.Fatalf("an abandoned lock is re-claimable, got %+v %v", j2, err)
	}
	// Same age, but the worker is alive and says so.
	stale()
	if err := d.TouchJob(ctx, j.ID); err != nil {
		t.Fatal(err)
	}
	if j3, err := d.ClaimJob(ctx); err != nil || j3 != nil {
		t.Fatalf("a job that heartbeats is still running, got %+v %v", j3, err)
	}
	// A finished job's lock is not something to refresh.
	if err := d.FinishJob(ctx, j.ID, nil); err != nil {
		t.Fatal(err)
	}
	if err := d.TouchJob(ctx, j.ID); err != nil {
		t.Fatal(err)
	}
	var locked *time.Time
	if err := d.QueryRow(ctx, "SELECT locked_at FROM jobs WHERE id = $1", j.ID).Scan(&locked); err != nil {
		t.Fatal(err)
	}
	if locked != nil {
		t.Fatalf("a done job stays unlocked, got %v", locked)
	}
}

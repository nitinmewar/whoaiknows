package db

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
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

	slug, existing, _, err := d.CreateRating(ctx, RatingReq{Domain: "acme.com", Email: "a@x.com", IPHash: "ip1"}, &lim)
	if err != nil || existing || slug == "" {
		t.Fatal(slug, existing, err)
	}
	// The same person asking for the same domain within 30 days gets their
	// own rating back instead of a new one (spec/34 §2).
	slug2, existing, _, err := d.CreateRating(ctx, RatingReq{Domain: "acme.com", Email: "a@x.com", IPHash: "ip2"}, &lim)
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
	if _, _, _, err := d.CreateRating(ctx, RatingReq{Domain: "two.com", Email: "a@x.com", IPHash: "ip1"}, &lim); err != nil {
		t.Fatal(err)
	}
	var lim1 *ErrLimited
	if _, _, _, err := d.CreateRating(ctx, RatingReq{Domain: "three.com", Email: "a@x.com", IPHash: "ip9"}, &lim); !errors.As(err, &lim1) || lim1.Reason != "email" {
		t.Fatalf("want email limit, got %v", err)
	}
	// Per IP.
	if _, _, _, err := d.CreateRating(ctx, RatingReq{Domain: "three.com", Email: "c@x.com", IPHash: "ip1"}, &lim); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := d.CreateRating(ctx, RatingReq{Domain: "four.com", Email: "d@x.com", IPHash: "ip1"}, &lim); !errors.As(err, &lim1) || lim1.Reason != "ip" {
		t.Fatalf("want ip limit, got %v", err)
	}
	// The daily cap is checked when the email link is opened (spec/38), not
	// here: TestTheDailyCapCountsConfirmedRatings.
}

// A rating is yours (spec/34 §2): the dedupe key is domain and email, and a
// per-domain cap of three fresh ratings in 30 days bounds a pile-on, past
// which the newest done rating comes back marked shared.
func TestARatingIsYours(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	lim := Limits{PerEmail: 9, PerIPPerDay: 9, DailyCap: 99}
	create := func(email string) (string, bool, bool) {
		t.Helper()
		slug, existing, shared, err := d.CreateRating(ctx, RatingReq{Domain: "acme.com", Email: email, IPHash: "ip-" + email}, &lim)
		if err != nil {
			t.Fatal(err)
		}
		return slug, existing, shared
	}
	finish := func(slug, status string) {
		t.Helper()
		if _, err := d.Exec(ctx, "UPDATE free_ratings SET status = $2 WHERE slug = $1", slug, status); err != nil {
			t.Fatal(err)
		}
	}

	a, existing, shared := create("a@x.com")
	if existing || shared {
		t.Fatal("first rating is fresh")
	}
	if again, existing, shared := create("a@x.com"); again != a || !existing || shared {
		t.Fatalf("same email reuses its own rating: %s %v %v", again, existing, shared)
	}
	b, existing, _ := create("b@x.com")
	if b == a || existing {
		t.Fatal("a different email gets a fresh rating")
	}
	// A failed row neither counts toward the cap nor is handed back.
	failed, _, _ := create("f@x.com")
	finish(failed, "failed")
	if again, existing, _ := create("f@x.com"); again == failed || existing {
		t.Fatal("a failed rating is never reused")
	}
	finish(a, "done")
	finish(b, "done")
	// Three live ratings now: a, b and f's retry. The next email is past the cap.
	if _, err := d.Exec(ctx, "UPDATE free_ratings SET created_at = created_at - interval '1 hour' WHERE slug = $1", a); err != nil {
		t.Fatal(err)
	}
	got, existing, shared := create("c@x.com")
	if got != b || !existing || !shared {
		t.Fatalf("past the cap: want the newest done rating %s shared, got %s %v %v", b, got, existing, shared)
	}
	var n int
	d.QueryRow(ctx, "SELECT count(*) FROM free_ratings WHERE domain = 'acme.com'").Scan(&n)
	if n != 4 {
		t.Fatalf("rows = %d, want 4 (a, b, the failed one, its retry)", n)
	}
	// Ratings older than 30 days do not count toward the cap.
	d.Exec(ctx, "UPDATE free_ratings SET created_at = now() - interval '31 days'")
	if _, existing, _ := create("c@x.com"); existing {
		t.Fatal("old ratings still count")
	}
}

// The market a visitor states travels to the worker on the job payload.
func TestCreateRatingCarriesTheMarket(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	lim := Limits{PerEmail: 9, PerIPPerDay: 9, DailyCap: 9}
	if _, _, _, err := d.CreateRating(ctx, RatingReq{Domain: "bandi.pl", Email: "a@x.com", IPHash: "ip1", Country: "PL", Language: "pl"}, &lim); err != nil {
		t.Fatal(err)
	}
	j, err := d.ClaimJob(ctx)
	if err != nil || j == nil || j.Payload.Country != "PL" || j.Payload.Language != "pl" {
		t.Fatalf("stated market: %+v %v", j, err)
	}
	if _, _, _, err := d.CreateRating(ctx, RatingReq{Domain: "acme.com", Email: "a@x.com", IPHash: "ip1"}, &lim); err != nil {
		t.Fatal(err)
	}
	j, err = d.ClaimJob(ctx)
	if err != nil || j == nil || j.Payload.Domain != "acme.com" || j.Payload.Country != "" || j.Payload.Language != "" {
		t.Fatalf("no market: %+v %v", j, err)
	}
}

func TestJobClaimFinish(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	lim := Limits{PerEmail: 9, PerIPPerDay: 9, DailyCap: 9}
	slug, _, _, err := d.CreateRating(ctx, RatingReq{Domain: "acme.com", Email: "a@x.com", IPHash: "ip1"}, &lim)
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
	if _, _, _, err := d.CreateRating(ctx, RatingReq{Domain: "acme.com", Email: "a@x.com", IPHash: "ip1"}, &Limits{PerEmail: 9, PerIPPerDay: 9, DailyCap: 9}); err != nil {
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

// Several workers claim from one queue (GEO_WORKERS): each job goes to
// exactly one of them, however the claims interleave.
func TestConcurrentClaimsNeverShareAJob(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	const jobs, workers = 12, 4
	for i := 0; i < jobs; i++ {
		if _, err := d.Exec(ctx, "INSERT INTO jobs (kind, payload) VALUES ('free_rating', '{}')"); err != nil {
			t.Fatal(err)
		}
	}
	var mu sync.Mutex
	seen := map[int64]int{}
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				j, err := d.ClaimJob(ctx)
				if err != nil {
					t.Error(err)
					return
				}
				if j == nil {
					return
				}
				mu.Lock()
				seen[j.ID]++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if len(seen) != jobs {
		t.Fatalf("claimed %d distinct jobs, want %d", len(seen), jobs)
	}
	for id, n := range seen {
		if n != 1 {
			t.Fatalf("job %d claimed %d times", id, n)
		}
	}
}

// The owner's outreach ratings are paid for apart (spec/37): twenty of them
// must not spend the strangers' daily cap.
func TestOutreachDoesNotSpendThePublicDailyCap(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	for _, dom := range []string{"a.com", "b.com", "c.com"} {
		if _, _, _, err := d.CreateRating(ctx, RatingReq{Domain: dom, Email: "me@x.co", IPHash: "ip", Source: "outreach"}, nil); err != nil {
			t.Fatal(err)
		}
	}
	lim := Limits{PerEmail: 9, PerIPPerDay: 9, DailyCap: 1}
	for _, r := range []RatingReq{{Domain: "d.com", Email: "s@x.co", IPHash: "ip2", ConfirmHash: "hd"}, {Domain: "e.com", Email: "t@x.co", IPHash: "ip3", ConfirmHash: "he"}} {
		if _, _, _, err := d.CreateRating(ctx, r, &lim); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.ConfirmRating(ctx, "hd", lim.DailyCap); err != nil {
		t.Fatalf("public rating refused after outreach rows: %v", err)
	}
	var lim1 *ErrLimited
	if _, err := d.ConfirmRating(ctx, "he", lim.DailyCap); !errors.As(err, &lim1) || lim1.Reason != "daily" {
		t.Fatalf("want daily cap on the second public rating, got %v", err)
	}
}

func jobCount(t *testing.T, d *DB) int {
	t.Helper()
	var n int
	if err := d.QueryRow(context.Background(), "SELECT count(*) FROM jobs").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func statusOf(t *testing.T, d *DB, slug string) string {
	t.Helper()
	r, err := d.Rating(context.Background(), slug)
	if err != nil {
		t.Fatal(err)
	}
	return r.Status
}

// A free rating runs only once the link mailed to its address is opened
// (spec/38): nothing is spent on an address nobody reads.
func TestAnOrganicRatingWaitsForItsEmail(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	lim := Limits{PerEmail: 9, PerIPPerDay: 9, DailyCap: 20}
	slug, _, _, err := d.CreateRating(ctx, RatingReq{Domain: "bandi.pl", Email: "a@x.com", IPHash: "ip1", Country: "PL", Language: "pl", ConfirmHash: "h1"}, &lim)
	if err != nil {
		t.Fatal(err)
	}
	if st := statusOf(t, d, slug); st != "unconfirmed" || jobCount(t, d) != 0 {
		t.Fatalf("before the link: status %s, jobs %d", st, jobCount(t, d))
	}
	if _, err := d.ConfirmRating(ctx, "wrong", lim.DailyCap); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a wrong token: %v", err)
	}
	got, err := d.ConfirmRating(ctx, "h1", lim.DailyCap)
	if err != nil || got != slug {
		t.Fatalf("confirm: %s %v", got, err)
	}
	if st := statusOf(t, d, slug); st != "pending" || jobCount(t, d) != 1 {
		t.Fatalf("after the link: status %s, jobs %d", st, jobCount(t, d))
	}
	// Clicking the link twice is normal: same slug, no second job.
	if got, err := d.ConfirmRating(ctx, "h1", lim.DailyCap); err != nil || got != slug || jobCount(t, d) != 1 {
		t.Fatalf("second click: %s %v, jobs %d", got, err, jobCount(t, d))
	}
	// The stated market waits on the row and travels on the job.
	j, err := d.ClaimJob(ctx)
	if err != nil || j == nil || j.Payload.Domain != "bandi.pl" || j.Payload.Country != "PL" || j.Payload.Language != "pl" {
		t.Fatalf("job: %+v %v", j, err)
	}

	// An expired link is refused and the row stays unconfirmed.
	old, _, _, err := d.CreateRating(ctx, RatingReq{Domain: "old.com", Email: "b@x.com", IPHash: "ip2", ConfirmHash: "h2"}, &lim)
	if err != nil {
		t.Fatal(err)
	}
	d.Exec(ctx, "UPDATE free_ratings SET confirm_expires = now() - interval '1 minute' WHERE slug = $1", old)
	if _, err := d.ConfirmRating(ctx, "h2", lim.DailyCap); !errors.Is(err, ErrNotFound) {
		t.Fatalf("an expired token: %v", err)
	}
	// Asking again rotates the token: the same slug, the old link dead, the
	// new one live.
	again, existing, _, err := d.CreateRating(ctx, RatingReq{Domain: "old.com", Email: "b@x.com", IPHash: "ip2", ConfirmHash: "h3"}, &lim)
	if err != nil || again != old || !existing {
		t.Fatalf("resubmit: %s %v %v", again, existing, err)
	}
	d.Exec(ctx, "UPDATE free_ratings SET confirm_expires = now() + interval '1 hour' WHERE confirm_hash = 'h2'")
	if _, err := d.ConfirmRating(ctx, "h2", lim.DailyCap); !errors.Is(err, ErrNotFound) {
		t.Fatalf("the rotated-out token still works: %v", err)
	}
	if got, err := d.ConfirmRating(ctx, "h3", lim.DailyCap); err != nil || got != old {
		t.Fatalf("the new token: %s %v", got, err)
	}
}

// The cap is a budget for runs, so it counts ratings whose link was opened:
// unopened requests cost nothing and must not lock strangers out.
func TestTheDailyCapCountsConfirmedRatings(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	lim := Limits{PerEmail: 99, PerIPPerDay: 99, DailyCap: 20}
	create := func(i int, hash string) {
		t.Helper()
		r := RatingReq{Domain: fmt.Sprintf("s%d.com", i), Email: fmt.Sprintf("u%d@x.co", i), IPHash: "ip", ConfirmHash: hash}
		if _, _, _, err := d.CreateRating(ctx, r, &lim); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 25 {
		create(i, fmt.Sprintf("u%d", i))
	}
	if _, err := d.ConfirmRating(ctx, "u0", lim.DailyCap); err != nil {
		t.Fatalf("25 unconfirmed rows blocked a confirm: %v", err)
	}
	for i := 1; i < 20; i++ {
		if _, err := d.ConfirmRating(ctx, fmt.Sprintf("u%d", i), lim.DailyCap); err != nil {
			t.Fatal(i, err)
		}
	}
	var lim1 *ErrLimited
	if _, err := d.ConfirmRating(ctx, "u20", lim.DailyCap); !errors.As(err, &lim1) || lim1.Reason != "daily" {
		t.Fatalf("20 confirmed rows: want the daily cap, got %v", err)
	}
	var st string
	d.QueryRow(ctx, "SELECT status FROM free_ratings WHERE confirm_hash = 'u20'").Scan(&st)
	if st != "unconfirmed" || jobCount(t, d) != 20 {
		t.Fatalf("over the cap: status %s, jobs %d", st, jobCount(t, d))
	}
}

// Past the per-domain cap a visitor is handed someone else's rating; one
// nobody confirmed is not a rating, so it neither counts nor comes back.
func TestTheSharedPathSkipsUnconfirmedRows(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	lim := Limits{PerEmail: 9, PerIPPerDay: 9, DailyCap: 9}
	for _, e := range []string{"a", "b", "c"} {
		if _, _, _, err := d.CreateRating(ctx, RatingReq{Domain: "acme.com", Email: e + "@x.co", IPHash: "ip-" + e, ConfirmHash: "h" + e}, &lim); err != nil {
			t.Fatal(err)
		}
	}
	slug, existing, shared, err := d.CreateRating(ctx, RatingReq{Domain: "acme.com", Email: "d@x.co", IPHash: "ip-d", ConfirmHash: "hd"}, &lim)
	if err != nil || existing || shared {
		t.Fatalf("three unconfirmed rows: want a fresh rating, got %s %v %v %v", slug, existing, shared, err)
	}
}

// Outreach ratings are the owner's (spec/37): stored confirmed and queued at once.
func TestAnOutreachRatingIsQueuedAtInsert(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	slug, _, _, err := d.CreateRating(ctx, RatingReq{Domain: "lead.com", Email: "me@x.co", IPHash: "ip", Source: "outreach"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var confirmed bool
	d.QueryRow(ctx, "SELECT confirmed_at IS NOT NULL FROM free_ratings WHERE slug = $1", slug).Scan(&confirmed)
	if st := statusOf(t, d, slug); st != "pending" || !confirmed || jobCount(t, d) != 1 {
		t.Fatalf("outreach: status %s, confirmed %v, jobs %d", st, confirmed, jobCount(t, d))
	}
}

// Package db is the Postgres layer: migrations, free ratings, job queue.
package db

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrations embed.FS

var ErrNotFound = errors.New("not found")

// ErrLimited is a rate-limit rejection; Reason is email|ip|daily.
type ErrLimited struct{ Reason string }

func (e *ErrLimited) Error() string { return "rate limited: " + e.Reason }

type DB struct{ *pgxpool.Pool }

func Open(ctx context.Context, url string) (*DB, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	d := &DB{pool}
	if err := d.migrate(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return d, nil
}

func (d *DB) migrate(ctx context.Context) error {
	if _, err := d.Exec(ctx, "CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())"); err != nil {
		return err
	}
	entries, err := migrations.ReadDir("migrations")
	if err != nil {
		return err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for _, e := range entries {
		var applied bool
		if err := d.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE name = $1)", e.Name()).Scan(&applied); err != nil {
			return err
		}
		if applied {
			continue
		}
		sql, _ := migrations.ReadFile("migrations/" + e.Name())
		tx, err := d.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(sql)); err != nil {
			tx.Rollback(ctx)
			return fmt.Errorf("migration %s: %w", e.Name(), err)
		}
		if _, err := tx.Exec(ctx, "INSERT INTO schema_migrations (name) VALUES ($1)", e.Name()); err != nil {
			tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

type Limits struct {
	PerEmail    int // per 30 days
	PerIPPerDay int
	DailyCap    int // global kill switch
}

type RatingRow struct {
	ID         int64
	Slug       string
	Domain     string
	Email      string
	Status     string
	Result     []byte
	Progress   []byte // what a pending run has learned so far; nil once finished
	Error      string
	Source     string // organic or outreach
	CreatedAt  time.Time
	FinishedAt *time.Time
}

// RatingReq is one ask for a free rating. Country and Language are the market
// the visitor stated, empty when none; Source empty means organic. With a
// ConfirmHash the row waits, unqueued, for its emailed link (spec/38);
// without one it is confirmed and queued at once (the owner's outreach runs).
type RatingReq struct{ Domain, Email, IPHash, Country, Language, Source, Referrer, ConfirmHash string }

// PerDomain is how many fresh free ratings one domain gets in 30 days.
const PerDomain = 3

// ConfirmTTL is how long an emailed rating link works.
const ConfirmTTL = time.Hour

// CreateRating enforces the free-rating limits and stores the row in one
// transaction. The same email asking for the same domain within 30 days gets
// its existing slug back, with its token rotated when it is still unconfirmed;
// past PerDomain, everyone gets the newest confirmed one, shared. A nil lim
// skips the email and IP caps (the owner's outreach runs). The daily cap is
// ConfirmRating's.
func (d *DB) CreateRating(ctx context.Context, r RatingReq, lim *Limits) (slug string, existing, shared bool, err error) {
	domain, email := r.Domain, r.Email
	if r.Source == "" {
		r.Source = "organic"
	}
	tx, err := d.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		return "", false, false, err
	}
	defer tx.Rollback(ctx)

	// Reuse is checked before the limits, so getting a rating back spends none.
	var status string
	err = tx.QueryRow(ctx, "SELECT slug, status FROM free_ratings WHERE domain = $1 AND email = $2 AND created_at > now() - interval '30 days' AND status <> 'failed' ORDER BY created_at DESC LIMIT 1", domain, email).Scan(&slug, &status)
	if err == nil {
		if status != "unconfirmed" || r.ConfirmHash == "" {
			return slug, true, false, nil
		}
		// A fresh link replaces the old one, which stops working.
		if _, err := tx.Exec(ctx, "UPDATE free_ratings SET confirm_hash = $2, confirm_expires = now() + $3::interval WHERE slug = $1", slug, r.ConfirmHash, ConfirmTTL.String()); err != nil {
			return "", false, false, err
		}
		return slug, true, false, tx.Commit(ctx)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", false, false, err
	}
	// Past the per-domain cap the newest done rating is shared; while every
	// live one is still pending, the newest of those. Unconfirmed rows never ran.
	err = tx.QueryRow(ctx, `SELECT slug FROM free_ratings WHERE domain = $1 AND created_at > now() - interval '30 days' AND status NOT IN ('failed', 'unconfirmed')
		AND (SELECT count(*) FROM free_ratings WHERE domain = $1 AND created_at > now() - interval '30 days' AND status NOT IN ('failed', 'unconfirmed')) >= $2
		ORDER BY status = 'done' DESC, created_at DESC LIMIT 1`, domain, PerDomain).Scan(&slug)
	if err == nil {
		return slug, true, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", false, false, err
	}
	if lim != nil {
		checks := []struct {
			reason, sql string
			arg         any
			max         int
		}{
			{"email", "SELECT count(*) FROM free_ratings WHERE email = $1 AND created_at > now() - interval '30 days'", email, lim.PerEmail},
			{"ip", "SELECT count(*) FROM free_ratings WHERE ip_hash = $1 AND created_at > now() - interval '1 day'", r.IPHash, lim.PerIPPerDay},
		}
		for _, c := range checks {
			var n int
			if err := tx.QueryRow(ctx, c.sql, c.arg).Scan(&n); err != nil {
				return "", false, false, err
			}
			if n >= c.max {
				return "", false, false, &ErrLimited{c.reason}
			}
		}
	}
	slug = strings.ReplaceAll(domain, ".", "-") + "-" + randHex(4)
	if r.ConfirmHash != "" {
		_, err := tx.Exec(ctx, `INSERT INTO free_ratings (slug, domain, email, ip_hash, source, referrer, status, confirm_hash, confirm_expires, country, language)
			VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), 'unconfirmed', $7, now() + $8::interval, NULLIF($9, ''), NULLIF($10, ''))`,
			slug, domain, email, r.IPHash, r.Source, r.Referrer, r.ConfirmHash, ConfirmTTL.String(), r.Country, r.Language)
		if err != nil {
			return "", false, false, err
		}
		return slug, false, false, tx.Commit(ctx)
	}
	var id int64
	if err := tx.QueryRow(ctx, "INSERT INTO free_ratings (slug, domain, email, ip_hash, source, referrer, confirmed_at) VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), now()) RETURNING id", slug, domain, email, r.IPHash, r.Source, r.Referrer).Scan(&id); err != nil {
		return "", false, false, err
	}
	if err := queueRating(ctx, tx, id, domain, r.Country, r.Language); err != nil {
		return "", false, false, err
	}
	return slug, false, false, tx.Commit(ctx)
}

func queueRating(ctx context.Context, tx pgx.Tx, id int64, domain, country, language string) error {
	_, err := tx.Exec(ctx, "INSERT INTO jobs (kind, payload) VALUES ('free_rating', jsonb_build_object('rating_id', $1::bigint, 'domain', $2::text, 'country', $3::text, 'language', $4::text))", id, domain, country, language)
	return err
}

// ConfirmRating starts the rating whose emailed link carries this token
// hash. An unknown or expired link is ErrNotFound; a confirmed one returns
// its slug and queues nothing, since a second click is normal. The daily cap
// counts organic ratings confirmed in the last day, so unopened requests
// spend none of it; over it, the row stays unconfirmed.
func (d *DB) ConfirmRating(ctx context.Context, hash string, dailyCap int) (string, error) {
	tx, err := d.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	var id int64
	var slug, domain, country, language string
	var confirmed, expired bool
	err = tx.QueryRow(ctx, `SELECT id, slug, domain, coalesce(country, ''), coalesce(language, ''), confirmed_at IS NOT NULL, coalesce(confirm_expires < now(), false)
		FROM free_ratings WHERE confirm_hash = $1 FOR UPDATE`, hash).Scan(&id, &slug, &domain, &country, &language, &confirmed, &expired)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return "", ErrNotFound
	case err != nil:
		return "", err
	case confirmed:
		return slug, nil
	case expired:
		return "", ErrNotFound
	}
	var n int
	if err := tx.QueryRow(ctx, "SELECT count(*) FROM free_ratings WHERE confirmed_at > now() - interval '1 day' AND source <> 'outreach'").Scan(&n); err != nil {
		return "", err
	}
	if n >= dailyCap {
		return "", &ErrLimited{"daily"}
	}
	// The hash stays so a second click still finds the row; only the expiry goes.
	if _, err := tx.Exec(ctx, "UPDATE free_ratings SET status = 'pending', confirmed_at = now(), confirm_expires = NULL WHERE id = $1", id); err != nil {
		return "", err
	}
	if err := queueRating(ctx, tx, id, domain, country, language); err != nil {
		return "", err
	}
	return slug, tx.Commit(ctx)
}

func (d *DB) Rating(ctx context.Context, slug string) (RatingRow, error) {
	return d.ratingWhere(ctx, "slug = $1", slug)
}

// RatingByID is the same row by id, for the jobs that carry one.
func (d *DB) RatingByID(ctx context.Context, id int64) (RatingRow, error) {
	return d.ratingWhere(ctx, "id = $1", id)
}

// ratingWhere is the one SELECT behind both lookups; where is a literal
// from this file, never input.
func (d *DB) ratingWhere(ctx context.Context, where string, arg any) (RatingRow, error) {
	var r RatingRow
	var errText *string
	err := d.QueryRow(ctx, "SELECT id, slug, domain, email, status, result, progress, error, source, created_at, finished_at FROM free_ratings WHERE "+where, arg).
		Scan(&r.ID, &r.Slug, &r.Domain, &r.Email, &r.Status, &r.Result, &r.Progress, &errText, &r.Source, &r.CreatedAt, &r.FinishedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrNotFound
	}
	if errText != nil {
		r.Error = *errText
	}
	return r, err
}

func (d *DB) FinishRating(ctx context.Context, id int64, result []byte, cost float64, errText string) error {
	status := "done"
	if errText != "" {
		status = "failed"
	}
	_, err := d.Exec(ctx, `UPDATE free_ratings SET status = $2, result = $3, cost_usd = $4, error = NULLIF($5, ''), progress = NULL, finished_at = now(),
		engines = engine_stats($3::jsonb, $4) WHERE id = $1`,
		id, status, result, cost, errText)
	return err
}

// SetProgress replaces the live snapshot of a pending rating. The worker
// calls it often and treats a failure as a log line, never as a failed run.
func (d *DB) SetProgress(ctx context.Context, id int64, progress []byte) error {
	_, err := d.Exec(ctx, "UPDATE free_ratings SET progress = $2 WHERE id = $1 AND status = 'pending'", id, progress)
	return err
}

type Payload struct {
	RatingID int64  `json:"rating_id,omitempty"` // free_rating
	Domain   string `json:"domain,omitempty"`
	Country  string `json:"country,omitempty"`  // free_rating: the market the visitor stated
	Language string `json:"language,omitempty"` // free_rating
	SiteID   int64  `json:"site_id,omitempty"`  // weekly_run, verify, rewrite
	RunID    int64  `json:"run_id,omitempty"`
	FixKey   string `json:"fix_key,omitempty"`  // verify
	DraftID  int64  `json:"draft_id,omitempty"` // rewrite
	Step     int    `json:"step,omitempty"`     // lead_mail
}

type Job struct {
	ID       int64
	Kind     string
	Payload  Payload
	Attempts int
}

const maxAttempts = 3

// LockTTL is how long a lock is honoured after the last heartbeat. A running
// job refreshes locked_at well inside this window, so the window has to
// outlive a missed beat, not the job: jobs run far longer than this and a
// rolling deploy that overlaps two workers must not re-claim one mid-flight.
// Only a dead worker's job goes stale, and it is retried this soon.
const LockTTL = 10 * time.Minute

// runnable is the job the queue will hand out: not done, due, attempts left,
// and either unlocked or holding a lock nobody has refreshed. $1 is
// maxAttempts, $2 the lock TTL in seconds.
const runnable = `done_at IS NULL AND run_after <= now() AND attempts < $1
	AND (locked_at IS NULL OR locked_at < now() - make_interval(secs => $2))`

// ClaimJob locks one runnable job (FOR UPDATE SKIP LOCKED).
func (d *DB) ClaimJob(ctx context.Context) (*Job, error) {
	var j Job
	err := d.QueryRow(ctx, `
		UPDATE jobs SET locked_at = now(), attempts = attempts + 1
		WHERE id = (
			SELECT id FROM jobs
			WHERE `+runnable+`
			ORDER BY run_after
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		RETURNING id, kind, payload, attempts`, maxAttempts, LockTTL.Seconds()).Scan(&j.ID, &j.Kind, &j.Payload, &j.Attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &j, err
}

// TouchJob refreshes a running job's lock. The worker calls it on a timer
// while the job runs; a failure is a log line, not a failed job.
func (d *DB) TouchJob(ctx context.Context, id int64) error {
	_, err := d.Exec(ctx, "UPDATE jobs SET locked_at = now() WHERE id = $1 AND done_at IS NULL", id)
	return err
}

// FinishJob marks success, or schedules a retry one minute later. After the
// last attempt the job is closed with its error kept.
func (d *DB) FinishJob(ctx context.Context, id int64, jobErr error) error {
	if jobErr == nil {
		_, err := d.Exec(ctx, "UPDATE jobs SET done_at = now(), locked_at = NULL WHERE id = $1", id)
		return err
	}
	msg := jobErr.Error()
	if len(msg) > 1000 {
		msg = msg[:1000]
	}
	_, err := d.Exec(ctx, `UPDATE jobs SET locked_at = NULL, last_error = $2,
		run_after = now() + interval '1 minute',
		done_at = CASE WHEN attempts >= $3 THEN now() ELSE NULL END WHERE id = $1`, id, msg, maxAttempts)
	return err
}

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

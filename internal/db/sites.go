package db

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type Site struct {
	ID     int64
	UserID int64
	Domain string
	Slug   string // the free rating it was claimed from; empty for a bare site
	// The market tracked runs ask in: ISO 3166-1 alpha-2 and ISO 639-1, both
	// empty for US English. See spec/14.
	Country  string
	Language string
	// What the crawlers saw last time we visited as each of them (spec/22 §5),
	// and the customer's GA4 connection (§6.2). GA4Token is a refresh token
	// encrypted at rest: it is never logged and never leaves the server.
	BotAudit    []byte
	BotAuditAt  *time.Time
	GA4Property string
	GA4Token    []byte
	// When the customer approved their questions and rivals (spec/21 §5).
	// Nil means the four steps are still ahead of them, and that is what
	// decides whether an `active` webhook starts a run (spec/20 §2).
	OnboardedAt *time.Time
}

// siteCols and scanSite are shared by every site read, so a column added here
// cannot reach one caller and not another.
const siteCols = `s.id, s.user_id, s.domain, COALESCE(f.slug, ''), s.country, s.language,
	s.bot_audit, s.bot_audit_at, s.ga4_property, s.ga4_token, s.onboarded_at`

func scanSite(row pgx.Row) (Site, error) {
	var s Site
	err := row.Scan(&s.ID, &s.UserID, &s.Domain, &s.Slug, &s.Country, &s.Language,
		&s.BotAudit, &s.BotAuditAt, &s.GA4Property, &s.GA4Token, &s.OnboardedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, ErrNotFound
	}
	return s, err
}

// SetBotAudit stores what the AI crawlers got on the site itself, so the
// newest audit is one read wherever the site is (spec/22 §5). The date is the
// server's, never the caller's: it is what the daily limit is measured from.
func (d *DB) SetBotAudit(ctx context.Context, siteID int64, audit []byte) error {
	_, err := d.Exec(ctx, `UPDATE sites SET bot_audit = $2, bot_audit_at = now() WHERE id = $1`, siteID, audit)
	return err
}

// EnqueueAudit queues one bot audit for a site, unless one is already
// waiting. It is a job, never a run: an audit measures the site, not a week.
func (d *DB) EnqueueAudit(ctx context.Context, siteID int64) error {
	_, err := d.Exec(ctx, `INSERT INTO jobs (kind, payload)
		SELECT 'audit', jsonb_build_object('site_id', $1::bigint)
		WHERE NOT EXISTS (SELECT 1 FROM jobs WHERE kind = 'audit' AND done_at IS NULL
			AND payload->>'site_id' = $1::text)`, siteID)
	return err
}

// FinishOnboarding marks the four steps done and reports whether this call
// is the one that did it. The check is in the UPDATE rather than in the
// caller, so two clicks on "Run it now" cannot both believe they were first
// and queue two first runs.
func (d *DB) FinishOnboarding(ctx context.Context, siteID int64) (bool, error) {
	tag, err := d.Exec(ctx, `UPDATE sites SET onboarded_at = now() WHERE id = $1 AND onboarded_at IS NULL`, siteID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// ViewedRun records the newest report this site has opened: half of spec/19
// §7.1's activation, which is onboarding finished AND the first report read.
// It only ever moves forward, so opening an old run does not un-record a
// newer one.
func (d *DB) ViewedRun(ctx context.Context, siteID, runID int64) error {
	_, err := d.Exec(ctx, `UPDATE sites SET last_viewed_run_id = $2
		WHERE id = $1 AND (last_viewed_run_id IS NULL OR last_viewed_run_id < $2)`, siteID, runID)
	return err
}

// SetMarket stores the country and language tracked runs ask in. Empty means
// the engine's own default, so clearing is storing empty, not null.
func (d *DB) SetMarket(ctx context.Context, siteID int64, country, language string) error {
	_, err := d.Exec(ctx, `UPDATE sites SET country = $2, language = $3 WHERE id = $1`, siteID, country, language)
	return err
}

type Query struct {
	ID     int64
	Text   string
	Source string // auto|user
	Note   string // why a customer's row looks off their market; empty when not
}

// QueryLabel is what the labeller said about one active query this run.
type QueryLabel struct {
	Text   string
	Off    bool   // fit == "off"
	Advice bool   // shape == "advice"
	Why    string // the labeller's clause, may be empty
}

// RetiredQuery is a query the runs stopped asking, with the reason, so the
// customer can see why and put it back.
type RetiredQuery struct {
	ID        int64
	Text      string
	Reason    string
	RetiredAt time.Time
}

// deadRunsToRetire is how many consecutive runs with no brand recommended
// retire a query: two, so one bad engine day does not throw a query away.
const deadRunsToRetire = 2

// offRunsToRetire is the same rule for "off your market" labels (spec/29).
const offRunsToRetire = 2

// The query and competitor caps used to be constants here, 50 and 5 for
// everyone. They are per-plan now and live with the plan table:
// billing.Limits(user.Plan). spec/21 §8.

func (d *DB) SiteByUser(ctx context.Context, userID int64) (Site, error) {
	return scanSite(d.QueryRow(ctx, `
		SELECT `+siteCols+`
		FROM sites s LEFT JOIN free_ratings f ON f.id = s.free_rating_id
		WHERE s.user_id = $1`, userID))
}

func (d *DB) SiteByID(ctx context.Context, id int64) (Site, error) {
	return scanSite(d.QueryRow(ctx, `
		SELECT `+siteCols+`
		FROM sites s LEFT JOIN free_ratings f ON f.id = s.free_rating_id
		WHERE s.id = $1`, id))
}

// CreateSite starts tracking a domain with no history behind it.
func (d *DB) CreateSite(ctx context.Context, userID int64, domain string) (Site, error) {
	s := Site{UserID: userID, Domain: domain}
	err := d.QueryRow(ctx, `INSERT INTO sites (user_id, domain) VALUES ($1, $2) RETURNING id`, userID, domain).Scan(&s.ID)
	if isDuplicate(err) {
		return s, ErrDuplicate
	}
	return s, err
}

// ClaimableRating is the most recent free rating for this address that no
// account has claimed yet: finished, so a new customer starts from work
// already done, or still pending, so the account can watch it run.
func (d *DB) ClaimableRating(ctx context.Context, email string) (RatingRow, error) {
	var r RatingRow
	err := d.QueryRow(ctx, `
		SELECT f.id, f.slug, f.domain, f.status, f.result, f.created_at
		FROM free_ratings f
		WHERE f.email = $1 AND f.status <> 'failed'
		  AND NOT EXISTS (SELECT 1 FROM sites s WHERE s.free_rating_id = f.id)
		ORDER BY f.created_at DESC LIMIT 1`, email).
		Scan(&r.ID, &r.Slug, &r.Domain, &r.Status, &r.Result, &r.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrNotFound
	}
	return r, err
}

// ClaimSite creates the site and seeds it from a free rating in one
// transaction. The email match is part of the SQL, so a slug alone is never
// enough to attach somebody else's rating to your account. A bare site for
// the same domain takes the rating instead of refusing it; any other site
// the account already has is ErrDuplicate.
func (d *DB) ClaimSite(ctx context.Context, userID int64, slug, email string, queries, competitors []string) (Site, error) {
	var s Site
	tx, err := d.Begin(ctx)
	if err != nil {
		return s, err
	}
	defer tx.Rollback(ctx)

	var ratingID int64
	var domain string
	err = tx.QueryRow(ctx,
		`SELECT id, domain FROM free_ratings WHERE slug = $1 AND email = $2 AND status = 'done'`, slug, email).
		Scan(&ratingID, &domain)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, ErrNotFound
	}
	if err != nil {
		return s, err
	}
	s = Site{UserID: userID, Domain: domain, Slug: slug}
	if err := tx.QueryRow(ctx,
		`INSERT INTO sites (user_id, domain, free_rating_id) VALUES ($1, $2, $3)
		 ON CONFLICT (user_id) DO UPDATE SET free_rating_id = EXCLUDED.free_rating_id
		 WHERE sites.free_rating_id IS NULL AND sites.domain = EXCLUDED.domain
		 RETURNING id`,
		userID, domain, ratingID).Scan(&s.ID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) || isDuplicate(err) {
			return s, ErrDuplicate
		}
		return s, err
	}
	if err := insertQueries(ctx, tx, s.ID, queries, "auto"); err != nil {
		return s, err
	}
	if err := insertCompetitors(ctx, tx, s.ID, competitors); err != nil {
		return s, err
	}
	return s, tx.Commit(ctx)
}

func insertQueries(ctx context.Context, tx pgx.Tx, siteID int64, texts []string, source string) error {
	for _, t := range texts {
		if t = strings.TrimSpace(t); t == "" {
			continue
		}
		// Re-adding a retired query restores it, as the customer's own.
		if _, err := tx.Exec(ctx,
			`INSERT INTO queries (site_id, text, source) VALUES ($1, $2, $3)
			 ON CONFLICT (site_id, lower(text)) DO UPDATE
			   SET retired_at = NULL, retire_reason = NULL, dead_runs = 0, off_runs = 0, note = NULL, text = EXCLUDED.text, source = EXCLUDED.source
			 WHERE queries.retired_at IS NOT NULL`, siteID, t, source); err != nil {
			return err
		}
	}
	return nil
}

func insertCompetitors(ctx context.Context, tx pgx.Tx, siteID int64, names []string) error {
	for _, n := range names {
		if n = strings.TrimSpace(n); n == "" {
			continue
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO competitors (site_id, name) VALUES ($1, $2)
			 ON CONFLICT (site_id, lower(name)) DO NOTHING`, siteID, n); err != nil {
			return err
		}
	}
	return nil
}

func (d *DB) Queries(ctx context.Context, siteID int64) ([]Query, error) {
	rows, err := d.Query(ctx, `SELECT id, text, source, COALESCE(note, '') FROM queries WHERE site_id = $1 AND retired_at IS NULL ORDER BY id`, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Query{}
	for rows.Next() {
		var q Query
		if err := rows.Scan(&q.ID, &q.Text, &q.Source, &q.Note); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

// SetQueries replaces the list: what the editor sends is what the site tracks.
func (d *DB) SetQueries(ctx context.Context, siteID int64, texts []string) error {
	tx, err := d.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `DELETE FROM queries WHERE site_id = $1 AND retired_at IS NULL`, siteID); err != nil {
		return err
	}
	if err := insertQueries(ctx, tx, siteID, texts, "user"); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// AddQueries keeps the customer's list and appends anything new a run
// generated, without disturbing what they wrote.
func (d *DB) AddQueries(ctx context.Context, siteID int64, texts []string) error {
	tx, err := d.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := insertQueries(ctx, tx, siteID, texts, "auto"); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (d *DB) RetiredQueries(ctx context.Context, siteID int64) ([]RetiredQuery, error) {
	rows, err := d.Query(ctx, `SELECT id, text, retire_reason, retired_at FROM queries WHERE site_id = $1 AND retired_at IS NOT NULL ORDER BY retired_at DESC, id`, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RetiredQuery{}
	for rows.Next() {
		var q RetiredQuery
		if err := rows.Scan(&q.ID, &q.Text, &q.Reason, &q.RetiredAt); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

// RecordQueryResults notes which active queries a run found dead (no engine
// recommended anyone) and, when labels is not nil, which the labeller read as
// off the site's market this week (spec/29). Counts reset for the rest. Dead
// deadRunsToRetire runs in a row retires; off as many runs retires a
// generated row and only flags the customer's own. nil labels means the
// labeller failed: off counts and notes are left as they were. Returns what
// was retired.
func (d *DB) RecordQueryResults(ctx context.Context, siteID int64, dead []string, labels []QueryLabel) ([]string, error) {
	key := func(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
	isDead := map[string]bool{}
	for _, q := range dead {
		isDead[key(q)] = true
	}
	label := map[string]QueryLabel{}
	for _, l := range labels {
		label[key(l.Text)] = l
	}
	tx, err := d.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	type row struct {
		id                int64
		text, source      string
		deadRuns, offRuns int
		note              *string
	}
	rows, err := tx.Query(ctx, `SELECT id, text, source, dead_runs, off_runs, note FROM queries
		WHERE site_id = $1 AND retired_at IS NULL FOR UPDATE`, siteID)
	if err != nil {
		return nil, err
	}
	var active []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.text, &r.source, &r.deadRuns, &r.offRuns, &r.note); err != nil {
			rows.Close()
			return nil, err
		}
		active = append(active, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var retired []string
	for _, r := range active {
		k := key(r.text)
		// A row the run did not label (labeller failed, or the plan cap
		// left it out) keeps its off count and note as they were.
		l, labelled := label[k]
		if isDead[k] {
			r.deadRuns++
		} else {
			r.deadRuns = 0
		}
		if labelled {
			if l.Off {
				r.offRuns++
			} else {
				r.offRuns, r.note = 0, nil
			}
		}
		why := l.Why
		if why == "" {
			why = "not about what the site sells now"
		}
		var reason *string
		switch {
		case r.deadRuns >= deadRunsToRetire && l.Advice:
			reason = ptr(fmt.Sprintf("engines answer this with advice, not a shortlist (%d runs)", deadRunsToRetire))
		case r.deadRuns >= deadRunsToRetire:
			reason = ptr(fmt.Sprintf("no engine recommended anyone for this in %d runs", deadRunsToRetire))
		case labelled && r.offRuns >= offRunsToRetire && r.source == "auto":
			reason = ptr("off your market: " + why)
		case labelled && r.offRuns >= offRunsToRetire:
			r.note = ptr("looks off your market: " + why)
		}
		if reason != nil {
			retired = append(retired, r.text)
		}
		if _, err := tx.Exec(ctx, `UPDATE queries SET dead_runs = $2, off_runs = $3, note = $4,
			retired_at = CASE WHEN $5::text IS NULL THEN NULL ELSE now() END, retire_reason = $5 WHERE id = $1`,
			r.id, r.deadRuns, r.offRuns, r.note, reason); err != nil {
			return nil, err
		}
	}
	return retired, tx.Commit(ctx)
}

func ptr(s string) *string { return &s }

func (d *DB) Competitors(ctx context.Context, siteID int64) ([]string, error) {
	rows, err := d.Query(ctx, `SELECT name FROM competitors WHERE site_id = $1 ORDER BY id`, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (d *DB) SetCompetitors(ctx context.Context, siteID int64, names []string) error {
	tx, err := d.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `DELETE FROM competitors WHERE site_id = $1`, siteID); err != nil {
		return err
	}
	if err := insertCompetitors(ctx, tx, siteID, names); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// FixDone is a fix the customer marked done, with the numbers at that moment.
// VerifiedAt is the first re-crawl that found the change live; until then
// VerifyNote says what is still missing, or is empty before the first check.
type FixDone struct {
	Key        string
	MarkedAt   time.Time
	Baseline   []byte
	VerifiedAt *time.Time
	VerifyNote string
}

// SetFixVerified records a verification pass. The first date a fix was seen
// live stands; a later miss cannot unverify it, only refresh the note.
func (d *DB) SetFixVerified(ctx context.Context, siteID int64, key string, verified bool, note string) error {
	_, err := d.Exec(ctx, `UPDATE fixes_done SET
		verified_at = CASE WHEN $3 THEN COALESCE(verified_at, now()) ELSE verified_at END,
		verify_note = CASE WHEN $3 THEN '' ELSE $4 END
		WHERE site_id = $1 AND fix_key = $2`, siteID, key, verified, note)
	return err
}

// EnqueueVerify queues a re-crawl for one fix, unless one is already waiting
// for the same site and fix. It is a job, never a run.
// VerifyCooldown is how long a fix waits before another verification of it
// can be queued. The "one pending at a time" rule alone did not bound this:
// mark, let the job finish, unmark, mark again queued a fresh ten-page crawl
// every cycle, on the worker paying customers share, from a checkbox behind
// `authed` rather than behind the plan. A customer who genuinely re-does the
// work inside the hour is not left waiting on it either — every weekly run
// re-checks each unverified fix (spec/21 §4.1), which is the path that
// matters for the slow case.
const VerifyCooldown = time.Hour

func (d *DB) EnqueueVerify(ctx context.Context, siteID int64, key string) error {
	_, err := d.Exec(ctx, `INSERT INTO jobs (kind, payload)
		SELECT 'verify', jsonb_build_object('site_id', $1::bigint, 'fix_key', $2::text)
		WHERE NOT EXISTS (SELECT 1 FROM jobs WHERE kind = 'verify'
			AND payload->>'site_id' = $1::text AND payload->>'fix_key' = $2
			AND (done_at IS NULL OR run_after > now() - $3::interval))`,
		siteID, key, VerifyCooldown.String())
	return err
}

// UnverifiedFixes are the keys marked done and not yet seen live, for the
// weekly run to check again.
func (d *DB) UnverifiedFixes(ctx context.Context, siteID int64) ([]string, error) {
	rows, err := d.Query(ctx, `SELECT fix_key FROM fixes_done WHERE site_id = $1 AND verified_at IS NULL ORDER BY marked_at`, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// MarkFixDone records the fix and the baseline it is measured against. Marking
// an already-marked fix keeps the first baseline: the comparison is to when
// the work was done, not to the last time a button was pressed.
func (d *DB) MarkFixDone(ctx context.Context, siteID int64, key string, baseline []byte) error {
	_, err := d.Exec(ctx, `INSERT INTO fixes_done (site_id, fix_key, baseline) VALUES ($1, $2, $3)
		ON CONFLICT (site_id, fix_key) DO NOTHING`, siteID, key, baseline)
	return err
}

func (d *DB) UnmarkFix(ctx context.Context, siteID int64, key string) error {
	_, err := d.Exec(ctx, `DELETE FROM fixes_done WHERE site_id = $1 AND fix_key = $2`, siteID, key)
	return err
}

func (d *DB) FixesDone(ctx context.Context, siteID int64) ([]FixDone, error) {
	rows, err := d.Query(ctx, `SELECT fix_key, marked_at, baseline, verified_at, verify_note FROM fixes_done WHERE site_id = $1 ORDER BY marked_at`, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []FixDone{}
	for rows.Next() {
		var f FixDone
		if err := rows.Scan(&f.Key, &f.MarkedAt, &f.Baseline, &f.VerifiedAt, &f.VerifyNote); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

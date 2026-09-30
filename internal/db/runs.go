package db

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type Run struct {
	ID     int64
	SiteID int64
	// weekly (the Monday scheduler) | manual (the dashboard) |
	// first (onboarding approved the list, or the plan turned active on a
	// site that had already approved it: spec/21 §5, spec/20 §2)
	Kind       string
	Status     string // pending|done|failed
	Result     []byte // the stored rating.Rating, nil until done
	Progress   []byte // what a pending run has learned so far; NULL once it finishes
	CostUSD    float64
	Error      string
	CreatedAt  time.Time
	FinishedAt *time.Time
}

// ErrTooSoon is a second run for a site within 24 hours of the last one: it
// would sample the same answers again, so both the dashboard and the
// scheduler are refused. A rolling window, not a UTC day: midnight UTC is
// nobody's midnight (spec/35 §1).
var ErrTooSoon = errors.New("ran in the last 24 hours")

// runGap is the least time between two runs of one site, as a Postgres
// interval so CreateRun and NextRunAt read the same rule.
const runGap = `interval '24 hours'`

// CreateRun records a pending run of the given kind and queues the job that
// performs it, in one transaction. The partial unique index on pending runs
// turns a second call while one is waiting into ErrDuplicate, so a site
// never has two in flight; a run created in the last 24 hours, whatever its
// status, is ErrTooSoon. The gap is a query, not a constraint, because it
// depends on now(); the pending index covers the only realistic race, two
// clicks at once.
func (d *DB) CreateRun(ctx context.Context, siteID int64, kind string) (int64, error) {
	tx, err := d.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	var status string
	err = tx.QueryRow(ctx, `SELECT status FROM runs WHERE site_id = $1
		AND created_at > now() - `+runGap+`
		ORDER BY created_at DESC LIMIT 1`, siteID).Scan(&status)
	switch {
	case err == nil && status == "pending":
		return 0, ErrDuplicate
	case err == nil:
		return 0, ErrTooSoon
	case !errors.Is(err, pgx.ErrNoRows):
		return 0, err
	}
	var id int64
	if err := tx.QueryRow(ctx, `INSERT INTO runs (site_id, kind) VALUES ($1, $2) RETURNING id`, siteID, kind).Scan(&id); err != nil {
		if isDuplicate(err) {
			return 0, ErrDuplicate
		}
		return 0, err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO jobs (kind, payload) VALUES ('weekly_run', jsonb_build_object('site_id', $1::bigint, 'run_id', $2::bigint))`,
		siteID, id); err != nil {
		return 0, err
	}
	return id, tx.Commit(ctx)
}

// NextRunAt is when the site may start its next run: the newest run's start
// plus 24 hours, or nil when that has passed and a run may start now.
func (d *DB) NextRunAt(ctx context.Context, siteID int64) (*time.Time, error) {
	var next *time.Time
	err := d.QueryRow(ctx, `SELECT max(created_at) + `+runGap+` FROM runs WHERE site_id = $1
		HAVING max(created_at) + `+runGap+` > now()`, siteID).Scan(&next)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return next, err
}

// ManualRunsSince counts the runs the customer started after since, whatever
// their status: a failed run spent money too. Scheduled runs are the plan's
// and do not count against the customer's three a week.
func (d *DB) ManualRunsSince(ctx context.Context, siteID int64, since time.Time) (int, error) {
	var n int
	err := d.QueryRow(ctx, `SELECT count(*) FROM runs WHERE site_id = $1 AND kind = 'manual' AND created_at > $2`, siteID, since).Scan(&n)
	return n, err
}

// SpendToday is what tracked runs have cost since midnight UTC, across every
// site, done or failed: the number the daily cap reads before a run spends.
func (d *DB) SpendToday(ctx context.Context) (float64, error) {
	var n float64
	err := d.QueryRow(ctx, `SELECT coalesce(sum(cost_usd), 0)::float8 FROM runs
		WHERE finished_at >= date_trunc('day', now() at time zone 'utc') at time zone 'utc'`).Scan(&n)
	return n, err
}

// runCols is the one column list every run reader uses, so a new column
// reaches all of them or none.
const runCols = `id, site_id, kind, status, result, progress, cost_usd::float8, COALESCE(error, ''), created_at, finished_at`

func scanRun(row pgx.Row) (Run, error) {
	var r Run
	err := row.Scan(&r.ID, &r.SiteID, &r.Kind, &r.Status, &r.Result, &r.Progress, &r.CostUSD, &r.Error, &r.CreatedAt, &r.FinishedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrNotFound
	}
	return r, err
}

func (d *DB) Run(ctx context.Context, id int64) (Run, error) {
	return scanRun(d.QueryRow(ctx, `SELECT `+runCols+` FROM runs WHERE id = $1`, id))
}

// FinishRun stores the outcome. An error text marks the run failed and is
// kept, so the Runs page can say why.
func (d *DB) FinishRun(ctx context.Context, id int64, result []byte, cost float64, errText string) error {
	status := "done"
	if errText != "" {
		status = "failed"
	}
	// engines is derived in SQL from the result, the same expression the
	// migration used to backfill history. The live snapshot is cleared here
	// exactly as FinishRating clears a free rating's: a finished run's
	// progress is its report.
	_, err := d.Exec(ctx,
		`UPDATE runs SET status = $2, result = $3, cost_usd = $4, error = NULLIF($5, ''), progress = NULL, finished_at = now(),
		 engines = engine_stats($3::jsonb, $4) WHERE id = $1`,
		id, status, result, cost, errText)
	return err
}

// SetRunProgress replaces the live snapshot of a pending run, the twin of
// SetProgress for a free rating. The worker calls it on every stage and
// every answer and treats a failure as a log line, never as a failed run.
func (d *DB) SetRunProgress(ctx context.Context, id int64, progress []byte) error {
	_, err := d.Exec(ctx, "UPDATE runs SET progress = $2 WHERE id = $1 AND status = 'pending'", id, progress)
	return err
}

// Runs lists a site's tracked runs, newest first.
func (d *DB) Runs(ctx context.Context, siteID int64) ([]Run, error) {
	rows, err := d.Query(ctx, `SELECT `+runCols+` FROM runs WHERE site_id = $1 ORDER BY created_at DESC, id DESC`, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Run{}
	for rows.Next() {
		r, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// entitled is the set of accounts User.Entitled says may spend right now.
// It exists so ActiveSites does not have to restate the rule in SQL: the
// literal that used to live there (`plan_status IN ('active','past_due')`)
// was a second definition of entitlement, and a second definition is how the
// scheduler and the API come to disagree.
//
// ponytail: reads every users row and filters in Go. That is fine while the
// accounts are in the hundreds and this runs once a week from the cron; if
// the table grows, narrow the SELECT, never the rule.
func (d *DB) entitled(ctx context.Context, now time.Time) (map[int64]bool, error) {
	rows, err := d.Query(ctx, `SELECT id, plan_status, period_end, cancel_at_period_end FROM users`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]bool{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.PlanStatus, &u.PeriodEnd, &u.CancelAtPeriodEnd); err != nil {
			return nil, err
		}
		if u.Entitled(now) {
			out[u.ID] = true
		}
	}
	return out, rows.Err()
}

// ActiveSites are the sites whose account is entitled: the ones a weekly run
// is for. The decision is User.Entitled, the same function the API gate and
// the worker's re-check ask.
func (d *DB) ActiveSites(ctx context.Context) ([]Site, error) {
	paying, err := d.entitled(ctx, time.Now())
	if err != nil {
		return nil, err
	}
	rows, err := d.Query(ctx, `
		SELECT `+siteCols+`
		FROM sites s
		LEFT JOIN free_ratings f ON f.id = s.free_rating_id
		ORDER BY s.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Site{}
	for rows.Next() {
		s, err := scanSite(rows)
		if err != nil {
			return nil, err
		}
		if paying[s.UserID] {
			out = append(out, s)
		}
	}
	return out, rows.Err()
}

// LatestRun is the newest finished tracked run for a site, the one the
// dashboard should be showing. ErrNotFound when the site has never had one.
func (d *DB) LatestRun(ctx context.Context, siteID int64) (Run, error) {
	return scanRun(d.QueryRow(ctx, `SELECT `+runCols+` FROM runs WHERE site_id = $1 AND status = 'done' AND result IS NOT NULL
		ORDER BY created_at DESC LIMIT 1`, siteID))
}

// RunForSite loads one run, with ownership in the query rather than in the
// caller, so a run id alone can never read another account's report.
func (d *DB) RunForSite(ctx context.Context, siteID, runID int64) (Run, error) {
	return scanRun(d.QueryRow(ctx, `SELECT `+runCols+` FROM runs WHERE id = $1 AND site_id = $2`, runID, siteID))
}

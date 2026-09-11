package db

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type Run struct {
	ID         int64
	SiteID     int64
	Status     string // pending|done|failed
	Result     []byte // the stored rating.Rating, nil until done
	CostUSD    float64
	Error      string
	CreatedAt  time.Time
	FinishedAt *time.Time
}

// CreateRun records a pending run and queues the job that performs it, in one
// transaction. The partial unique index on pending runs turns a second call
// while one is waiting into ErrDuplicate, so a site never has two in flight.
func (d *DB) CreateRun(ctx context.Context, siteID int64) (int64, error) {
	tx, err := d.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	var id int64
	if err := tx.QueryRow(ctx, `INSERT INTO runs (site_id) VALUES ($1) RETURNING id`, siteID).Scan(&id); err != nil {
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

// RunsSince counts the runs a site created after since, whatever their
// status: a failed run spent money too.
func (d *DB) RunsSince(ctx context.Context, siteID int64, since time.Time) (int, error) {
	var n int
	err := d.QueryRow(ctx, `SELECT count(*) FROM runs WHERE site_id = $1 AND created_at > $2`, siteID, since).Scan(&n)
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

func (d *DB) Run(ctx context.Context, id int64) (Run, error) {
	var r Run
	var errText *string
	err := d.QueryRow(ctx,
		`SELECT id, site_id, status, result, cost_usd::float8, error, created_at, finished_at FROM runs WHERE id = $1`, id).
		Scan(&r.ID, &r.SiteID, &r.Status, &r.Result, &r.CostUSD, &errText, &r.CreatedAt, &r.FinishedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrNotFound
	}
	if errText != nil {
		r.Error = *errText
	}
	return r, err
}

// FinishRun stores the outcome. An error text marks the run failed and is
// kept, so the Runs page can say why.
func (d *DB) FinishRun(ctx context.Context, id int64, result []byte, cost float64, errText string) error {
	status := "done"
	if errText != "" {
		status = "failed"
	}
	// engines is derived in SQL from the result, the same expression the
	// migration used to backfill history.
	_, err := d.Exec(ctx,
		`UPDATE runs SET status = $2, result = $3, cost_usd = $4, error = NULLIF($5, ''), finished_at = now(),
		 engines = engine_stats($3::jsonb, $4) WHERE id = $1`,
		id, status, result, cost, errText)
	return err
}

// Runs lists a site's tracked runs, newest first.
func (d *DB) Runs(ctx context.Context, siteID int64) ([]Run, error) {
	rows, err := d.Query(ctx,
		`SELECT id, site_id, status, result, cost_usd::float8, COALESCE(error, ''), created_at, finished_at
		 FROM runs WHERE site_id = $1 ORDER BY created_at DESC, id DESC`, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Run{}
	for rows.Next() {
		var r Run
		if err := rows.Scan(&r.ID, &r.SiteID, &r.Status, &r.Result, &r.CostUSD, &r.Error, &r.CreatedAt, &r.FinishedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ActiveSites are the sites whose account is paying: the ones a weekly run
// is for. past_due counts, as it does everywhere else, so a card hiccup does
// not silently skip a week.
func (d *DB) ActiveSites(ctx context.Context) ([]Site, error) {
	rows, err := d.Query(ctx, `
		SELECT `+siteCols+`
		FROM sites s
		JOIN users u ON u.id = s.user_id
		LEFT JOIN free_ratings f ON f.id = s.free_rating_id
		WHERE u.plan_status IN ('active', 'past_due')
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
		out = append(out, s)
	}
	return out, rows.Err()
}

// LatestRun is the newest finished tracked run for a site, the one the
// dashboard should be showing. ErrNotFound when the site has never had one.
func (d *DB) LatestRun(ctx context.Context, siteID int64) (Run, error) {
	var r Run
	err := d.QueryRow(ctx, `SELECT id, site_id, status, result, cost_usd, created_at, finished_at
		FROM runs WHERE site_id = $1 AND status = 'done' AND result IS NOT NULL
		ORDER BY created_at DESC LIMIT 1`, siteID).
		Scan(&r.ID, &r.SiteID, &r.Status, &r.Result, &r.CostUSD, &r.CreatedAt, &r.FinishedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrNotFound
	}
	return r, err
}

// RunForSite loads one run, with ownership in the query rather than in the
// caller, so a run id alone can never read another account's report.
func (d *DB) RunForSite(ctx context.Context, siteID, runID int64) (Run, error) {
	var r Run
	var errText *string
	err := d.QueryRow(ctx, `SELECT id, site_id, status, result, error, cost_usd, created_at, finished_at
		FROM runs WHERE id = $1 AND site_id = $2`, runID, siteID).
		Scan(&r.ID, &r.SiteID, &r.Status, &r.Result, &errText, &r.CostUSD, &r.CreatedAt, &r.FinishedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrNotFound
	}
	if errText != nil {
		r.Error = *errText
	}
	return r, err
}

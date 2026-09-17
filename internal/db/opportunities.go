package db

import (
	"context"
	"errors"
	"time"
)

// OpportunityRow is the stored half of an opportunity: the status a page keeps
// between runs, and the run that proved a win (spec/22 §4.2). What a run
// counted about the page lives in the rating; merging the two is not storage's
// business.
type OpportunityRow struct {
	URL       string
	Status    string // new|contacted|won|skip
	WonRunID  *int64 // the run whose answers first cited it beside us
	UpdatedAt time.Time
}

// ErrBadStatus rejects a status the customer may not set. Won is counted by
// the run-end sweep, never clicked.
var ErrBadStatus = errors.New("status must be new, contacted or skip")

// UpsertOpportunityStatus records what the customer did about a page.
func (d *DB) UpsertOpportunityStatus(ctx context.Context, siteID int64, url, status string) error {
	switch status {
	case "new", "contacted", "skip":
	default:
		return ErrBadStatus
	}
	_, err := d.Exec(ctx, `INSERT INTO opportunities (site_id, url, status) VALUES ($1, $2, $3)
		ON CONFLICT (site_id, url) DO UPDATE SET status = $3, updated_at = now()`, siteID, url, status)
	return err
}

// MarkOpportunitiesWon is the storage half of the run-end sweep: the pages this
// run's answers cited while naming us are won, with the run that proved it. A
// page already won keeps its first run id, because that is when it happened.
func (d *DB) MarkOpportunitiesWon(ctx context.Context, siteID, runID int64, urls []string) error {
	if len(urls) == 0 {
		return nil
	}
	// DISTINCT: one statement may not touch the same row twice on conflict.
	_, err := d.Exec(ctx, `INSERT INTO opportunities (site_id, url, status, won_run_id)
		SELECT DISTINCT $1::bigint, u, 'won', $2::bigint FROM unnest($3::text[]) AS u
		ON CONFLICT (site_id, url) DO UPDATE SET status = 'won', won_run_id = $2, updated_at = now()
		WHERE opportunities.status <> 'won'`, siteID, runID, urls)
	return err
}

// OpportunityRows is every status this site has stored, whatever this week's
// run cited.
func (d *DB) OpportunityRows(ctx context.Context, siteID int64) ([]OpportunityRow, error) {
	rows, err := d.Query(ctx, `SELECT url, status, won_run_id, updated_at FROM opportunities WHERE site_id = $1`, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []OpportunityRow
	for rows.Next() {
		var o OpportunityRow
		if err := rows.Scan(&o.URL, &o.Status, &o.WonRunID, &o.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

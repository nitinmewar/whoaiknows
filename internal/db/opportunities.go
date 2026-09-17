package db

import (
	"context"
	"errors"
	"sort"
	"time"

	"geo/internal/rating"
)

// Opportunity is one row of the list a customer works through: what this run
// counted, plus the status that survives runs (spec/22 §4.2). A row the run no
// longer cites keeps its place and reads zero answers.
type Opportunity struct {
	rating.Opportunity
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

// ListOpportunities merges what this run counted with the stored statuses, so a
// page marked contacted, skipped or won stays on the list in a week the engines
// did not cite it. This run's pages come first, in its own rank order.
func (d *DB) ListOpportunities(ctx context.Context, siteID int64, run []rating.Opportunity) ([]Opportunity, error) {
	rows, err := d.Query(ctx, `SELECT url, status, won_run_id, updated_at FROM opportunities WHERE site_id = $1`, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	stored := map[string]Opportunity{}
	for rows.Next() {
		var o Opportunity
		if err := rows.Scan(&o.URL, &o.Status, &o.WonRunID, &o.UpdatedAt); err != nil {
			return nil, err
		}
		o.Host, o.Kind = rating.Host(o.URL), rating.Kind(o.URL)
		stored[o.URL] = o
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]Opportunity, 0, len(run)+len(stored))
	for _, x := range run {
		o := Opportunity{Opportunity: x, Status: "new"}
		if s, ok := stored[x.URL]; ok {
			o.Status, o.WonRunID, o.UpdatedAt = s.Status, s.WonRunID, s.UpdatedAt
			delete(stored, x.URL)
		}
		out = append(out, o)
	}
	rest := make([]Opportunity, 0, len(stored))
	for _, o := range stored {
		rest = append(rest, o)
	}
	sort.Slice(rest, func(i, j int) bool { return rest[i].URL < rest[j].URL })
	return append(out, rest...), nil
}

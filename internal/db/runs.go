package db

import (
	"context"
	"time"
)

type Run struct {
	ID         int64
	Status     string // pending|done|failed
	Result     []byte // the stored rating.Rating, nil until done
	CreatedAt  time.Time
	FinishedAt *time.Time
}

// Runs lists a site's tracked runs, newest first.
func (d *DB) Runs(ctx context.Context, siteID int64) ([]Run, error) {
	rows, err := d.Query(ctx,
		`SELECT id, status, result, created_at, finished_at FROM runs WHERE site_id = $1 ORDER BY created_at DESC, id DESC`, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Run{}
	for rows.Next() {
		var r Run
		if err := rows.Scan(&r.ID, &r.Status, &r.Result, &r.CreatedAt, &r.FinishedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

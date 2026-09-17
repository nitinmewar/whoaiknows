package db

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// MaxRewritesPerWeek is how many page rewrites one site may ask for in seven
// days. It is a flat number until plans exist: spec/21 §8 adds the column and
// spec/22 §7 the per-plan values (Indie 3, Company 10).
const MaxRewritesPerWeek = 10

// MaxOutreachPerWeek is the same for outreach drafts (spec/21 §8, spec/22 §7:
// Indie 5, Company 25).
const MaxOutreachPerWeek = 25

// Draft is one piece of copy written for the customer to publish or send.
// Body is nil while the job runs and when it failed; Error is then the
// sentence the page shows instead.
type Draft struct {
	ID        int64
	Kind      string // rewrite|outreach
	Target    string
	FixKey    string
	Body      []byte
	CostUSD   float64
	Error     string
	CreatedAt time.Time
}

// CreateRewrite counts the week's rewrites, stores the draft and queues its
// job in one transaction, so two clicks at once cannot slip past the limit.
// Over it, the error is *ErrLimited.
func (d *DB) CreateRewrite(ctx context.Context, siteID int64, url, fixKey string) (int64, error) {
	return d.createDraft(ctx, siteID, "rewrite", url, fixKey, nil, MaxRewritesPerWeek)
}

// CreateOutreach is the same for one external page (spec/22 §4.3). A body
// given here is a draft Go already wrote (the review-site checklist): it is
// stored finished and no job is queued.
func (d *DB) CreateOutreach(ctx context.Context, siteID int64, url string, body []byte) (int64, error) {
	return d.createDraft(ctx, siteID, "outreach", url, "", body, MaxOutreachPerWeek)
}

// createDraft counts this kind's week, stores the row and queues its job in
// one transaction, so two clicks at once cannot slip past the limit.
func (d *DB) createDraft(ctx context.Context, siteID int64, kind, url, fixKey string, body []byte, max int) (int64, error) {
	tx, err := d.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	var n int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM drafts
		WHERE site_id = $1 AND kind = $2 AND created_at > now() - interval '7 days'`, siteID, kind).Scan(&n); err != nil {
		return 0, err
	}
	if n >= max {
		return 0, &ErrLimited{kind}
	}
	var id int64
	if err := tx.QueryRow(ctx, `INSERT INTO drafts (site_id, kind, target, fix_key, body)
		VALUES ($1, $2, $3, $4, $5) RETURNING id`, siteID, kind, url, fixKey, body).Scan(&id); err != nil {
		return 0, err
	}
	if len(body) > 0 {
		return id, tx.Commit(ctx) // already written; there is nothing to run
	}
	if _, err := tx.Exec(ctx, `INSERT INTO jobs (kind, payload)
		VALUES ($1, jsonb_build_object('site_id', $2::bigint, 'draft_id', $3::bigint))`, kind, siteID, id); err != nil {
		return 0, err
	}
	return id, tx.Commit(ctx)
}

// FinishDraft stores what the job produced. A body is written only when there
// is something in it; errText is the customer's sentence, empty on success.
func (d *DB) FinishDraft(ctx context.Context, id int64, body []byte, cost float64, errText string) error {
	_, err := d.Exec(ctx, `UPDATE drafts SET body = $2, cost_usd = $3, error = NULLIF($4, '') WHERE id = $1`,
		id, body, cost, errText)
	return err
}

// Drafts are the site's drafts, newest first, at most limit of them.
func (d *DB) Drafts(ctx context.Context, siteID int64, limit int) ([]Draft, error) {
	rows, err := d.Query(ctx, `SELECT id, kind, target, fix_key, body, cost_usd, COALESCE(error, ''), created_at
		FROM drafts WHERE site_id = $1 ORDER BY created_at DESC, id DESC LIMIT $2`, siteID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Draft{}
	for rows.Next() {
		var x Draft
		if err := rows.Scan(&x.ID, &x.Kind, &x.Target, &x.FixKey, &x.Body, &x.CostUSD, &x.Error, &x.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// DraftByID reads one draft of this site; another site's id is ErrNotFound,
// so the ownership check is part of the query and not of the caller.
func (d *DB) DraftByID(ctx context.Context, siteID, id int64) (Draft, error) {
	var x Draft
	err := d.QueryRow(ctx, `SELECT id, kind, target, fix_key, body, cost_usd, COALESCE(error, ''), created_at
		FROM drafts WHERE site_id = $1 AND id = $2`, siteID, id).
		Scan(&x.ID, &x.Kind, &x.Target, &x.FixKey, &x.Body, &x.CostUSD, &x.Error, &x.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return x, ErrNotFound
	}
	return x, err
}

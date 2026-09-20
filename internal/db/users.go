package db

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ErrDuplicate is a unique-constraint violation, such as signing up twice.
var ErrDuplicate = errors.New("already exists")

type User struct {
	ID                int64
	Email             string
	PasswordHash      string // empty for magic-link users
	CustomerID        string
	SubID             string
	PlanStatus        string // none|active|past_due|canceled
	PeriodEnd         *time.Time
	CancelAtPeriodEnd bool
	CreatedAt         time.Time
}

// Entitled is the one decision in the product: may this account use what the
// plan pays for? Every gate asks it and nothing else asks the question its
// own way. It used to be answered in five places in four shapes — this
// method, `PlanStatus != "none"` on the free rating's full report, a SQL
// literal in ActiveSites, and the worker's re-check — and `PlanStatus !=
// "none"` was strictly the most permissive, so a cancelled customer was
// refused every paid route except the one full report they kept forever.
//
// past_due counts: the card is the problem, not the access, and Polar is
// still retrying it. canceled and none never count.
func (u User) Entitled() bool { return u.PlanStatus == "active" || u.PlanStatus == "past_due" }

// Always qualified: the session lookup joins two tables that share column names.
const userCols = `u.id, u.email, coalesce(u.password_hash, ''), coalesce(u.billing_customer_id, ''),
	coalesce(u.billing_sub_id, ''), u.plan_status, u.period_end, u.cancel_at_period_end, u.created_at`

func scanUser(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.CustomerID, &u.SubID,
		&u.PlanStatus, &u.PeriodEnd, &u.CancelAtPeriodEnd, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, ErrNotFound
	}
	return u, err
}

func isDuplicate(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505"
}

// CreateUser inserts a user; passwordHash may be empty for magic-link signups.
func (d *DB) CreateUser(ctx context.Context, email, passwordHash string) (User, error) {
	u, err := scanUser(d.QueryRow(ctx,
		`INSERT INTO users AS u (email, password_hash) VALUES ($1, nullif($2, '')) RETURNING `+userCols,
		email, passwordHash))
	if isDuplicate(err) {
		return u, ErrDuplicate
	}
	return u, err
}

// EnsureUser returns the user for email, creating one without a password if it
// is new. Used by the magic link, where signing in and signing up are one step.
func (d *DB) EnsureUser(ctx context.Context, email string) (User, error) {
	// DO UPDATE rather than DO NOTHING so the row is always returned.
	return scanUser(d.QueryRow(ctx,
		`INSERT INTO users AS u (email) VALUES ($1)
		 ON CONFLICT (email) DO UPDATE SET email = excluded.email
		 RETURNING `+userCols, email))
}

func (d *DB) UserByEmail(ctx context.Context, email string) (User, error) {
	return scanUser(d.QueryRow(ctx, `SELECT `+userCols+` FROM users u WHERE u.email = $1`, email))
}

func (d *DB) UserByID(ctx context.Context, id int64) (User, error) {
	return scanUser(d.QueryRow(ctx, `SELECT `+userCols+` FROM users u WHERE u.id = $1`, id))
}

func (d *DB) SetPassword(ctx context.Context, userID int64, passwordHash string) error {
	_, err := d.Exec(ctx, `UPDATE users SET password_hash = nullif($2, '') WHERE id = $1`, userID, passwordHash)
	return err
}

func (d *DB) CreateSession(ctx context.Context, userID int64, tokenHash string, ttl time.Duration) error {
	_, err := d.Exec(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, now() + $3::interval)`,
		tokenHash, userID, ttl.String())
	return err
}

// UserBySession is the authentication lookup: one query, expiry enforced in SQL.
func (d *DB) UserBySession(ctx context.Context, tokenHash string) (User, error) {
	return scanUser(d.QueryRow(ctx,
		`SELECT `+userCols+` FROM users u JOIN sessions s ON s.user_id = u.id
		 WHERE s.token_hash = $1 AND s.expires_at > now()`, tokenHash))
}

func (d *DB) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := d.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	return err
}

func (d *DB) CreateMagicLink(ctx context.Context, email, next, tokenHash string, ttl time.Duration) error {
	_, err := d.Exec(ctx,
		`INSERT INTO magic_links (token_hash, email, next, expires_at) VALUES ($1, $2, $3, now() + $4::interval)`,
		tokenHash, email, next, ttl.String())
	return err
}

// ConsumeMagicLink marks the link used and returns it, in one statement so a
// link cannot be redeemed twice by two concurrent requests.
func (d *DB) ConsumeMagicLink(ctx context.Context, tokenHash string) (email, next string, err error) {
	err = d.QueryRow(ctx,
		`UPDATE magic_links SET used_at = now()
		 WHERE token_hash = $1 AND used_at IS NULL AND expires_at > now()
		 RETURNING email, next`, tokenHash).Scan(&email, &next)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", ErrNotFound
	}
	return email, next, err
}

// MagicLinkCount backs the per-email rate limit.
func (d *DB) MagicLinkCount(ctx context.Context, email string, within time.Duration) (int, error) {
	var n int
	err := d.QueryRow(ctx,
		`SELECT count(*) FROM magic_links WHERE email = $1 AND created_at > now() - $2::interval`,
		email, within.String()).Scan(&n)
	return n, err
}

// PurgeExpired drops dead sessions and spent links; called by the scheduler.
func (d *DB) PurgeExpired(ctx context.Context) error {
	if _, err := d.Exec(ctx, `DELETE FROM sessions WHERE expires_at < now()`); err != nil {
		return err
	}
	_, err := d.Exec(ctx, `DELETE FROM magic_links WHERE expires_at < now() - interval '1 day'`)
	return err
}

func (d *DB) UserByCustomer(ctx context.Context, customerID string) (User, error) {
	return scanUser(d.QueryRow(ctx, `SELECT `+userCols+` FROM users u WHERE u.billing_customer_id = $1`, customerID))
}

// RecordBillingEvent notes an event id. False means it was seen before, so
// the caller acknowledges it and applies nothing.
func (d *DB) RecordBillingEvent(ctx context.Context, id, typ string) (bool, error) {
	tag, err := d.Exec(ctx, `INSERT INTO billing_events (id, type) VALUES ($1, $2) ON CONFLICT (id) DO NOTHING`, id, typ)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// recordEvent is RecordBillingEvent inside a transaction, so the id and the
// change it carries land together or not at all.
func recordEvent(ctx context.Context, tx pgx.Tx, id, typ string) (bool, error) {
	tag, err := tx.Exec(ctx, `INSERT INTO billing_events (id, type) VALUES ($1, $2) ON CONFLICT (id) DO NOTHING`, id, typ)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// ApplySubscription sets the plan from a subscription event, once per event
// id. periodEnd nil clears the date, which is what a deleted subscription
// carries.
func (d *DB) ApplySubscription(ctx context.Context, eventID, typ string, userID int64, customerID, subID, planStatus string, periodEnd *time.Time, cancelAtPeriodEnd bool) (bool, error) {
	tx, err := d.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	fresh, err := recordEvent(ctx, tx, eventID, typ)
	if err != nil || !fresh {
		return false, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE users SET
		  billing_customer_id = coalesce(nullif($2, ''), billing_customer_id),
		  billing_sub_id = coalesce(nullif($3, ''), billing_sub_id),
		  plan_status = $4, period_end = $5, cancel_at_period_end = $6
		WHERE id = $1`,
		userID, customerID, subID, planStatus, periodEnd, cancelAtPeriodEnd); err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}

// SetAPIToken stores the digest of a read-only API token, replacing any the
// account already had: one token per account, and creating a new one is how
// a leaked one is revoked.
func (d *DB) SetAPIToken(ctx context.Context, userID int64, tokenHash string) error {
	_, err := d.Exec(ctx,
		`INSERT INTO api_tokens (user_id, token_hash) VALUES ($1, $2)
		 ON CONFLICT (user_id) DO UPDATE SET token_hash = EXCLUDED.token_hash, created_at = now(), last_used_at = NULL`,
		userID, tokenHash)
	return err
}

func (d *DB) DeleteAPIToken(ctx context.Context, userID int64) error {
	_, err := d.Exec(ctx, `DELETE FROM api_tokens WHERE user_id = $1`, userID)
	return err
}

func (d *DB) HasAPIToken(ctx context.Context, userID int64) (bool, error) {
	var ok bool
	err := d.QueryRow(ctx, `SELECT true FROM api_tokens WHERE user_id = $1`, userID).Scan(&ok)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return ok, err
}

// UserByAPIToken is the bearer-token authentication lookup. It stamps the use
// and returns the account in one statement, so a request costs one query.
func (d *DB) UserByAPIToken(ctx context.Context, tokenHash string) (User, error) {
	return scanUser(d.QueryRow(ctx,
		`WITH t AS (UPDATE api_tokens SET last_used_at = now() WHERE token_hash = $1 RETURNING user_id)
		 SELECT `+userCols+` FROM users u JOIN t ON t.user_id = u.id`, tokenHash))
}

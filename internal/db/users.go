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
	StripeCustomerID  string
	StripeSubID       string
	PlanStatus        string // none|active|past_due|canceled
	PeriodEnd         *time.Time
	CancelAtPeriodEnd bool
	CreatedAt         time.Time
}

// Paid reports whether the account may use the paid features. past_due keeps
// access while Stripe retries the card; canceled keeps reads only.
func (u User) Paid() bool { return u.PlanStatus == "active" || u.PlanStatus == "past_due" }

// Always qualified: the session lookup joins two tables that share column names.
const userCols = `u.id, u.email, coalesce(u.password_hash, ''), coalesce(u.stripe_customer_id, ''),
	coalesce(u.stripe_sub_id, ''), u.plan_status, u.period_end, u.cancel_at_period_end, u.created_at`

func scanUser(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.StripeCustomerID, &u.StripeSubID,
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

func (d *DB) UserByStripeCustomer(ctx context.Context, customerID string) (User, error) {
	return scanUser(d.QueryRow(ctx, `SELECT `+userCols+` FROM users u WHERE u.stripe_customer_id = $1`, customerID))
}

// RecordStripeEvent notes an event id. False means it was seen before, so
// the caller acknowledges it and applies nothing.
func (d *DB) RecordStripeEvent(ctx context.Context, id, typ string) (bool, error) {
	tag, err := d.Exec(ctx, `INSERT INTO stripe_events (id, type) VALUES ($1, $2) ON CONFLICT (id) DO NOTHING`, id, typ)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// recordEvent is RecordStripeEvent inside a transaction, so the id and the
// change it carries land together or not at all.
func recordEvent(ctx context.Context, tx pgx.Tx, id, typ string) (bool, error) {
	tag, err := tx.Exec(ctx, `INSERT INTO stripe_events (id, type) VALUES ($1, $2) ON CONFLICT (id) DO NOTHING`, id, typ)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// ApplyCheckout stores the customer and subscription a completed Checkout
// created. It does not touch the plan: the subscription event does that,
// and it carries the period end this one lacks.
func (d *DB) ApplyCheckout(ctx context.Context, eventID, typ string, userID int64, customerID, subID string) (bool, error) {
	tx, err := d.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	fresh, err := recordEvent(ctx, tx, eventID, typ)
	if err != nil || !fresh {
		return false, err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE users SET stripe_customer_id = nullif($2, ''), stripe_sub_id = nullif($3, '') WHERE id = $1`,
		userID, customerID, subID); err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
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
		  stripe_customer_id = coalesce(nullif($2, ''), stripe_customer_id),
		  stripe_sub_id = coalesce(nullif($3, ''), stripe_sub_id),
		  plan_status = $4, period_end = $5, cancel_at_period_end = $6
		WHERE id = $1`,
		userID, customerID, subID, planStatus, periodEnd, cancelAtPeriodEnd); err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}

package db

import "context"

// ScheduleLeadMail queues the three mails a finished free rating earns
// (spec/20 §4): the result now, the lost questions in three days, an
// invitation to rate again in thirty when the per-domain month has lapsed.
// Suppression is checked when each job runs, not here: the address may
// convert in between, and a customer gets no sales mail. An outreach rating
// carries the owner's address and earns none.
func (d *DB) ScheduleLeadMail(ctx context.Context, ratingID int64) error {
	_, err := d.Exec(ctx, `INSERT INTO jobs (kind, payload, run_after)
		SELECT 'lead_mail', jsonb_build_object('rating_id', f.id, 'step', v.step), now() + v.after
		FROM free_ratings f, (VALUES (0, interval '0'), (1, interval '3 days'), (2, interval '30 days')) AS v(step, after)
		WHERE f.id = $1::bigint AND f.source = 'organic'`, ratingID)
	return err
}

// OptOut records that an address wants no more lead mail. Asking twice is
// not an error: the link in a mail is clicked more than once.
func (d *DB) OptOut(ctx context.Context, email string) error {
	_, err := d.Exec(ctx, `INSERT INTO mail_optouts (email) VALUES ($1) ON CONFLICT DO NOTHING`, email)
	return err
}

// LeadSuppressed says whether a rating's address must not be mailed: it
// opted out, the rating was claimed by an account, or the address has since
// become an account with a site. The last two mean the lead converted.
func (d *DB) LeadSuppressed(ctx context.Context, ratingID int64) (bool, error) {
	var s bool
	err := d.QueryRow(ctx, `SELECT
		EXISTS (SELECT 1 FROM mail_optouts o JOIN free_ratings f ON f.email = o.email WHERE f.id = $1)
		OR EXISTS (SELECT 1 FROM sites WHERE free_rating_id = $1)
		OR EXISTS (SELECT 1 FROM sites s JOIN users u ON u.id = s.user_id JOIN free_ratings f ON f.email = u.email WHERE f.id = $1)`,
		ratingID).Scan(&s)
	return s, err
}

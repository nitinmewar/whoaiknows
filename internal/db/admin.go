package db

import (
	"context"
	"time"
)

// The admin overview: what the people running the service look at each
// morning. Every query here reads counts, costs and the small per-engine
// column; none loads a stored result. See spec/17.

type AdminNow struct {
	Paying        int            `json:"paying"`
	ByPlan        map[string]int `json:"by_plan"`
	Sites         int            `json:"sites"`
	PendingJobs   int            `json:"pending_jobs"`   // waiting to be claimed, as ClaimJob counts it
	OldestPending *time.Time     `json:"oldest_pending"` // when the oldest waiting job became due
	FailedOutJobs int            `json:"failed_out_jobs"`
	FailedRuns24h int            `json:"failed_runs_24h"`
	FreeToday     int            `json:"free_today"`
	SpentMonth    float64        `json:"spent_month"` // runs and free ratings finished this calendar month
}

// EngineTotal is one engine over the period, across runs and free ratings.
type EngineTotal struct {
	Engine   string  `json:"engine"`
	USD      float64 `json:"usd"`
	OK       int     `json:"ok"`
	Missing  int     `json:"missing"`
	Searched int     `json:"searched"`
}

// DaySpend is one day's cost per engine, tracked runs and free ratings apart.
type DaySpend struct {
	Day     string             `json:"day"`
	Tracked map[string]float64 `json:"tracked"`
	Free    map[string]float64 `json:"free"`
}

type AdminUser struct {
	ID          int64      `json:"id"`
	Email       string     `json:"email"`
	Plan        string     `json:"plan"`
	PeriodEnd   *time.Time `json:"period_end"`
	Domain      string     `json:"domain"`
	Country     string     `json:"country"`
	Language    string     `json:"language"`
	Queries     int        `json:"queries"`
	Competitors int        `json:"competitors"`
	Runs        int        `json:"runs"`
	LastRunAt   *time.Time `json:"last_run_at"`
	LastStatus  string     `json:"last_run_status"`
	LastScore   *int       `json:"last_score"` // newest finished run
	Spend       float64    `json:"spend"`      // in the period: tracked runs plus the claimed rating
	SpendAll    float64    `json:"spend_all"`
	CreatedAt   time.Time  `json:"created_at"`
}

type AdminRun struct {
	ID         int64      `json:"id"`
	Domain     string     `json:"domain"`
	Kind       string     `json:"kind"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	FinishedAt *time.Time `json:"finished_at"`
	CostUSD    float64    `json:"cost_usd"`
	Score      *int       `json:"score"`
	Error      string     `json:"error"` // verbatim: the admin gets the raw string
}

type AdminFree struct {
	Count     int        `json:"count"`
	Done      int        `json:"done"`
	Failed    int        `json:"failed"`
	CostUSD   float64    `json:"cost_usd"`
	Claimed   int        `json:"claimed"`  // of Count, ratings that became a site
	Outreach  int        `json:"outreach"` // of Count, the owner's own runs
	Referrers []Referrer `json:"referrers"`
}

// Referrer is a host organic ratings came from, with how many.
type Referrer struct {
	Host  string `json:"host"`
	Count int    `json:"count"`
}

type AdminBilling struct {
	ID         string    `json:"id"`
	Type       string    `json:"type"`
	ReceivedAt time.Time `json:"received_at"`
}

func (d *DB) AdminNow(ctx context.Context) (AdminNow, error) {
	var n AdminNow
	n.ByPlan = map[string]int{}
	rows, err := d.Query(ctx, `SELECT plan_status, count(*) FROM users GROUP BY 1`)
	if err != nil {
		return n, err
	}
	for rows.Next() {
		var st string
		var c int
		if err := rows.Scan(&st, &c); err != nil {
			rows.Close()
			return n, err
		}
		n.ByPlan[st] = c
	}
	rows.Close()
	n.Paying = n.ByPlan["active"] + n.ByPlan["past_due"]
	err = d.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM sites),
		       (SELECT count(*) FROM jobs WHERE `+runnable+`),
		       (SELECT min(run_after) FROM jobs WHERE `+runnable+`),
		       (SELECT count(*) FROM jobs WHERE done_at IS NULL AND attempts >= $1),
		       (SELECT count(*) FROM runs WHERE status = 'failed' AND finished_at > now() - interval '1 day'),
		       (SELECT count(*) FROM free_ratings WHERE confirmed_at > now() - interval '1 day' AND source <> 'outreach'),
		       (SELECT coalesce(sum(cost_usd), 0)::float8 FROM runs WHERE finished_at >= date_trunc('month', now()))
		     + (SELECT coalesce(sum(cost_usd), 0)::float8 FROM free_ratings WHERE finished_at >= date_trunc('month', now()))`,
		maxAttempts, LockTTL.Seconds()).Scan(&n.Sites, &n.PendingJobs, &n.OldestPending, &n.FailedOutJobs, &n.FailedRuns24h, &n.FreeToday, &n.SpentMonth)
	return n, err
}

// engineRows is the per-engine column of every run and rating finished in
// the period, one row per engine per finish, shared by the two aggregates.
const engineRows = `
	SELECT finished_at, 'tracked' AS kind, e.key AS engine, e.value FROM runs, jsonb_each(engines) e
	 WHERE finished_at > now() - make_interval(days => $1) AND engines IS NOT NULL
	UNION ALL
	SELECT finished_at, 'free', e.key, e.value FROM free_ratings, jsonb_each(engines) e
	 WHERE finished_at > now() - make_interval(days => $1) AND engines IS NOT NULL`

func (d *DB) AdminEngines(ctx context.Context, days int) ([]EngineTotal, error) {
	rows, err := d.Query(ctx, `
		SELECT engine,
		       coalesce(sum((value->>'usd')::float8), 0),
		       coalesce(sum((value->>'ok')::int), 0),
		       coalesce(sum((value->>'missing')::int), 0),
		       coalesce(sum((value->>'searched')::int), 0)
		FROM (`+engineRows+`) x GROUP BY engine ORDER BY 2 DESC`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []EngineTotal{}
	for rows.Next() {
		var e EngineTotal
		if err := rows.Scan(&e.Engine, &e.USD, &e.OK, &e.Missing, &e.Searched); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (d *DB) AdminSpend(ctx context.Context, days int) ([]DaySpend, error) {
	rows, err := d.Query(ctx, `
		SELECT to_char(date(finished_at), 'YYYY-MM-DD'), kind, engine, coalesce(sum((value->>'usd')::float8), 0)
		FROM (`+engineRows+`) x GROUP BY 1, 2, 3 ORDER BY 1`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DaySpend
	for rows.Next() {
		var day, kind, engine string
		var usd float64
		if err := rows.Scan(&day, &kind, &engine, &usd); err != nil {
			return nil, err
		}
		if len(out) == 0 || out[len(out)-1].Day != day {
			out = append(out, DaySpend{Day: day, Tracked: map[string]float64{}, Free: map[string]float64{}})
		}
		cur := &out[len(out)-1]
		if kind == "tracked" {
			cur.Tracked[engine] += usd
		} else {
			cur.Free[engine] += usd
		}
	}
	return out, rows.Err()
}

func (d *DB) AdminUsers(ctx context.Context, days int) ([]AdminUser, error) {
	rows, err := d.Query(ctx, `
		SELECT u.id, u.email, u.plan_status, u.period_end, u.created_at,
		       coalesce(s.domain, ''), coalesce(s.country, ''), coalesce(s.language, ''),
		       (SELECT count(*) FROM queries q WHERE q.site_id = s.id AND q.retired_at IS NULL),
		       (SELECT count(*) FROM competitors c WHERE c.site_id = s.id),
		       (SELECT count(*) FROM runs r WHERE r.site_id = s.id),
		       (SELECT max(created_at) FROM runs r WHERE r.site_id = s.id),
		       coalesce((SELECT status FROM runs r WHERE r.site_id = s.id ORDER BY created_at DESC LIMIT 1), ''),
		       (SELECT (result->'Overall'->>'Score')::int FROM runs r WHERE r.site_id = s.id AND status = 'done' ORDER BY created_at DESC LIMIT 1),
		       coalesce((SELECT sum(cost_usd) FROM runs r WHERE r.site_id = s.id AND finished_at > now() - make_interval(days => $1)), 0)::float8
		     + coalesce((SELECT cost_usd FROM free_ratings f WHERE f.id = s.free_rating_id AND finished_at > now() - make_interval(days => $1)), 0)::float8,
		       coalesce((SELECT sum(cost_usd) FROM runs r WHERE r.site_id = s.id), 0)::float8
		     + coalesce((SELECT cost_usd FROM free_ratings f WHERE f.id = s.free_rating_id), 0)::float8
		FROM users u LEFT JOIN sites s ON s.user_id = u.id
		ORDER BY 15 DESC, u.created_at DESC`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AdminUser{}
	for rows.Next() {
		var a AdminUser
		if err := rows.Scan(&a.ID, &a.Email, &a.Plan, &a.PeriodEnd, &a.CreatedAt, &a.Domain, &a.Country, &a.Language,
			&a.Queries, &a.Competitors, &a.Runs, &a.LastRunAt, &a.LastStatus, &a.LastScore, &a.Spend, &a.SpendAll); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (d *DB) AdminRuns(ctx context.Context, limit int) ([]AdminRun, error) {
	rows, err := d.Query(ctx, `
		SELECT r.id, s.domain, r.status, r.created_at, r.finished_at, r.cost_usd::float8,
		       (r.result->'Overall'->>'Score')::int, coalesce(r.error, '')
		FROM runs r JOIN sites s ON s.id = r.site_id
		ORDER BY r.created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AdminRun{}
	for rows.Next() {
		a := AdminRun{Kind: "weekly"}
		if err := rows.Scan(&a.ID, &a.Domain, &a.Status, &a.CreatedAt, &a.FinishedAt, &a.CostUSD, &a.Score, &a.Error); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (d *DB) AdminFree(ctx context.Context, days int) (AdminFree, error) {
	var f AdminFree
	err := d.QueryRow(ctx, `
		SELECT count(*), count(*) FILTER (WHERE status = 'done'), count(*) FILTER (WHERE status = 'failed'),
		       coalesce(sum(cost_usd), 0)::float8,
		       count(*) FILTER (WHERE EXISTS (SELECT 1 FROM sites s WHERE s.free_rating_id = f.id)),
		       count(*) FILTER (WHERE source = 'outreach')
		FROM free_ratings f WHERE created_at > now() - make_interval(days => $1)`, days).
		Scan(&f.Count, &f.Done, &f.Failed, &f.CostUSD, &f.Claimed, &f.Outreach)
	if err != nil {
		return f, err
	}
	rows, err := d.Query(ctx, `SELECT h, count(*) FROM (
		SELECT substring(referrer from '^[a-z]+://([^/]+)') AS h FROM free_ratings
		WHERE source = 'organic' AND created_at > now() - make_interval(days => $1)) r
		WHERE h IS NOT NULL AND h <> '' GROUP BY h ORDER BY 2 DESC, h LIMIT 5`, days)
	if err != nil {
		return f, err
	}
	defer rows.Close()
	f.Referrers = []Referrer{}
	for rows.Next() {
		var r Referrer
		if err := rows.Scan(&r.Host, &r.Count); err != nil {
			return f, err
		}
		f.Referrers = append(f.Referrers, r)
	}
	return f, rows.Err()
}

func (d *DB) AdminBilling(ctx context.Context, limit int) ([]AdminBilling, error) {
	rows, err := d.Query(ctx, `SELECT id, type, received_at FROM billing_events ORDER BY received_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AdminBilling{}
	for rows.Next() {
		var b AdminBilling
		if err := rows.Scan(&b.ID, &b.Type, &b.ReceivedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

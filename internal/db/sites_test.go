package db

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// seedRating inserts a finished free rating owned by email.
func seedRating(t *testing.T, d *DB, slug, domain, email string) int64 {
	t.Helper()
	var id int64
	err := d.QueryRow(context.Background(),
		`INSERT INTO free_ratings (slug, domain, email, ip_hash, status, result, finished_at)
		 VALUES ($1, $2, $3, 'ip', 'done', '{}'::jsonb, now()) RETURNING id`, slug, domain, email).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestClaimSiteRequiresTheSameEmail(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	owner, _ := d.CreateUser(ctx, "owner@b.co", "h")
	stranger, _ := d.CreateUser(ctx, "stranger@b.co", "h")
	seedRating(t, d, "acme-com-1", "acme.com", "owner@b.co")

	// Knowing the public slug must not be enough to take somebody's rating.
	if _, err := d.ClaimSite(ctx, stranger.ID, "acme-com-1", "stranger@b.co", nil, nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a different address must not claim it: %v", err)
	}
	site, err := d.ClaimSite(ctx, owner.ID, "acme-com-1", "owner@b.co",
		[]string{"best widgets", "widgets for teams", "best widgets"}, []string{"Widgetron", "Gizmo"})
	if err != nil || site.Domain != "acme.com" {
		t.Fatalf("%+v %v", site, err)
	}
	qs, _ := d.Queries(ctx, site.ID)
	if len(qs) != 2 || qs[0].Text != "best widgets" || qs[0].Source != "auto" {
		t.Fatalf("seeded queries, deduplicated: %+v", qs)
	}
	comps, _ := d.Competitors(ctx, site.ID)
	if len(comps) != 2 || comps[0] != "Widgetron" {
		t.Fatalf("seeded competitors: %v", comps)
	}
	// One site per account.
	seedRating(t, d, "acme-com-2", "other.com", "owner@b.co")
	if _, err := d.ClaimSite(ctx, owner.ID, "acme-com-2", "owner@b.co", nil, nil); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("second site: %v", err)
	}
}

func TestClaimableRating(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, _ := d.CreateUser(ctx, "owner@b.co", "h")
	seedRating(t, d, "old", "old.com", "owner@b.co")
	seedRating(t, d, "new", "new.com", "owner@b.co")

	got, err := d.ClaimableRating(ctx, "owner@b.co")
	if err != nil || got.Slug != "new" {
		t.Fatalf("the most recent rating is offered: %+v %v", got, err)
	}
	if _, err := d.ClaimableRating(ctx, "nobody@b.co"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("%v", err)
	}
	// Once claimed it is no longer on offer, and the older one takes its place.
	if _, err := d.ClaimSite(ctx, u.ID, "new", "owner@b.co", nil, nil); err != nil {
		t.Fatal(err)
	}
	got, err = d.ClaimableRating(ctx, "owner@b.co")
	if err != nil || got.Slug != "old" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestQueryAndCompetitorEditing(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, _ := d.CreateUser(ctx, "a@b.co", "h")
	site, err := d.CreateSite(ctx, u.ID, "acme.com")
	if err != nil {
		t.Fatal(err)
	}

	if err := d.SetQueries(ctx, site.ID, []string{"one", "two", " three "}); err != nil {
		t.Fatal(err)
	}
	qs, _ := d.Queries(ctx, site.ID)
	if len(qs) != 3 || qs[2].Text != "three" || qs[0].Source != "user" {
		t.Fatalf("%+v", qs)
	}
	// Replace semantics: what the editor sends is what the site tracks.
	if err := d.SetQueries(ctx, site.ID, []string{"two", "four"}); err != nil {
		t.Fatal(err)
	}
	qs, _ = d.Queries(ctx, site.ID)
	if len(qs) != 2 || qs[0].Text != "two" || qs[1].Text != "four" {
		t.Fatalf("%+v", qs)
	}
	// A run's newly generated queries are added without disturbing those.
	if err := d.AddQueries(ctx, site.ID, []string{"four", "five"}); err != nil {
		t.Fatal(err)
	}
	qs, _ = d.Queries(ctx, site.ID)
	if len(qs) != 3 || qs[2].Text != "five" || qs[2].Source != "auto" {
		t.Fatalf("added without duplicating: %+v", qs)
	}

	if err := d.SetCompetitors(ctx, site.ID, []string{"A", "B"}); err != nil {
		t.Fatal(err)
	}
	if err := d.SetCompetitors(ctx, site.ID, []string{"C"}); err != nil {
		t.Fatal(err)
	}
	if comps, _ := d.Competitors(ctx, site.ID); len(comps) != 1 || comps[0] != "C" {
		t.Fatalf("%v", comps)
	}
	// Deleting the site takes its queries with it.
	d.Exec(ctx, `DELETE FROM sites WHERE id = $1`, site.ID)
	if qs, _ := d.Queries(ctx, site.ID); len(qs) != 0 {
		t.Fatalf("queries outlived the site: %+v", qs)
	}
}

// The market is a site setting, empty by default, and every way of reading a
// site carries it: the dashboard reads one, the scheduler reads them all.
func TestSiteMarketRoundTripsEverywhereASiteIsRead(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, err := d.CreateUser(ctx, "market@b.co", "")
	if err != nil {
		t.Fatal(err)
	}
	site, err := d.CreateSite(ctx, u.ID, "acme.com")
	if err != nil {
		t.Fatal(err)
	}
	if site.Country != "" || site.Language != "" {
		t.Fatalf("a new site has no market: %+v", site)
	}
	if err := d.SetMarket(ctx, site.ID, "IN", "hi"); err != nil {
		t.Fatal(err)
	}
	got, err := d.SiteByUser(ctx, u.ID)
	if err != nil || got.Country != "IN" || got.Language != "hi" {
		t.Fatalf("SiteByUser: %+v %v", got, err)
	}
	if got, err := d.SiteByID(ctx, site.ID); err != nil || got.Country != "IN" {
		t.Fatalf("SiteByID: %+v %v", got, err)
	}

	// The scheduler builds its runs from ActiveSites, so a market that does
	// not survive that read is a market that never reaches an engine.
	d.Exec(ctx, `UPDATE users SET plan_status = 'active' WHERE id = $1`, u.ID)
	sites, err := d.ActiveSites(ctx)
	if err != nil || len(sites) == 0 {
		t.Fatalf("active sites: %v %v", sites, err)
	}
	for _, s := range sites {
		if s.ID == site.ID && (s.Country != "IN" || s.Language != "hi") {
			t.Fatalf("ActiveSites drops the market: %+v", s)
		}
	}

	// Clearing it goes back to the default rather than storing a null.
	if err := d.SetMarket(ctx, site.ID, "", ""); err != nil {
		t.Fatal(err)
	}
	if got, _ := d.SiteByUser(ctx, u.ID); got.Country != "" || got.Language != "" {
		t.Fatalf("cleared: %+v", got)
	}

	// Migration 013's columns travel the same way: a bot audit or a GA4
	// property that reaches the dashboard and not the scheduler is a feature
	// that works on one page only (spec/22 §8).
	if _, err := d.Exec(ctx, `UPDATE sites SET bot_audit = '{"requests":3}'::jsonb, bot_audit_at = now(),
		ga4_property = 'properties/42', ga4_token = '\x0102'::bytea WHERE id = $1`, site.ID); err != nil {
		t.Fatal(err)
	}
	byUser, _ := d.SiteByUser(ctx, u.ID)
	byID, _ := d.SiteByID(ctx, site.ID)
	sites, _ = d.ActiveSites(ctx)
	var active Site
	for _, s := range sites {
		if s.ID == site.ID {
			active = s
		}
	}
	for name, got := range map[string]Site{"SiteByUser": byUser, "SiteByID": byID, "ActiveSites": active} {
		if len(got.BotAudit) == 0 || got.BotAuditAt == nil || got.GA4Property != "properties/42" || len(got.GA4Token) != 2 {
			t.Fatalf("%s drops the spec/22 columns: %+v", name, got)
		}
	}
}

// The bot audit is a fact about the site, not a week's measurement: it is
// stored on sites, queued as its own job kind, and writes no run (spec/22 §5).
func TestBotAuditIsStoredOnTheSiteAndQueuedAsAJob(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, _ := d.CreateUser(ctx, "audit@b.co", "h")
	site, err := d.CreateSite(ctx, u.ID, "acme.com")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := d.SiteByID(ctx, site.ID); got.BotAudit != nil || got.BotAuditAt != nil {
		t.Fatalf("a site starts with no audit: %+v", got)
	}
	if err := d.SetBotAudit(ctx, site.ID, []byte(`{"findings":[{"key":"bot_blocked:GPTBot"}]}`)); err != nil {
		t.Fatal(err)
	}
	got, err := d.SiteByID(ctx, site.ID)
	if err != nil || !strings.Contains(string(got.BotAudit), "bot_blocked:GPTBot") || got.BotAuditAt == nil {
		t.Fatalf("the audit and its date are stored together: %+v %v", got, err)
	}
	if time.Since(*got.BotAuditAt) > time.Minute {
		t.Fatalf("bot_audit_at is when we looked: %v", got.BotAuditAt)
	}

	// Queued once while one is waiting, and never as a run.
	for i := 0; i < 2; i++ {
		if err := d.EnqueueAudit(ctx, site.ID); err != nil {
			t.Fatal(err)
		}
	}
	var jobs, runs int
	d.QueryRow(ctx, "SELECT count(*) FROM jobs WHERE kind = 'audit' AND done_at IS NULL").Scan(&jobs)
	d.QueryRow(ctx, "SELECT count(*) FROM runs WHERE site_id = $1", site.ID).Scan(&runs)
	if jobs != 1 || runs != 0 {
		t.Fatalf("jobs=%d runs=%d, want one pending audit job and no run", jobs, runs)
	}
	job, err := d.ClaimJob(ctx)
	if err != nil || job == nil || job.Kind != "audit" || job.Payload.SiteID != site.ID {
		t.Fatalf("claimed %+v, %v", job, err)
	}
}

// Onboarding is recorded on the site and only once: two clicks on "Run it
// now" must not become two first runs (spec/21 §5). The column travels
// through every site reader for the same reason the market does — the
// `active` webhook reads it from SiteByUser, the app from the same row.
func TestOnboardingIsRecordedOnceAndReachesEverySiteReader(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, err := d.CreateUser(ctx, "onboard@b.co", "")
	if err != nil {
		t.Fatal(err)
	}
	site, err := d.CreateSite(ctx, u.ID, "acme.com")
	if err != nil {
		t.Fatal(err)
	}
	if site.OnboardedAt != nil {
		t.Fatalf("a new site has not been onboarded: %+v", site)
	}
	first, err := d.FinishOnboarding(ctx, site.ID)
	if err != nil || !first {
		t.Fatalf("the first call is the one that onboards: %v %v", first, err)
	}
	again, err := d.FinishOnboarding(ctx, site.ID)
	if err != nil || again {
		t.Fatalf("a second call changes nothing: %v %v", again, err)
	}

	d.Exec(ctx, `UPDATE users SET plan_status = 'active' WHERE id = $1`, u.ID)
	byUser, _ := d.SiteByUser(ctx, u.ID)
	byID, _ := d.SiteByID(ctx, site.ID)
	sites, _ := d.ActiveSites(ctx)
	var active Site
	for _, s := range sites {
		if s.ID == site.ID {
			active = s
		}
	}
	for name, got := range map[string]Site{"SiteByUser": byUser, "SiteByID": byID, "ActiveSites": active} {
		if got.OnboardedAt == nil {
			t.Fatalf("%s drops onboarded_at: %+v", name, got)
		}
	}
}

// Activation is "approved a baseline and opened the first report" (spec/19
// §3.2), so the report half is recorded rather than inferred — and opening an
// older run afterwards must not un-record the newer one.
func TestTheViewedRunOnlyEverMovesForward(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, err := d.CreateUser(ctx, "viewed@b.co", "")
	if err != nil {
		t.Fatal(err)
	}
	site, err := d.CreateSite(ctx, u.ID, "acme.com")
	if err != nil {
		t.Fatal(err)
	}
	viewed := func() *int64 {
		var id *int64
		if err := d.QueryRow(ctx, `SELECT last_viewed_run_id FROM sites WHERE id = $1`, site.ID).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	if viewed() != nil {
		t.Fatal("a new site has opened no report")
	}
	first, err := d.CreateRun(ctx, site.ID, "first")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.FinishRun(ctx, first, []byte(`{}`), 0, ""); err != nil {
		t.Fatal(err)
	}
	backdate(t, d, site.ID)
	second, err := d.CreateRun(ctx, site.ID, "weekly")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.ViewedRun(ctx, site.ID, second); err != nil {
		t.Fatal(err)
	}
	if got := viewed(); got == nil || *got != second {
		t.Fatalf("viewing a run records it: %v", got)
	}
	if err := d.ViewedRun(ctx, site.ID, first); err != nil {
		t.Fatal(err)
	}
	if got := viewed(); got == nil || *got != second {
		t.Fatalf("opening an older report must not move it back: %v", got)
	}
}

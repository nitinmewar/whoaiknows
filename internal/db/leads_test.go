package db

import (
	"context"
	"errors"
	"testing"
)

// A finished rating earns three mails on three clocks, and only the first
// is due now.
func TestScheduleLeadMailQueuesThreeStepsOnTheirClocks(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	id := seedRating(t, d, "acme-com-1", "acme.com", "lead@x.co")
	if err := d.ScheduleLeadMail(ctx, id); err != nil {
		t.Fatal(err)
	}
	var now, soon, later int
	d.QueryRow(ctx, `SELECT count(*) FROM jobs WHERE kind = 'lead_mail' AND run_after <= now()`).Scan(&now)
	d.QueryRow(ctx, `SELECT count(*) FROM jobs WHERE kind = 'lead_mail' AND run_after BETWEEN now() + interval '2 days' AND now() + interval '4 days'`).Scan(&soon)
	d.QueryRow(ctx, `SELECT count(*) FROM jobs WHERE kind = 'lead_mail' AND run_after > now() + interval '29 days'`).Scan(&later)
	if now != 1 || soon != 1 || later != 1 {
		t.Fatalf("steps due now/+3d/+30d: %d %d %d", now, soon, later)
	}
	job, err := d.ClaimJob(ctx)
	if err != nil || job == nil || job.Kind != "lead_mail" || job.Payload.RatingID != id || job.Payload.Step != 0 {
		t.Fatalf("the due job is step 0 for the rating: %+v %v", job, err)
	}
}

// The address stops getting mail the moment it opts out, claims the rating,
// or turns out to be an account with a site: a customer is not a lead.
func TestLeadSuppressedOnOptOutClaimOrConversion(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	check := func(id int64, want bool, why string) {
		t.Helper()
		got, err := d.LeadSuppressed(ctx, id)
		if err != nil || got != want {
			t.Fatalf("%s: suppressed=%v err=%v, want %v", why, got, err, want)
		}
	}

	fresh := seedRating(t, d, "fresh-1", "fresh.com", "fresh@x.co")
	check(fresh, false, "a fresh lead")

	out := seedRating(t, d, "out-1", "out.com", "out@x.co")
	if err := d.OptOut(ctx, "out@x.co"); err != nil {
		t.Fatal(err)
	}
	if err := d.OptOut(ctx, "out@x.co"); err != nil {
		t.Fatal("opting out twice must be fine:", err)
	}
	check(out, true, "opted out")

	claimed := seedRating(t, d, "claimed-1", "claimed.com", "claim@x.co")
	u, _ := d.CreateUser(ctx, "claim@x.co", "hash")
	if _, err := d.ClaimSite(ctx, u.ID, "claimed-1", "claim@x.co", nil, nil); err != nil {
		t.Fatal(err)
	}
	check(claimed, true, "claimed")

	converted := seedRating(t, d, "conv-1", "conv.com", "conv@x.co")
	u2, _ := d.CreateUser(ctx, "conv@x.co", "hash")
	if _, err := d.CreateSite(ctx, u2.ID, "other.com"); err != nil {
		t.Fatal(err)
	}
	check(converted, true, "an account with a site")
	check(fresh, false, "the fresh lead is still a lead")
}

// The owner's outreach runs skip the stranger limits and earn no lead mail:
// the address on the row is the owner's.
func TestOutreachRatingsSkipTheLimitsAndTheLeadMail(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	lim := &Limits{PerEmail: 1, PerIPPerDay: 1, DailyCap: 1}
	if _, _, _, err := d.CreateRating(ctx, RatingReq{Domain: "first.com", Email: "me@x.co", IPHash: "ip"}, lim); err != nil {
		t.Fatal(err)
	}
	var limited *ErrLimited
	if _, _, _, err := d.CreateRating(ctx, RatingReq{Domain: "second.com", Email: "me@x.co", IPHash: "ip"}, lim); !errors.As(err, &limited) {
		t.Fatalf("an organic second rating is limited, got %v", err)
	}
	var slug string
	for _, dom := range []string{"a.com", "b.com", "c.com"} {
		s, _, _, err := d.CreateRating(ctx, RatingReq{Domain: dom, Email: "me@x.co", IPHash: "ip", Source: "outreach"}, nil)
		if err != nil {
			t.Fatalf("outreach %s: %v", dom, err)
		}
		slug = s
	}
	var outreach, organic int64
	var source string
	d.QueryRow(ctx, `SELECT id, source FROM free_ratings WHERE slug = $1`, slug).Scan(&outreach, &source)
	d.QueryRow(ctx, `SELECT id FROM free_ratings WHERE domain = 'first.com'`).Scan(&organic)
	if source != "outreach" {
		t.Fatalf("source = %q", source)
	}
	count := func() (n int) {
		d.QueryRow(ctx, `SELECT count(*) FROM jobs WHERE kind = 'lead_mail'`).Scan(&n)
		return n
	}
	if err := d.ScheduleLeadMail(ctx, outreach); err != nil || count() != 0 {
		t.Fatalf("outreach queued %d lead mails, err %v", count(), err)
	}
	if err := d.ScheduleLeadMail(ctx, organic); err != nil || count() != 3 {
		t.Fatalf("organic queued %d lead mails, err %v", count(), err)
	}
}

// Referrers are stored, and the admin funnel counts outreach apart and
// lists organic referrer hosts only.
func TestReferrerIsStoredAndAdminCountsIt(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	lim := &Limits{PerEmail: 9, PerIPPerDay: 9, DailyCap: 9}
	for _, r := range []RatingReq{
		{Domain: "a.com", Email: "a@x.co", Referrer: "https://news.ycombinator.com/item?id=1"},
		{Domain: "b.com", Email: "b@x.co", Referrer: "https://news.ycombinator.com/"},
		{Domain: "c.com", Email: "me@x.co", Referrer: "https://reddit.com/", Source: "outreach"},
	} {
		if _, _, _, err := d.CreateRating(ctx, r, lim); err != nil {
			t.Fatal(err)
		}
	}
	var ref string
	d.QueryRow(ctx, `SELECT referrer FROM free_ratings WHERE domain = 'a.com'`).Scan(&ref)
	if ref != "https://news.ycombinator.com/item?id=1" {
		t.Fatalf("referrer = %q", ref)
	}
	f, err := d.AdminFree(ctx, 7)
	if err != nil {
		t.Fatal(err)
	}
	if f.Count != 3 || f.Outreach != 1 || len(f.Referrers) != 1 || f.Referrers[0] != (Referrer{"news.ycombinator.com", 2}) {
		t.Fatalf("%+v", f)
	}
}

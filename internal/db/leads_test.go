package db

import (
	"context"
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

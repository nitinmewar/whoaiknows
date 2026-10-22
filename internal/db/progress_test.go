package db

import (
	"context"
	"errors"
	"testing"
)

func TestProgressLivesOnTheRatingUntilItFinishes(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	slug, _, _, err := d.CreateRating(ctx, RatingReq{Domain: "acme.com", Email: "a@x.com", IPHash: "ip"}, &Limits{PerEmail: 3, PerIPPerDay: 3, DailyCap: 9})
	if err != nil {
		t.Fatal(err)
	}
	job, _ := d.ClaimJob(ctx)
	if row, _ := d.Rating(ctx, slug); len(row.Progress) != 0 {
		t.Fatalf("a fresh rating has no progress: %s", row.Progress)
	}
	if err := d.SetProgress(ctx, job.Payload.RatingID, []byte(`{"stage":"engines","pages":3}`)); err != nil {
		t.Fatal(err)
	}
	row, err := d.Rating(ctx, slug)
	if err != nil || string(row.Progress) != `{"pages": 3, "stage": "engines"}` {
		t.Fatalf("progress reads back: %s %v", row.Progress, err)
	}
	// Finishing clears it: the row carries the result, not the trail.
	if err := d.FinishRating(ctx, job.Payload.RatingID, []byte(`{}`), 0.5, ""); err != nil {
		t.Fatal(err)
	}
	if row, _ := d.Rating(ctx, slug); row.Status != "done" || len(row.Progress) != 0 {
		t.Fatalf("finished rating keeps progress: %+v", row)
	}
}

// A run started in the app before the account exists is still the customer's:
// the account must be able to watch it, so it is on offer while pending.
func TestClaimableIncludesAPendingRating(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	slug, _, _, err := d.CreateRating(ctx, RatingReq{Domain: "acme.com", Email: "owner@b.co", IPHash: "ip"}, &Limits{PerEmail: 3, PerIPPerDay: 3, DailyCap: 9})
	if err != nil {
		t.Fatal(err)
	}
	got, err := d.ClaimableRating(ctx, "owner@b.co")
	if err != nil || got.Slug != slug || got.Status != "pending" {
		t.Fatalf("pending rating on offer with its status: %+v %v", got, err)
	}
	// A failed one is not: there is nothing to attach.
	job, _ := d.ClaimJob(ctx)
	d.FinishRating(ctx, job.Payload.RatingID, nil, 0, "no such host")
	if _, err := d.ClaimableRating(ctx, "owner@b.co"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("failed rating must not be offered: %v", err)
	}
}

// "Rate my site" on a bare site needs somewhere to land: the finished rating
// attaches to the site it was run for. It never silently swaps the domain.
func TestClaimSiteAttachesToABareSiteOfTheSameDomain(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, _ := d.CreateUser(ctx, "owner@b.co", "h")
	bare, err := d.CreateSite(ctx, u.ID, "acme.com")
	if err != nil {
		t.Fatal(err)
	}
	seedRating(t, d, "other-com-1", "other.com", "owner@b.co")
	if _, err := d.ClaimSite(ctx, u.ID, "other-com-1", "owner@b.co", nil, nil); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("a rating for another domain must not attach: %v", err)
	}
	seedRating(t, d, "acme-com-1", "acme.com", "owner@b.co")
	site, err := d.ClaimSite(ctx, u.ID, "acme-com-1", "owner@b.co", []string{"best widgets"}, []string{"Widgetron"})
	if err != nil || site.ID != bare.ID || site.Slug != "acme-com-1" {
		t.Fatalf("attach to the existing site: %+v %v", site, err)
	}
	if got, _ := d.SiteByUser(ctx, u.ID); got.Slug != "acme-com-1" {
		t.Fatalf("site now carries the rating: %+v", got)
	}
	if qs, _ := d.Queries(ctx, site.ID); len(qs) != 1 {
		t.Fatalf("seeded on attach: %+v", qs)
	}
	// Once attached, a second rating is refused as before.
	seedRating(t, d, "acme-com-2", "acme.com", "owner@b.co")
	if _, err := d.ClaimSite(ctx, u.ID, "acme-com-2", "owner@b.co", nil, nil); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("a site with a rating keeps it: %v", err)
	}
}

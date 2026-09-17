package db

import (
	"context"
	"testing"
)

// A fix's verification is written by the worker, once: the first date it
// was seen live is the honest one, and a note explains a miss (spec/21 §4.1).
func TestFixVerificationIsStoredOnce(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, _ := d.CreateUser(ctx, "o@x.com", "h")
	site, _ := d.CreateSite(ctx, u.ID, "acme.com")
	if err := d.MarkFixDone(ctx, site.ID, "jsonld", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if err := d.SetFixVerified(ctx, site.ID, "jsonld", false, "the homepage still has no Organization JSON-LD"); err != nil {
		t.Fatal(err)
	}
	fs, _ := d.FixesDone(ctx, site.ID)
	if len(fs) != 1 || fs[0].VerifiedAt != nil || fs[0].VerifyNote == "" {
		t.Fatalf("a miss keeps the note and no date: %+v", fs)
	}
	if err := d.SetFixVerified(ctx, site.ID, "jsonld", true, ""); err != nil {
		t.Fatal(err)
	}
	fs, _ = d.FixesDone(ctx, site.ID)
	if fs[0].VerifiedAt == nil || fs[0].VerifyNote != "" {
		t.Fatalf("verified clears the note and sets the date: %+v", fs)
	}
	first := *fs[0].VerifiedAt
	d.SetFixVerified(ctx, site.ID, "jsonld", true, "")
	fs, _ = d.FixesDone(ctx, site.ID)
	if !fs[0].VerifiedAt.Equal(first) {
		t.Fatalf("a second pass must not move the first date: %v vs %v", fs[0].VerifiedAt, first)
	}

	// The verify job is queued once per fix while one is pending, and it is a
	// job, not a run: nothing lands in runs.
	for i := 0; i < 2; i++ {
		if err := d.EnqueueVerify(ctx, site.ID, "jsonld"); err != nil {
			t.Fatal(err)
		}
	}
	var jobs, runs int
	d.QueryRow(ctx, "SELECT count(*) FROM jobs WHERE kind = 'verify' AND done_at IS NULL").Scan(&jobs)
	d.QueryRow(ctx, "SELECT count(*) FROM runs WHERE site_id = $1", site.ID).Scan(&runs)
	if jobs != 1 || runs != 0 {
		t.Fatalf("jobs=%d runs=%d, want one pending verify job and no run", jobs, runs)
	}
	job, err := d.ClaimJob(ctx)
	if err != nil || job == nil || job.Kind != "verify" || job.Payload.SiteID != site.ID || job.Payload.FixKey != "jsonld" {
		t.Fatalf("claimed %+v, %v", job, err)
	}
	pending, _ := d.UnverifiedFixes(ctx, site.ID)
	if len(pending) != 0 {
		t.Fatalf("a verified fix is not pending: %v", pending)
	}
	d.MarkFixDone(ctx, site.ID, "robots", []byte(`{}`))
	if pending, _ = d.UnverifiedFixes(ctx, site.ID); len(pending) != 1 || pending[0] != "robots" {
		t.Fatalf("pending: %v", pending)
	}
}

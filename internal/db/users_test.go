package db

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestUsersAndPasswords(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()

	u, err := d.CreateUser(ctx, "a@b.co", "hash1")
	if err != nil || u.ID == 0 || u.Email != "a@b.co" || u.PlanStatus != "none" {
		t.Fatalf("%+v %v", u, err)
	}
	if _, err := d.CreateUser(ctx, "a@b.co", "hash2"); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("duplicate email must be reported as such, got %v", err)
	}
	got, err := d.UserByEmail(ctx, "a@b.co")
	if err != nil || got.ID != u.ID || got.PasswordHash != "hash1" {
		t.Fatalf("%+v %v", got, err)
	}
	if _, err := d.UserByEmail(ctx, "nobody@b.co"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if err := d.SetPassword(ctx, u.ID, "hash3"); err != nil {
		t.Fatal(err)
	}
	if got, _ := d.UserByEmail(ctx, "a@b.co"); got.PasswordHash != "hash3" {
		t.Fatalf("password not updated: %q", got.PasswordHash)
	}

	// A magic-link user has no password at all; the empty hash must round-trip.
	m, err := d.EnsureUser(ctx, "new@b.co")
	if err != nil || m.ID == 0 || m.PasswordHash != "" {
		t.Fatalf("%+v %v", m, err)
	}
	again, err := d.EnsureUser(ctx, "new@b.co")
	if err != nil || again.ID != m.ID {
		t.Fatalf("EnsureUser must be idempotent: %+v %+v %v", m, again, err)
	}
}

func TestSessions(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, _ := d.CreateUser(ctx, "a@b.co", "h")

	if err := d.CreateSession(ctx, u.ID, "hash-live", 30*24*time.Hour); err != nil {
		t.Fatal(err)
	}
	got, err := d.UserBySession(ctx, "hash-live")
	if err != nil || got.ID != u.ID || got.Email != "a@b.co" {
		t.Fatalf("%+v %v", got, err)
	}
	if _, err := d.UserBySession(ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown session: %v", err)
	}
	// An expired session is as good as no session.
	if err := d.CreateSession(ctx, u.ID, "hash-old", -time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := d.UserBySession(ctx, "hash-old"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired session must not authenticate: %v", err)
	}
	if err := d.DeleteSession(ctx, "hash-live"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.UserBySession(ctx, "hash-live"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted session: %v", err)
	}
	// Purging clears the expired row and leaves live ones alone.
	d.CreateSession(ctx, u.ID, "hash-keep", time.Hour)
	if err := d.PurgeExpired(ctx); err != nil {
		t.Fatal(err)
	}
	var n int
	d.QueryRow(ctx, "SELECT count(*) FROM sessions").Scan(&n)
	if n != 1 {
		t.Fatalf("purge left %d sessions, want 1", n)
	}
}

func TestMagicLinks(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()

	if err := d.CreateMagicLink(ctx, "a@b.co", "/app?claim=x", "mh1", 15*time.Minute); err != nil {
		t.Fatal(err)
	}
	email, next, err := d.ConsumeMagicLink(ctx, "mh1")
	if err != nil || email != "a@b.co" || next != "/app?claim=x" {
		t.Fatalf("%q %q %v", email, next, err)
	}
	// Single use: the second attempt must fail even though the row still exists.
	if _, _, err := d.ConsumeMagicLink(ctx, "mh1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a link must work once: %v", err)
	}
	if err := d.CreateMagicLink(ctx, "a@b.co", "/app", "mh2", -time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, _, err := d.ConsumeMagicLink(ctx, "mh2"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired link: %v", err)
	}
	if _, _, err := d.ConsumeMagicLink(ctx, "unknown"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown link: %v", err)
	}
	// The count backs the per-email rate limit.
	n, err := d.MagicLinkCount(ctx, "a@b.co", 15*time.Minute)
	if err != nil || n != 2 {
		t.Fatalf("count %d %v", n, err)
	}
	if n, _ := d.MagicLinkCount(ctx, "other@b.co", 15*time.Minute); n != 0 {
		t.Fatalf("count is per email, got %d", n)
	}
}

// One API token per account: creating another replaces it, which is how a
// token is rotated, and the old one stops working the moment it does.
func TestAPITokenIsOnePerAccountAndReplacedNotAdded(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, err := d.CreateUser(ctx, "api@b.co", "")
	if err != nil {
		t.Fatal(err)
	}
	if has, err := d.HasAPIToken(ctx, u.ID); err != nil || has {
		t.Fatalf("a new account has no token: %v %v", has, err)
	}
	if err := d.SetAPIToken(ctx, u.ID, "hash-one"); err != nil {
		t.Fatal(err)
	}
	got, err := d.UserByAPIToken(ctx, "hash-one")
	if err != nil || got.ID != u.ID {
		t.Fatalf("lookup by token: %+v %v", got, err)
	}
	if has, _ := d.HasAPIToken(ctx, u.ID); !has {
		t.Fatal("HasAPIToken must see the token it just stored")
	}

	// Rotation: the second token works and the first is gone, so a leaked
	// token is revoked by creating a new one.
	if err := d.SetAPIToken(ctx, u.ID, "hash-two"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.UserByAPIToken(ctx, "hash-one"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("the replaced token must stop working: %v", err)
	}
	if got, err := d.UserByAPIToken(ctx, "hash-two"); err != nil || got.ID != u.ID {
		t.Fatalf("the new token works: %+v %v", got, err)
	}

	// A lookup records the use, so a customer can see the token is live.
	var used *time.Time
	if err := d.QueryRow(ctx, `SELECT last_used_at FROM api_tokens WHERE user_id = $1`, u.ID).Scan(&used); err != nil {
		t.Fatal(err)
	}
	if used == nil {
		t.Fatal("a successful lookup stamps last_used_at")
	}

	if err := d.DeleteAPIToken(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := d.UserByAPIToken(ctx, "hash-two"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a revoked token is gone: %v", err)
	}
	if has, _ := d.HasAPIToken(ctx, u.ID); has {
		t.Fatal("HasAPIToken is false after revoking")
	}
}

// Entitlement is plan_status AND period_end, so a webhook that never arrives
// lapses the plan instead of granting it forever. Every case here sits one
// hour either side of a boundary, because every way this can be wrong is an
// off-by-one-grace-period: before this, period_end was never compared to the
// clock anywhere in the product and cancel_at_period_end was read by no
// authorisation decision at all.
func TestEntitlementIsBoundedByPeriodEnd(t *testing.T) {
	now := time.Date(2026, 9, 20, 12, 0, 0, 0, time.UTC)
	ago := func(d time.Duration) *time.Time { at := now.Add(-d); return &at }
	hour := time.Hour

	for _, c := range []struct {
		name string
		u    User
		want bool
	}{
		{"active, period still running", User{PlanStatus: "active", PeriodEnd: ago(-30 * 24 * hour)}, true},
		// The reason the grace exists: a renewal charges, the period rolls
		// over, and for a moment period_end is in the past because the webhook
		// carrying the new one has not landed yet.
		{"active, renewal webhook an hour late", User{PlanStatus: "active", PeriodEnd: ago(hour)}, true},
		{"active, an hour inside the renewal grace", User{PlanStatus: "active", PeriodEnd: ago(renewalGrace - hour)}, true},
		// The case this whole change is for: the webhook never came.
		{"active, an hour past the renewal grace", User{PlanStatus: "active", PeriodEnd: ago(renewalGrace + hour)}, false},

		// Cancelling at period end says no renewal is coming, so there is no
		// late webhook to wait for and no grace to give.
		{"cancelling, an hour before the end", User{PlanStatus: "active", CancelAtPeriodEnd: true, PeriodEnd: ago(-hour)}, true},
		{"cancelling, an hour after the end", User{PlanStatus: "active", CancelAtPeriodEnd: true, PeriodEnd: ago(hour)}, false},

		// A failed card gets longer than a late renewal, because Polar is
		// still retrying it and the customer is about to pay.
		{"past_due, well inside the dunning window", User{PlanStatus: "past_due", PeriodEnd: ago(renewalGrace + hour)}, true},
		{"past_due, an hour inside the dunning window", User{PlanStatus: "past_due", PeriodEnd: ago(dunningGrace - hour)}, true},
		{"past_due, an hour past the dunning window", User{PlanStatus: "past_due", PeriodEnd: ago(dunningGrace + hour)}, false},

		// A date in the future never rescues a status that already ended.
		{"canceled with a period still running", User{PlanStatus: "canceled", PeriodEnd: ago(-30 * 24 * hour)}, false},
		{"never paid", User{PlanStatus: "none"}, false},

		// No date stored is no bound to apply: trust the status rather than
		// revoke a paying customer over a field Polar omitted.
		{"active with no period stored", User{PlanStatus: "active"}, true},
	} {
		if got := c.u.Entitled(now); got != c.want {
			t.Errorf("%s: Entitled = %v, want %v", c.name, got, c.want)
		}
	}
}

// The shared-column-list lesson, applied to users.plan: userCols is one
// const read by seven different lookups, and a column added to the struct but
// not to that list reaches one caller and not the others. This reads the plan
// back through every function that returns a User, so a lookup that grows its
// own SELECT is caught here rather than by a customer whose limits change
// depending on which screen loaded them.
func TestThePlanIsReadBackThroughEveryUserLookup(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, err := d.CreateUser(ctx, "plan@b.co", "x")
	if err != nil {
		t.Fatal(err)
	}
	// Not the default, or the test passes on a column that is never read.
	if _, err := d.Exec(ctx, `UPDATE users SET plan = 'indie', billing_customer_id = 'cus_plan' WHERE id = $1`, u.ID); err != nil {
		t.Fatal(err)
	}
	if err := d.CreateSession(ctx, u.ID, "hash_plan", time.Hour); err != nil {
		t.Fatal(err)
	}
	if err := d.SetAPIToken(ctx, u.ID, "token_plan"); err != nil {
		t.Fatal(err)
	}
	lookups := map[string]func() (User, error){
		"UserByID":       func() (User, error) { return d.UserByID(ctx, u.ID) },
		"UserByEmail":    func() (User, error) { return d.UserByEmail(ctx, "plan@b.co") },
		"UserBySession":  func() (User, error) { return d.UserBySession(ctx, "hash_plan") },
		"UserByCustomer": func() (User, error) { return d.UserByCustomer(ctx, "cus_plan") },
		"UserByAPIToken": func() (User, error) { return d.UserByAPIToken(ctx, "token_plan") },
		"EnsureUser":     func() (User, error) { return d.EnsureUser(ctx, "plan@b.co") },
	}
	for name, get := range lookups {
		got, err := get()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got.Plan != "indie" {
			t.Fatalf("%s returned plan %q, want indie", name, got.Plan)
		}
	}
	// And a brand-new account is on the default plan, never the empty string:
	// billing.Limits is handed this value directly.
	fresh, err := d.CreateUser(ctx, "fresh@b.co", "x")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := d.UserByID(ctx, fresh.ID); got.Plan != "company" {
		t.Fatalf("a new account starts on the default plan, got %q", got.Plan)
	}
}

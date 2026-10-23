package api

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"

	"geo/internal/billing"
	"geo/internal/rating"
)

// activate gives an account a live plan, the way the billing webhook does.
func activate(t *testing.T, s *Server, email string) {
	t.Helper()
	if _, err := s.DB.Exec(context.Background(),
		`UPDATE users SET plan_status = 'active' WHERE id = $1`, mustUser(t, s, email).ID); err != nil {
		t.Fatal(err)
	}
}

func setPlan(t *testing.T, s *Server, email, plan string) {
	t.Helper()
	if _, err := s.DB.Exec(context.Background(),
		`UPDATE users SET plan = $2 WHERE id = $1`, mustUser(t, s, email).ID, plan); err != nil {
		t.Fatal(err)
	}
}

// noPlan takes the fixture's plan away again, for the tests whose subject is
// what happens without one. ownerWithSite grants it, because every screen it
// sets up for is behind the plan now.
func noPlan(t *testing.T, s *Server, email string) {
	t.Helper()
	if _, err := s.DB.Exec(context.Background(),
		`UPDATE users SET plan_status = 'none' WHERE id = $1`, mustUser(t, s, email).ID); err != nil {
		t.Fatal(err)
	}
}

// A rewrite, an outreach draft and an audit each spend money the moment they
// are queued, so they belong to the plan and not to the session (spec/22 §0).
// Reading what is already paid for stays open to anyone signed in.
func TestSpendingPostsNeedAnActivePlan(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	site := siteOf(t, s, "owner@b.co")
	runWith(t, s, site.ID, rating.Rating{Domain: "acme.com", Opportunities: []rating.Opportunity{
		{URL: "https://reddit.com/r/widgets/1", Host: "reddit.com", Kind: "community", Answers: 3},
	}})

	posts := []struct {
		path string
		body any
		want int
	}{
		{"/api/site/rewrite", map[string]string{"url": "https://acme.com/pricing"}, 201},
		{"/api/site/outreach", map[string]string{"url": "https://reddit.com/r/widgets/1"}, 201},
		{"/api/site/audit", nil, 202},
	}
	reads := []string{"/api/site/drafts", "/api/site/audit", "/api/site/opportunities"}

	// Every POST carries a valid CSRF token. 402 and not 403 is the point:
	// 403 is what the CSRF gate answers and what another account's report
	// answers, so an unpaid request is the one thing that is neither.
	noPlan(t, s, "owner@b.co")
	for _, p := range posts {
		if st, out := c.post(p.path, p.body, true); st != 402 || out["error"] != "subscription required" {
			t.Fatalf("POST %s without a plan: %d %v", p.path, st, out)
		}
	}
	// These three used to answer 200 to any signed-in account, which is how a
	// free account read every draft body and the opportunity list the public
	// page caps at three. Reading is not free either.
	for _, path := range reads {
		if st, out := c.get(path); st != 402 {
			t.Fatalf("GET %s without a plan: %d %v", path, st, out)
		}
	}

	// A plan that ended. The reads come back — they are what the customer
	// already paid for, and a history that cannot be rebuilt is a better
	// reason to resubscribe than an empty screen — and the spending stays
	// shut.
	if _, err := s.DB.Exec(context.Background(),
		`UPDATE users SET plan_status = 'canceled' WHERE id = $1`, site.UserID); err != nil {
		t.Fatal(err)
	}
	for _, path := range reads {
		if st, out := c.get(path); st != 200 {
			t.Fatalf("GET %s on an ended plan: %d %v", path, st, out)
		}
	}
	for _, p := range posts {
		if st, out := c.post(p.path, p.body, true); st != 402 {
			t.Fatalf("POST %s on an ended plan: %d %v", p.path, st, out)
		}
	}

	activate(t, s, "owner@b.co")
	for _, p := range posts {
		if st, out := c.post(p.path, p.body, true); st != p.want {
			t.Fatalf("POST %s with a plan: %d %v", p.path, st, out)
		}
	}
}

// lastRun is the newest run row for a site, for the tests that need to ask
// for a report by id.
func lastRun(t *testing.T, s *Server, siteID int64) int64 {
	t.Helper()
	var id int64
	if err := s.DB.QueryRow(context.Background(),
		`SELECT id FROM runs WHERE site_id = $1 ORDER BY id DESC LIMIT 1`, siteID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// Entitlement is one decision with one answer. Before this it was five: the
// free rating's full report asked `PlanStatus != "none"` and answered 402,
// `s.active` asked `u.Paid()` and answered 403, and the scheduler asked a SQL
// literal. `PlanStatus != "none"` was the most permissive of the three, so a
// cancelled customer was refused every paid route in the product except that
// one report, which they kept for as long as the row lived.
func TestOneEntitlementDecisionWithOneStatusCode(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	ctx := context.Background()
	site := siteOf(t, s, "owner@b.co")
	runWith(t, s, site.ID, rating.Rating{Domain: "acme.com"})
	runID := lastRun(t, s, site.ID)
	slug := site.Slug

	// A customer who paid, then cancelled. The plan is over; every paid
	// surface has to say the same thing about that, including the one that
	// used to make an exception for itself.
	if _, err := s.DB.Exec(ctx, `UPDATE users SET plan_status = 'canceled' WHERE id = $1`, site.UserID); err != nil {
		t.Fatal(err)
	}
	gets := []string{
		"/api/r/" + slug + "/full",
		fmt.Sprintf("/api/site/runs/%d/full", runID),
		fmt.Sprintf("/api/site/runs/%d/results.csv", runID),
		"/api/site/history.csv",
	}
	for _, path := range gets {
		if st, _ := c.get(path); st != 402 {
			t.Fatalf("cancelled account GET %s: %d, want 402", path, st)
		}
	}
	if st, out := c.post("/api/site/runs", nil, true); st != 402 {
		t.Fatalf("cancelled account POST /api/site/runs: %d %v", st, out)
	}
	// /api/me carries the decision itself, so the browser never re-derives it.
	if _, out := c.get("/api/me"); out["user"].(map[string]any)["entitled"] != false {
		t.Fatalf("me must carry the decision: %v", out["user"])
	}

	// The same account, paying again: every one of them opens.
	activate(t, s, "owner@b.co")
	for _, path := range gets {
		if st, _ := c.get(path); st != 200 {
			t.Fatalf("paying account GET %s: %d", path, st)
		}
	}
	if _, out := c.get("/api/me"); out["user"].(map[string]any)["entitled"] != true {
		t.Fatalf("me must carry the decision: %v", out["user"])
	}
}

// The wiring for the rule above, end to end: a status alone is not a plan.
// An account left `active` by a webhook that never arrived is refused at the
// gate and dropped by the weekly scheduler, instead of being run and billed
// for every Monday until somebody notices.
func TestALapsedActivePlanIsRefusedAndNotScheduled(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	ctx := context.Background()
	site := siteOf(t, s, "owner@b.co")

	period := func(interval string) {
		t.Helper()
		if _, err := s.DB.Exec(ctx,
			`UPDATE users SET plan_status = 'active', period_end = now() - $2::interval WHERE id = $1`,
			site.UserID, interval); err != nil {
			t.Fatal(err)
		}
	}

	// Still `active`, and the period ended a month ago: nothing ever told us
	// it was over.
	period("30 days")
	if st, out := c.post("/api/site/runs", nil, true); st != 402 {
		t.Fatalf("a lapsed plan must not start a run: %d %v", st, out)
	}
	if _, out := c.get("/api/me"); out["user"].(map[string]any)["entitled"] != false {
		t.Fatalf("a lapsed plan is not entitled: %v", out["user"])
	}
	// Lapsed by the date and not by the status, which is the case the table
	// in this file cannot reach: it drives plan_status only. The reads stay
	// open — this account paid for what it is reading, and EverPaid does not
	// consult the clock — and only the spending stops.
	for _, path := range []string{"/api/site/latest", "/api/site/drafts", "/api/site/queries"} {
		if st, _ := c.get(path); st != 200 {
			t.Fatalf("a lapsed plan still reads what it paid for: GET %s: %d", path, st)
		}
	}
	sites, err := s.DB.ActiveSites(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(sites) != 0 {
		t.Fatalf("the Monday enqueue must not pick up a lapsed plan: %+v", sites)
	}

	// The same row an hour past its period end is a customer whose renewal
	// webhook is merely in flight, and nothing is taken away.
	period("1 hour")
	if st, out := c.post("/api/site/runs", nil, true); st != 201 {
		t.Fatalf("a renewal in flight must not lock the customer out: %d %v", st, out)
	}
	if sites, err := s.DB.ActiveSites(ctx); err != nil || len(sites) != 1 {
		t.Fatalf("the enqueue keeps them: %+v %v", sites, err)
	}
}

// The paywall, route by route. Every pattern the mux serves appears here
// exactly once, with what each kind of account gets from it, because the bug
// this table closes was never a wrong gate: it was ten dashboard reads nobody
// had classified, sitting on `authed` while the browser drew a lock over
// them. A lock in front of an open door is decoration.
//
// The three columns are the decision the author made:
//
//	none      Signed in, never paid. The billing prompt, and nothing behind
//	          it. Identity, account security, checkout and the claim stay
//	          open — an account that cannot reach checkout cannot stop being
//	          an account that never paid, and an account that cannot claim
//	          its own free rating never becomes a customer at all.
//	canceled  Paid once, not now. Keeps every read of what it built and the
//	          edits that spend nothing, because a run history cannot be
//	          backfilled and "everything you built is still here" is a better
//	          argument for coming back than a blank wall. Loses runs, drafts,
//	          the audit, the full report and the exports.
//	active    Pays now. All of it.
//
// `pay` is 402 and nothing else. `open` is any other status: the gate let the
// request through, and what the handler then said (200, 409, 422, 503) is
// that handler's business and its own test's. An empty column is a route with
// no session gate at all — listed so the set is complete, not exercised here,
// because logging out or signing up in the middle of a table would test the
// table instead of the paywall.
const (
	pay  = "pay"
	open = "open"
)

type gated struct {
	pattern            string // exactly as server.go registers it
	body               any
	none, lapsed, live string
}

func paywallRoutes() []gated {
	return []gated{
		// No session gate. Their rules live in their own tests.
		{pattern: "POST /api/rate"},
		{pattern: "POST /api/rate/confirm"},
		{pattern: "POST /api/auth/signup"},
		{pattern: "POST /api/auth/login"},
		{pattern: "POST /api/auth/logout"},
		{pattern: "POST /api/auth/magic"},
		{pattern: "POST /api/auth/magic/verify"},
		{pattern: "POST /api/billing/webhook"},
		{pattern: "GET /healthz"},
		// Two files a crawler asks for before it asks for anything else, and
		// neither can be gated on a session it will never have.
		{pattern: "GET /robots.txt"},
		{pattern: "GET /sitemap.xml"},
		{pattern: "GET /llms.txt"},
		// A favicon, drawn on the public rating for a visitor with no session.
		// Its limits are its own: host shape, a cache, and a per-IP count of
		// outbound fetches (icon.go).
		{pattern: "GET /api/icon/{host}"},
		// The way out of the lead mails: a signed link a lead clicks from
		// their inbox, with no account and no session (spec/20 §4).
		{pattern: "GET /unsubscribe"},
		// The same way out as a one-click POST from the mail provider (RFC 8058).
		{pattern: "POST /unsubscribe"},
		{pattern: "GET /"},

		// Signed in, and open in every state. This is the list that keeps the
		// paywall from being a trap.
		{"GET /api/me", nil, open, open, open},
		{"POST /api/auth/password", map[string]string{"password": "anotherpassword"}, open, open, open},
		{"POST /api/site", nil, open, open, open},
		{"POST /api/billing/checkout", nil, open, open, open},
		{"POST /api/billing/portal", nil, open, open, open},
		{"GET /api/admin/overview", nil, open, open, open}, // 404 to a non-admin, in every state
		{"POST /api/admin/rate", nil, open, open, open},    // the same: 404 to a non-admin
		{"GET /api/r/{slug}", nil, open, open, open},       // the public rating page

		// The dashboard. A plan has to have existed.
		{"GET /api/site/latest", nil, pay, open, open},
		{"GET /api/site/trend", nil, pay, open, open},
		{"GET /api/site/share", nil, pay, open, open},
		{"GET /api/site/runs", nil, pay, open, open},
		// One run and its live progress: a read of what was already paid for.
		{"GET /api/site/runs/{id}", nil, pay, open, open},
		{"GET /api/site/fixes", nil, pay, open, open},
		{"GET /api/site/audit", nil, pay, open, open},
		{"GET /api/site/queries", nil, pay, open, open},
		{"GET /api/site/competitors", nil, pay, open, open},
		// Uncapped where the public page shows three and says so.
		{"GET /api/site/opportunities", nil, pay, open, open},
		// The bodies of paid LLM output, and no delete path anywhere in
		// internal/db/drafts.go. They were bought, so they are kept; they were
		// bought, so a signed-in stranger does not read them.
		{"GET /api/site/drafts", nil, pay, open, open},
		{"GET /api/site/drafts/{id}", nil, pay, open, open},
		// Edits that spend nothing. A lapsed customer may still tidy the
		// account they are being asked to come back to.
		{"PUT /api/site/queries", map[string]any{"queries": []string{"best widgets"}}, pay, open, open},
		{"PUT /api/site/competitors", map[string]any{"competitors": []string{"Rivalco"}}, pay, open, open},
		{"PUT /api/site/opportunities", map[string]string{"url": "https://reddit.com/r/w/1", "status": "skipped"}, pay, open, open},
		{"PUT /api/site/market", map[string]string{"country": "US", "language": "en"}, pay, open, open},
		{"DELETE /api/site/fixes/done/{key}", nil, pay, open, open},

		// Spends money, queues work, or hands over new paid output.
		{"POST /api/site/runs", nil, pay, pay, open},
		{"POST /api/site/rewrite", map[string]string{"url": "https://acme.com/pricing"}, pay, pay, open},
		{"POST /api/site/outreach", map[string]string{"url": "https://reddit.com/r/w/1"}, pay, pay, open},
		{"POST /api/site/audit", nil, pay, pay, open},
		// Marking a fix done queues a verify crawl; unmarking queues nothing.
		{"POST /api/site/fixes/done", map[string]string{"key": "technical:publish-llms-txt"}, pay, pay, open},
		// Approving the questions starts the first run, which spends.
		{"POST /api/site/onboarding/done", nil, pay, pay, open},
		{"GET /api/site/runs/{id}/full", nil, pay, pay, open},
		{"GET /api/site/runs/{id}/results.csv", nil, pay, pay, open},
		{"GET /api/site/history.csv", nil, pay, pay, open},
		{"GET /api/r/{slug}/full", nil, pay, pay, open},
	}
}

// send makes the one request a table row describes.
func (c *client) send(pattern string, body any, sub *strings.Replacer) (int, map[string]any) {
	method, path, _ := strings.Cut(pattern, " ")
	path = sub.Replace(path)
	switch method {
	case http.MethodGet:
		return c.get(path)
	case http.MethodPut:
		return c.put(path, body, true)
	case http.MethodDelete:
		return c.del(path, true)
	default:
		return c.post(path, body, true)
	}
}

func TestThePaywallIsOnTheDataNotOnTheButton(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	ctx := context.Background()
	site := siteOf(t, s, "owner@b.co")
	runWith(t, s, site.ID, rating.Rating{Domain: "acme.com"})
	sub := strings.NewReplacer(
		"{slug}", site.Slug,
		"{id}", fmt.Sprint(lastRun(t, s, site.ID)),
		"{key}", "technical:publish-llms-txt",
	)

	// The account starts where every account starts: signed in, no plan. The
	// order matters — `none` before `canceled` before `active` — because the
	// live pass is the only one that gets past the gate and leaves a pending
	// run and a queued job behind it.
	for _, state := range []struct {
		plan string
		col  func(g gated) string
	}{
		{"none", func(g gated) string { return g.none }},
		{"canceled", func(g gated) string { return g.lapsed }},
		{"active", func(g gated) string { return g.live }},
	} {
		if _, err := s.DB.Exec(ctx, `UPDATE users SET plan_status = $2 WHERE id = $1`, site.UserID, state.plan); err != nil {
			t.Fatal(err)
		}
		for _, g := range paywallRoutes() {
			want := state.col(g)
			if want == "" {
				continue
			}
			st, out := c.send(g.pattern, g.body, sub)
			switch {
			case want == pay && (st != http.StatusPaymentRequired || out["error"] != "subscription required"):
				t.Errorf("%s on a %q plan: %d %v, want 402 subscription required", g.pattern, state.plan, st, out)
			case want == open && st == http.StatusPaymentRequired:
				t.Errorf("%s on a %q plan: 402, and this one must never be paywalled", g.pattern, state.plan)
			}
		}
	}
}

// The table above is only a paywall if it is the whole route table. A new
// endpoint that nobody classified is exactly the bug this closes, so adding
// one without deciding who may call it is a red suite and not an open door.
func TestEveryRouteIsInThePaywallTable(t *testing.T) {
	src, err := os.ReadFile("server.go")
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	for _, g := range paywallRoutes() {
		if listed[g.pattern] {
			t.Errorf("%s is in the table twice", g.pattern)
		}
		listed[g.pattern] = true
	}
	served := map[string]bool{}
	for _, m := range regexp.MustCompile(`mux\.Handle(?:Func)?\("([^"]+)"`).FindAllSubmatch(src, -1) {
		served[string(m[1])] = true
		if !listed[string(m[1])] {
			t.Errorf("server.go serves %q and the paywall table does not say who may call it", m[1])
		}
	}
	for p := range listed {
		if !served[p] {
			t.Errorf("the paywall table has %q and server.go does not serve it", p)
		}
	}
}

// A customer who cannot become a customer is the paywall eating the business
// it protects. Both halves of that, end to end: an account with no plan and a
// finished free rating waiting on its email attaches it, and an account whose
// plan has ended still gets a checkout link and a portal link out of Polar.
func TestNoPlanCanStillClaimAndLapsedCanStillPay(t *testing.T) {
	s, srv := testServer(t)
	polar, _ := fakePolar(t)
	s.Billing = billing.New("polar_oat_test", whsec, "prod_1", polar.URL)
	ctx := context.Background()

	slug := finishedRating(t, s, "acme.com", "new@b.co")
	c := signedIn(t, s, srv, "new@b.co")
	if _, out := c.get("/api/me"); out["claimable"] == nil {
		t.Fatalf("the rating must be offered to the account it was run for: %v", out)
	}
	if st, out := c.post("/api/site", map[string]string{"slug": slug}, true); st != 201 {
		t.Fatalf("an account that never paid must be able to claim its rating: %d %v", st, out)
	}

	if _, err := s.DB.Exec(ctx, `UPDATE users SET plan_status = 'canceled' WHERE email = 'new@b.co'`); err != nil {
		t.Fatal(err)
	}
	// Reaching the dashboard is one thing; reaching the till is the thing the
	// whole wall depends on.
	if st, out := c.post("/api/billing/checkout", map[string]any{"plan": billing.Default}, true); st != 200 || out["url"] != "https://polar.example/checkout" {
		t.Fatalf("a lapsed account must still reach checkout: %d %v", st, out)
	}
	if _, err := s.DB.Exec(ctx,
		`UPDATE users SET billing_customer_id = 'cus_1' WHERE email = 'new@b.co'`); err != nil {
		t.Fatal(err)
	}
	if st, out := c.post("/api/billing/portal", nil, true); st != 200 || out["url"] != "https://polar.example/portal" {
		t.Fatalf("a lapsed account must still reach the portal: %d %v", st, out)
	}
}

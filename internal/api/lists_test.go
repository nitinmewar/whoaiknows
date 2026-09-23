package api

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"geo/internal/auth"
	"geo/internal/billing"
	"geo/internal/db"
)

// ownerWithSite signs in the rating's owner, claims it, and puts the account
// on a live plan, so the account has the seeded lists to read and edit.
//
// The plan is part of the fixture now. It did not used to be, because the
// dashboard was `authed` and a claim was the whole setup — which was the bug:
// a signed-in account with no plan read the entire product. Every screen this
// helper sets up for is behind the plan today, so a test that renders one is
// a test about a customer. The gate itself is not tested through here: it has
// its own table (gate_test.go), which drives all three plan states.
func ownerWithSite(t *testing.T, s *Server, c *client) {
	t.Helper()
	slug := finishedRating(t, s, "acme.com", "owner@b.co")
	s.DB.CreateUser(context.Background(), "owner@b.co", auth.HashPassword("rightpassword"))
	c.post("/api/auth/login", map[string]string{"email": "owner@b.co", "password": "rightpassword"}, true)
	if st, _ := c.post("/api/site", map[string]string{"slug": slug}, true); st != 201 {
		t.Fatalf("claim: %d", st)
	}
	activate(t, s, "owner@b.co")
}

func texts(out map[string]any, key string) []string {
	var got []string
	for _, x := range out[key].([]any) {
		switch v := x.(type) {
		case string:
			got = append(got, v)
		case map[string]any:
			got = append(got, v["text"].(string))
		}
	}
	return got
}

func TestListsAreSeededAndReplacedWhole(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	s.DB.CreateUser(context.Background(), "owner@b.co", auth.HashPassword("rightpassword"))
	c.post("/api/auth/login", map[string]string{"email": "owner@b.co", "password": "rightpassword"}, true)
	// Paying, and between checkout and the claim: the thing missing here is
	// the site, not the plan, or the gate answers before the handler does.
	activate(t, s, "owner@b.co")

	// Before a site exists there is nothing to list.
	if st, _ := c.get("/api/site/queries"); st != 404 {
		t.Fatalf("no site yet: %d", st)
	}

	slug := finishedRating(t, s, "acme.com", "owner@b.co")
	if st, _ := c.post("/api/site", map[string]string{"slug": slug}, true); st != 201 {
		t.Fatalf("claim: %d", st)
	}

	st, out := c.get("/api/site/queries")
	if st != 200 || strings.Join(texts(out, "queries"), "|") != "best widgets|widgets for teams" {
		t.Fatalf("seeded queries: %d %v", st, out)
	}
	if out["queries"].([]any)[0].(map[string]any)["source"] != "auto" {
		t.Fatalf("seeded queries are marked auto: %v", out)
	}
	if st, out := c.get("/api/site/competitors"); st != 200 || strings.Join(texts(out, "competitors"), "|") != "Widgetron|Gizmo" {
		t.Fatalf("seeded competitors: %d %v", st, out)
	}

	// The editor sends the whole list; blanks and padding are cleaned up, the
	// result is what is stored, and it is the customer's list now.
	st, out = c.put("/api/site/queries", map[string]any{"queries": []string{"  best widgets ", "", "cheap widgets"}}, true)
	if st != 200 || strings.Join(texts(out, "queries"), "|") != "best widgets|cheap widgets" {
		t.Fatalf("replace queries: %d %v", st, out)
	}
	if out["queries"].([]any)[0].(map[string]any)["source"] != "user" {
		t.Fatalf("edited queries are the customer's: %v", out)
	}
	if _, out := c.get("/api/site/queries"); strings.Join(texts(out, "queries"), "|") != "best widgets|cheap widgets" {
		t.Fatalf("replacement did not stick: %v", out)
	}

	st, out = c.put("/api/site/competitors", map[string]any{"competitors": []string{"Gizmo", " Acme Rival "}}, true)
	if st != 200 || strings.Join(texts(out, "competitors"), "|") != "Gizmo|Acme Rival" {
		t.Fatalf("replace competitors: %d %v", st, out)
	}
}

// The caps a test account has: users.plan defaults to billing.Default, so
// every account these tests make is on the Company plan. Read through
// billing.Limits rather than written as 50 and 5, so a change to the plan
// table moves the tests with it.
var fullQueries, fullRivals = billing.Limits(billing.Default)

func TestListsRejectOverTheCapAndLeaveTheStoredListAlone(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)

	// A full list at both caps must fit: it is bigger than the 8KB the other
	// endpoints allow, which is why the editors have their own limit.
	full := make([]string, fullQueries)
	for i := range full {
		// Each one distinct, or the unique index folds them and the count lies.
		full[i] = strings.Repeat("q", 190) + fmt.Sprintf("%03d", i)
	}
	if st, out := c.put("/api/site/queries", map[string]any{"queries": full}, true); st != 200 || len(out["queries"].([]any)) != fullQueries {
		t.Fatalf("%d queries of 200 chars must be accepted: %d %v", fullQueries, st, out["error"])
	}
	// The cap is the plan: a weekly run at fifty queries on five engines
	// stays profitable, and one over is refused with the field named.
	over := append(append([]string{}, full...), "one more")
	if st, out := c.put("/api/site/queries", map[string]any{"queries": over}, true); st != 422 || out["field"] != "queries" {
		t.Fatalf("one over the cap: %d %v", st, out)
	}
	if st, _ := c.put("/api/site/queries", map[string]any{"queries": []string{"best widgets", "widgets for teams"}}, true); st != 200 {
		t.Fatalf("restore: %d", st)
	}

	tooMany := make([]string, 101)
	for i := range tooMany {
		tooMany[i] = "query " + strings.Repeat("x", i%7+1)
	}
	if st, out := c.put("/api/site/queries", map[string]any{"queries": tooMany}, true); st != 422 || out["field"] != "queries" {
		t.Fatalf("101 queries: %d %v", st, out)
	}
	if st, out := c.put("/api/site/queries", map[string]any{"queries": []string{strings.Repeat("q", 201)}}, true); st != 422 || out["field"] != "queries" {
		t.Fatalf("201-char query: %d %v", st, out)
	}
	if _, out := c.get("/api/site/queries"); len(out["queries"].([]any)) != 2 {
		t.Fatalf("a rejected write must not touch the list: %v", out)
	}

	if st, out := c.put("/api/site/competitors", map[string]any{"competitors": []string{"a", "b", "c", "d", "e", "f"}}, true); st != 422 || out["field"] != "competitors" {
		t.Fatalf("6 competitors: %d %v", st, out)
	}
	if st, out := c.put("/api/site/competitors", map[string]any{"competitors": []string{strings.Repeat("c", 81)}}, true); st != 422 || out["field"] != "competitors" {
		t.Fatalf("81-char competitor: %d %v", st, out)
	}
	if _, out := c.get("/api/site/competitors"); len(out["competitors"].([]any)) != 2 {
		t.Fatalf("a rejected write must not touch the list: %v", out)
	}
}

func TestListsNeedASession(t *testing.T) {
	_, srv := testServer(t)
	c := newClient(t, srv)
	if st, _ := c.get("/api/site/queries"); st != 401 {
		t.Fatalf("anonymous read: %d", st)
	}
	if st, _ := c.put("/api/site/competitors", map[string]any{"competitors": []string{"x"}}, true); st != 401 {
		t.Fatalf("anonymous write: %d", st)
	}
}

// Retired queries come back with their reason, and sending one back in the
// list restores it: the customer always has the last word.
func TestRetiredQueriesAreShownAndRestoredByReAdding(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	slug := finishedRating(t, s, "acme.com", "owner@b.co")
	s.DB.CreateUser(context.Background(), "owner@b.co", auth.HashPassword("rightpassword"))
	c.post("/api/auth/login", map[string]string{"email": "owner@b.co", "password": "rightpassword"}, true)
	c.post("/api/site", map[string]string{"slug": slug}, true)
	activate(t, s, "owner@b.co")
	site, _ := s.DB.SiteByUser(context.Background(), mustUser(t, s, "owner@b.co").ID)
	for i := 0; i < 2; i++ {
		if _, err := s.DB.RecordQueryResults(context.Background(), site.ID, []string{"widgets for teams"}, nil); err != nil {
			t.Fatal(err)
		}
	}
	_, out := c.get("/api/site/queries")
	active, _ := out["queries"].([]any)
	retired, _ := out["retired"].([]any)
	if len(active) != 1 || len(retired) != 1 {
		t.Fatalf("one active, one retired: %v", out)
	}
	row := retired[0].(map[string]any)
	if row["text"] != "widgets for teams" || !strings.Contains(row["reason"].(string), "2 runs") || row["retired_at"] == nil {
		t.Fatalf("retired row: %v", row)
	}
	st, out := c.put("/api/site/queries", map[string]any{"queries": []string{"best widgets", "widgets for teams"}}, true)
	active, _ = out["queries"].([]any)
	retired, _ = out["retired"].([]any)
	if st != 200 || len(active) != 2 || len(retired) != 0 {
		t.Fatalf("re-adding restores: %d %v", st, out)
	}
}

// A customer's own row the labeller reads as off their market twice keeps
// running and carries a note the page shows; other rows carry no note key.
func TestAnOffMarketCustomerQueryCarriesANote(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	slug := finishedRating(t, s, "acme.com", "owner@b.co")
	s.DB.CreateUser(context.Background(), "owner@b.co", auth.HashPassword("rightpassword"))
	c.post("/api/auth/login", map[string]string{"email": "owner@b.co", "password": "rightpassword"}, true)
	c.post("/api/site", map[string]string{"slug": slug}, true)
	activate(t, s, "owner@b.co")
	// The claim seeds generated rows; the customer adds their own.
	if st, out := c.put("/api/site/queries", map[string]any{"queries": []string{"best widgets", "payroll for widget shops"}}, true); st != 200 {
		t.Fatalf("put: %d %v", st, out)
	}
	site, _ := s.DB.SiteByUser(context.Background(), mustUser(t, s, "owner@b.co").ID)
	labels := []db.QueryLabel{{Text: "best widgets"}, {Text: "payroll for widget shops", Off: true, Why: "asks about payroll; the site sells widgets"}}
	for i := 0; i < 2; i++ {
		if _, err := s.DB.RecordQueryResults(context.Background(), site.ID, nil, labels); err != nil {
			t.Fatal(err)
		}
	}
	_, out := c.get("/api/site/queries")
	active, _ := out["queries"].([]any)
	if len(active) != 2 {
		t.Fatalf("both rows stay active: %v", out)
	}
	for _, a := range active {
		row := a.(map[string]any)
		note, has := row["note"]
		switch row["text"] {
		case "payroll for widget shops":
			if note != "looks off your market: asks about payroll; the site sells widgets" {
				t.Fatalf("flagged row: %v", row)
			}
		default:
			if has {
				t.Fatalf("an unflagged row has no note key: %v", row)
			}
		}
	}
}

// The refusal named a cap twice the one being enforced: "Up to 100 queries"
// while the cap was 50. A customer trimming a list to the number the
// error gave them would be refused again.
func TestTheListRefusalNamesTheCapThatIsEnforced(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)

	tooMany := make([]string, fullQueries+1)
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf("buying question number %d", i)
	}
	st, out := c.put("/api/site/queries", map[string]any{"queries": tooMany}, true)
	msg, _ := out["error"].(string)
	if st != 422 || !strings.Contains(msg, fmt.Sprint(fullQueries)) {
		t.Fatalf("the refusal must name the Company plan's cap (%d): %d %q", fullQueries, st, msg)
	}
	// Exactly the cap it names is accepted, which is what makes the number
	// worth printing.
	if st, out := c.put("/api/site/queries", map[string]any{"queries": tooMany[:fullQueries]}, true); st != 200 {
		t.Fatalf("the cap it names must be accepted: %d %v", st, out)
	}

	tooManyRivals := make([]string, fullRivals+1)
	for i := range tooManyRivals {
		tooManyRivals[i] = fmt.Sprintf("Rival%d", i)
	}
	_, out = c.put("/api/site/competitors", map[string]any{"competitors": tooManyRivals}, true)
	msg, _ = out["error"].(string)
	if !strings.Contains(msg, fmt.Sprint(fullRivals)) {
		t.Fatalf("the competitor refusal must name the Company plan's cap (%d): %q", fullRivals, msg)
	}
}

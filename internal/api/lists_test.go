package api

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"geo/internal/auth"
)

// ownerWithSite signs in the rating's owner and claims it, so the account has
// the seeded lists to read and edit.
func ownerWithSite(t *testing.T, s *Server, c *client) {
	t.Helper()
	slug := finishedRating(t, s, "acme.com", "owner@b.co")
	s.DB.CreateUser(context.Background(), "owner@b.co", auth.HashPassword("rightpassword"))
	c.post("/api/auth/login", map[string]string{"email": "owner@b.co", "password": "rightpassword"}, true)
	if st, _ := c.post("/api/site", map[string]string{"slug": slug}, true); st != 201 {
		t.Fatalf("claim: %d", st)
	}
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

func TestListsRejectOverTheCapAndLeaveTheStoredListAlone(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)

	// A full list at both caps must fit: it is bigger than the 8KB the other
	// endpoints allow, which is why the editors have their own limit.
	full := make([]string, 100)
	for i := range full {
		// Each one distinct, or the unique index folds them and the count lies.
		full[i] = strings.Repeat("q", 190) + fmt.Sprintf("%03d", i)
	}
	if st, out := c.put("/api/site/queries", map[string]any{"queries": full}, true); st != 200 || len(out["queries"].([]any)) != 100 {
		t.Fatalf("100 queries of 200 chars must be accepted: %d %v", st, out["error"])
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

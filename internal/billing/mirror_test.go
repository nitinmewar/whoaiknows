package billing

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// The app names the plans too. plan.ts draws the price on the Billing page's
// buttons and caps the query and competitor editors from the same table, and
// TypeScript cannot import a Go const, so there are two copies of these
// numbers and there is no build step that links them.
//
// This is that link. It reads the file and fails if the tables disagree, so
// changing a price in Go and not in the app is a red suite rather than a
// Billing page that charges $129 under a button reading $29.
//
// The pair it replaces is the one this whole change came out of:
// frontend/src/api.ts carried `MAX_QUERIES = 50` under a comment saying it
// mirrored db.MaxQueries, and nothing checked that it still did.
func TestThePlanTableMatchesTheApp(t *testing.T) {
	const path = "../../frontend/src/plan.ts"
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	for _, p := range Plans {
		// The exact line plan.ts is written with. Formatting is part of the
		// contract on purpose: a loose regex over four numbers is how a
		// mirror test passes while the mirror is wrong.
		want := fmt.Sprintf("{ key: '%s', name: '%s', price: '%s', queries: %d, rivals: %d, rewrites: %d, outreach: %d, perDomain: %t, yearPrice: '%s' },",
			p.Key, p.Name, p.Price, p.Queries, p.Competitors, p.Rewrites, p.Outreach, p.PerDomain, p.YearPrice)
		if !strings.Contains(src, want) {
			t.Errorf("%s must contain the line for %s:\n  %s", path, p.Key, want)
		}
	}
	if want := fmt.Sprintf("DEFAULT_PLAN: PlanKey = '%s'", Default); !strings.Contains(src, want) {
		t.Errorf("%s must contain %q", path, want)
	}
	// And no plan the app knows that Go does not: a key in the app with no
	// product and no limits behind it is a button that cannot check out.
	for _, line := range strings.Split(src, "\n") {
		key, ok := between(line, "{ key: '", "'")
		if !ok {
			continue
		}
		if _, known := PlanByKey(key); !known {
			t.Errorf("%s names a plan %q that billing.Plans does not have", path, key)
		}
	}
}

func between(s, open, close string) (string, bool) {
	i := strings.Index(s, open)
	if i < 0 {
		return "", false
	}
	rest := s[i+len(open):]
	j := strings.Index(rest, close)
	if j < 0 {
		return "", false
	}
	return rest[:j], true
}

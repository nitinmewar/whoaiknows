package rating

import (
	"bytes"
	"log"
	"os"
	"strings"
	"testing"

	"geo/internal/llm"
)

// The writer's Detail may not send the customer to a site the fix is not
// about: run 95 wrote "mirrors the claims SSL.com wins with" under a fix for
// another host (spec/42 §3).
func TestTheWritersDetailNamesOnlyTheFixsOwnSites(t *testing.T) {
	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)
	const fallback = "Go's fallback."
	for _, c := range []struct {
		detail string
		kept   bool
	}{
		{"Mirror the claims SSL.com wins with.", false},
		{"List yourself on g2.com.", true},
		{"Claim your profile at www.g2.com and on reviews.g2.com.", true},
		{"Answer the question in your own words.", true},
		{"Put the price on acme.com/pricing.", true},
		{"Publish the corrected robots.txt and a sitemap.xml.", true},
	} {
		r := &Rating{Domain: "acme.com", Fixes: []Fix{{ID: 1, Key: "presence", Sources: []string{"g2.com"}, Detail: fallback}}}
		applyAnalysis(r, llm.Analysis{Fixes: []llm.FixCopy{{ID: 1, Detail: c.detail}}})
		if got := r.Fixes[0].Detail; (got == c.detail) != c.kept || !c.kept && got != fallback {
			t.Errorf("%q: kept=%v, detail now %q", c.detail, c.kept, got)
		}
	}
	if l := logs.String(); strings.Count(l, "\n") != 1 || !strings.Contains(l, "presence") || !strings.Contains(l, "SSL.com") {
		t.Fatalf("one line per rejection, with the key and the domain: %q", l)
	}
}

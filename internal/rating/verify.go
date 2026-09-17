package rating

import (
	"context"
	"strings"

	"geo/internal/crawl"
	"geo/internal/match"
	"geo/internal/score"
)

// VerifyResult is one fix's state after a re-crawl: seen live, still
// missing (with the note the card shows), or not something the site can
// tell us.
type VerifyResult struct {
	Verified     bool
	Unverifiable bool
	Note         string
}

// verifiedBy maps a fix key to the crawl signal that must now be true. A
// fix exists because the signal was false; it is verified when it is true.
// Keys absent here come from the engines' answers, not the site, and are
// unverifiable by crawl (spec/21 §4.1).
var verifiedBy = map[string]func(score.Signals) bool{
	"robots":          func(s score.Signals) bool { return s.AICrawlersAllowed },
	"jsonld":          func(s score.Signals) bool { return s.JSONLD },
	"entity_page":     func(s score.Signals) bool { return s.EntityPage },
	"server_rendered": func(s score.Signals) bool { return s.ServerRendered },
	"definition":      func(s score.Signals) bool { return s.Definition },
	"structure":       func(s score.Signals) bool { return s.QuestionHeadings && s.CitableBlock },
	"faq":             func(s score.Signals) bool { return s.QuestionHeadings && s.CitableBlock },
}

// stillMissing is what the card says while the signal is false.
var stillMissing = map[string]string{
	"robots":          "robots.txt still blocks an AI crawler",
	"jsonld":          "the homepage still has no Organization JSON-LD",
	"entity_page":     "no about page found yet",
	"server_rendered": "the homepage still has no readable text without JavaScript",
	"definition":      "the homepage still does not open with a one-sentence definition",
	"structure":       "no question heading with a quotable answer under it yet",
	"faq":             "no question heading with a quotable answer under it yet",
}

// unverifiable is what the card says for a fix the site cannot answer for.
const unverifiable = "we can't see this from your site; the Monday runs will show it"

// Verify crawls the site once and reports, per fix key, whether the change
// is live. name is the brand as the last run knew it, for the definition
// check; base is the test override for the site URL. proof carries, per key,
// the strings whose presence on a page proves that key is live: a rewrite is
// verified by its own words appearing, not by a crawl signal (spec/22 §3).
func Verify(ctx context.Context, c *crawl.Client, domain, name string, keys []string, base string, proof map[string][]string) (map[string]VerifyResult, error) {
	site, err := crawlSite(ctx, c, domain, Options{BaseURL: base, Pages: 10})
	if err != nil {
		return nil, err
	}
	sig := site.Signals
	if len(site.Pages) > 0 {
		sig.Definition = crawl.HasDefinition(site.Pages[0].Text, match.Aliases(name, domain, nil))
	}
	origin := base
	if origin == "" {
		origin = "https://" + domain
	}
	out := map[string]VerifyResult{}
	for _, k := range keys {
		kind, target, _ := strings.Cut(k, ":")
		if kind == "rewrite" {
			out[k] = rewritten(ctx, c, origin+target, proof[k])
			continue
		}
		check, ok := verifiedBy[kind]
		switch {
		case !ok:
			out[k] = VerifyResult{Unverifiable: true, Note: unverifiable}
		case check(sig):
			out[k] = VerifyResult{Verified: true}
		default:
			out[k] = VerifyResult{Note: stillMissing[kind]}
		}
	}
	return out, nil
}

// rewritten fetches the page the draft was written for and passes when any of
// the draft's headings or FAQ questions is on it. Case-insensitive substring:
// the customer will have edited around the block, not kept it to the letter.
func rewritten(ctx context.Context, c *crawl.Client, pageURL string, proof []string) VerifyResult {
	if len(proof) == 0 {
		return VerifyResult{Unverifiable: true, Note: unverifiable}
	}
	page, err := c.Page(ctx, pageURL)
	if err != nil {
		return VerifyResult{Note: "we could not read that page yet"}
	}
	text := strings.ToLower(page.Text)
	for _, p := range proof {
		if p = strings.ToLower(strings.TrimSpace(p)); p != "" && strings.Contains(text, p) {
			return VerifyResult{Verified: true}
		}
	}
	return VerifyResult{Note: "the rewritten blocks are not on that page yet"}
}

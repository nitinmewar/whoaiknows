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
	audit := auditOnce(ctx, c, origin)
	for _, k := range keys {
		kind, target, _ := strings.Cut(k, ":")
		if kind == "rewrite" {
			out[k] = rewritten(ctx, c, rewriteURL(origin, target), proof[k])
			continue
		}
		if auditKinds[kind] {
			a, err := audit()
			out[k] = audited(a, err, k)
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

// auditOnce returns a function that visits the site as every AI crawler the
// first time it is called and replays that result afterwards: a list of audit
// keys is one audit of the site, never one per key (spec/22 §5).
func auditOnce(ctx context.Context, c *crawl.Client, origin string) func() (*crawl.BotAudit, error) {
	var a crawl.BotAudit
	var err error
	done := false
	return func() (*crawl.BotAudit, error) {
		if !done {
			done = true
			a, err = c.BotAudit(ctx, origin, nil)
			// An audit cut short by the deadline reports fewer findings than
			// the site has, which would verify a fix that is still broken.
			if err == nil && ctx.Err() != nil {
				err = ctx.Err()
			}
		}
		return &a, err
	}
}

// audited passes a key that the fresh audit no longer reports. While it is
// still there, the note is what we saw this time, not what we saw last time.
func audited(a *crawl.BotAudit, err error, key string) VerifyResult {
	if err != nil {
		return VerifyResult{Note: "we could not visit your site as the AI crawlers just now"}
	}
	for _, f := range a.Findings {
		if f.Key == key {
			return VerifyResult{Note: evidence(f)}
		}
	}
	return VerifyResult{Verified: true}
}

// rewriteURL is the page a rewrite key names. The key carries the host
// (rewrite:blog.acme.com/pricing) because a customer may rewrite any
// subdomain, and the apex is a different page. A key written before the host
// was in it is a bare path on the site's own origin.
func rewriteURL(origin, target string) string {
	if target == "" || strings.HasPrefix(target, "/") {
		return origin + target
	}
	scheme, _, _ := strings.Cut(origin, ":")
	return scheme + "://" + target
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

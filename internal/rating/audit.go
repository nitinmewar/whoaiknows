package rating

import (
	"strings"

	"geo/internal/crawl"
)

// auditKinds are the fix keys the bot audit produces, and the only ones
// verified by visiting the site as the crawlers again (spec/22 §5).
var auditKinds = map[string]bool{"bot_blocked": true, "broken": true, "sitemap": true}

func fromAudit(key string) bool {
	k, _, _ := strings.Cut(key, ":")
	return auditKinds[k]
}

// auditFixes turns the audit's findings into fix candidates. The copy is
// written here, like every other candidate's fallback, and the gain is zero:
// nothing the audit reports is a score input, so it is counted beside the
// score and never inside it.
func auditFixes(a *crawl.BotAudit) []Fix {
	if a == nil {
		return nil
	}
	out := make([]Fix, 0, len(a.Findings))
	for _, f := range a.Findings {
		kind, target, _ := strings.Cut(f.Key, ":")
		fix := Fix{Key: f.Key, Category: "technical", Artifact: f.Artifact, Detail: evidence(f)}
		switch kind {
		case "bot_blocked":
			fix.Title = "Let " + target + " fetch your site"
			if f.Artifact == crawl.WAFFix {
				fix.Detail += " Your robots.txt allows it, so the refusal comes from your edge, not your site: " + crawl.WAFFix + "."
			} else {
				fix.Detail += " Publish the corrected robots.txt below: it keeps every line you already have and adds the permission."
			}
		case "broken":
			fix.Title = "Fix the " + target + " " + plural(target, "page") + " engines were sent to"
			fix.Detail += " Every crawler we tried got the same error, ours included. Restore the page or redirect it to whatever replaced it."
		case "sitemap":
			fix.Title = "Publish a sitemap and name it in robots.txt"
			fix.Detail += " Without one a crawler has to guess which pages you have. Publish /sitemap.xml and add a Sitemap: line to robots.txt."
		default:
			continue // a finding this build has no copy for is not shown as a guess
		}
		out = append(out, fix)
	}
	return out
}

// evidence is the finding's first sentence: what we actually saw, which is
// also the note the fix card shows while the finding is still there.
func evidence(f crawl.Finding) string {
	if len(f.Evidence) == 0 {
		return ""
	}
	return f.Evidence[0] + "."
}

func plural(n, word string) string {
	if n == "1" {
		return word
	}
	return word + "s"
}

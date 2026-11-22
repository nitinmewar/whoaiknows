package rating

import (
	"context"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"geo/internal/crawl"
	"geo/internal/match"
)

// Opportunity is an external page the engines cite on our questions, ranked
// (spec/41 §2). No domain authority is claimed anywhere; the count of citing
// answers is the rank and the reason the card gives.
type Opportunity struct {
	URL, Host, Kind string   // kind: community|video|review|listicle|homepage|reference|other
	Answers         int      // answers citing it
	WithUs          int      `json:",omitempty"` // of those, answers that named us
	Advertise       string   `json:",omitempty"` // the host's advertising page, when it links one (spec/41 §3)
	Queries         []string // the questions those answers were for
	Competitors     []string // brands named in those answers, by count
	Engines         []string
}

const (
	// maxOpportunities is a list a customer can work through, not every page
	// the web has.
	maxOpportunities = 40
	// maxOpportunityBrands is how many rivals the card names before "and others".
	maxOpportunityBrands = 5
	// maxAdvertiseHosts bounds the homepage fetches a run makes for the
	// advertise flag (spec/41 §3).
	maxAdvertiseHosts = 15
)

// oppHostKinds is the host half of the kind lookup; everything else falls to
// the path, then the title of the page if a run read it, then "other".
var oppHostKinds = map[string]string{
	"reddit.com": "community", "quora.com": "community", "news.ycombinator.com": "community",
	"youtube.com": "video", "youtu.be": "video", "vimeo.com": "video",
	"g2.com": "review", "capterra.com": "review", "trustradius.com": "review",
	"trustpilot.com": "review", "producthunt.com": "review", "gartner.com": "review",
}

// listicleRe is what a ranked list calls itself, in a path or a title.
var listicleRe = regexp.MustCompile(`(?i)\b(best|top|alternatives?|vs|compare|comparison|reviews?)\b`)

// referenceRe is a path segment that marks documentation or a specification.
var referenceRe = regexp.MustCompile(`(?i)(^|/)(docs|documentation|specs?|specifications?|wiki|api|reference)(/|\.|$)`)

func oppKind(h, path, title string) string {
	if k, ok := oppHostKinds[h]; ok {
		return k
	}
	if h == "stackexchange.com" || strings.HasSuffix(h, ".stackexchange.com") {
		return "community"
	}
	if h == "wikipedia.org" || strings.HasSuffix(h, ".wikipedia.org") {
		return "reference"
	}
	if path == "" || path == "/" {
		return "homepage"
	}
	if referenceRe.MatchString(path) || strings.HasSuffix(strings.ToLower(path), ".pdf") {
		return "reference"
	}
	if listicleRe.MatchString(path) || listicleRe.MatchString(title) {
		return "listicle"
	}
	return "other"
}

// opportunities ranks the pages cited in every answer, on hosts that are not
// ours or a rival's. Go only: no model sees this.
func opportunities(r *Rating, m *match.Matcher) []Opportunity {
	titles := map[string]string{}
	for _, p := range r.Pages {
		titles[p.URL] = p.Title
	}
	merged := map[string]int{}
	for _, c := range r.Competitors {
		merged[c.Name] = c.Mentions
	}
	type acc struct {
		o                        Opportunity
		queries, engines, brands *counter
	}
	by, order := map[string]*acc{}, []string{}
	rival := rivalHosts(r)
	for i, a := range r.Answers {
		if i >= len(r.Results) {
			break
		}
		res := r.Results[i]
		if res.Missing {
			continue
		}
		// A rival is one the board recognises: a brand the judge extracted but
		// the decider called a helper or a source (or that never cleared the
		// mean-P(alternative) bar) never made the board, so it is not a reason
		// to act on a page either (spec/28).
		var rivals []string
		for _, b := range res.Brands {
			if strings.TrimSpace(b) == "" || m.Mentioned(b, nil) {
				continue
			}
			if _, onBoard := merged[canonicalBrand(b, merged)]; !onBoard {
				continue
			}
			rivals = append(rivals, b)
		}
		seen := map[string]bool{}
		for _, u := range a.CitedURLs {
			// Engine text is untrusted: only a plain, sane http(s) URL ever
			// becomes a row a customer is asked to act on.
			p, err := url.Parse(u)
			if err != nil || len(u) > 300 || p.Scheme != "http" && p.Scheme != "https" || p.Hostname() == "" {
				continue
			}
			h := strings.TrimPrefix(strings.ToLower(p.Hostname()), "www.")
			// A rival's own site is not an opportunity: nobody gets listed
			// on a competitor's page (spec/28).
			if seen[u] || m.Mentioned("", []string{u}) || competitorHost(h, r.Competitors) || underRival(rival, h) {
				continue // ours, already counted for this one answer, or a rival's own host
			}
			seen[u] = true
			x := by[u]
			if x == nil {
				x = &acc{o: Opportunity{URL: u, Host: h, Kind: oppKind(h, p.Path, titles[u])},
					queries: newCounter(), engines: newCounter(), brands: newCounter()}
				by[u], order = x, append(order, u)
			}
			x.o.Answers++
			if res.Mentioned {
				x.o.WithUs++
			}
			x.queries.add(res.Query)
			x.engines.add(res.Engine)
			for _, b := range rivals {
				x.brands.add(canonicalBrand(b, merged))
			}
		}
	}
	out := make([]Opportunity, 0, len(order))
	for _, u := range order {
		x := by[u]
		x.o.Queries = x.queries.top(len(x.queries.order))
		x.o.Engines = x.engines.top(len(x.engines.order))
		x.o.Competitors = x.brands.top(maxOpportunityBrands)
		out = append(out, x.o)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Answers != b.Answers {
			return a.Answers > b.Answers
		}
		if len(a.Queries) != len(b.Queries) {
			return len(a.Queries) > len(b.Queries)
		}
		return a.URL < b.URL
	})
	if len(out) > maxOpportunities {
		out = out[:maxOpportunities]
	}
	return out
}

// CitedWithUs is the set of pages this run's answers cite in an answer that
// mentions us. An opportunity in that set has been earned, which is how "won"
// is decided: counted, never clicked (spec/22 §4.2).
func CitedWithUs(r *Rating) map[string]bool {
	out := map[string]bool{}
	for i, a := range r.Answers {
		if i >= len(r.Results) || r.Results[i].Missing || !r.Results[i].Mentioned {
			continue
		}
		for _, u := range a.CitedURLs {
			out[u] = true
		}
	}
	return out
}

// Host and Kind describe a URL on its own, for the stored opportunity rows a
// run no longer cites (spec/22 §4.2). Host is the same fold every count in this
// package uses; Kind is the host and path lookup without a page title, which
// can only sharpen the answer and never contradict it.
func Host(raw string) string { return host(raw) }

func Kind(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "other"
	}
	return oppKind(host(raw), u.Path, "")
}

// advertiseLinks flags the top placement hosts that link an advertising page.
// A cited page this run already read is used first; otherwise the host's
// homepage is fetched once, since footers carry the link. A failed fetch
// flags nothing: "not found" is not "does not sell" (spec/41 §3).
func advertiseLinks(ctx context.Context, r *Rating, got map[string]crawl.PageResult, fetch func(context.Context, []string) map[string]crawl.PageResult) {
	placement := func(o Opportunity) bool { return o.Kind == "listicle" || o.Kind == "other" }
	link := map[string]string{}
	home := map[string]string{} // homepage URL -> host
	var homes []string
	for _, o := range r.Opportunities {
		if _, seen := link[o.Host]; seen || !placement(o) || len(link) == maxAdvertiseHosts {
			continue
		}
		link[o.Host] = ""
		for u, res := range got {
			if res.Page.Advertise != "" && host(u) == o.Host {
				link[o.Host] = res.Page.Advertise
				break
			}
		}
		if p, err := url.Parse(o.URL); err == nil && link[o.Host] == "" {
			h := p.Scheme + "://" + p.Host + "/"
			home[h] = o.Host
			homes = append(homes, h)
		}
	}
	if len(homes) > 0 {
		ctx, cancel := context.WithTimeout(ctx, pageFetchBudget)
		defer cancel()
		for u, res := range fetch(ctx, homes) {
			if res.Err == nil && home[u] != "" {
				link[home[u]] = res.Page.Advertise
			}
		}
	}
	for i, o := range r.Opportunities {
		if placement(o) {
			r.Opportunities[i].Advertise = link[o.Host]
		}
	}
}

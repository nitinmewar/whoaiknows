package rating

import (
	"context"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"geo/internal/crawl"
	"geo/internal/engine"
	"geo/internal/llm"
	"geo/internal/match"
)

// A citation count says a customer is losing; the cited page says why. Each
// tracked run reads the pages the most answers lean on and records what an
// engine would see there. See spec/16-winning-pages.md.
const (
	maxPagesRead    = 10
	maxPageQueries  = 5
	maxPageBrands   = 12
	knownPageMaxAge = 30 * 24 * time.Hour
	pageFetchBudget = 45 * time.Second
)

// PageNote is one cited page, read: what the engines saw, measured, and the
// writer model's read of why it wins. Copy fields are empty when the page
// could not be fetched or the model call failed; the facts stand alone.
type PageNote struct {
	URL, Host string
	Type      string   // the host's Source.Type, from the analysis
	Count     int      // answers citing this URL in this run
	Queries   []string // queries whose answers cited it, at most maxPageQueries
	Engines   []string
	ReadAt    time.Time
	Fetched   bool   // false: robots, an error status, a timeout, or not html
	Reason    string // why it was not fetched
	Title     string
	Words     int
	Tables    int      // comparison tables on the page
	Year      string   // newest year in the text; freshness
	Priced    bool     // a currency amount appears
	Questions int      // question-shaped headings
	Brands    []string // brands named on the page, in first-appearance order
	NamesUs   bool
	OurPlace  int    // 1-based order in Brands, 0 when absent
	Move      string // beat|join|pitch|listing, from Type, never the model
	What      string // the page in one phrase
	Why       string // why an engine cites it, resting on a fact above
	Do        string // the one thing to publish, post, pitch or fix
	excerpt   string // the opening of the page text, for the writer during the run only
}

// pageCandidates ranks the cited URLs by how many answers cite them, drops
// our own host and anything that is not a sane http(s) URL, and keeps the
// top maxPagesRead with the queries and engines that cited each.
func pageCandidates(as []engine.Answer, m *match.Matcher) []PageNote {
	byURL := map[string]*PageNote{}
	var order []string
	for _, a := range as {
		if a.Err != "" {
			continue
		}
		seen := map[string]bool{}
		for _, u := range a.CitedURLs {
			if seen[u] || len(u) > 300 {
				continue
			}
			p, err := url.Parse(u)
			if err != nil || p.Hostname() == "" || p.Scheme != "http" && p.Scheme != "https" {
				continue
			}
			if m.Cited([]string{u}) {
				continue
			}
			seen[u] = true
			n, ok := byURL[u]
			if !ok {
				n = &PageNote{URL: u, Host: strings.TrimPrefix(strings.ToLower(p.Hostname()), "www.")}
				byURL[u] = n
				order = append(order, u)
			}
			n.Count++
			if len(n.Queries) < maxPageQueries && !contains(n.Queries, a.Query) {
				n.Queries = append(n.Queries, a.Query)
			}
			if !contains(n.Engines, a.Engine) {
				n.Engines = append(n.Engines, a.Engine)
			}
		}
	}
	sort.SliceStable(order, func(i, j int) bool { return byURL[order[i]].Count > byURL[order[j]].Count })
	if len(order) > maxPagesRead {
		order = order[:maxPagesRead]
	}
	out := make([]PageNote, 0, len(order))
	for _, u := range order {
		out = append(out, *byURL[u])
	}
	return out
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

// knownPage returns a note for this URL read recently enough to reuse.
func knownPage(known []PageNote, u string) (PageNote, bool) {
	for _, k := range known {
		if k.URL == u && k.Fetched && time.Since(k.ReadAt) < knownPageMaxAge {
			return k, true
		}
	}
	return PageNote{}, false
}

// fetchPages reads the candidates that are not already known.
func fetchPages(ctx context.Context, cr *crawl.Client, cands []PageNote, known []PageNote) map[string]crawl.PageResult {
	ctx, cancel := context.WithTimeout(ctx, pageFetchBudget)
	defer cancel()
	var urls []string
	for _, c := range cands {
		if _, ok := knownPage(known, c.URL); !ok {
			urls = append(urls, c.URL)
		}
	}
	if len(urls) == 0 {
		return nil
	}
	return cr.Pages(ctx, urls)
}

// pageNotes joins the candidates with what was fetched and what was already
// known: a known note keeps its facts and copy and takes this run's counts.
func pageNotes(r *Rating, cands []PageNote, got map[string]crawl.PageResult, known []PageNote, m *match.Matcher) []PageNote {
	var rivals []string
	for _, row := range r.ShareOfVoice {
		if !row.Own && len(rivals) < maxPageBrands {
			rivals = append(rivals, row.Brand)
		}
	}
	out := make([]PageNote, 0, len(cands))
	for _, c := range cands {
		if k, ok := knownPage(known, c.URL); ok {
			k.Count, k.Queries, k.Engines, k.Host = c.Count, c.Queries, c.Engines, c.Host
			out = append(out, k)
			continue
		}
		n := c
		n.ReadAt = time.Now().UTC()
		f, ok := got[c.URL]
		if !ok || f.Err != nil {
			if f.Err != nil {
				n.Reason = capChars(f.Err.Error(), 120)
			} else {
				n.Reason = "not fetched"
			}
			out = append(out, n)
			continue
		}
		// A page with no readable text is a JavaScript shell to us and to an
		// engine reading it the same way; there is nothing to write up.
		if len(strings.Fields(f.Page.Text)) == 0 {
			n.Reason = "no readable text; the page is rendered by JavaScript"
			out = append(out, n)
			continue
		}
		n.Fetched = true
		pageFacts(&n, f.Page, m, rivals)
		out = append(out, n)
	}
	return out
}

var (
	yearRe  = regexp.MustCompile(`\b(20[123]\d)\b`)
	priceRe = regexp.MustCompile(`(?i)([$€£₹]\s?\d|\d\s?(usd|eur|gbp|inr|aud|cad)\b)`)
)

// pageFacts measures the page: what it contains, and where each brand first
// appears in the order an engine reads them. Nothing here is an opinion.
func pageFacts(n *PageNote, p crawl.Page, m *match.Matcher, rivals []string) {
	n.Title = capChars(strings.TrimSpace(p.Title), 200)
	n.Words = len(strings.Fields(p.Text))
	n.excerpt = capChars(strings.TrimSpace(p.Text), maxPageExcerpt)
	n.Tables = p.Tables
	n.Priced = priceRe.MatchString(p.Text)
	for _, y := range yearRe.FindAllString(p.Text, -1) {
		if y > n.Year {
			n.Year = y
		}
	}
	for _, h := range p.Headings {
		if crawl.IsQuestion(h) {
			n.Questions++
		}
	}
	toks := strings.Fields(match.Normalize(p.Text))
	type hit struct {
		name string
		at   int
	}
	var hits []hit
	if at := firstAlias(toks, m.AliasTokens()); at >= 0 {
		hits = append(hits, hit{"", at})
	}
	for _, b := range rivals {
		if at := firstSeq(toks, strings.Fields(match.Normalize(b))); at >= 0 {
			hits = append(hits, hit{b, at})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].at < hits[j].at })
	n.Brands, n.OurPlace, n.NamesUs = nil, 0, false
	for i, h := range hits {
		if h.name == "" {
			n.OurPlace, n.NamesUs = i+1, true
			n.Brands = append(n.Brands, m.Name())
		} else {
			n.Brands = append(n.Brands, h.name)
		}
	}
}

// firstAlias is the earliest position at which any alias appears.
func firstAlias(toks []string, aliases [][]string) int {
	best := -1
	for _, a := range aliases {
		if at := firstSeq(toks, a); at >= 0 && (best < 0 || at < best) {
			best = at
		}
	}
	return best
}

// firstSeq is the index of the first exact occurrence of seq in toks, or -1.
func firstSeq(toks, seq []string) int {
	if len(seq) == 0 || len(toks) < len(seq) {
		return -1
	}
	for i := 0; i+len(seq) <= len(toks); i++ {
		ok := true
		for j := range seq {
			if toks[i+j] != seq[j] {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	return -1
}

// moveFor picks the shape of the work from the host type, so the label is an
// enumerated fact and the model only writes the sentence under it.
func moveFor(typ string) string {
	switch typ {
	case "forum":
		return "join"
	case "review_site", "directory":
		return "listing"
	case "listicle", "news":
		return "pitch"
	case "competitor", "docs", "other":
		return "beat"
	}
	return ""
}

// linkPages gives each losing query the read pages that were cited on it.
func linkPages(r *Rating) {
	for i := range r.Diagnoses {
		d := &r.Diagnoses[i]
		d.Pages = nil
		for _, p := range r.Pages {
			if p.Fetched && contains(p.Queries, d.Query) && len(d.Pages) < 3 {
				d.Pages = append(d.Pages, p.URL)
			}
		}
	}
}

// maxPageExcerpt is how much of a page the writer sees: the opening, where a
// direct answer lives if the page has one.
const maxPageExcerpt = 1500

// pageEvidence is what the writer model gets: the fetched pages that have no
// copy yet, with their measured facts and the opening of their text. A page
// reused from a previous run already carries its copy and is not sent.
func pageEvidence(r *Rating) []llm.PageEvidence {
	var out []llm.PageEvidence
	for _, p := range r.Pages {
		if !p.Fetched || p.What != "" {
			continue
		}
		out = append(out, llm.PageEvidence{
			URL: p.URL, Type: p.Type, Count: p.Count, Queries: p.Queries, Title: p.Title,
			Words: p.Words, Tables: p.Tables, Year: p.Year, Priced: p.Priced, Questions: p.Questions,
			Brands: p.Brands, NamesUs: p.NamesUs, OurPlace: p.OurPlace, Move: p.Move,
			Excerpt: p.excerpt,
		})
	}
	return out
}

// applyPageNotes lands each write-up on its page by URL.
func applyPageNotes(r *Rating, notes []llm.PageCopy) {
	byURL := map[string]llm.PageCopy{}
	for _, n := range notes {
		byURL[n.URL] = n
	}
	for i := range r.Pages {
		if n, ok := byURL[r.Pages[i].URL]; ok {
			r.Pages[i].What, r.Pages[i].Why, r.Pages[i].Do = n.What, n.Why, n.Do
		}
	}
}

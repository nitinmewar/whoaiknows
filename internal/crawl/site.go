package crawl

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"sync"

	"geo/internal/score"
)

type Page struct {
	URL, Title, Description, Text string
	Headings                      []string `json:"-"`
	Paragraphs                    []string `json:"-"`
	Tables                        int      `json:"-"`          // comparison tables: the most cited page shape
	Lang                          string   `json:"-"`          // <html lang>, as written; the free rating infers its market from it
	Advertise                     string   `json:",omitempty"` // the site's own advertising page, if it links one (spec/41 §3)
}

// SignalDetail is the evidence behind the content signals, for the report.
type SignalDetail struct {
	Words           int    // homepage words readable without JavaScript
	QuestionHeading string // first question-shaped heading found
	CitableWords    int    // length of the first citable paragraph found
	Registered      string // domain registration date, YYYY-MM-DD, from RDAP; "" when unknown
}

type Site struct {
	Domain        string
	Pages         []Page // Pages[0] is the homepage
	Signals       score.Signals
	Detail        SignalDetail
	JSONLD        []string // raw JSON-LD blocks from the homepage
	BlockedAIBots []string
}

// Site crawls the homepage plus up to maxPages-1 same-host internal links.
// base is a scheme+host URL; tests pass an httptest URL.
func (c *Client) Site(ctx context.Context, base string, maxPages int) (*Site, error) {
	u, err := url.Parse(base)
	if err != nil {
		return nil, err
	}
	site := &Site{Domain: u.Hostname()}
	// Beside the page fetches, so its own timeout is the most it can add.
	registered := make(chan string, 1)
	go func() { registered <- c.Registered(ctx, site.Domain) }()
	rb := &robots{groups: map[string][]rule{}}
	if b, _, err := c.get(ctx, base+"/robots.txt"); err == nil {
		rb = parseRobots(string(b))
	}
	for _, bot := range AIBots {
		if !rb.allowed(bot, "/") {
			site.BlockedAIBots = append(site.BlockedAIBots, bot)
		}
	}
	site.Signals.AICrawlersAllowed = len(site.BlockedAIBots) == 0
	if b, ct, err := c.get(ctx, base+"/llms.txt"); err == nil && len(b) > 0 && !strings.Contains(ct, "html") && !strings.Contains(strings.ToLower(string(b[:min(len(b), 200)])), "<html") {
		site.Signals.LLMsTxt = true
	}

	homeRaw, _, err := c.get(ctx, base+"/")
	if err != nil {
		return nil, err
	}
	home := extract(base+"/", homeRaw)
	site.Pages = append(site.Pages, home.Page)
	site.JSONLD = home.JSONLD
	site.Signals.JSONLD = hasOrgSchema(home.JSONLD)

	// Entity pages are checked across every homepage link and crawled first,
	// so the profile always sees the about page when one exists.
	var links, entity []string
	seen := map[string]bool{"/": true, "": true}
	for _, l := range home.Links {
		lu, err := url.Parse(l)
		if err != nil {
			continue
		}
		lu = u.ResolveReference(lu)
		if lu.Host != u.Host || seen[lu.Path] || !rb.allowed(UserAgent, lu.Path) {
			continue
		}
		seen[lu.Path] = true
		if IsEntityPath(lu.Path) {
			site.Signals.EntityPage = true
			entity = append(entity, lu.String())
		} else {
			links = append(links, lu.String())
		}
	}
	links = append(entity, links...)
	if len(links) > maxPages-1 {
		links = links[:maxPages-1]
	}

	// ponytail: 4 parallel fetches; a site-wide budget is the caller's ctx timeout.
	pages := make([]Page, len(links))
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i, l := range links {
		wg.Add(1)
		go func(i int, l string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			if raw, ct, err := c.get(ctx, l); err == nil && strings.Contains(ct, "html") {
				pages[i] = extract(l, raw).Page
			}
		}(i, l)
	}
	wg.Wait()
	for _, p := range pages {
		if p.URL != "" {
			site.Pages = append(site.Pages, p)
		}
	}
	cs, detail := ContentSignals(site.Pages)
	site.Signals.ServerRendered, site.Signals.QuestionHeadings, site.Signals.CitableBlock = cs.ServerRendered, cs.QuestionHeadings, cs.CitableBlock
	site.Detail = detail
	site.Detail.Registered = <-registered
	return site, nil
}

const minRenderedWords = 150

// Question phrases buyers actually type; a bare "Who it's for" is a label, not a question.
var questionStarts = []string{"what is ", "what are ", "how to ", "how do ", "how does ", "how much ", "why ", "which ", "when should ", "can i ", "can you ", "should i ", "is it ", "does "}

// IsQuestion says whether a heading is shaped like a buyer's question.
func IsQuestion(h string) bool {
	h = strings.TrimSpace(h)
	if strings.HasSuffix(h, "?") {
		return true
	}
	l := strings.ToLower(h) + " "
	for _, q := range questionStarts {
		if strings.HasPrefix(l, q) && words(h) >= 3 {
			return true
		}
	}
	return false
}

// contentSignals: AI crawlers do not run JavaScript, so a thin homepage text
// means an invisible site; question headings and 100 to 170 word paragraphs
// are what engines quote. Thresholds follow the passage-citability studies in spec/03.
func ContentSignals(pages []Page) (score.Signals, SignalDetail) {
	var s score.Signals
	var d SignalDetail
	if len(pages) > 0 {
		d.Words = words(pages[0].Text)
		s.ServerRendered = d.Words >= minRenderedWords
	}
	for _, p := range pages {
		for _, h := range p.Headings {
			if !s.QuestionHeadings && IsQuestion(h) {
				s.QuestionHeadings, d.QuestionHeading = true, h
			}
		}
		for _, para := range p.Paragraphs {
			if n := words(para); n >= 100 && n <= 170 && !s.CitableBlock {
				s.CitableBlock, d.CitableWords = true, n
			}
		}
	}
	return s, d
}

// HasDefinition reports whether an alias is followed by "is" or "are" within
// the first 60 words: the "X is ..." opening engines lift as a definition.
func HasDefinition(text string, aliases []string) bool {
	ws := strings.Fields(strings.ToLower(text))
	if len(ws) > 60 {
		ws = ws[:60]
	}
	head := " " + strings.Join(ws, " ") + " "
	for _, a := range aliases {
		a = strings.ToLower(strings.TrimSpace(a))
		if a == "" {
			continue
		}
		for _, verb := range []string{" is ", " are ", "'s "} {
			if strings.Contains(head, " "+a+verb) || strings.Contains(head, " "+a+","+verb) {
				return true
			}
		}
	}
	return false
}

// IsEntityPath reports whether a path is the page a site uses to say who
// it is: about, company, team.
func IsEntityPath(p string) bool {
	p = strings.ToLower(p)
	for _, k := range []string{"about", "company", "who-we-are", "our-story", "team"} {
		if strings.Contains(p, k) {
			return true
		}
	}
	return false
}

func hasOrgSchema(blocks []string) bool {
	for _, b := range blocks {
		for _, t := range []string{`"Organization"`, `"LocalBusiness"`, `"Corporation"`, `"Store"`, `"Restaurant"`, `"ProfessionalService"`, `"SoftwareApplication"`} {
			if strings.Contains(b, t) {
				return true
			}
		}
	}
	return false
}

// PageResult is one fetched page or the reason it was not.
type PageResult struct {
	Page Page
	Err  error
}

// Pages reads the pages cited URLs point at, four at a time, under the same
// guards as the site crawl: the SSRF dial, the redirect cap, the body cap,
// the timeout, and each host's robots.txt, fetched once per host. A cited
// URL comes from an engine answer and is untrusted; it gets nothing weaker
// than the customer's own site does.
func (c *Client) Pages(ctx context.Context, urls []string) map[string]PageResult {
	out := make(map[string]PageResult, len(urls))
	parsed := map[string]*url.URL{}
	hosts := map[string]bool{}
	for _, raw := range urls {
		u, err := url.Parse(raw)
		if err != nil {
			out[raw] = PageResult{Err: err}
			continue
		}
		if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			out[raw] = PageResult{Err: fmt.Errorf("not a web page: %s", raw)}
			continue
		}
		parsed[raw] = u
		hosts[u.Scheme+"://"+u.Host] = true
	}

	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	rb := map[string]*robots{}
	for origin := range hosts {
		wg.Add(1)
		go func(origin string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			r := &robots{groups: map[string][]rule{}}
			if b, _, err := c.get(ctx, origin+"/robots.txt"); err == nil {
				r = parseRobots(string(b))
			}
			mu.Lock()
			rb[origin] = r
			mu.Unlock()
		}(origin)
	}
	wg.Wait()

	for raw, u := range parsed {
		wg.Add(1)
		go func(raw string, u *url.URL) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			var res PageResult
			switch {
			case !rb[u.Scheme+"://"+u.Host].allowed(UserAgent, u.Path):
				res.Err = fmt.Errorf("robots.txt disallows %s", u.Path)
			default:
				body, ct, err := c.get(ctx, u.String())
				switch {
				case err != nil:
					res.Err = err
				case !strings.Contains(ct, "html"):
					res.Err = fmt.Errorf("not html: %s", ct)
				default:
					res.Page = extract(u.String(), body).Page
				}
			}
			mu.Lock()
			out[raw] = res
			mu.Unlock()
		}(raw, u)
	}
	wg.Wait()
	return out
}

// Page reads one cited page; see Pages.
func (c *Client) Page(ctx context.Context, raw string) (Page, error) {
	r := c.Pages(ctx, []string{raw})[raw]
	return r.Page, r.Err
}

package crawl

import (
	"context"
	"net/url"
	"strings"
	"sync"

	"geo/internal/score"
)

type Page struct {
	URL, Title, Description, Text string
}

type Site struct {
	Domain        string
	Pages         []Page // Pages[0] is the homepage
	Signals       score.Signals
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
		if isEntityPath(lu.Path) {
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
	return site, nil
}

func isEntityPath(p string) bool {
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

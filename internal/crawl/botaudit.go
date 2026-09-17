package crawl

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Bots is the table we visit a site as. Google-Extended is a robots token
// rather than a crawler: Gemini's grounding fetch arrives as Googlebot, so
// that is the User-Agent an edge rule would actually see.
var Bots = []struct{ Name, UA string }{
	{"GPTBot", "Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko); compatible; GPTBot/1.1; +https://openai.com/gptbot"},
	{"OAI-SearchBot", "Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko); compatible; OAI-SearchBot/1.0; +https://openai.com/searchbot"},
	{"ChatGPT-User", "Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko); compatible; ChatGPT-User/1.0; +https://openai.com/bot"},
	{"ClaudeBot", "Mozilla/5.0 (compatible; ClaudeBot/1.0; +claudebot@anthropic.com)"},
	{"PerplexityBot", "Mozilla/5.0 (compatible; PerplexityBot/1.0; +https://perplexity.ai/perplexitybot)"},
	{"Google-Extended", "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"},
	{"Bingbot", "Mozilla/5.0 (compatible; bingbot/2.0; +http://www.bing.com/bingbot.htm)"},
}

// WAFFix is the fix when robots.txt allows a bot and the edge refuses it.
const WAFFix = "Cloudflare → Security → Bots → allow verified AI bots"

const (
	controlBot       = "control" // the same URL as our own UA, to tell a block from an outage
	maxAuditRequests = 160
	maxAuditURLs     = 20
	maxAuditCited    = 10
)

var botPace = time.Second // one request per second per host; tests lower it

// BotResult is one URL fetched as one UA: what that crawler would get.
type BotResult struct {
	Bot     string `json:"bot"`
	URL     string `json:"url"`
	Allowed bool   `json:"allowed"` // robots.txt verdict for this UA
	Status  int    `json:"status"`
	Bytes   int    `json:"bytes"`
	Ms      int    `json:"ms"`
	Err     string `json:"err,omitempty"`
}

// Finding is one fix key with the evidence that produced it and the thing the
// customer pastes: a corrected robots.txt, a setting to change, a URL list.
type Finding struct {
	Key      string   `json:"key"`
	Evidence []string `json:"evidence"`
	Artifact string   `json:"artifact,omitempty"`
}

// BotAudit is what each AI crawler got, stored on the site as JSON.
type BotAudit struct {
	At       time.Time   `json:"at"`
	URLs     []string    `json:"urls"`
	Sitemap  string      `json:"sitemap,omitempty"`
	Results  []BotResult `json:"results"` // one row per URL per bot, plus one as controlBot
	Findings []Finding   `json:"findings"`
	Requests int         `json:"requests"`
}

// BotAudit visits the site as each crawler in Bots and reports what it got:
// the robots.txt verdict, then a GET per UA plus one as ourselves for the
// control. We cannot read the customer's server logs; this is what they would
// show. base is a scheme+host URL as Site takes; cited are URLs from the last
// run, of which only the ones on this site are audited.
func (c *Client) BotAudit(ctx context.Context, base string, cited []string) (BotAudit, error) {
	u, err := url.Parse(base)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return BotAudit{}, fmt.Errorf("bot audit: not a site URL: %q", base)
	}
	a := BotAudit{At: time.Now().UTC()}
	x := &auditor{c: c, ctx: ctx, a: &a, last: map[string]time.Time{}, robots: map[string]*robots{}}
	origin := u.Scheme + "://" + u.Host

	urls := []string{origin + "/"}
	seen := map[string]bool{origin + "/": true}
	for _, raw := range cited {
		cu, err := url.Parse(raw)
		if err != nil || !sameSite(u.Host, cu.Host) || seen[cu.String()] {
			continue
		}
		seen[cu.String()] = true
		urls = append(urls, cu.String())
		if len(urls) > maxAuditCited {
			break
		}
	}

	var entries []string
	a.Sitemap, entries = x.sitemap(origin)
	// Every remaining request is one URL times every bot plus the control, so
	// the budget decides how many URLs we can afford before we start.
	room := min(maxAuditURLs, (maxAuditRequests-a.Requests)/(len(Bots)+1))
	for _, e := range entries {
		if len(urls) >= room {
			break
		}
		if eu, err := url.Parse(e); err == nil && sameSite(u.Host, eu.Host) && !seen[eu.String()] {
			seen[eu.String()] = true
			urls = append(urls, eu.String())
		}
	}
	a.URLs = urls[:min(len(urls), room)]

	for _, raw := range a.URLs {
		pu, err := url.Parse(raw)
		if err != nil {
			continue
		}
		rb := x.robotsFor(pu.Scheme + "://" + pu.Host)
		for _, b := range Bots {
			r, _ := x.fetch(raw, b.UA)
			r.Bot, r.Allowed = b.Name, rb.allowed(b.Name, pu.Path)
			a.Results = append(a.Results, r)
		}
		r, _ := x.fetch(raw, UserAgent)
		r.Bot, r.Allowed = controlBot, rb.allowed(UserAgent, pu.Path)
		a.Results = append(a.Results, r)
	}
	a.Findings = a.findings(x.raw)
	return a, nil
}

// SameSite reports whether raw is a web URL on the site or a subdomain of it.
// It is the gate on every URL a customer hands us to act on (spec/22 §3): a
// lookalike host and a path that merely names them are not their site.
func SameSite(site, raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	return sameSite(site, u.Host)
}

// sameSite reports whether host is the site or a subdomain of it. The port is
// part of the comparison so two test servers on loopback stay different sites.
func sameSite(site, host string) bool {
	site, host = strings.ToLower(site), strings.ToLower(host)
	site = strings.TrimPrefix(site, "www.")
	return host == site || strings.HasSuffix(host, "."+site)
}

type auditor struct {
	c      *Client
	ctx    context.Context
	a      *BotAudit
	last   map[string]time.Time // host -> last request, for the pacing
	robots map[string]*robots   // origin -> parsed robots.txt, fetched once
	raw    string               // the site's own robots.txt, the file we correct
}

// fetch is one paced, counted, bounded GET as ua. HEAD is never used: edge
// rules answer it differently from the GET a crawler actually makes.
func (x *auditor) fetch(raw, ua string) (BotResult, []byte) {
	r := BotResult{URL: raw}
	u, err := url.Parse(raw)
	if err != nil {
		r.Err = "bad url"
		return r, nil
	}
	if x.a.Requests >= maxAuditRequests {
		r.Err = "request cap reached"
		return r, nil
	}
	pace := botPace
	if x.c.BotPace > 0 {
		pace = x.c.BotPace
	}
	if d := pace - time.Since(x.last[u.Host]); d > 0 {
		select {
		case <-x.ctx.Done():
			r.Err = x.ctx.Err().Error()
			return r, nil
		case <-time.After(d):
		}
	}
	// The pace is measured from the end of the last request, so a slow reply
	// never shortens the gap the host actually sees.
	defer func() { x.last[u.Host] = time.Now() }()
	x.a.Requests++
	req, err := http.NewRequestWithContext(x.ctx, http.MethodGet, raw, nil)
	if err != nil {
		r.Err = "bad request"
		return r, nil
	}
	req.Header.Set("User-Agent", ua)
	start := time.Now()
	res, err := x.c.http.Do(req)
	if err != nil {
		r.Err, r.Ms = err.Error(), int(time.Since(start).Milliseconds())
		return r, nil
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, maxBody))
	r.Status, r.Bytes, r.Ms = res.StatusCode, len(b), int(time.Since(start).Milliseconds())
	return r, b
}

func (x *auditor) robotsFor(origin string) *robots {
	if rb, ok := x.robots[origin]; ok {
		return rb
	}
	rb := &robots{groups: map[string][]rule{}}
	if r, body := x.fetch(origin+"/robots.txt", UserAgent); r.Status == http.StatusOK {
		if len(x.robots) == 0 {
			x.raw = string(body) // the site's own file is fetched first
		}
		rb = parseRobots(string(body))
	}
	x.robots[origin] = rb
	return rb
}

// sitemap returns the sitemap that answered and its first entries, following a
// sitemap index one level down, which is where a large site keeps its URLs.
func (x *auditor) sitemap(origin string) (string, []string) {
	rb := x.robotsFor(origin)
	for i, cand := range append(append([]string{}, rb.sitemaps...), origin+"/sitemap.xml") {
		if i >= 2 {
			break
		}
		r, body := x.fetch(cand, UserAgent)
		if r.Status != http.StatusOK {
			continue
		}
		index, locs := sitemapLocs(cand, body)
		if index && len(locs) > 0 {
			if r, body := x.fetch(locs[0], UserAgent); r.Status == http.StatusOK {
				_, locs = sitemapLocs(locs[0], body)
			}
		}
		return cand, locs
	}
	return "", nil
}

// sitemapLocs reads <loc> values out of a sitemap or a sitemap index. The
// file is untrusted: entries are resolved against it and capped.
func sitemapLocs(from string, body []byte) (index bool, locs []string) {
	base, err := url.Parse(from)
	if err != nil {
		return false, nil
	}
	d := xml.NewDecoder(bytes.NewReader(body))
	for len(locs) < maxAuditURLs {
		t, err := d.Token()
		if err != nil {
			break
		}
		se, ok := t.(xml.StartElement)
		if !ok {
			continue
		}
		switch se.Name.Local {
		case "sitemapindex":
			index = true
		case "loc":
			var s string
			if err := d.DecodeElement(&s, &se); err != nil {
				return index, locs
			}
			if lu, err := url.Parse(strings.TrimSpace(s)); err == nil {
				locs = append(locs, base.ResolveReference(lu).String())
			}
		}
	}
	return index, locs
}

// refused are the statuses an edge returns to a bot it does not want.
var refused = map[int]bool{http.StatusForbidden: true, http.StatusTooManyRequests: true, http.StatusServiceUnavailable: true}

// dead are the statuses that mean the page is not there for anyone.
var dead = map[int]bool{http.StatusNotFound: true, http.StatusGone: true, http.StatusInternalServerError: true}

func (a *BotAudit) findings(robotsTxt string) []Finding {
	control := map[string]BotResult{}
	for _, r := range a.Results {
		if r.Bot == controlBot {
			control[r.URL] = r
		}
	}
	var out []Finding
	for _, b := range Bots {
		var ev []string
		disallowed := false
		for _, r := range a.Results {
			switch {
			case r.Bot != b.Name:
			case !r.Allowed:
				disallowed = true
				ev = append(ev, fmt.Sprintf("%s: robots.txt disallows %s", r.URL, b.Name))
			case refused[r.Status] && control[r.URL].Status == http.StatusOK:
				ev = append(ev, fmt.Sprintf("%s: %d as %s, %d as our crawler", r.URL, r.Status, b.Name, control[r.URL].Status))
			}
		}
		if len(ev) == 0 {
			continue
		}
		f := Finding{Key: "bot_blocked:" + b.Name, Evidence: ev, Artifact: WAFFix}
		if disallowed {
			f.Artifact = FixRobots(robotsTxt, b.Name)
		}
		out = append(out, f)
	}

	var broken, ev []string
	for _, u := range a.URLs {
		status := control[u].Status
		if !dead[status] {
			continue
		}
		for _, r := range a.Results {
			if r.URL == u && !dead[r.Status] {
				status = 0
				break
			}
		}
		if status != 0 {
			broken = append(broken, u)
			ev = append(ev, fmt.Sprintf("%s: %d to every crawler", u, status))
		}
	}
	if len(broken) > 0 {
		out = append(out, Finding{Key: fmt.Sprintf("broken:%d", len(broken)), Evidence: ev, Artifact: strings.Join(broken, "\n")})
	}
	if a.Sitemap == "" {
		out = append(out, Finding{Key: "sitemap", Evidence: []string{"no sitemap at /sitemap.xml and none named in robots.txt"}})
	}
	return out
}

// FixRobots returns the site's robots.txt with an allow group appended for
// each bot. Every existing line is kept: we only ever add permission.
func FixRobots(robotsTxt string, bots ...string) string {
	var b strings.Builder
	if s := strings.TrimRight(robotsTxt, "\n"); s != "" {
		b.WriteString(s + "\n")
	}
	for _, bot := range bots {
		fmt.Fprintf(&b, "\nUser-agent: %s\nAllow: /\n", bot)
	}
	return b.String()
}

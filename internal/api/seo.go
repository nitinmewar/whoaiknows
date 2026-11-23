package api

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"geo/internal/crawl"
)

// robots.txt and sitemap.xml.
//
// Neither existed. spa() answers index.html for every unmatched path, so a
// crawler asking for /robots.txt got an HTML document with HTTP 200 and
// Content-Type text/html — which is not a malformed robots.txt it recovers
// from, it is a site that has none, and the same for the sitemap. On a product
// whose whole subject is how AI crawlers read a website, that was the wrong
// thing to be missing. Both are registered as exact patterns in Handler, which
// Go's mux prefers over the "GET /" catch-all.

// disallowed is every path no crawler belongs in, written once because it is
// repeated into every group below.
//
// robots.txt has no inheritance: a crawler obeys the single most specific
// group that names it and ignores `User-agent: *` entirely. So the moment a
// named group exists, a rule that is not in it does not apply to that crawler
// — which is how a file meaning "AI crawlers welcome" quietly becomes one
// inviting them into the API and the dashboard. One list, both groups.
var disallowed = []string{
	"/api/",     // JSON; nothing here is a page and nothing should be a result
	"/app/",     // the signed-in product: every route needs a session anyway
	"/auth/",    // /auth/magic carries a live single-use sign-in token
	"/r/*/full", // the paid report. Anyone not signed in gets 401
}

// sitemapPaths is the marketing site, and deliberately only that.
//
// The rating pages at /r/{slug} are the SEO-valuable ones and they are
// deliberately public, but listing them here is a different act from each of
// them being reachable by a link: a sitemap publishes a directory of every
// business that has been rated, and anyone can ask us to rate a domain they
// have nothing to do with. That is the author's decision to make, not this
// handler's — see the PR. Leaving them out costs discovery, not indexing:
// nothing here is noindex and a linked rating page is still crawled.
//
// /login and /signup are left out as utility pages with no search intent.
// /auth/magic is left out because it is a credential.
var sitemapPaths = append([]string{"/", "/about", "/privacy", "/terms", "/blog"}, featurePaths...)

// featurePaths is the one list of feature pages on the Go side: what spa
// serves, the sitemap and llms.txt all read it. A path here with no
// prerendered file behind it is a 404, as an unknown article is.
// frontend/src/features.ts FEATURES is the same list with the copy.
var featurePaths = []string{
	"/features/ai-competitor-analysis",
	"/features/ai-citation-analysis",
	"/features/ai-visibility-fixes",
	"/features/ai-visibility-tracking",
}

// featureLine is what llms.txt says each feature page answers.
var featureLine = map[string]string{
	"/features/ai-competitor-analysis": "AI competitor analysis: which rival an assistant names instead of you, question by question",
	"/features/ai-citation-analysis":   "AI citation analysis: the pages assistants read for your questions, and the ones that leave you out",
	"/features/ai-visibility-fixes":    "AI visibility fixes: what to change, ranked by the answers it reaches, with the draft written",
	"/features/ai-visibility-tracking": "AI visibility tracking: the same questions asked every Monday, and what really moved",
}

// slugRe is the shape db.CreateRating produces (domain with dots swapped for
// dashes, plus a hex suffix). Featured comes from an env var, so anything
// that is not slug-shaped is dropped before it reaches an XML document.
var slugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,300}$`)

// featured is the opt-in allowlist: rating pages the site owner agreed to
// publish. One filter, used by both the sitemap and llms.txt.
func (s *Server) featured() []string {
	var out []string
	for _, slug := range s.Featured {
		if slugRe.MatchString(slug) {
			out = append(out, slug)
		}
	}
	return out
}

func (s *Server) robots(w http.ResponseWriter, r *http.Request) {
	var b strings.Builder
	b.WriteString("# Who AI Knows\n")
	b.WriteString("#\n")
	b.WriteString("# We measure how AI assistants read a website, so what this file tells them\n")
	b.WriteString("# about ours is not a detail. The assistants named below are the same ones we\n")
	b.WriteString("# audit a customer's site for, and every one of them is welcome here.\n\n")

	group := func(agents ...string) {
		for _, a := range agents {
			fmt.Fprintf(&b, "User-agent: %s\n", a)
		}
		b.WriteString("Allow: /\n")
		for _, d := range disallowed {
			fmt.Fprintf(&b, "Disallow: %s\n", d)
		}
		b.WriteString("\n")
	}

	group("*")

	// Named on purpose. Most of these default to allowed, so the group changes
	// no crawler's behaviour today — it is the statement, in the one file
	// every one of them reads, that this product does not ask to be read by
	// assistants while hiding from them. crawl.Bots is the table the bot audit
	// visits a customer's site as, so the two lists cannot drift.
	agents := make([]string, len(crawl.Bots))
	for i, bot := range crawl.Bots {
		agents[i] = bot.Name
	}
	group(agents...)

	fmt.Fprintf(&b, "Sitemap: %s/sitemap.xml\n", s.BaseURL)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Write([]byte(b.String()))
}

func (s *Server) sitemap(w http.ResponseWriter, r *http.Request) {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, p := range sitemapPaths {
		// s.BaseURL has its trailing slash trimmed at startup and every path
		// here begins with one, so "/" alone yields the bare origin plus "/".
		fmt.Fprintf(&b, "  <url><loc>%s%s</loc></url>\n", s.BaseURL, p)
	}
	for _, slug := range s.featured() {
		fmt.Fprintf(&b, "  <url><loc>%s/r/%s</loc></url>\n", s.BaseURL, slug)
	}
	// Slugs are ^[a-z0-9-]+$ and dates YYYY-MM-DD, checked by scripts/blog.mjs.
	for _, p := range blogPosts() {
		fmt.Fprintf(&b, "  <url><loc>%s/blog/%s</loc><lastmod>%s</lastmod></url>\n", s.BaseURL, p.Slug, p.lastmod())
	}
	b.WriteString("</urlset>\n")

	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Write([]byte(b.String()))
}

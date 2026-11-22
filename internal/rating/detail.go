package rating

import (
	"regexp"
	"strings"

	"geo/internal/crawl"
)

// domainRe is spec/42 §3's domain token.
var domainRe = regexp.MustCompile(`(?i)\b[a-z0-9-]+(\.[a-z0-9-]+)*\.[a-z]{2,}\b`)

// fileExt are the file names a fix's copy names on purpose (robots.txt,
// sitemap.xml); the token shape cannot tell them from a domain.
var fileExt = map[string]bool{"txt": true, "xml": true, "json": true, "html": true, "htm": true, "js": true, "css": true, "php": true, "pdf": true}

// strangeDomain is the first domain in the writer's text that is neither ours
// nor one of the fix's sources, compared by registrable form so www. and
// subdomains pass; "" when there is none.
func strangeDomain(text, own string, sources []string) string {
	ok := map[string]bool{crawl.Registrable(own): true}
	for _, s := range sources {
		ok[crawl.Registrable(s)] = true
	}
	for _, d := range domainRe.FindAllString(text, -1) {
		low := strings.ToLower(d)
		if !ok[crawl.Registrable(low)] && !fileExt[low[strings.LastIndex(low, ".")+1:]] {
			return d
		}
	}
	return ""
}

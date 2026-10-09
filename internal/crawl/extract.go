package crawl

import (
	"bytes"
	"strings"

	"golang.org/x/net/html"
)

type extracted struct {
	Page
	Links  []string
	JSONLD []string
}

func words(s string) int { return len(strings.Fields(s)) }

// extract pulls title, meta description, visible text, links and JSON-LD.
func extract(pageURL string, raw []byte) extracted {
	e := extracted{Page: Page{URL: pageURL}}
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return e
	}
	var text strings.Builder
	// inner collects the visible text of one element subtree.
	var inner func(n *html.Node, b *strings.Builder)
	inner = func(n *html.Node, b *strings.Builder) {
		if n.Type == html.TextNode {
			if s := strings.TrimSpace(n.Data); s != "" {
				b.WriteString(s)
				b.WriteByte(' ')
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != html.ElementNode || (c.Data != "script" && c.Data != "style") {
				inner(c, b)
			}
		}
	}
	var walk func(n *html.Node, skip bool)
	walk = func(n *html.Node, skip bool) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "h1", "h2", "h3":
				var b strings.Builder
				inner(n, &b)
				if h := strings.TrimSpace(b.String()); h != "" && len(e.Headings) < 100 {
					e.Headings = append(e.Headings, h)
				}
			case "p":
				var b strings.Builder
				inner(n, &b)
				if p := strings.TrimSpace(b.String()); p != "" && len(e.Paragraphs) < 200 {
					e.Paragraphs = append(e.Paragraphs, p)
				}
			}
			switch n.Data {
			case "html":
				e.Lang = strings.TrimSpace(attr(n, "lang"))
			case "table":
				e.Tables++
			case "script":
				if attr(n, "type") == "application/ld+json" && n.FirstChild != nil {
					e.JSONLD = append(e.JSONLD, strings.TrimSpace(n.FirstChild.Data))
				}
				return
			case "style", "noscript", "svg":
				return
			case "title":
				if n.FirstChild != nil && e.Title == "" {
					e.Title = strings.TrimSpace(n.FirstChild.Data)
				}
				return
			case "meta":
				if strings.EqualFold(attr(n, "name"), "description") {
					e.Description = attr(n, "content")
				}
			case "a":
				if h := attr(n, "href"); h != "" {
					e.Links = append(e.Links, h)
				}
			}
		}
		if n.Type == html.TextNode && !skip {
			if s := strings.TrimSpace(n.Data); s != "" {
				text.WriteString(s)
				text.WriteByte(' ')
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, skip)
		}
	}
	walk(doc, false)
	e.Text = strings.TrimSpace(text.String())
	return e
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

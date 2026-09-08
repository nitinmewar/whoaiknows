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

// extract pulls title, meta description, visible text, links and JSON-LD.
func extract(pageURL string, raw []byte) extracted {
	e := extracted{Page: Page{URL: pageURL}}
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return e
	}
	var text strings.Builder
	var walk func(n *html.Node, skip bool)
	walk = func(n *html.Node, skip bool) {
		if n.Type == html.ElementNode {
			switch n.Data {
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

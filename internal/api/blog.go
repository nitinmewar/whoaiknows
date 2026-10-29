package api

import (
	"encoding/json"
	"log"
	"sync"
)

// post is one article as frontend/scripts/prerender.mjs lists it in
// pre/blog.json, beside the page it wrote for it (spec/39).
type post struct {
	Slug    string `json:"slug"`
	Title   string `json:"title"`
	Dek     string `json:"dek"`
	Date    string `json:"date"`
	Updated string `json:"updated"`
	Author  string `json:"author"`
	Image   *struct {
		Src string `json:"src"`
	} `json:"image"`
}

// lastmod is the date the sitemap carries: updated when the article was.
func (p post) lastmod() string {
	if p.Updated != "" {
		return p.Updated
	}
	return p.Date
}

// blogPosts is read once: the list is embedded and never changes at runtime.
var blogPosts = sync.OnceValue(func() []post {
	b, err := dist.ReadFile("dist/pre/blog.json")
	if err != nil {
		return nil
	}
	var ps []post
	if err := json.Unmarshal(b, &ps); err != nil {
		log.Printf("blog: pre/blog.json: %v", err)
		return nil
	}
	return ps
})

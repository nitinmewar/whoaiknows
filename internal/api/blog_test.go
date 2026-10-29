package api

import (
	"encoding/json"
	"html"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

// The blog (spec/39) is read by crawlers that run no JavaScript, so every tag
// is asserted on the HTML as served. The articles are whatever the build
// wrote; to run these against the fixture, in frontend/:
// BLOG_DIR=scripts/testdata/blog BLOG_PUBLIC=scripts/testdata/public npm run build

var (
	ldRe  = regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`)
	imgRe = regexp.MustCompile(`<img [^>]*>`)
)

// jsonLD is every JSON-LD block on a page, keyed by @type.
func jsonLD(t *testing.T, body string) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	for _, m := range ldRe.FindAllStringSubmatch(body, -1) {
		var o map[string]any
		if err := json.Unmarshal([]byte(m[1]), &o); err != nil {
			t.Fatalf("JSON-LD does not parse: %v\n%s", err, m[1])
		}
		typ, _ := o["@type"].(string)
		out[typ] = o
	}
	return out
}

func words(body string) int {
	root := body[strings.Index(body, `<div id="root">`):]
	return len(strings.Fields(regexp.MustCompile(`<[^>]+>`).ReplaceAllString(root, " ")))
}

func TestTheBlogIndexIsReadableWithoutJavaScript(t *testing.T) {
	w := get(t, "/blog")
	body := w.Body.String()
	if w.Code != http.StatusOK || strings.Contains(body, `<div id="root"></div>`) {
		t.Fatalf("/blog is %d or the empty shell", w.Code)
	}
	for _, want := range []string{
		"<title>Blog · Who AI Knows</title>",
		`<link rel="canonical" href="https://whoaiknows.com/blog" />`,
		`<meta property="og:url" content="https://whoaiknows.com/blog" />`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("/blog lacks %s", want)
		}
	}
	if strings.Count(body, "<h1") != 1 || strings.Contains(body, "noindex") {
		t.Error("/blog needs exactly one h1 and must be indexable")
	}
	blog := jsonLD(t, body)["Blog"]
	if blog == nil {
		t.Fatal("/blog has no Blog JSON-LD")
	}
	listed, _ := blog["blogPost"].([]any)
	if len(listed) != len(blogPosts()) {
		t.Errorf("Blog JSON-LD lists %d posts, the build wrote %d", len(listed), len(blogPosts()))
	}
	for _, p := range blogPosts() {
		if !strings.Contains(body, `href="/blog/`+p.Slug+`"`) {
			t.Errorf("/blog does not link %s", p.Slug)
		}
	}
}

func TestEveryArticleIsAPageWithItsOwnHead(t *testing.T) {
	if len(blogPosts()) == 0 {
		t.Skip("no articles in dist; build with the fixture (see the top of this file)")
	}
	for _, p := range blogPosts() {
		path := "/blog/" + p.Slug
		url := "https://whoaiknows.com" + path
		w := get(t, path)
		body := w.Body.String()
		if w.Code != http.StatusOK || strings.Contains(body, "noindex") {
			t.Fatalf("%s: %d, or noindex", path, w.Code)
		}
		title, dek := html.EscapeString(p.Title), html.EscapeString(p.Dek)
		want := []string{
			"<title>" + title + " — Who AI Knows</title>",
			`<meta name="description" content="` + dek + `" />`,
			`<link rel="canonical" href="` + url + `" />`,
			`<meta property="og:type" content="article" />`,
			`<meta property="og:url" content="` + url + `" />`,
			`<meta property="og:title" content="` + title + `" />`,
			`<meta property="og:description" content="` + dek + `" />`,
			`<meta property="article:published_time" content="` + p.Date + `" />`,
		}
		if p.Image != nil {
			want = append(want,
				`<meta property="og:image" content="https://whoaiknows.com`+p.Image.Src+`" />`,
				`<meta name="twitter:card" content="summary_large_image" />`)
		}
		for _, s := range want {
			if !strings.Contains(body, s) {
				t.Errorf("%s lacks %s", path, s)
			}
		}
		if n := strings.Count(body, "<h1"); n != 1 {
			t.Errorf("%s has %d h1s", path, n)
		}
		if n := words(body); n < 300 {
			t.Errorf("%s has %d words", path, n)
		}
		for _, img := range imgRe.FindAllString(body, -1) {
			if !regexp.MustCompile(`alt="[^"]+"`).MatchString(img) || !strings.Contains(img, "width=") || !strings.Contains(img, "height=") {
				t.Errorf("%s: image without alt, width or height: %s", path, img)
			}
		}

		ld := jsonLD(t, body)
		post := ld["BlogPosting"]
		if post == nil {
			t.Fatalf("%s has no BlogPosting", path)
		}
		modified := p.Date
		if p.Updated != "" {
			modified = p.Updated
		}
		for k, v := range map[string]string{"headline": p.Title, "description": p.Dek, "datePublished": p.Date, "dateModified": modified, "mainEntityOfPage": url} {
			if post[k] != v {
				t.Errorf("%s BlogPosting %s = %v, want %q", path, k, post[k], v)
			}
		}
		// No byline means the article is the company's, so the company is the author.
		wantType, wantName := "Person", p.Author
		if p.Author == "" {
			wantType, wantName = "Organization", "Who AI Knows"
		}
		if a, _ := post["author"].(map[string]any); a["@type"] != wantType || a["name"] != wantName {
			t.Errorf("%s BlogPosting author = %v", path, post["author"])
		}
		if o, _ := post["publisher"].(map[string]any); o["@type"] != "Organization" || o["name"] != "Who AI Knows" {
			t.Errorf("%s BlogPosting publisher = %v", path, post["publisher"])
		}
		if p.Image != nil && post["image"] != "https://whoaiknows.com"+p.Image.Src {
			t.Errorf("%s BlogPosting image = %v", path, post["image"])
		}
		crumbs, _ := ld["BreadcrumbList"]["itemListElement"].([]any)
		if len(crumbs) != 3 || crumbs[2].(map[string]any)["item"] != url {
			t.Errorf("%s BreadcrumbList = %v, want Home → Blog → article", path, crumbs)
		}
	}
}

// An unknown slug is not the shell under a 200: that would make every guessed
// /blog/<anything> an indexable copy of the homepage's head.
func TestAnUnknownArticleIsA404(t *testing.T) {
	for _, path := range []string{"/blog/nope", "/blog/a/b"} {
		w := get(t, path)
		if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), `<meta name="robots" content="noindex" />`) {
			t.Errorf("%s: %d, want 404 and noindex", path, w.Code)
		}
	}
}

func TestTheSitemapAndLlmsTxtListEveryArticle(t *testing.T) {
	sitemap := get(t, "/sitemap.xml").Body.String()
	if !strings.Contains(sitemap, "<loc>https://example.test/blog</loc>") {
		t.Error("sitemap lacks /blog")
	}
	llms := get(t, "/llms.txt").Body.String()
	if !strings.Contains(llms, "https://example.test/blog)") {
		t.Error("llms.txt lacks /blog")
	}
	for _, p := range blogPosts() {
		lastmod := p.Date
		if p.Updated != "" {
			lastmod = p.Updated
		}
		if want := "<url><loc>https://example.test/blog/" + p.Slug + "</loc><lastmod>" + lastmod + "</lastmod></url>"; !strings.Contains(sitemap, want) {
			t.Errorf("sitemap lacks %s", want)
		}
		if want := "- [" + p.Title + "](https://example.test/blog/" + p.Slug + "): " + p.Dek; !strings.Contains(llms, want) {
			t.Errorf("llms.txt lacks %s", want)
		}
	}
}

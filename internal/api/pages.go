package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"geo/internal/db"
	"geo/internal/rating"
)

// The pages a crawler that runs no JavaScript can read (spec/28).
//
// GPTBot, OAI-SearchBot, ClaudeBot and PerplexityBot fetch the HTML and stop.
// Served `<div id="root"></div>`, they read the title and the description and
// nothing else — which is exactly the "JavaScript shell" rating/pages.go
// refuses to write up on a customer's site. So the marketing pages are
// rendered once at build time (frontend/scripts/prerender.mjs writes
// dist/pre/*.html) and a rating page is rendered here from the stored result.
// The client still mounts with createRoot and replaces whatever is in #root;
// there is no hydration contract, and nothing on the client changes.

// engineLabel is frontend/src/api.ts's engineLabel written a second time, for
// the one page Go renders. TestEveryEngineHasALabel keeps it complete.
var engineLabel = map[string]string{
	"chatgpt": "ChatGPT", "gemini": "Gemini", "perplexity": "Perplexity", "aio": "Google AI Overviews", "claude": "Claude",
}

// prerendered maps a marketing path to the file the build wrote for it.
var prerendered = map[string]string{"/": "pre/index.html", "/privacy": "pre/privacy.html", "/terms": "pre/terms.html", "/about": "pre/about.html", "/blog": "pre/blog.html"}

// spa serves the built frontend; a path with no file behind it falls back to
// index.html so client-side routes like /r/{slug} load. A path that is no
// route either gets the same body with a 404 status, so the reader still sees
// the not-found screen inside the landing's chrome and a crawler is told.
func (s *Server) spa() http.Handler {
	sub, _ := fs.Sub(dist, "dist")
	files := http.FileServer(http.FS(sub))
	shell, _ := fs.ReadFile(sub, "index.html")
	// The bare shell has no words, so wherever it is served as-is it asks not
	// to be indexed; indexable pages are prerendered or rendered in Go.
	bare := robotsRe.ReplaceAll(shell, []byte(`<meta name="robots" content="noindex" />`))
	pre := map[string][]byte{}
	for path, name := range prerendered {
		if b, err := fs.ReadFile(sub, name); err == nil {
			pre[path] = b
		}
	}
	for _, path := range featurePaths {
		if b, err := fs.ReadFile(sub, "pre"+path+".html"); err == nil {
			pre[path] = b
		}
	}
	// An article not in this map is not a route: clientRoute leaves
	// /blog/<slug> out, so an unknown slug is a 404 with noindex.
	for _, p := range blogPosts() {
		if b, err := fs.ReadFile(sub, "pre/blog/"+p.Slug+".html"); err == nil {
			pre["/blog/"+p.Slug] = b
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// One page, one spelling: /privacy/ served the same 200 body as
		// /privacy, two URLs for an index to split a page's signals across.
		// The mux has already collapsed repeated slashes, so the trimmed
		// path keeps its single leading one and cannot start a //host URL.
		if p := r.URL.Path; len(p) > 1 && strings.HasSuffix(p, "/") {
			target := strings.TrimRight(p, "/")
			if target == "" {
				target = "/"
			}
			if r.URL.RawQuery != "" {
				target += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, target, http.StatusMovedPermanently)
			return
		}
		if body, ok := pre[r.URL.Path]; ok {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "public, max-age=300")
			w.Write(body)
			return
		}
		p := strings.TrimPrefix(r.URL.Path, "/")
		if p == "" {
			p = "index.html"
		}
		if f, err := sub.Open(p); err == nil {
			f.Close()
			if strings.HasPrefix(p, "assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			files.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if !clientRoute(r.URL.Path) {
			w.WriteHeader(http.StatusNotFound)
			w.Write(bare)
			return
		}
		if slug, ok := strings.CutPrefix(r.URL.Path, "/r/"); ok && !strings.Contains(slug, "/") && s.DB != nil {
			body, found := s.ratingPage(r.Context(), slug, shell)
			if body != nil {
				w.Write(body)
				return
			}
			if !found {
				w.WriteHeader(http.StatusNotFound)
			}
		}
		w.Write(bare)
	})
}

// ratingPage is the shell with the rating written into #root, or nil when
// there is no rating to write (the client renders not-found as before).
// found is false only when no such rating exists; a failed read is not a 404.
func (s *Server) ratingPage(ctx context.Context, slug string, shell []byte) (page []byte, found bool) {
	if len(slug) > 300 {
		return nil, false
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	row, err := s.DB.Rating(ctx, slug)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			return nil, false
		}
		log.Printf("rating page %s: %v", slug, err)
		return nil, true
	}
	canonical := s.BaseURL + "/r/" + row.Slug
	if row.Status != "done" {
		// Nothing to read yet, and nothing an index should keep.
		body := fmt.Sprintf(`<main><h1>Rating %s</h1><p>Who AI Knows is asking five AI assistants about %s. This page fills in when the rating is done.</p></main>`,
			html.EscapeString(row.Domain), html.EscapeString(row.Domain))
		return withHead(shell, body, "Rating "+row.Domain+" · Who AI Knows", "", canonical, false), true
	}
	var rt rating.Rating
	if err := json.Unmarshal(row.Result, &rt); err != nil {
		return nil, true
	}
	rt.Public()
	v := ratingView{Rating: &rt, Slug: row.Slug, Date: row.CreatedAt.Format("2 January 2006"), Rated: ratedAgo(row.CreatedAt, time.Now())}
	var b bytes.Buffer
	if err := ratingTmpl.Execute(&b, v); err != nil {
		log.Printf("rating page %s: %v", slug, err)
		return nil, true
	}
	title := fmt.Sprintf("%s: %d/100 AI visibility rating · Who AI Knows", rt.Domain, rt.Overall.Score)
	// Unlisted unless the owner opted in (spec/34 §1): anyone can rate any domain.
	return withHead(shell, b.String(), title, v.Summary(), canonical, slices.Contains(s.featured(), row.Slug)), true
}

type ratingView struct {
	*rating.Rating
	Slug, Date, Rated string
}

func (v ratingView) Label(engine string) string {
	if l := engineLabel[engine]; l != "" {
		return l
	}
	return engine
}

// Summary is the one sentence the description carries and the page opens with.
func (v ratingView) Summary() string {
	o := v.Overall
	return fmt.Sprintf("Who AI Knows asked ChatGPT, Gemini, Perplexity, Claude and Google AI Overviews %d buyer questions about %s on %s and read %d answers. %s was mentioned in %d of them and named first in %d.",
		len(v.Queries), v.Domain, v.Date, o.Attempted, v.Domain, o.Mentioned, o.Recommended)
}

// Asked is the engines that answered at all; one that never ran says nothing.
func (v ratingView) Asked() []rating.EngineScore {
	var out []rating.EngineScore
	for _, e := range v.PerEngine {
		if e.Attempted > 0 {
			out = append(out, e)
		}
	}
	return out
}

func (v ratingView) TopCompetitors() []rating.Competitor {
	if len(v.Competitors) > 5 {
		return v.Competitors[:5]
	}
	return v.Competitors
}

var ratingTmpl = template.Must(template.New("rating").Parse(`<main>
<h1>{{.Domain}} scores {{.Overall.Score}} of 100 for AI visibility</h1>
<p>Rated {{.Rated}}</p>
{{if .Headline}}<p>{{.Headline}}</p>{{end}}
<p>{{.Summary}}</p>
{{if .Asked}}<h2>By assistant</h2>
<table><thead><tr><th>Assistant</th><th>Answers mentioning {{.Domain}}</th><th>Answers</th></tr></thead><tbody>
{{range .Asked}}<tr><td>{{$.Label .Engine}}</td><td>{{.Mentioned}}</td><td>{{.Attempted}}</td></tr>
{{end}}</tbody></table>{{end}}
{{if .TopCompetitors}}<h2>Who the assistants name instead</h2>
<ol>{{range .TopCompetitors}}<li>{{.Name}}, in {{.Mentions}} answers</li>{{end}}</ol>{{end}}
{{if .Queries}}<h2>The questions asked</h2>
<ul>{{range .Queries}}<li>{{.}}</li>{{end}}</ul>{{end}}
<p><a href="/">Rate your own site</a></p>
</main>
`))

var (
	titleRe     = regexp.MustCompile(`<title>[^<]*</title>`)
	descRe      = regexp.MustCompile(`<meta name="description" content="[^"]*" />`)
	canonicalRe = regexp.MustCompile(`<link rel="canonical" href="[^"]*" />`)
	robotsRe    = regexp.MustCompile(`<meta name="robots" content="[^"]*" />`)
)

// withHead is the shell with its head rewritten for one page and body inside
// #root. The shell is our own file, so the four tags it is asked to replace
// are known to be there; every value is escaped here or by the template.
func withHead(shell []byte, body, title, desc, canonical string, index bool) []byte {
	s := string(shell)
	s = titleRe.ReplaceAllLiteralString(s, "<title>"+html.EscapeString(title)+"</title>")
	if desc != "" {
		s = descRe.ReplaceAllLiteralString(s, `<meta name="description" content="`+html.EscapeString(desc)+`" />`)
	}
	s = canonicalRe.ReplaceAllLiteralString(s, `<link rel="canonical" href="`+html.EscapeString(canonical)+`" />`)
	if !index {
		s = robotsRe.ReplaceAllLiteralString(s, `<meta name="robots" content="noindex" />`)
	}
	s = strings.Replace(s, `<div id="root"></div>`, `<div id="root">`+body+`</div>`, 1)
	return []byte(s)
}

// llms.txt: optional, ignored by Google Search, read by some other crawlers.
func (s *Server) llms(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	fmt.Fprintf(w, `# Who AI Knows
> Measures whether ChatGPT, Gemini, Perplexity, Claude and Google AI Overviews recommend a business when buyers ask, and hands back the fixes with paste-ready code. Plans ask again every Monday.

## Pages
- [Home](%[1]s/): who AI assistants name when your buyers ask, the fixes written for you, pricing
- [About](%[1]s/about): who runs this and how a rating is made
- [Blog](%[1]s/blog): what we measured while building it, written up in full
- [Privacy](%[1]s/privacy)
- [Terms](%[1]s/terms)
`, s.BaseURL)
	for _, p := range featurePaths {
		name, what, _ := strings.Cut(featureLine[p], ": ")
		fmt.Fprintf(w, "- [%s](%s%s): %s\n", name, s.BaseURL, p, what)
	}
	for _, slug := range s.featured() {
		fmt.Fprintf(w, "- [Sample rating](%s/r/%s): a real, published rating\n", s.BaseURL, slug)
	}
	if ps := blogPosts(); len(ps) > 0 {
		fmt.Fprint(w, "\n## Articles\n")
		for _, p := range ps {
			fmt.Fprintf(w, "- [%s](%s/blog/%s): %s\n", p.Title, s.BaseURL, p.Slug, p.Dek)
		}
	}
}

// ratedAgo is how old a rating reads on its page: whole days elapsed for a
// month, then the date. frontend/src/components/ResultView.tsx ratedAgo is the same rule.
func ratedAgo(created, now time.Time) string {
	switch days := int(now.Sub(created).Hours() / 24); {
	case days < 1:
		return "today"
	case days == 1:
		return "yesterday"
	case days < 30:
		return fmt.Sprintf("%d days ago", days)
	default:
		return created.UTC().Format("2 January 2006")
	}
}

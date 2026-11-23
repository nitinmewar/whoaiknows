package rating

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"geo/internal/crawl"
	"geo/internal/engine"
	"geo/internal/llm"
)

// site serves a two-page fake site; lang, when given, goes on the homepage's
// <html lang>.
func site(lang ...string) *httptest.Server {
	open := "<html>"
	if len(lang) > 0 && lang[0] != "" {
		open = `<html lang="` + lang[0] + `">`
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, open+`<title>Acme Widgets</title><body><a href="/about">About</a><p>Acme Widgets makes widgets in Berlin.</p></body></html>`)
	})
	mux.HandleFunc("/about", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><title>About</title><p>Founded 2020.</p></html>`)
	})
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "User-agent: GPTBot\nDisallow: /\n") })
	return httptest.NewServer(mux)
}

// router fakes OpenRouter: engine calls have a web plugin, LLM tasks are told
// apart by their system prompt. scout, when given, answers the generated
// queries whose text starts with "scout ", so a test can vary what the scout
// pass gets without touching the tracked answers.
func router(t *testing.T, scout ...func(q string) string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body struct {
			Model    string `json:"model"`
			Messages []llm.Msg
			Plugins  []any
		}
		json.Unmarshal(raw, &body)
		var content string
		switch {
		case len(body.Plugins) > 0:
			q := body.Messages[0].Content
			if len(scout) > 0 && strings.HasPrefix(q, "scout ") {
				content = scout[0](q)
			} else if body.Model == "perp/model" {
				content = "Widgetron is the leader. Nobody else matters."
			} else {
				content = "For " + q + ", Widgetron and Acme Widgets are both good. Gizmo too."
			}
		case strings.Contains(body.Messages[0].Content, "who pays this business"):
			content = `{"name":"Acme Widgets","aliases":["Acme"],"what":"Makes widgets for teams","category":"widgets","location":"Berlin","competitors":["Widgetron"]}`
		case strings.Contains(body.Messages[0].Content, "real people"):
			content = `{"queries":["best widgets in berlin","widgets for small teams","widgetron alternatives","scout one","scout two"]}`
		case strings.Contains(body.Messages[0].Content, "label the questions"):
			content = `{"labels":[{"shape":"vendors","fit":"core"},{"shape":"vendors","fit":"core"},{"shape":"vendors","fit":"core"},{"shape":"vendors","fit":"core"},{"shape":"vendors","fit":"core"}]}`
		case strings.Contains(body.Messages[0].Content, "GEO (generative engine optimization) analyst"):
			content = `{"headline":"Acme wins on ChatGPT but Widgetron owns Perplexity.","diagnoses":[{"query":"best widgets in berlin","why":"Perplexity only names Widgetron, citing reviews.example."}],"fixes":[{"id":1,"title":"Custom title one","detail":"Custom detail one."}],"sources":[{"host":"reviews.example","type":"review_site","action":"Claim your listing on reviews.example."}]}`
		case strings.Contains(body.Messages[0].Content, "write website content"):
			content = `{"llms_txt":"# Acme Widgets\n> Widgets for teams","entity_page_md":"Acme Widgets is a Berlin widget maker.","comparison_page_md":"## Acme Widgets vs Widgetron"}`
		case strings.Contains(body.Messages[0].Content, "FAQ page"):
			content = `{"faq":[{"q":"How does Acme Widgets make widgets in Berlin?","a":"Acme Widgets makes widgets in Berlin for teams that need them delivered within a week. Acme Widgets makes widgets in Berlin for teams that need them delivered within a week. Acme Widgets makes widgets in Berlin for teams that need them delivered within a week. Acme Widgets makes widgets in Berlin for teams that need them delivered within a week. Acme Widgets makes widgets in Berlin for teams that need them delivered within a week. Acme Widgets makes widgets in Berlin for teams that need them delivered within a week. Acme Widgets makes widgets in Berlin for teams that need them delivered within a week. Acme Widgets makes widgets in Berlin for teams that need them delivered within a week."}]}`
		case strings.Contains(body.Messages[0].Content, "competitor board"):
			content = `{"rivals":[{"name":"Widgetron","credited":"Assistants cite a Berlin case study and 10,000 teams, per reviews.example.","edge":"ChatGPT put Widgetron first on price; you are credited with delivery speed.","move":"Publish a Berlin delivery-time page."}]}`
		case strings.Contains(body.Messages[0].Content, "read the winning pages"):
			content = pageNotesFor(body.Messages[1].Content)
		case strings.Contains(body.Messages[0].Content, "analyse AI assistant answers"):
			n := strings.Count(body.Messages[1].Content, "Answer ")
			var js []string
			for i := 0; i < n; i++ {
				if strings.Contains(body.Messages[1].Content, "Nobody else") {
					js = append(js, `{"brands":["Widgetron"],"sentiment":"neutral","accuracy":"ok"}`)
				} else if strings.Contains(body.Messages[1].Content, "Acme Widgets first") {
					js = append(js, `{"brands":["Acme Widgets","Widgetron"],"sentiment":"positive","accuracy":"ok"}`)
				} else {
					js = append(js, `{"brands":["Widgetron","Acme Widgets","Gizmo"],"sentiment":"positive","accuracy":"partial"}`)
				}
			}
			content = `{"answers":[` + strings.Join(js, ",") + `]}`
		default:
			t.Errorf("unexpected prompt: %s", body.Messages[0].Content)
		}
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%q,"annotations":[{"type":"url_citation","url_citation":{"url":"https://reviews.example/widgets"}}]}}],"usage":{"cost":0.01}}`, content)
	}))
}

func TestRun(t *testing.T) {
	s := site()
	defer s.Close()
	or := router(t)
	defer or.Close()
	c := llm.New("k", "judge")
	c.BaseURL = or.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	deps := Deps{
		Crawler: cr, LLM: c, Concurrency: 4,
		Engines: []engine.Engine{engine.NewLLM("chatgpt", "gpt/model", c), engine.NewLLM("perplexity", "perp/model", c), engine.NewSerper("", c.HTTP)},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	r, err := Run(ctx, deps, "acmewidgets.com", Options{BaseURL: s.URL, Queries: 3, Pages: 5})
	if err != nil {
		t.Fatal(err)
	}
	if r.Profile.Name != "Acme Widgets" || len(r.Queries) != 3 || len(r.Answers) != 9 {
		t.Fatalf("profile=%+v queries=%d answers=%d", r.Profile, len(r.Queries), len(r.Answers))
	}
	// A free run has no scouts: one run is the ruler, nothing beside it (spec/25 §2).
	if len(r.Scouts) != 0 {
		t.Fatalf("a free run scouts nothing: %+v", r.Scouts)
	}
	for _, a := range r.Answers {
		if a.Scout {
			t.Fatalf("a free run asked a scout question: %+v", a)
		}
	}
	// chatgpt: 3 mentioned at position 2, partial. perplexity: 3 not mentioned. aio: 3 missing.
	// mr = 3/6 = 0.5, pos = 0.75, acc = 0.5, signals: entity page only (about) = 2/15
	// 100*(0.25 + 0.15 + 0.075 + 0.02) = 49.5 -> 50
	if r.Overall.Score != 50 || r.Overall.Unreliable {
		t.Fatalf("overall %+v", r.Overall)
	}
	pe := map[string]int{}
	for _, e := range r.PerEngine {
		pe[e.Engine] = e.Score
	}
	if pe["chatgpt"] <= pe["perplexity"] || pe["chatgpt"] == 0 {
		t.Fatalf("per engine: %v", pe)
	}
	if len(r.Competitors) == 0 || r.Competitors[0].Name != "Widgetron" || r.Competitors[0].Mentions != 6 {
		t.Fatalf("competitors: %+v", r.Competitors)
	}
	if len(r.Sources) == 0 || r.Sources[0].Host != "reviews.example" {
		t.Fatalf("sources: %+v", r.Sources)
	}
	// The writer's title is ignored (spec/30 §3); its detail lands.
	if len(r.Fixes) < 3 || r.Fixes[0].Key != "robots" || r.Fixes[0].Title != "Unblock GPTBot in robots.txt" || r.Fixes[0].Detail != "Custom detail one." || r.Fixes[0].EstGain == 0 {
		t.Fatalf("fixes: %+v", r.Fixes)
	}
	// The one page every engine cites is cited beside us too, so nothing is
	// missing from us and there is no earn fix (spec/42 §1).
	if f, ok := byKey(r.Fixes, "presence"); ok {
		t.Fatalf("no missing page, no earn fix: %+v", f)
	}
	if r.Headline != "Acme wins on ChatGPT but Widgetron owns Perplexity." {
		t.Fatalf("headline: %q", r.Headline)
	}
	// The fixture engines cite reviews.example and never our own host, so every
	// chatgpt answer is named but not cited, and the run cites us nowhere.
	for _, res := range r.Results {
		if res.Engine == "chatgpt" && (!res.Named || res.Cited || !res.Mentioned) {
			t.Fatalf("named without being the source: %+v", res)
		}
	}
	if r.Overall.Cited != 0 || r.Overall.CitationRate != 0 {
		t.Fatalf("no answer cited our host: %+v", r.Overall)
	}
	// Which model each engine was, recorded with the run: the free rating
	// strips the answers, and a trend needs this to say when a model changed.
	if r.Models["chatgpt"] != "gpt/model" || r.Models["perplexity"] != "perp/model" {
		t.Fatalf("models: %v", r.Models)
	}
	if _, ok := r.Models["aio"]; ok {
		t.Fatalf("an engine that answered nothing has no model to pin: %v", r.Models)
	}
	if len(r.Diagnoses) != 3 || !strings.Contains(r.Diagnoses[0].Why, "Perplexity only names") {
		t.Fatalf("diagnoses: %+v", r.Diagnoses)
	}
	if len(r.Artifacts) != 6 || r.Artifacts[0].Kind != "jsonld_org" {
		t.Fatalf("artifacts: %d %+v", len(r.Artifacts), r.Artifacts)
	}
	// The competitor board carries the head to head and the model's read of it.
	if len(r.Rivals) == 0 || r.Rivals[0].Name != "Widgetron" || r.Rivals[0].Mentions != 6 {
		t.Fatalf("rivals: %+v", r.Rivals)
	}
	if !strings.Contains(r.Rivals[0].Credited, "Berlin case study") || r.Rivals[0].Move == "" {
		t.Fatalf("rival copy: %+v", r.Rivals[0])
	}
	if r.Rivals[0].Mentions != r.ShareOfVoice[1].Total {
		t.Fatalf("the board and share of voice must agree: %d vs %d", r.Rivals[0].Mentions, r.ShareOfVoice[1].Total)
	}
	if r.ShareOfVoice[0].Brand != "Acme Widgets" || !r.ShareOfVoice[0].Own || r.ShareOfVoice[1].Brand != "Widgetron" {
		t.Fatalf("sov: %+v", r.ShareOfVoice)
	}
	if r.Sources[0].Type != "review_site" {
		t.Fatalf("source type: %+v", r.Sources[0])
	}
	if r.CostUSD <= 0 {
		t.Fatal("cost must be summed")
	}
	if r.Results[0].Engine != "chatgpt" || !r.Results[0].Mentioned || r.Results[0].Position != 2 {
		t.Fatalf("result[0]: %+v", r.Results[0])
	}
}

// stageDeps returns the same deps TestRun uses: three engines, one that
// never answers because it has no key, so a stage-timing test sees a real
// judge call count (two engines, not three) and a real missing-answer engine.
func stageDeps(c *llm.Client) Deps {
	return Deps{
		LLM: c, Concurrency: 4,
		Engines: []engine.Engine{engine.NewLLM("chatgpt", "gpt/model", c), engine.NewLLM("perplexity", "perp/model", c), engine.NewSerper("", c.HTTP)},
	}
}

// Every stage the pipeline runs through is timed and recorded once, in
// order, with the calls it made (spec/27).
func TestRunRecordsEveryStageOnceInOrder(t *testing.T) {
	s := site()
	defer s.Close()
	or := router(t)
	defer or.Close()
	c := llm.New("k", "judge")
	c.BaseURL = or.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	deps := stageDeps(c)
	deps.Crawler = cr
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	r, err := Run(ctx, deps, "acmewidgets.com", Options{BaseURL: s.URL, Queries: 3, Pages: 5})
	if err != nil {
		t.Fatal(err)
	}
	want := []Stage{
		{Name: "crawl", Calls: 0},
		{Name: "profile", Calls: 1},
		{Name: "queries", Calls: 1},
		{Name: "engines", Calls: 9},
		{Name: "engines/chatgpt", Calls: 3},
		{Name: "engines/perplexity", Calls: 3},
		{Name: "engines/aio", Calls: 3},
		{Name: "judge", Calls: 2}, // aio never answers, so it never reaches the judge
		{Name: "analyze", Calls: 3},
	}
	if len(r.Stages) != len(want) {
		t.Fatalf("stages = %+v, want %d entries", r.Stages, len(want))
	}
	for i, w := range want {
		g := r.Stages[i]
		if g.Name != w.Name || g.Calls != w.Calls || g.Seconds <= 0 {
			t.Fatalf("stage %d = %+v, want name=%s calls=%d seconds>0", i, g, w.Name, w.Calls)
		}
	}
}

// The live page shows elapsed time per finished stage, so the last snapshot
// a run reports must carry every stage that finished (spec/27).
func TestRunProgressCarriesTheFinishedStages(t *testing.T) {
	s := site()
	defer s.Close()
	or := router(t)
	defer or.Close()
	c := llm.New("k", "judge")
	c.BaseURL = or.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	deps := stageDeps(c)
	deps.Crawler = cr
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var mu sync.Mutex
	var last Progress
	r, err := Run(ctx, deps, "acmewidgets.com", Options{
		BaseURL: s.URL, Queries: 3, Pages: 5,
		OnProgress: func(p Progress) {
			mu.Lock()
			defer mu.Unlock()
			last = p
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(last.Stages) != len(r.Stages) {
		t.Fatalf("last progress stages = %+v, want the run's %+v", last.Stages, r.Stages)
	}
	for i, s := range r.Stages {
		if last.Stages[i] != s {
			t.Fatalf("last progress stage %d = %+v, want %+v", i, last.Stages[i], s)
		}
	}
}

// The log line is the before-and-after evidence spec/27 asks for: it names
// every stage the run went through and the total.
func TestRunLogsTheStageLine(t *testing.T) {
	s := site()
	defer s.Close()
	or := router(t)
	defer or.Close()
	c := llm.New("k", "judge")
	c.BaseURL = or.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	deps := stageDeps(c)
	deps.Crawler = cr
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)
	if _, err := Run(ctx, deps, "acmewidgets.com", Options{BaseURL: s.URL, Queries: 3, Pages: 5}); err != nil {
		t.Fatal(err)
	}
	l := logs.String()
	if !strings.Contains(l, "rating acmewidgets.com:") {
		t.Fatalf("log = %q, want the run's stage line", l)
	}
	for _, name := range []string{"crawl", "profile", "queries", "engines", "engines/chatgpt", "engines/perplexity", "engines/aio", "judge", "analyze", "total"} {
		if !strings.Contains(l, name+" ") {
			t.Fatalf("log = %q, missing stage %q", l, name)
		}
	}
}

// The per-engine judge loop runs one goroutine per engine, each writing only
// its own answers' indices: nothing from one engine's goroutine must land on
// another's results (spec/27).
func TestRunJudgesEnginesConcurrentlyWithoutMixingResults(t *testing.T) {
	s := site()
	defer s.Close()
	or := router(t)
	defer or.Close()
	c := llm.New("k", "judge")
	c.BaseURL = or.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	deps := Deps{
		Crawler: cr, LLM: c, Concurrency: 4,
		Engines: []engine.Engine{engine.NewLLM("chatgpt", "gpt/model", c), engine.NewLLM("perplexity", "perp/model", c)},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	r, err := Run(ctx, deps, "acmewidgets.com", Options{BaseURL: s.URL, Queries: 3, Pages: 5})
	if err != nil {
		t.Fatal(err)
	}
	chatgpt, perplexity := 0, 0
	for _, res := range r.Results {
		switch res.Engine {
		case "chatgpt":
			chatgpt++
			// router() answers chatgpt with "Widgetron and Acme Widgets are
			// both good. Gizmo too.", judged as three brands in that order.
			if len(res.Brands) != 3 || res.Brands[0] != "Widgetron" || res.Brands[1] != "Acme Widgets" || res.Brands[2] != "Gizmo" {
				t.Fatalf("perplexity's judgment landed on a chatgpt result: %+v", res)
			}
		case "perplexity":
			perplexity++
			// router() answers perplexity with "Widgetron is the leader.
			// Nobody else matters.", judged as one brand.
			if len(res.Brands) != 1 || res.Brands[0] != "Widgetron" {
				t.Fatalf("chatgpt's judgment landed on a perplexity result: %+v", res)
			}
		default:
			t.Fatalf("unexpected engine %q", res.Engine)
		}
	}
	if chatgpt != 3 || perplexity != 3 {
		t.Fatalf("chatgpt=%d perplexity=%d, want 3 each", chatgpt, perplexity)
	}
}

// Scouts run beside the judge, not after it, and are timed on their own
// start-to-return stamp: a slow scout pass must not inflate the judge
// stage's own duration, and joining scouts before the next stage must not
// leak the wait into that stage's clock either (spec/27).
func TestRunTimesScoutsOnTheirOwnClockNotTheJudgesOrTheNextStages(t *testing.T) {
	s := site()
	defer s.Close()
	const scoutDelay = 150 * time.Millisecond
	// router's scout hook lets a test vary only what the scout pass gets; a
	// sleep in there holds just the scout engine calls, nothing else.
	or := router(t, func(q string) string {
		time.Sleep(scoutDelay)
		return "For " + q + ", Acme Widgets is good."
	})
	defer or.Close()

	c := llm.New("k", "judge")
	c.BaseURL = or.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	deps := Deps{
		Crawler: cr, LLM: c, Concurrency: 4,
		Engines: []engine.Engine{engine.NewLLM("chatgpt", "gpt/model", c)},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	r, err := Run(ctx, deps, "acmewidgets.com", Options{BaseURL: s.URL, Queries: 3, Pages: 5, Scouts: 2})
	if err != nil {
		t.Fatal(err)
	}

	var judge, scouts, analyze *Stage
	for i := range r.Stages {
		switch r.Stages[i].Name {
		case "judge":
			judge = &r.Stages[i]
		case "scouts":
			scouts = &r.Stages[i]
		case "analyze":
			analyze = &r.Stages[i]
		}
	}
	if judge == nil || scouts == nil || analyze == nil {
		t.Fatalf("missing a stage: %+v", r.Stages)
	}
	if scouts.Seconds < scoutDelay.Seconds() {
		t.Fatalf("scouts stage %vs must cover their own dispatch-to-return time, at least the %v they were held", scouts.Seconds, scoutDelay)
	}
	if judge.Seconds >= scoutDelay.Seconds() {
		t.Fatalf("judge stage %vs must not carry the slow scout pass running beside it", judge.Seconds)
	}
	if analyze.Seconds >= scoutDelay.Seconds() {
		t.Fatalf("analyze stage %vs must not carry the wait for scouts to join", analyze.Seconds)
	}
}

// A tracked run supplies its own query list and competitors: the customer edits
// them, so the pipeline must not regenerate or ignore them.
func TestRunWithFixedQueriesAndCompetitors(t *testing.T) {
	s := site()
	defer s.Close()
	or := router(t)
	defer or.Close()
	c := llm.New("k", "judge")
	c.BaseURL = or.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	deps := Deps{
		Crawler: cr, LLM: c, Concurrency: 4,
		Engines: []engine.Engine{engine.NewLLM("chatgpt", "gpt/model", c)},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	fixed := []string{"my own query one", "my own query two", "my own query three"}
	r, err := Run(ctx, deps, "acmewidgets.com", Options{
		BaseURL: s.URL, Queries: 3, Pages: 5,
		Fixed:       fixed,
		Competitors: []string{"Widgetron", "Never Mentioned Ltd"},
	})
	if err != nil {
		t.Fatal(err)
	}
	// Fixes that target the customer's own questions come before the rest,
	// and the ids are sequential after the ranking (spec/21 §3).
	seenOther := false
	for i, f := range r.Fixes {
		rel := false
		for _, q := range f.Queries {
			for _, k := range fixed {
				rel = rel || q == k
			}
		}
		if f.ID != i+1 || rel && seenOther {
			t.Fatalf("fixes not ranked by relevance: %+v", r.Fixes)
		}
		seenOther = seenOther || !rel
	}
	if len(r.Queries) != 3 || r.Queries[0] != fixed[0] || r.Queries[2] != fixed[2] {
		t.Fatalf("tracked queries must be used verbatim: %v", r.Queries)
	}
	// A tracked competitor stays on the board even at zero mentions, otherwise
	// the customer's chosen rival vanishes the week it is not named.
	var names []string
	for _, c := range r.Competitors {
		names = append(names, c.Name)
	}
	if len(names) < 2 || names[0] != "Widgetron" || names[1] != "Never Mentioned Ltd" {
		t.Fatalf("tracked competitors must be pinned first: %v", names)
	}
	// A tracked rival stays on the board in a week nobody named them.
	quiet := false
	for _, v := range r.Rivals {
		if v.Name == "Never Mentioned Ltd" {
			quiet = v.Tracked && v.Mentions == 0
		}
	}
	if !quiet {
		t.Fatalf("a tracked rival must stay on the board at zero: %+v", r.Rivals)
	}
	var sov []string
	for _, row := range r.ShareOfVoice {
		sov = append(sov, row.Brand)
	}
	if len(sov) < 3 || !r.ShareOfVoice[0].Own || sov[1] != "Widgetron" || sov[2] != "Never Mentioned Ltd" {
		t.Fatalf("share of voice must pin them too: %v", sov)
	}
}

func TestRunTopsUpShortQueryLists(t *testing.T) {
	s := site()
	defer s.Close()
	var mu sync.Mutex
	generated := 0
	or := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body struct {
			Messages []llm.Msg
			Plugins  []any
		}
		json.Unmarshal(raw, &body)
		content := `{"name":"Acme Widgets","aliases":[],"what":"w","category":"c","location":"l","competitors":[]}`
		switch {
		case len(body.Plugins) > 0:
			content = "Acme Widgets is good."
		case strings.Contains(body.Messages[0].Content, "real people"):
			mu.Lock()
			generated++
			mu.Unlock()
			content = `{"queries":["generated one","generated two"]}`
		case strings.Contains(body.Messages[0].Content, "label the questions"):
			content = `{"labels":[{"shape":"vendors","fit":"core"},{"shape":"vendors","fit":"core"}]}`
		case strings.Contains(body.Messages[0].Content, "competitor board"):
			content = `{"rivals":[{"name":"Widgetron","credited":"Assistants cite a Berlin case study and 10,000 teams, per reviews.example.","edge":"ChatGPT put Widgetron first on price; you are credited with delivery speed.","move":"Publish a Berlin delivery-time page."}]}`
		case strings.Contains(body.Messages[0].Content, "read the winning pages"):
			content = pageNotesFor(body.Messages[1].Content)
		case strings.Contains(body.Messages[0].Content, "analyse AI assistant answers"):
			content = `{"answers":[{"brands":["Acme Widgets"],"sentiment":"positive","accuracy":"ok"}]}`
		case strings.Contains(body.Messages[0].Content, "GEO (generative engine optimization) analyst"):
			content = `{"headline":"h","diagnoses":[],"fixes":[],"sources":[]}`
		case strings.Contains(body.Messages[0].Content, "FAQ page"):
			content = `{"faq":[]}`
		case strings.Contains(body.Messages[0].Content, "write website content"):
			content = `{"llms_txt":"x","entity_page_md":"x","comparison_page_md":"x"}`
		}
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}],"usage":{"cost":0.01}}`, content)
	}))
	defer or.Close()
	c := llm.New("k", "judge")
	c.BaseURL = or.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	deps := Deps{Crawler: cr, LLM: c, Concurrency: 2, Engines: []engine.Engine{engine.NewLLM("chatgpt", "m", c)}}

	r, err := Run(context.Background(), deps, "acmewidgets.com", Options{
		BaseURL: s.URL, Queries: 3, Pages: 5, Fixed: []string{"kept query"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if generated != 1 {
		t.Fatalf("a short list must be topped up once, generated %d times", generated)
	}
	if len(r.Queries) != 3 || r.Queries[0] != "kept query" {
		t.Fatalf("the customer's query stays first: %v", r.Queries)
	}
}

func TestRunSkipsGenerationWhenTheListIsFull(t *testing.T) {
	s := site()
	defer s.Close()
	or := router(t)
	defer or.Close()
	c := llm.New("k", "judge")
	c.BaseURL = or.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	deps := Deps{Crawler: cr, LLM: c, Concurrency: 2, Engines: []engine.Engine{engine.NewLLM("chatgpt", "m", c)}}

	// The router fails the test on an unexpected prompt, so a query-generation
	// call here would be caught; the point is that it must not happen.
	r, err := Run(context.Background(), deps, "acmewidgets.com", Options{
		BaseURL: s.URL, Queries: 2, Pages: 5, Fixed: []string{"one", "two", "three"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Queries) != 3 {
		t.Fatalf("all supplied queries run even past the target: %v", r.Queries)
	}
}

// The board is measurement; the copy is a bonus. A model that answers with
// nonsense must not take the run down with it.
func TestRunSurvivesAFailedRivalCall(t *testing.T) {
	s := site()
	defer s.Close()
	base := router(t)
	defer base.Close()
	or := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if strings.Contains(string(raw), "competitor board") {
			fmt.Fprint(w, `{"choices":[{"message":{"content":"not json at all"}}],"usage":{"cost":0.02}}`)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(raw))
		httputil.NewSingleHostReverseProxy(mustURL(base.URL)).ServeHTTP(w, r)
	}))
	defer or.Close()
	c := llm.New("k", "judge")
	c.BaseURL = or.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	deps := Deps{Crawler: cr, LLM: c, Concurrency: 4, Engines: []engine.Engine{engine.NewLLM("chatgpt", "gpt/model", c)}}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	r, err := Run(ctx, deps, "acmewidgets.com", Options{BaseURL: s.URL, Queries: 3, Pages: 5, Competitors: []string{"Widgetron"}})
	if err != nil {
		t.Fatalf("a failed rival call must not fail the run: %v", err)
	}
	if len(r.Rivals) == 0 || r.Rivals[0].Mentions == 0 {
		t.Fatalf("the numbers stand without the copy: %+v", r.Rivals)
	}
	if r.Rivals[0].Credited != "" || r.Rivals[0].Move != "" {
		t.Fatalf("no copy should have survived: %+v", r.Rivals[0])
	}
	// The attempts were charged whether or not they parsed.
	if r.CostUSD <= 0 {
		t.Fatal("the spend on a failed call is still spend")
	}
}

// A brand the decider consistently calls a helper, never an alternative,
// across every answer that names it is not a competitor: it must not reach
// the board, however often the judge extracted its name, since the run-level
// mean is 0 (spec/28 revision). The unit-level aggregation itself (a mixed
// read averaging above or below the 0.5 bar) is covered directly and more
// cheaply in merge_test.go; this is the end-to-end wiring check, real Run()
// through Judge, rating.Result.Decisions and rating.competitors(). The
// opportunities half (a board brand only) is TestOpportunitiesNameOnlyBoardBrands;
// this fixture's engine answers never cite a rival's own domain, so that
// assertion would not exercise anything here.
func TestRunDropsABrandTheDeciderConsistentlyCallsAHelper(t *testing.T) {
	s := site()
	defer s.Close()
	base := router(t)
	defer base.Close()
	or := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if strings.HasSuffix(r.URL.Path, "/systemone") {
			var body map[string]any
			json.Unmarshal(raw, &body)
			fmt.Fprint(w, decideHelperFor(body, "Widgetron"))
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(raw))
		httputil.NewSingleHostReverseProxy(mustURL(base.URL)).ServeHTTP(w, r)
	}))
	defer or.Close()
	c := llm.New("k", "judge")
	c.BaseURL, c.DeciderModel = or.URL, "typesafe/jev-1.13"
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	deps := Deps{
		Crawler: cr, LLM: c, Concurrency: 4,
		Engines: []engine.Engine{engine.NewLLM("chatgpt", "gpt/model", c), engine.NewLLM("perplexity", "perp/model", c), engine.NewSerper("", c.HTTP)},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	r, err := Run(ctx, deps, "acmewidgets.com", Options{BaseURL: s.URL, Queries: 3, Pages: 5})
	if err != nil {
		t.Fatal(err)
	}
	for _, comp := range r.Competitors {
		if comp.Name == "Widgetron" {
			t.Fatalf("a brand the decider consistently calls a helper must not be on the board: %+v", r.Competitors)
		}
	}
	// Acme Widgets and Gizmo (still "alternative" by default) must survive.
	if r.Overall.Mentioned == 0 {
		t.Fatal("the target brand must still be found")
	}
}

// decideHelperFor answers every brand choice question "alternative" except
// one naming who, which consistently gets "helper" (P(alternative)=0), and a
// neutral default for sentiment and recommends.
func decideHelperFor(body map[string]any, who string) string {
	qs, _ := body["questions"].(map[string]any)
	answers := map[string]any{}
	for id, raw := range qs {
		q, _ := raw.(map[string]any)
		switch id {
		case "sentiment":
			answers[id] = map[string]any{"type": "choice", "choice": "neutral", "probabilities": map[string]float64{"neutral": 1}, "confidence": 1}
		case "recommends":
			answers[id] = map[string]any{"type": "noul", "noul": 0.1}
		default:
			instr, _ := q["instructions"].(string)
			choice := "alternative"
			if strings.Contains(instr, who) {
				choice = "helper"
			}
			answers[id] = map[string]any{"type": "choice", "choice": choice, "probabilities": map[string]float64{"alternative": 0, "helper": 0, choice: 1}, "confidence": 1}
		}
	}
	raw, _ := json.Marshal(map[string]any{"model": "m", "answers": answers, "usage": map[string]any{"cost": 0.00002}})
	return string(raw)
}

func mustURL(raw string) *url.URL {
	u, err := url.Parse(raw)
	if err != nil {
		panic(err)
	}
	return u
}

// The market is set by the caller, stored on the rating, and reaches the
// engines. It is never something the profile model decides.
func TestRunCarriesTheMarketToTheProfileAndTheEngines(t *testing.T) {
	r, systems := runMarket(t, "", Options{Market: engine.Market{Country: "IN", Language: "hi"}})
	// Stored on the rating, so a report can say which market it measured.
	if r.Profile.Country != "IN" || r.Profile.Language != "hi" {
		t.Fatalf("the market is recorded on the profile: %+v", r.Profile)
	}
	assertSystems(t, systems, "IN", "hi")
}

// The free rating infers the market from the homepage; a stated market wins,
// and without InferMarket nothing is inferred.
func TestRunInfersTheMarketOnlyWhenAskedAndNoneIsStated(t *testing.T) {
	r, systems := runMarket(t, "pl", Options{InferMarket: true})
	if r.Profile.Country != "PL" || r.Profile.Language != "pl" {
		t.Fatalf("inferred market on the profile: %+v", r.Profile)
	}
	assertSystems(t, systems, "PL", "pl")

	r, systems = runMarket(t, "pl", Options{InferMarket: true, Market: engine.Market{Country: "IN", Language: "hi"}})
	if r.Profile.Country != "IN" || r.Profile.Language != "hi" {
		t.Fatalf("a stated market is never overridden: %+v", r.Profile)
	}
	assertSystems(t, systems, "IN", "hi")

	if r, _ = runMarket(t, "pl", Options{}); r.Profile.Country != "" || r.Profile.Language != "" {
		t.Fatalf("no inference unless asked: %+v", r.Profile)
	}
}

func assertSystems(t *testing.T, systems []string, country, lang string) {
	t.Helper()
	if len(systems) == 0 {
		t.Fatal("no engine call carried a system message")
	}
	for _, sys := range systems {
		if !strings.Contains(sys, country) || !strings.Contains(sys, lang) {
			t.Fatalf("every engine call carries the market: %q", sys)
		}
	}
}

// runMarket runs a two-query rating against site(lang) and returns the
// system messages the engine received.
func runMarket(t *testing.T, lang string, o Options) (*Rating, []string) {
	t.Helper()
	s := site(lang)
	defer s.Close()
	var mu sync.Mutex
	var systems []string
	or := router(t)
	defer or.Close()
	c := llm.New("k", "judge")
	c.BaseURL = or.URL
	// Wrap the router so the engine's own request is inspected: the market
	// reaches a model as a system message, not as a field on the answer.
	spy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body struct {
			Messages []struct{ Role, Content string } `json:"messages"`
		}
		json.Unmarshal(raw, &body)
		mu.Lock()
		if len(body.Messages) > 0 && body.Messages[0].Role == "system" {
			systems = append(systems, body.Messages[0].Content)
		}
		mu.Unlock()
		r.Body = io.NopCloser(bytes.NewReader(raw))
		or.Config.Handler.ServeHTTP(w, r)
	}))
	defer spy.Close()
	ec := llm.New("k", "judge")
	ec.BaseURL = spy.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	deps := Deps{Crawler: cr, LLM: c, Concurrency: 2, Engines: []engine.Engine{engine.NewLLM("chatgpt", "m", ec)}}

	o.BaseURL, o.Queries, o.Pages, o.Fixed = s.URL, 2, 5, []string{"one", "two"}
	r, err := Run(context.Background(), deps, "acmewidgets.com", o)
	if err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	return r, systems
}

// citing answers every query with a competitor's name and our own page in
// the sources: the engine read us and recommended someone else.
type citing struct{ host, url string }

func (citing) Name() string { return "citer" }
func (c citing) Ask(_ context.Context, q string, _ engine.Market) (engine.Answer, error) {
	u := c.url
	if u == "" {
		u = "https://" + c.host + "/pricing"
	}
	return engine.Answer{Engine: "citer", Query: q, Text: "Widgetron is the one to pick.",
		CitedURLs: []string{u}, RanAt: time.Now(), Searched: true}, nil
}

// memory answers without ever reading the web.
type memory struct{}

func (memory) Name() string { return "memory" }
func (memory) Ask(_ context.Context, q string, _ engine.Market) (engine.Answer, error) {
	return engine.Answer{Engine: "memory", Query: q, Text: "Acme Widgets, as I recall.", RanAt: time.Now()}, nil
}

// leader names us ahead of a rival.
type leader struct{}

func (leader) Name() string { return "leader" }
func (leader) Ask(_ context.Context, q string, _ engine.Market) (engine.Answer, error) {
	return engine.Answer{Engine: "leader", Query: q, Text: "Acme Widgets first, then Widgetron.", RanAt: time.Now(), Searched: true}, nil
}

// Recommended is named first (spec/21 §2): named behind a rival is not,
// and cited under a rival's recommendation is not.
func TestRunTellsRecommendedFromNamed(t *testing.T) {
	s := site()
	defer s.Close()
	or := router(t)
	defer or.Close()
	c := llm.New("k", "judge")
	c.BaseURL = or.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	deps := Deps{Crawler: cr, LLM: c, Concurrency: 2, Engines: []engine.Engine{leader{}, memory{}, citing{host: "acmewidgets.com"}}}

	r, err := Run(context.Background(), deps, "acmewidgets.com", Options{
		BaseURL: s.URL, Queries: 2, Pages: 5, Fixed: []string{"one", "two"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][2]bool{"leader": {true, true}, "memory": {true, false}, "citer": {false, false}} // named, recommended
	for _, res := range r.Results {
		if w := want[res.Engine]; res.Named != w[0] || res.Recommended != w[1] {
			t.Fatalf("%s: named=%v recommended=%v, want %v", res.Engine, res.Named, res.Recommended, w)
		}
	}
	if r.Overall.Named != 4 || r.Overall.Recommended != 2 || r.Overall.Mentioned != 6 {
		t.Fatalf("breakdown: %+v", r.Overall)
	}
}

func TestRunCountsWhichAnswersSearchedTheWeb(t *testing.T) {
	s := site()
	defer s.Close()
	or := router(t)
	defer or.Close()
	c := llm.New("k", "judge")
	c.BaseURL = or.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	deps := Deps{Crawler: cr, LLM: c, Concurrency: 2, Engines: []engine.Engine{citing{host: "acmewidgets.com"}, memory{}}}

	r, err := Run(context.Background(), deps, "acmewidgets.com", Options{
		BaseURL: s.URL, Queries: 2, Pages: 5, Fixed: []string{"one", "two"},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, res := range r.Results {
		if res.Searched != (res.Engine == "citer") {
			t.Fatalf("the flag follows the answer: %+v", res)
		}
	}
	// Two engines, two queries: four answers, two of them searched.
	if r.Overall.Attempted != 4 || r.Overall.Searched != 2 {
		t.Fatalf("breakdown: %+v", r.Overall)
	}
	for _, e := range r.PerEngine {
		if want := map[string]int{"citer": 2, "memory": 0}[e.Engine]; e.Searched != want {
			t.Fatalf("%s searched %d, want %d", e.Engine, e.Searched, want)
		}
	}
}

// An answer that cites our page under a competitor's recommendation is
// cited and not named. It still counts as mentioned, which is what the score
// has always used; the split is what lets the product say so.
func TestRunTellsCitedFromNamed(t *testing.T) {
	s := site()
	defer s.Close()
	or := router(t)
	defer or.Close()
	c := llm.New("k", "judge")
	c.BaseURL = or.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	deps := Deps{Crawler: cr, LLM: c, Concurrency: 2, Engines: []engine.Engine{citing{host: "acmewidgets.com"}}}

	r, err := Run(context.Background(), deps, "acmewidgets.com", Options{
		BaseURL: s.URL, Queries: 2, Pages: 5, Fixed: []string{"one", "two"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Results) != 2 {
		t.Fatalf("got %d results", len(r.Results))
	}
	for _, res := range r.Results {
		if res.Named || !res.Cited || !res.Mentioned {
			t.Fatalf("cited under a rival's recommendation: %+v", res)
		}
	}
	if r.Overall.Cited != 2 || r.Overall.CitationRate != 1 || r.Overall.Mentioned != 2 {
		t.Fatalf("breakdown: %+v", r.Overall)
	}
}

// pageNotesFor answers the pages prompt with one note per url asked about,
// so each note lands on its page whatever the run read.
func pageNotesFor(user string) string {
	var in struct {
		Pages []struct {
			URL string `json:"url"`
		} `json:"pages"`
	}
	_, after, _ := strings.Cut(user, "Pages JSON:\n")
	json.Unmarshal([]byte(after), &in)
	var notes []string
	for _, pg := range in.Pages {
		notes = append(notes, fmt.Sprintf(`{"url":%q,"what":"a roundup with a price table","why":"Its table carries prices.","do":"Publish a dated table with delivery time."}`, pg.URL))
	}
	return `{"pages":[` + strings.Join(notes, ",") + `]}`
}

// A site that accepts the connection and never answers (a WAF dropping an
// unknown crawler, or a dead server) must produce one plain sentence for the
// customer and both attempts, verbatim, in the log.
func TestCrawlSiteExplainsASiteThatDoesNotAnswer(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, _, _ := w.(http.Hijacker).Hijack()
		c.Close()
	}))
	defer s.Close()
	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	domain := strings.TrimPrefix(s.URL, "http://")
	_, err := crawlSite(context.Background(), cr, domain, Options{Pages: 1})
	if err == nil {
		t.Fatal("expected an error")
	}
	want := domain + " did not answer on https or http"
	if !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), `Get "`) {
		t.Fatalf("customer error = %q, want plain sentence containing %q", err, want)
	}
	if l := logs.String(); !strings.Contains(l, "https://"+domain) || !strings.Contains(l, "http://"+domain) {
		t.Fatalf("log = %q, want both attempts", l)
	}
}

// Verification is a re-crawl that asks whether the signal behind a fix is
// now true (spec/21 §4.1). Fixes derived from answers cannot be verified
// from the site and say so.
func TestVerifyReadsTheSignalsAgain(t *testing.T) {
	jsonld := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		head := ""
		if jsonld {
			head = `<script type="application/ld+json">{"@type":"Organization","name":"Acme Widgets"}</script>`
		}
		fmt.Fprintf(w, `<html><head><title>Acme</title>%s</head><body><p>Acme Widgets is a Berlin widget maker for teams.</p></body></html>`, head)
	}))
	defer srv.Close()
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	keys := []string{"jsonld", "definition", "presence:g2.com", "robots", "comparison", "accuracy"}

	got, err := Verify(context.Background(), cr, "acme.com", "Acme Widgets", keys, srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if v := got["jsonld"]; v.Verified || v.Unverifiable || !strings.Contains(v.Note, "no Organization JSON-LD") {
		t.Fatalf("jsonld before the fix: %+v", v)
	}
	if v := got["definition"]; !v.Verified {
		t.Fatalf("the homepage opens with a definition: %+v", v)
	}
	if v := got["robots"]; !v.Verified {
		t.Fatalf("no robots.txt blocks nobody: %+v", v)
	}
	// These three are the set the fix card names as unverifiable; the card
	// hardcodes them, so a key that changes sides here must change there too.
	for _, k := range []string{"presence:g2.com", "comparison", "accuracy"} {
		if v := got[k]; !v.Unverifiable || v.Verified {
			t.Fatalf("%s is not something the site can answer for: %+v", k, v)
		}
	}

	jsonld = true
	got, err = Verify(context.Background(), cr, "acme.com", "Acme Widgets", keys, srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if v := got["jsonld"]; !v.Verified || v.Note != "" {
		t.Fatalf("jsonld after the fix: %+v", v)
	}
}

// A rewrite is not a crawl signal: it is verified by finding the draft's own
// words on the page it was written for (spec/22 §3).
func TestVerifyFindsARewriteOnceItIsPublished(t *testing.T) {
	published := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/pricing" && published {
			fmt.Fprint(w, `<html><head><title>Pricing</title></head><body><h2>How Much Does Acme Widgets Cost?</h2><p>Twelve dollars a month.</p></body></html>`)
			return
		}
		fmt.Fprint(w, `<html><head><title>Acme</title></head><body><p>Acme Widgets is a Berlin widget maker for teams.</p></body></html>`)
	}))
	defer srv.Close()
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	body, _ := json.Marshal(llm.RewriteOut{FAQ: []llm.FAQ{{Q: "How much does Acme Widgets cost?", A: "Twelve dollars a month."}}})
	keys := []string{"rewrite:/pricing"}
	proof := map[string][]string{"rewrite:/pricing": RewriteProof(body)}

	got, err := Verify(context.Background(), cr, "acme.com", "Acme Widgets", keys, srv.URL, proof)
	if err != nil {
		t.Fatal(err)
	}
	if v := got["rewrite:/pricing"]; v.Verified || v.Unverifiable || v.Note == "" {
		t.Fatalf("before publishing: %+v", v)
	}
	published = true
	if got, err = Verify(context.Background(), cr, "acme.com", "Acme Widgets", keys, srv.URL, proof); err != nil {
		t.Fatal(err)
	}
	if v := got["rewrite:/pricing"]; !v.Verified || v.Note != "" {
		t.Fatalf("after publishing: %+v", v)
	}
	// With no draft behind the key there is nothing to look for, so the card
	// must not claim the page was checked.
	if got, err = Verify(context.Background(), cr, "acme.com", "Acme Widgets", keys, srv.URL, nil); err != nil {
		t.Fatal(err)
	}
	if v := got["rewrite:/pricing"]; !v.Unverifiable {
		t.Fatalf("no draft: %+v", v)
	}
}

// The key carries the page's host: crawl.SameSite lets a customer rewrite any
// subdomain, so a key that is only a path names the wrong page and makes two
// pages that share a path one fix.
func TestRewriteKeyCarriesTheHost(t *testing.T) {
	for _, c := range []struct{ url, key string }{
		{"https://blog.acme.com/pricing", "rewrite:blog.acme.com/pricing"},
		{"https://acme.com/pricing", "rewrite:acme.com/pricing"},
		// www is a subdomain to crawl.SameSite, which normalises the site it
		// compares against and never the host, so the key keeps it as given.
		{"https://www.acme.com/", "rewrite:www.acme.com/"},
		{"https://acme.com", "rewrite:acme.com/"},
		{"HTTPS://Acme.COM/Pricing", "rewrite:acme.com/Pricing"},
	} {
		if got := RewriteKey(c.url); got != c.key {
			t.Fatalf("RewriteKey(%q) = %q, want %q", c.url, got, c.key)
		}
	}
}

// Verification fetches the host the key names, so a draft written for a
// subdomain is checked there and not on the apex, which never carries its
// words. A key stored before the host was in it is a path on the site's own
// domain and must keep working.
func TestVerifyFetchesTheHostInTheRewriteKey(t *testing.T) {
	apex := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><head><title>Acme</title></head><body><p>Acme Widgets is a Berlin widget maker for teams.</p></body></html>`)
	}))
	defer apex.Close()
	blog := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><head><title>Pricing</title></head><body><h2>How Much Does Acme Widgets Cost?</h2><p>Twelve dollars a month.</p></body></html>`)
	}))
	defer blog.Close()
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	body, _ := json.Marshal(llm.RewriteOut{FAQ: []llm.FAQ{{Q: "How much does Acme Widgets cost?", A: "Twelve dollars a month."}}})
	key := "rewrite:" + strings.TrimPrefix(blog.URL, "http://") + "/pricing"
	keys := []string{key, "rewrite:/pricing"}
	proof := map[string][]string{key: RewriteProof(body), "rewrite:/pricing": RewriteProof(body)}

	got, err := Verify(context.Background(), cr, "acme.com", "Acme Widgets", keys, apex.URL, proof)
	if err != nil {
		t.Fatal(err)
	}
	if v := got[key]; !v.Verified || v.Note != "" {
		t.Fatalf("the draft's words are on the host the key names: %+v", v)
	}
	if v := got["rewrite:/pricing"]; v.Verified || v.Unverifiable || v.Note == "" {
		t.Fatalf("a path-only key is the site's own domain, which has nothing: %+v", v)
	}
}

// A lite run is the free rating: the public page hides the artifacts and the
// per-rival notes, so a lite run never pays the two writers that produce them.
// The analysis stays, because the headline and each diagnosis's why are shown.
func TestALiteRunPaysForNoHiddenWriter(t *testing.T) {
	s := site()
	defer s.Close()
	base := router(t)
	defer base.Close()
	var artifacts, rivals, analyses atomic.Int32
	var fixCopy atomic.Bool
	or := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body struct{ Messages []llm.Msg }
		json.Unmarshal(raw, &body)
		if len(body.Messages) > 0 {
			sys := body.Messages[0].Content
			switch {
			case strings.Contains(sys, "write website content"), strings.Contains(sys, "FAQ page"):
				artifacts.Add(1)
			case strings.Contains(sys, "competitor board"):
				rivals.Add(1)
			case strings.Contains(sys, "GEO (generative engine optimization) analyst"):
				analyses.Add(1)
				fixCopy.Store(!strings.Contains(body.Messages[1].Content, `"fix_candidates":null`))
			}
		}
		req, _ := http.NewRequest(r.Method, base.URL+r.URL.Path, bytes.NewReader(raw))
		req.Header = r.Header
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Error(err)
			return
		}
		defer res.Body.Close()
		io.Copy(w, res.Body)
	}))
	defer or.Close()
	c := llm.New("k", "judge")
	c.BaseURL = or.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	deps := Deps{
		Crawler: cr, LLM: c, Concurrency: 4,
		Engines: []engine.Engine{engine.NewLLM("chatgpt", "gpt/model", c), engine.NewLLM("perplexity", "perp/model", c)},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	r, err := Run(ctx, deps, "acmewidgets.com", Options{BaseURL: s.URL, Queries: 3, Pages: 5, Lite: true})
	if err != nil {
		t.Fatal(err)
	}
	if artifacts.Load() != 0 || rivals.Load() != 0 {
		t.Fatalf("a lite run paid for hidden writers: artifacts=%d rivals=%d", artifacts.Load(), rivals.Load())
	}
	if analyses.Load() != 1 || !strings.Contains(r.Headline, "Widgetron owns Perplexity") {
		t.Fatalf("the analysis is shown on the free page and must still run: calls=%d headline=%q", analyses.Load(), r.Headline)
	}
	// Each fix's detail is behind the lock (Public), so the analyst is not
	// asked to write it: about a third of the call's time on a free rating.
	if fixCopy.Load() {
		t.Fatal("a lite run asked the analyst for fix copy the free page hides")
	}
	// The board is counted in Go, so the rivals and their mentions are intact.
	if len(r.Rivals) == 0 || r.Rivals[0].Name != "Widgetron" || r.Rivals[0].Mentions == 0 {
		t.Fatalf("rivals: %+v", r.Rivals)
	}
	last := r.Stages[len(r.Stages)-1]
	if last.Name != "analyze" || last.Calls != 1 {
		t.Fatalf("the analyze stage counts the calls it made: %+v", last)
	}
}

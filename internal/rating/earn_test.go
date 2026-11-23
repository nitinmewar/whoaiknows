package rating

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"geo/internal/crawl"
	"geo/internal/engine"
	"geo/internal/llm"
)

// The per-host presence fixes picked hosts before the model labelled them,
// so a rival's site could be a fix (spec/42 §1).
func TestNoFixCandidateIsAPerHostPresenceFix(t *testing.T) {
	r1, m1 := fixture()
	r2, m2 := citedFixture()
	for _, fixes := range [][]Fix{fixCandidates(r1, m1), fixCandidates(r2, m2)} {
		for _, f := range fixes {
			if f.Category == "presence" || strings.HasPrefix(f.Key, "presence") {
				t.Fatalf("fixCandidates built a presence fix: %+v", f)
			}
		}
	}
	r1.Fixes = fixCandidates(r1, m1)
	for _, c := range analysisInput(r1, m1).FixCandidates {
		if c.Category == "presence" {
			t.Fatalf("the writer was handed a presence candidate: %+v", c)
		}
	}
}

func TestTheEarnFixCountsEachAnswerOnce(t *testing.T) {
	// fixture: four answers leave us out. Answer 3 cites two missing pages.
	r, m := fixture()
	r.Opportunities = opportunities(r, m)
	f, ok := earnFix(r)
	if !ok {
		t.Fatal("missing pages exist, so the earn fix must too")
	}
	if f.Key != "presence" || f.Category != "presence" || f.Bucket != "earn" || f.Effort != "L" {
		t.Fatalf("identity: %+v", f)
	}
	if f.Converts != 4 || len(f.Queries) != 3 || f.EstGain == 0 {
		t.Fatalf("four answers, counted once each: %+v", f)
	}
	if !slices.Equal(f.Sources, []string{"reviews.example", "reddit.com"}) {
		t.Fatalf("sources are the top pages' hosts in rank order: %v", f.Sources)
	}
	want := "Engines read 4 pages that do not name you on 4 of 6 answers. The most read is reviews.example (2 answers). Most-cited pages lists every one with a draft pitch."
	if f.Title != "Get onto the pages engines read for your questions" || f.Detail != want {
		t.Fatalf("copy:\n%q\n%q", f.Title, f.Detail)
	}
	r.Opportunities[0].Advertise = "https://reviews.example/advertise"
	if f, _ := earnFix(r); !strings.HasSuffix(f.Detail, " reviews.example has an advertising page.") {
		t.Fatalf("the advertise line: %q", f.Detail)
	}

	// An answer that names us takes the page it cites off the missing list,
	// so the unnamed answer citing only that page no longer counts either.
	r, m = citedFixture()
	r.Opportunities = opportunities(r, m)
	if f, _ := earnFix(r); f.Converts != 2 {
		t.Fatalf("the answer that cites us is not counted: %+v", f)
	}
}

func TestNoEarnFixWithoutMissingPages(t *testing.T) {
	r, m := fixture()
	// Every unnamed answer cites a homepage, a reference page or a rival.
	for i := 2; i < len(r.Answers); i++ {
		r.Answers[i].CitedURLs = []string{"https://reviews.example/", "https://docs.example/docs/widgets", "https://widgetron.com/pricing"}
	}
	r.Opportunities = opportunities(r, m)
	if len(r.Opportunities) == 0 {
		t.Fatal("the pages are ranked, just not missing")
	}
	if f, ok := earnFix(r); ok {
		t.Fatalf("no page a person can get onto, no fix: %+v", f)
	}
}

// byQuery cites one page for the question "one" and another for the rest,
// so one test can put a rival's page and an ordinary page under different
// answers.
type byQuery struct{ one, rest string }

func (byQuery) Name() string { return "citer" }
func (b byQuery) Ask(_ context.Context, q string, _ engine.Market) (engine.Answer, error) {
	u := b.rest
	if q == "one" {
		u = b.one
	}
	return engine.Answer{Engine: "citer", Query: q, Text: "Widgetron is the one to pick.",
		CitedURLs: []string{u}, RanAt: time.Now(), Searched: true}, nil
}

// The earn fix is built after the model labels hosts, so a host the model
// calls a competitor never counts, whatever its name (spec/42 §1).
func TestTheEarnFixReadsTheModelsRivalLabel(t *testing.T) {
	s := site()
	defer s.Close()
	base := router(t)
	defer base.Close()
	var presence atomic.Bool
	or := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body struct{ Messages []llm.Msg }
		json.Unmarshal(raw, &body)
		if len(body.Messages) > 1 && strings.Contains(body.Messages[0].Content, "GEO (generative engine optimization) analyst") {
			presence.Store(strings.Contains(body.Messages[1].Content, `"presence"`))
			content := `{"headline":"h","diagnoses":[],"fixes":[],"sources":[{"host":"shopco.example","type":"competitor","action":""}]}`
			io.WriteString(w, `{"choices":[{"message":{"content":`+strconvQuote(content)+`}}],"usage":{"cost":0.01}}`)
			return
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
	deps := Deps{Crawler: cr, LLM: c, Concurrency: 2, Engines: []engine.Engine{byQuery{
		one: "https://shopco.example/best-widgets", rest: "https://blog.example/top-widgets",
	}}}
	r, err := Run(context.Background(), deps, "acmewidgets.com", Options{BaseURL: s.URL, Queries: 2, Pages: 5, Fixed: []string{"one", "two"}})
	if err != nil {
		t.Fatal(err)
	}
	if presence.Load() {
		t.Fatal("the analysis input carried a presence candidate")
	}
	f, ok := byKey(r.Fixes, "presence")
	if !ok || f.Converts != 1 || !slices.Equal(f.Queries, []string{"two"}) || !slices.Equal(f.Sources, []string{"blog.example"}) {
		t.Fatalf("only the answer citing a non-rival page counts: %+v", r.Fixes)
	}
	for i, x := range r.Fixes {
		if x.ID != i+1 {
			t.Fatalf("ids run in the final order: %+v", r.Fixes)
		}
	}
}

func strconvQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// One page reads as one page, and one answer as one answer.
func TestTheEarnFixCountsInTheSingular(t *testing.T) {
	r, m := fixture()
	r.Opportunities = opportunities(r, m)
	r.Opportunities = r.Opportunities[:1]
	r.Opportunities[0].Answers = 1
	f, ok := earnFix(r)
	if !ok {
		t.Fatal("one missing page is still an earn fix")
	}
	if !strings.HasPrefix(f.Detail, "Engines read 1 page that does not name you on ") || !strings.Contains(f.Detail, "(1 answer).") {
		t.Fatalf("singular copy: %q", f.Detail)
	}
}

package rating

import (
	"strings"
	"testing"
)

func raceOn(rs []Race, q string) (Race, bool) {
	for _, x := range rs {
		if x.Query == q {
			return x, true
		}
	}
	return Race{}, false
}

// A race is one prompt: who the engines named most there, against us.
func TestRacesSplitLosingFromWinning(t *testing.T) {
	r, m := fixture()
	// gemini names us on "acme widgets vs widgetron" too: 2 against Widgetron's 2.
	r.Results[4].Named, r.Results[4].Mentioned, r.Results[4].Position = true, true, 2
	r.Results[4].Brands = []string{"Widgetron", "Acme Widgets"}
	// "cheap widgets" is a tie, Gizmo on chatgpt and Widgetron on gemini.
	r.Results[5].Brands = []string{"Widgetron"}
	// A prompt both engines answered and nobody was named on.
	r.Queries = append(r.Queries, "widget glue")
	r.Results = append(r.Results, Result{Engine: "chatgpt", Query: "widget glue", Named: false}, Result{Engine: "gemini", Query: "widget glue", Missing: true})
	r.ShareOfVoice = shareOfVoice(r, m, nil)
	r.Rivals = rivals(r, nil)
	if r.Rivals[0].Name != "Widgetron" {
		t.Fatalf("board order: %+v", r.Rivals)
	}
	rs := Races(r)

	lose, _ := raceOn(rs, "best widgets for teams")
	if lose != (Race{Query: "best widgets for teams", You: 1, Leader: "Widgetron", Them: 2, Engines: 2}) {
		t.Fatalf("losing: %+v", lose)
	}
	if !lose.Losing() || lose.Winning() {
		t.Fatalf("a lead of 1 is a loss: %+v", lose)
	}
	win, _ := raceOn(rs, "acme widgets vs widgetron")
	if win.You != 2 || win.Them != 2 || !win.Winning() || win.Losing() {
		t.Fatalf("a tie with us named is a win: %+v", win)
	}
	tie, _ := raceOn(rs, "cheap widgets")
	if tie.Leader != "Widgetron" || tie.Them != 1 {
		t.Fatalf("a tie for leader goes to the rival higher on the board: %+v", tie)
	}
	glue, ok := raceOn(rs, "widget glue")
	if !ok || glue.Engines != 1 || glue.Losing() || glue.Winning() {
		t.Fatalf("nobody named is in neither list: %+v %v", glue, ok)
	}

	// Losing first by lead, then winning; the order is the page's order.
	var order []string
	for _, x := range rs {
		order = append(order, x.Query)
	}
	want := []string{"best widgets for teams", "cheap widgets", "acme widgets vs widgetron", "widget glue"}
	for i := range want {
		if i >= len(order) || order[i] != want[i] {
			t.Fatalf("order: %v", order)
		}
	}
}

// You is the board's own count, so the card and the grid never disagree.
func TestRacesCountUsTheWayTheBoardDoes(t *testing.T) {
	r, m := fixture()
	r.Results[3].Missing, r.Results[3].Mentioned = true, true // a missing row never counts
	r.ShareOfVoice = shareOfVoice(r, m, nil)
	r.Rivals = rivals(r, nil)
	for _, x := range Races(r) {
		n := 0
		for _, res := range r.Results {
			if res.Query == x.Query && !res.Missing && res.Mentioned {
				n++
			}
		}
		if x.You != n {
			t.Fatalf("%s: race says %d, board says %d", x.Query, x.You, n)
		}
	}
}

func TestRaceOrderWithinEachList(t *testing.T) {
	lose := []Race{{Query: "b", You: 0, Them: 2}, {Query: "a", You: 1, Them: 3}, {Query: "c", You: 0, Them: 3}}
	got := sortRaces(append(lose, Race{Query: "w2", You: 1}, Race{Query: "w1", You: 3, Them: 3}))
	want := "c a b w1 w2"
	s := ""
	for i, x := range got {
		if i > 0 {
			s += " "
		}
		s += x.Query
	}
	if s != want {
		t.Fatalf("order: %s, want %s", s, want)
	}
}

// Quotes are what the engines said about a rival, in their own words: at most
// three, one per prompt, and the answers that skipped us first.
func TestQuotesPreferTheAnswersThatSkipUs(t *testing.T) {
	r, m := fixture()
	for i := range r.Answers {
		r.Answers[i].Text = "On " + r.Answers[i].Query + ", widgetron is the pick for most teams."
	}
	// A fourth prompt where only gemini answered and named Widgetron.
	r.Queries = append(r.Queries, "widget glue")
	r.Answers = append(r.Answers, r.Answers[4])
	r.Answers[6].Query, r.Answers[6].Text = "widget glue", "Widgetron sells glue too."
	r.Results = append(r.Results, Result{Engine: "gemini", Query: "widget glue", Brands: []string{"Widgetron"}})
	r.ShareOfVoice = shareOfVoice(r, m, nil)
	r.Rivals = rivals(r, nil)
	Quotes(r)

	w := rivalNamed(r.Rivals, "Widgetron")
	if len(w.Quotes) != 3 {
		t.Fatalf("at most 3: %+v", w.Quotes)
	}
	seen := map[string]bool{}
	for _, q := range w.Quotes {
		if seen[q.Query] {
			t.Fatalf("one per prompt: %+v", w.Quotes)
		}
		seen[q.Query] = true
		if !strings.Contains(strings.ToLower(q.Text), "widgetron") {
			t.Fatalf("a quote names its rival: %q", q.Text)
		}
		if len([]rune(q.Text)) > 300 {
			t.Fatalf("capped: %d runes", len([]rune(q.Text)))
		}
	}
	// gemini skipped us on both of the first two prompts; the glue answer did
	// too. chatgpt named us on both, so it comes in only if room is left.
	for _, q := range w.Quotes {
		if q.Engine != "gemini" {
			t.Fatalf("answers without us come first: %+v", w.Quotes)
		}
	}
	if w.Quotes[0].Query != "best widgets for teams" || w.Quotes[2].Query != "widget glue" {
		t.Fatalf("result order within the group: %+v", w.Quotes)
	}
}

// An answer that names the rival only in its brand list, never in its text,
// has nothing to quote, and excerpt's fallback to the opening is no quote.
func TestQuotesNeedTheRivalInTheText(t *testing.T) {
	r, m := fixture()
	for i := range r.Answers {
		r.Answers[i].Text = "A long answer about widgets that names nobody in particular."
	}
	r.Answers[3].Text = "WIDGETRON leads here."
	r.ShareOfVoice = shareOfVoice(r, m, nil)
	r.Rivals = rivals(r, nil)
	Quotes(r)
	if g := rivalNamed(r.Rivals, "Gizmo"); g.Quotes != nil {
		t.Fatalf("named in no answer text, no quote: %+v", g.Quotes)
	}
	w := rivalNamed(r.Rivals, "Widgetron")
	if len(w.Quotes) != 1 || w.Quotes[0].Text != "WIDGETRON leads here." || w.Quotes[0].Engine != "gemini" {
		t.Fatalf("one quote, case-insensitive: %+v", w.Quotes)
	}
}

// The rival page says how often their own site was cited; which source is
// their own is the same host rule MarkRivals uses, never a second copy.
func TestMarkRivalsFlagsEachRivalsOwnSite(t *testing.T) {
	r := &Rating{Rivals: []Rival{{Name: "Widgetron", Sources: []RivalSource{{Host: "reviews.example", Count: 2}, {Host: "widgetron.com", Count: 1}}}}}
	MarkRivals(r)
	s := r.Rivals[0].Sources
	if s[0].Own || !s[1].Own {
		t.Fatalf("own site: %+v", s)
	}
}

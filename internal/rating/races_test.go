package rating

import "testing"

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

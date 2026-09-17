package score

import "testing"

func TestCompute(t *testing.T) {
	rs := []Result{
		{Mentioned: true, Position: 1, Accuracy: "ok"},
		{Mentioned: true, Position: 3, Accuracy: "partial"},
		{Mentioned: false},
		{Missing: true},
	}
	sig := Signals{JSONLD: true, EntityPage: true, AICrawlersAllowed: true, ServerRendered: true, Definition: true, QuestionHeadings: true, CitableBlock: true}
	s := Compute(rs, sig)
	// mr = 2/3, pos = (1+0.5)/2 = 0.75, acc = (1+0.5)/2 = 0.75, sig = 15/15 = 1
	// 100*(0.5*0.6667 + 0.2*0.75 + 0.15*0.75 + 0.15*1) = 33.33+15+11.25+15 = 74.58
	if s.Score != 75 {
		t.Fatalf("score got %d want 75", s.Score)
	}
	if s.Unreliable {
		t.Fatal("3 of 4 attempted should be reliable")
	}
}

func TestSignalWeights(t *testing.T) {
	var total float64
	for _, w := range SignalWeights {
		total += w.Weight
	}
	if total != 15 {
		t.Fatalf("weights must sum to 15, got %v", total)
	}
	if (Signals{LLMsTxt: true}).Fraction() != 0 {
		t.Fatal("llms.txt must carry no weight")
	}
	if f := (Signals{AICrawlersAllowed: true, ServerRendered: true}).Fraction(); f != 6.0/15 {
		t.Fatalf("crawlers+rendered = 6/15, got %v", f)
	}
	all := Signals{JSONLD: true, LLMsTxt: true, EntityPage: true, AICrawlersAllowed: true, ServerRendered: true, Definition: true, QuestionHeadings: true, CitableBlock: true}
	if all.Fraction() != 1 {
		t.Fatalf("all signals = 1, got %v", all.Fraction())
	}
}

func TestNoMentions(t *testing.T) {
	s := Compute([]Result{{}, {}}, Signals{})
	if s.Score != 0 || s.Unreliable {
		t.Fatalf("got %+v", s)
	}
}

func TestUnreliable(t *testing.T) {
	s := Compute([]Result{{Missing: true}, {Missing: true}, {Mentioned: true, Position: 1, Accuracy: "ok"}}, Signals{})
	if !s.Unreliable {
		t.Fatal("2 of 3 missing must be unreliable")
	}
	s = Compute(nil, Signals{})
	if !s.Unreliable {
		t.Fatal("empty must be unreliable")
	}
}

// Citation is counted beside mention, never inside the score: the formula is
// unchanged by this field, which a test pins so a later edit cannot slip it
// into the weights unnoticed.
func TestCitedIsCountedBesideTheScoreNotInsideIt(t *testing.T) {
	rs := []Result{
		{Mentioned: true, Cited: true, Position: 1, Accuracy: "ok"},
		{Mentioned: true, Cited: false, Position: 2, Accuracy: "ok"},
		{Mentioned: true, Cited: true, Position: 1, Accuracy: "ok"},
		{Mentioned: false},
		{Missing: true, Cited: true}, // a missing answer counts for nothing
	}
	b := Compute(rs, Signals{})
	if b.Attempted != 4 || b.Mentioned != 3 || b.Cited != 2 {
		t.Fatalf("counts: %+v", b)
	}
	if b.CitationRate != 0.5 {
		t.Fatalf("citation rate is cited over attempted: %v", b.CitationRate)
	}
	// Same inputs with every Cited flipped give the same score.
	for i := range rs {
		rs[i].Cited = !rs[i].Cited
	}
	if got := Compute(rs, Signals{}); got.Score != b.Score {
		t.Fatalf("Cited must not move the score: %d vs %d", got.Score, b.Score)
	}
}

// Recommended is named first: it is the number the verdict line leads with,
// and like Cited it sits beside the score, never inside it (spec/21).
func TestRecommendedIsCountedBesideTheScoreNotInsideIt(t *testing.T) {
	rs := []Result{
		{Mentioned: true, Named: true, Recommended: true, Position: 1, Accuracy: "ok"},
		{Mentioned: true, Named: true, Position: 2, Accuracy: "ok"},
		{Mentioned: true, Cited: true, Position: 3, Accuracy: "ok"}, // cited only: named by nobody
		{Mentioned: false},
		{Missing: true, Recommended: true},
	}
	b := Compute(rs, Signals{})
	if b.Attempted != 4 || b.Named != 2 || b.Recommended != 1 {
		t.Fatalf("counts: %+v", b)
	}
	if b.RecommendedRate != 0.25 {
		t.Fatalf("recommended rate is recommended over attempted: %v", b.RecommendedRate)
	}
	for i := range rs {
		rs[i].Recommended = !rs[i].Recommended
	}
	if got := Compute(rs, Signals{}); got.Score != b.Score {
		t.Fatalf("Recommended must not move the score: %d vs %d", got.Score, b.Score)
	}
}

func TestSearchedIsCountedNotScored(t *testing.T) {
	rs := []Result{
		{Mentioned: true, Searched: true, Position: 1, Accuracy: "ok"},
		{Mentioned: false, Searched: true},
		{Mentioned: false, Searched: false},
		{Missing: true, Searched: true},
	}
	b := Compute(rs, Signals{})
	if b.Attempted != 3 || b.Searched != 2 {
		t.Fatalf("a missing answer does not count as searched: %+v", b)
	}
	for i := range rs {
		rs[i].Searched = !rs[i].Searched
	}
	if got := Compute(rs, Signals{}); got.Score != b.Score {
		t.Fatalf("Searched must not move the score: %d vs %d", got.Score, b.Score)
	}
}

// ExternalShare is how much of what the engines cite is somebody else's page.
// Like Cited it is counted beside the score and never inside it (spec/22 §4.1).
func TestExternalShareIsCountedBesideTheScoreNotInsideIt(t *testing.T) {
	rs := []Result{
		{Mentioned: true, Position: 1, Accuracy: "ok", Citations: 2, OwnCitations: 1},
		{Mentioned: false, Citations: 2},
		{Mentioned: false, Citations: 1},
		{Missing: true, Citations: 9}, // a missing answer cited nothing we can count
	}
	b := Compute(rs, Signals{})
	if b.ExternalShare != 0.8 {
		t.Fatalf("4 of 5 cited pages are not ours: %v", b.ExternalShare)
	}
	// Same inputs with every citation host flipped give the same score.
	for i := range rs {
		rs[i].OwnCitations = rs[i].Citations - rs[i].OwnCitations
	}
	got := Compute(rs, Signals{})
	if got.Score != b.Score {
		t.Fatalf("ExternalShare must not move the score: %d vs %d", got.Score, b.Score)
	}
	if got.ExternalShare != 0.2 {
		t.Fatalf("flipped share: %v", got.ExternalShare)
	}
	if Compute([]Result{{Mentioned: true, Position: 1, Accuracy: "ok"}}, Signals{}).ExternalShare != 0 {
		t.Fatal("no citations, no share")
	}
}

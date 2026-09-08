package score

import "testing"

func TestCompute(t *testing.T) {
	rs := []Result{
		{Mentioned: true, Position: 1, Accuracy: "ok"},
		{Mentioned: true, Position: 3, Accuracy: "partial"},
		{Mentioned: false},
		{Missing: true},
	}
	sig := Signals{JSONLD: true, LLMsTxt: false, EntityPage: true, AICrawlersAllowed: true}
	s := Compute(rs, sig)
	// mr = 2/3, pos = (1+0.5)/2 = 0.75, acc = (1+0.5)/2 = 0.75, sig = 0.75
	// 100*(0.5*0.6667 + 0.2*0.75 + 0.15*0.75 + 0.15*0.75) = 33.33+15+11.25+11.25 = 70.83
	if s.Score != 71 {
		t.Fatalf("score got %d want 71", s.Score)
	}
	if s.Unreliable {
		t.Fatal("3 of 4 attempted should be reliable")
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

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

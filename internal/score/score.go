// Package score implements the PRD score formula.
package score

import "math"

type Result struct {
	Missing   bool // engine call failed; excluded from all ratios
	Mentioned bool
	Position  int    // 1-based, only when Mentioned
	Accuracy  string // ok|partial|wrong, only when Mentioned
}

// Signals are the AI-readability checks from the crawl. Fraction still
// averages the original four; weighting lands with the score change.
type Signals struct {
	JSONLD, LLMsTxt, EntityPage, AICrawlersAllowed bool
	ServerRendered                                 bool // homepage text readable without JavaScript
	Definition                                     bool // "Brand is ..." within the first 60 words
	QuestionHeadings                               bool // an H2/H3 shaped like a buyer question
	CitableBlock                                   bool // a self-contained paragraph of 100 to 170 words
}

func (s Signals) Fraction() float64 {
	n := 0.0
	for _, b := range []bool{s.JSONLD, s.LLMsTxt, s.EntityPage, s.AICrawlersAllowed} {
		if b {
			n++
		}
	}
	return n / 4
}

type Breakdown struct {
	Score                                    int
	MentionRate, Position, Accuracy, Signals float64
	Attempted, Mentioned                     int
	Unreliable                               bool // under half of engine calls succeeded
}

func Compute(rs []Result, sig Signals) Breakdown {
	var b Breakdown
	var posSum, accSum float64
	for _, r := range rs {
		if r.Missing {
			continue
		}
		b.Attempted++
		if !r.Mentioned {
			continue
		}
		b.Mentioned++
		posSum += posWeight(r.Position)
		accSum += accWeight(r.Accuracy)
	}
	b.Unreliable = len(rs) == 0 || b.Attempted*2 < len(rs)
	if b.Attempted > 0 {
		b.MentionRate = float64(b.Mentioned) / float64(b.Attempted)
	}
	if b.Mentioned > 0 {
		b.Position = posSum / float64(b.Mentioned)
		b.Accuracy = accSum / float64(b.Mentioned)
	}
	b.Signals = sig.Fraction()
	b.Score = int(math.Round(100 * (0.50*b.MentionRate + 0.20*b.Position + 0.15*b.Accuracy + 0.15*b.Signals)))
	return b
}

func posWeight(p int) float64 {
	switch p {
	case 1:
		return 1
	case 2:
		return 0.75
	case 3:
		return 0.5
	}
	return 0.25
}

func accWeight(a string) float64 {
	switch a {
	case "ok":
		return 1
	case "partial":
		return 0.5
	}
	return 0
}

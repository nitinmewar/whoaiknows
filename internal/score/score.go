// Package score implements the PRD score formula.
package score

import "math"

type Result struct {
	Missing     bool // engine call failed; excluded from all ratios
	Mentioned   bool
	Named       bool   // an alias appears in the answer text; counted, not scored
	Recommended bool   // named first: no other brand before us; counted, not scored
	Cited       bool   // our own domain among the cited sources; counted, not scored
	Searched    bool   // the engine read the web for this answer; counted, not scored
	Position    int    // 1-based, only when Mentioned
	Accuracy    string // ok|partial|wrong, only when Mentioned
	// Citations is how many sources this answer cited and OwnCitations how
	// many of those are on our domain. Counted, not scored.
	Citations, OwnCitations int
}

// Signals are the AI-readability checks from the crawl, weighted by the
// evidence in spec/03-signals.md. llms.txt is reported but carries no weight:
// Google states Search ignores it and no major engine consumes it.
type Signals struct {
	JSONLD, LLMsTxt, EntityPage, AICrawlersAllowed bool
	ServerRendered                                 bool // homepage text readable without JavaScript
	Definition                                     bool // "Brand is ..." within the first 60 words
	QuestionHeadings                               bool // an H2/H3 shaped like a buyer question
	CitableBlock                                   bool // a self-contained paragraph of 100 to 170 words
}

// SignalWeights sum to 15, matching the 15% the signals carry in the score.
var SignalWeights = []struct {
	Key    string
	Weight float64
}{
	{"AICrawlersAllowed", 3}, {"ServerRendered", 3},
	{"Definition", 2}, {"EntityPage", 2}, {"JSONLD", 2},
	{"QuestionHeadings", 1.5}, {"CitableBlock", 1.5},
	{"LLMsTxt", 0},
}

func (s Signals) get(key string) bool {
	switch key {
	case "AICrawlersAllowed":
		return s.AICrawlersAllowed
	case "ServerRendered":
		return s.ServerRendered
	case "Definition":
		return s.Definition
	case "EntityPage":
		return s.EntityPage
	case "JSONLD":
		return s.JSONLD
	case "QuestionHeadings":
		return s.QuestionHeadings
	case "CitableBlock":
		return s.CitableBlock
	case "LLMsTxt":
		return s.LLMsTxt
	}
	return false
}

// Fraction is the weighted share of signals present, 0 to 1.
func (s Signals) Fraction() float64 {
	var got, total float64
	for _, w := range SignalWeights {
		total += w.Weight
		if s.get(w.Key) {
			got += w.Weight
		}
	}
	return got / total
}

type Breakdown struct {
	Score                                    int
	MentionRate, Position, Accuracy, Signals float64
	Attempted, Mentioned                     int
	// Named, Recommended and Cited sit beside the score and are not inputs to
	// it: the score counts every answer that mentions us; the verdict line
	// counts the ones that name us first. See spec/15 and spec/21.
	Named           int
	Recommended     int
	RecommendedRate float64
	Cited           int
	CitationRate    float64
	// ExternalShare is the share of everything the engines cited that is not
	// ours. It is the size of the opportunity list, not an input to the score
	// (spec/22 4.1).
	ExternalShare float64
	// Searched is how many attempted answers read the web. The rest came from
	// the model's memory and say nothing about visibility today.
	Searched   int
	Unreliable bool // under half of engine calls succeeded
}

func Compute(rs []Result, sig Signals) Breakdown {
	var b Breakdown
	var posSum, accSum float64
	var urls, ownURLs int
	for _, r := range rs {
		if r.Missing {
			continue
		}
		b.Attempted++
		if r.Named {
			b.Named++
		}
		if r.Recommended {
			b.Recommended++
		}
		if r.Cited {
			b.Cited++
		}
		if r.Searched {
			b.Searched++
		}
		urls, ownURLs = urls+r.Citations, ownURLs+r.OwnCitations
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
		b.CitationRate = float64(b.Cited) / float64(b.Attempted)
		b.RecommendedRate = float64(b.Recommended) / float64(b.Attempted)
	}
	if urls > 0 {
		b.ExternalShare = float64(urls-ownURLs) / float64(urls)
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

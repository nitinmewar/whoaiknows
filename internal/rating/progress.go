package rating

import (
	"geo/internal/engine"
	"geo/internal/score"
)

// Progress is what a pending rating can show while the pipeline runs: the
// stage it is in and everything already learned. Every field is real; the
// page never invents movement. Nothing here is paid detail: names, queries
// and booleans, never answer text.
type Progress struct {
	Stage   string         `json:"stage"` // crawl|profile|queries|engines|recognize|judge|pages|analyze|retry
	Attempt int            `json:"attempt,omitempty"`
	Pages   int            `json:"pages,omitempty"`
	Signals *score.Signals `json:"signals,omitempty"`
	Name    string         `json:"name,omitempty"`
	What    string         `json:"what,omitempty"`
	Queries []string       `json:"queries,omitempty"`
	Engines []string       `json:"engines,omitempty"`
	Answers []Cell         `json:"answers,omitempty"`
	// Recognition is the branded check landing per engine; Mentioned here
	// means the engine cited the business's own site.
	Recognition []Cell `json:"recognition,omitempty"`
}

// Cell is one engine's answer to one query, as far as the live grid needs it.
type Cell struct {
	Engine    string `json:"engine"`
	Query     string `json:"query"`
	Mentioned bool   `json:"mentioned"`
	Missing   bool   `json:"missing"`
}

func engineNames(es []engine.Engine) []string {
	out := make([]string, len(es))
	for i, e := range es {
		out[i] = e.Name()
	}
	return out
}

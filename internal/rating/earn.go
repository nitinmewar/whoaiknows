package rating

import (
	"fmt"
	"slices"

	"geo/internal/score"
)

// MissingFromUs is the "Missing from you" view (spec/41 §4): pages no answer
// named us beside, without homepages and reference pages, which nobody adds
// a vendor to.
func MissingFromUs(os []Opportunity) []Opportunity {
	var out []Opportunity
	for _, o := range os {
		if o.WithUs == 0 && o.Kind != "homepage" && o.Kind != "reference" {
			out = append(out, o)
		}
	}
	return out
}

// earnFix is the one earn fix, built from the ranking (spec/42 §1). It reads
// r.Opportunities, so it runs after the rival labels and never reaches the
// writer: its copy is Go's alone.
func earnFix(r *Rating) (Fix, bool) {
	pages := MissingFromUs(r.Opportunities)
	if len(pages) == 0 {
		return Fix{}, false
	}
	missing := map[string]bool{}
	var sources []string
	for i, o := range pages {
		missing[o.URL] = true
		if i < 3 && !slices.Contains(sources, o.Host) {
			sources = append(sources, o.Host)
		}
	}
	var idx []int
	for i, a := range r.Answers {
		if i >= len(r.Results) || r.Results[i].Missing || r.Results[i].Mentioned {
			continue
		}
		for _, u := range a.CitedURLs {
			if missing[u] {
				idx = append(idx, i) // once per answer, however many it cites
				break
			}
		}
	}
	top := pages[0]
	read := fmt.Sprintf("%d pages that do not", len(pages))
	if len(pages) == 1 {
		read = "1 page that does not"
	}
	cites := fmt.Sprintf("%d answers", top.Answers)
	if top.Answers == 1 {
		cites = "1 answer"
	}
	detail := fmt.Sprintf("Engines read %s name you on %d of %d answers. The most read is %s (%s). Most-cited pages lists every one with a draft pitch.",
		read, len(idx), r.Overall.Attempted, top.Host, cites)
	if top.Advertise != "" {
		detail += " " + top.Host + " has an advertising page."
	}
	k, _ := kindOf("presence")
	return Fix{Key: "presence", Category: "presence", Title: "Get onto the pages engines read for your questions",
		Detail: detail, Queries: queriesOf(r, idx), Sources: sources, Converts: len(idx), Effort: k.Effort, Bucket: k.Bucket,
		EstGain: r.gain(func(rs []score.Result, _ *score.Signals) { flip(rs, idx) })}, true
}

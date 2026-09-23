package rating

import "time"

// FixState is how a fix's target prompts stood at one moment: the baseline is
// this at the moment the customer said the work was done, and "now" is the
// same numbers from the newest run. The difference is the only proof the
// product can offer that the work paid off (spec/26 §4.4).
//
// It lives beside Fix rather than in the API because two callers need the
// same numbers out of the same rating: the dashboard's "Did my last change
// work" rows and the Monday brief's second block. Derived twice, the mail and
// the screen would eventually disagree about whether the work paid off.
type FixState struct {
	// Title is the fix's own title, frozen with the baseline. A fix that is
	// done leaves the run's fix list — Go drops what is finished — so by the
	// time the card is drawn there is nowhere else to read it from, and the
	// dashboard printed a humanised key ("Publish llms txt") at the customer.
	// Absent on baselines frozen before this shipped; the browser still falls
	// back for those.
	Title     string    `json:"title,omitempty"`
	Queries   []string  `json:"queries,omitempty"`
	Named     int       `json:"named"`     // of those prompts, how many name us
	Score     int       `json:"score"`     // overall, out of 100
	Mentioned int       `json:"mentioned"` // answers naming us, across the run
	Attempted int       `json:"attempted"`
	At        time.Time `json:"at"`
}

// StateOf measures the prompts a fix targets. A fix with no prompts of its own
// (a crawler block, missing structured data) is measured on the whole run.
func StateOf(r Rating, queries []string) FixState {
	st := FixState{Queries: queries, Score: r.Overall.Score, Mentioned: r.Overall.Mentioned, Attempted: r.Overall.Attempted, At: time.Now().UTC()}
	want := map[string]bool{}
	for _, q := range queries {
		want[q] = true
	}
	named := map[string]bool{}
	for _, res := range r.Results {
		if !res.Missing && res.Mentioned && want[res.Query] {
			named[res.Query] = true
		}
	}
	st.Named = len(named)
	return st
}

package report

import (
	"fmt"
	"strings"

	"geo/internal/rating"
)

// LeadLinks are the places a lead mail can send someone.
type LeadLinks struct {
	Result      string // the public result page
	Plan        string // the pricing section
	Rate        string // where to rate again
	Unsubscribe string
}

// Lead writes the mail a free rating earns at each step (spec/20 §4): the
// result the moment it lands, the questions being lost three days on, and
// an invitation to rate again once the per-domain month has lapsed. Plain
// text, every number from the rating, and every step ends with the way out.
func Lead(step int, r *rating.Rating, l LeadLinks) (subject, body string) {
	var b strings.Builder
	switch step {
	case 1:
		var lost []rating.Diagnosis
		for _, d := range r.Diagnoses {
			if len(d.Winners) > 0 {
				lost = append(lost, d)
			}
		}
		if len(lost) == 0 {
			subject = fmt.Sprintf("What %s could gain with AI assistants", r.Domain)
			fmt.Fprintf(&b, "No buying question in your rating went to a rival while %s was left out.\n", r.Domain)
		} else {
			subject = fmt.Sprintf("The %s %s is losing", plural(len(lost), "question"), r.Domain)
			fmt.Fprintf(&b, "On these buying questions the assistants named a rival and not %s:\n", r.Domain)
			for i, d := range lost {
				if i == 5 {
					fmt.Fprintf(&b, "  and %d more.\n", len(lost)-5)
					break
				}
				fmt.Fprintf(&b, "  %s\n    named instead: %s\n", d.Query, strings.Join(d.Winners, ", "))
			}
		}
		if len(r.Fixes) > 0 {
			fmt.Fprintf(&b, "\nThe fix with the most to gain: %s (+%d points).\n", r.Fixes[0].Title, r.Fixes[0].EstGain)
		}
		fmt.Fprintf(&b, "\nTrack these every week and get every fix written for you: %s\n", l.Plan)
	case 2:
		subject = fmt.Sprintf("Rate %s again", r.Domain)
		fmt.Fprintf(&b, "A month has passed since we rated %s, so it can be rated again. The assistants re-read the web all the time; see what moved: %s\n", r.Domain, l.Rate)
	default:
		subject = fmt.Sprintf("%s scores %d: who AI recommends instead", r.Domain, r.Overall.Score)
		head := r.Headline
		if head == "" {
			head = fmt.Sprintf("Named in %d of %d answers.", r.Overall.Mentioned, r.Overall.Attempted)
		}
		fmt.Fprintf(&b, "%s scores %d out of 100.\n\n%s\n", r.Domain, r.Overall.Score, head)
		var rivals []string
		for _, c := range r.Competitors {
			if c.Mentions > 0 && len(rivals) < 3 {
				rivals = append(rivals, fmt.Sprintf("%s (%s)", c.Name, plural(c.Mentions, "answer")))
			}
		}
		if len(rivals) > 0 {
			fmt.Fprintf(&b, "\nWho the assistants recommend instead: %s.\n", strings.Join(rivals, ", "))
		}
		fmt.Fprintf(&b, "\nYour rating, with the questions and the fixes: %s\n", l.Result)
	}
	fmt.Fprintf(&b, "\nYou asked for a rating of %s at Who AI Knows. No more email: %s\n", r.Domain, l.Unsubscribe)
	return subject, b.String()
}

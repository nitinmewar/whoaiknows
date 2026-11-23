package report

import (
	"fmt"
	"strings"

	"geo/internal/mail"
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
// LeadHTML is the same mail's HTML part.
func Lead(step int, r *rating.Rating, l LeadLinks) (subject, body string) {
	var b strings.Builder
	switch step {
	case 1:
		lost := lostQuestions(r)
		if len(lost) == 0 {
			subject = fmt.Sprintf("What %s could gain with AI assistants", r.Domain)
			fmt.Fprintf(&b, "No buying question in your rating went to a rival while %s was left out.\n", r.Domain)
		} else {
			subject = fmt.Sprintf("The %s %s is losing", plural(len(lost), "question"), r.Domain)
			fmt.Fprintf(&b, "On these buying questions the assistants named a rival and not %s:\n", r.Domain)
			for i, d := range lost {
				if i == 5 {
					fmt.Fprintf(&b, "  and %d more.\n  See all %d questions: %s\n", len(lost)-5, len(lost), l.Result)
					break
				}
				fmt.Fprintf(&b, "  %s\n    named instead: %s\n", d.Query, strings.Join(d.Winners, ", "))
			}
		}
		// A count is a fact and points were a forecast (spec/42 §2).
		if f := r.Fixes; len(f) > 0 && f[0].Converts > 0 {
			fmt.Fprintf(&b, "\nThe fix that reaches the most answers: %s (%d of %d).\n", f[0].Title, f[0].Converts, r.Overall.Attempted)
		} else if len(f) > 0 {
			fmt.Fprintf(&b, "\nThe fix to start with: %s.\n", f[0].Title)
		}
		fmt.Fprintf(&b, "\nTrack these every week and get every fix written for you: %s\n", l.Plan)
	case 2:
		subject = fmt.Sprintf("Rate %s again", r.Domain)
		fmt.Fprintf(&b, "A month has passed since we rated %s, so it can be rated again. The assistants re-read the web all the time; see what moved: %s\n", r.Domain, l.Rate)
	default:
		subject = fmt.Sprintf("%s scores %d: who AI recommends instead", r.Domain, r.Overall.Score)
		fmt.Fprintf(&b, "%s scores %d out of 100.\n\n%s\n", r.Domain, r.Overall.Score, headline(r))
		var rivals []string
		for _, c := range topRivals(r) {
			rivals = append(rivals, fmt.Sprintf("%s (%s)", c.Name, plural(c.Mentions, "answer")))
		}
		if len(rivals) > 0 {
			fmt.Fprintf(&b, "\nWho the assistants recommend instead: %s.\n", strings.Join(rivals, ", "))
		}
		fmt.Fprintf(&b, "\nYour rating, with the questions and the fixes: %s\n", l.Result)
	}
	fmt.Fprintf(&b, "\nYou asked for a rating of %s at Who AI Knows. No more email: %s\n", r.Domain, l.Unsubscribe)
	return subject, b.String()
}

// LeadHTML is the HTML part of the mail Lead writes (spec/39). It offers
// every link the text part does, and every string from the rating goes
// through the template's escaping.
func LeadHTML(step int, r *rating.Rating, l LeadLinks) string {
	subject, _ := Lead(step, r, l)
	d := map[string]any{
		"Subject": subject, "Domain": r.Domain, "Score": r.Overall.Score, "Unsubscribe": l.Unsubscribe,
		"Why": fmt.Sprintf("You asked for a rating of %s at Who AI Knows.", r.Domain),
	}
	switch step {
	case 1:
		lost := lostQuestions(r)
		d["LostCount"] = plural(len(lost), "buying question")
		d["Preheader"] = fmt.Sprintf("The questions where AI assistants named a rival and not %s.", r.Domain)
		if len(lost) == 0 {
			d["Preheader"] = "No buying question in your rating went to a rival."
		}
		if len(lost) > 5 {
			d["More"] = mail.Link{URL: l.Result, Label: fmt.Sprintf("See all %d questions", len(lost))}
			lost = lost[:5]
		}
		d["Lost"] = lost
		if len(r.Fixes) > 0 {
			d["Fix"] = r.Fixes[0]
		}
		d["Button"] = mail.Link{URL: l.Plan, Label: "Track these every week"}
		return mail.Render("lead1", d)
	case 2:
		d["Preheader"] = "A month has passed since your rating. See what moved."
		d["Button"] = mail.Link{URL: l.Rate, Label: fmt.Sprintf("Rate %s again", r.Domain)}
		return mail.Render("lead2", d)
	default:
		type rival struct{ Name, Answers string }
		var rivals []rival
		for _, c := range topRivals(r) {
			rivals = append(rivals, rival{c.Name, plural(c.Mentions, "answer")})
		}
		d["Headline"], d["Rivals"] = headline(r), rivals
		d["Preheader"] = fmt.Sprintf("%s scores %d out of 100, and who AI recommends instead.", r.Domain, r.Overall.Score)
		d["Button"] = mail.Link{URL: l.Result, Label: "See your rating"}
		return mail.Render("lead0", d)
	}
}

// lostQuestions are the diagnoses where a rival was named and we were not.
func lostQuestions(r *rating.Rating) []rating.Diagnosis {
	var lost []rating.Diagnosis
	for _, d := range r.Diagnoses {
		if len(d.Winners) > 0 {
			lost = append(lost, d)
		}
	}
	return lost
}

// topRivals are the first three competitors named at all.
func topRivals(r *rating.Rating) []rating.Competitor {
	var rivals []rating.Competitor
	for _, c := range r.Competitors {
		if c.Mentions > 0 && len(rivals) < 3 {
			rivals = append(rivals, c)
		}
	}
	return rivals
}

func headline(r *rating.Rating) string {
	if r.Headline != "" {
		return r.Headline
	}
	return fmt.Sprintf("Named in %d of %d answers.", r.Overall.Mentioned, r.Overall.Attempted)
}

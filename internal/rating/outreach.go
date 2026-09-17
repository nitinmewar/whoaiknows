package rating

import (
	"context"
	"fmt"
	"log"

	"geo/internal/llm"
)

// MaxOutreachUSD is the cap on one outreach draft (spec/22 §4.3). One call
// cannot be stopped in flight, so the token budget is what holds the cost
// down; this is the line in the log that says the budget slipped.
const MaxOutreachUSD = 0.10

// FindOpportunity is the run's row for one URL. Nothing is written for a page
// this run did not put in front of the customer.
func FindOpportunity(r *Rating, url string) (Opportunity, bool) {
	for _, o := range r.Opportunities {
		if o.URL == url {
			return o, true
		}
	}
	return Opportunity{}, false
}

// OutreachBrief is what the writer may use for one page: the questions that
// page was cited for, the rivals named in those answers, and the fact the
// judge found those answers got wrong about us, per question, when the run
// has one. Nothing from any other opportunity, so one draft is about one page.
func OutreachBrief(r *Rating, o Opportunity) llm.OutreachBrief {
	b := llm.OutreachBrief{Profile: r.Profile, URL: o.URL, Host: o.Host, Kind: o.Kind,
		Questions: o.Queries, Competitors: o.Competitors}
	for _, q := range o.Queries {
		for _, c := range r.Claims {
			if c.Query == q && c.Correction != "" {
				b.Facts = append(b.Facts, c.Correction)
				break
			}
		}
	}
	return b
}

// Outreach writes the message that earns a mention on one page the engines
// already cite (spec/22 §4.3). The run is the site's last full one: it is
// what says the page is an opportunity at all.
func Outreach(ctx context.Context, d Deps, r *Rating, url string) (llm.OutreachOut, error) {
	o, ok := FindOpportunity(r, url)
	if !ok {
		return llm.OutreachOut{}, fmt.Errorf("outreach: %s is not in the last run", url)
	}
	out, err := d.LLM.Outreach(ctx, OutreachBrief(r, o))
	if err != nil {
		return out, err
	}
	if out.CostUSD > MaxOutreachUSD {
		log.Printf("outreach %s: $%.3f, over the $%.2f cap", url, out.CostUSD, MaxOutreachUSD)
	}
	return out, nil
}

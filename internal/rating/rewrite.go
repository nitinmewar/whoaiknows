package rating

import (
	"context"
	"encoding/json"
	"log"
	"net/url"
	"strings"

	"geo/internal/crawl"
	"geo/internal/llm"
)

// MaxRewriteUSD is the cap on one draft (spec/22 §3). A single call cannot be
// stopped in flight, so llm.Rewrite's token budget is what holds the cost
// down; this is the line in the log that says the budget slipped.
const MaxRewriteUSD = 0.50

const (
	maxRewriteQueries = 8   // questions the writer is briefed with
	maxRewriteClaims  = 5   // wrong claims worth answering on one page
	maxWinnerExcerpt  = 300 // chars of what won the question today
)

// RewriteInput is one draft's job: the customer's page, the fix that asked for
// it, and what the last full run knows about the questions it must answer.
type RewriteInput struct {
	URL     string
	FixKey  string
	Last    *Rating  // the site's last full run; nil when there is none yet
	Queries []string // the site's own list, used when the fix names none
}

// RewriteDraft is what the job stores: the blocks, or the sentence saying why
// there are none.
type RewriteDraft struct {
	Out   llm.RewriteOut
	Error string
}

// Rewrite reads one of the customer's own pages and returns the blocks
// assistants quote, written from that page's words (spec/22 §3).
func Rewrite(ctx context.Context, d Deps, in RewriteInput) (RewriteDraft, error) {
	page, err := d.Crawler.Page(ctx, in.URL)
	if err != nil {
		return RewriteDraft{}, err
	}
	// A title with no readable text is a JavaScript shell. An empty excerpt is
	// not something to hand a writer, so nothing is asked and nothing spent.
	if len(strings.Fields(page.Text)) == 0 {
		return RewriteDraft{Error: "we could not read this page"}, nil
	}
	out, err := d.LLM.Rewrite(ctx, rewriteBrief(in, page))
	if err != nil {
		return RewriteDraft{}, err
	}
	if out.CostUSD > MaxRewriteUSD {
		log.Printf("rewrite %s: $%.3f, over the $%.2f cap", in.URL, out.CostUSD, MaxRewriteUSD)
	}
	draft := RewriteDraft{Out: out}
	if len(out.Passages)+len(out.FAQ)+len(out.Comparison.Rows) == 0 {
		draft.Error = "nothing usable came back"
	}
	return draft, nil
}

// rewriteBrief builds the brief in Go: the questions the fix targets, what
// won each of them, the profile, and what the judge found assistants get
// wrong about us. The model is handed the evidence, never asked for it.
func rewriteBrief(in RewriteInput, page crawl.Page) llm.RewriteBrief {
	b := llm.RewriteBrief{URL: in.URL, PageText: page.Text, Compare: in.FixKey == "comparison"}
	qs, won := in.Queries, map[string]string{}
	if r := in.Last; r != nil {
		b.Profile = r.Profile
		for _, f := range r.Fixes {
			if f.Key == in.FixKey && len(f.Queries) > 0 {
				qs = f.Queries
			}
		}
		for _, c := range r.Claims {
			if len(b.Claims) < maxRewriteClaims {
				b.Claims = append(b.Claims, llm.RewriteClaim{Query: c.Query, Claim: c.Claim, Correction: c.Correction})
			}
		}
		for _, s := range r.ShareOfVoice {
			b.Brands = append(b.Brands, s.Brand)
		}
		for _, d := range r.Diagnoses {
			won[d.Query] = d.Why
		}
	}
	if len(qs) > maxRewriteQueries {
		qs = qs[:maxRewriteQueries]
	}
	for _, q := range qs {
		b.Questions = append(b.Questions, llm.RewriteQuestion{Question: q, Excerpt: capChars(won[q], maxWinnerExcerpt)})
	}
	return b
}

// RewriteKey is the fix key a draft for this page creates. Host and path are
// the identity: rewriting the same page twice is one fix, but a customer may
// rewrite any subdomain (crawl.SameSite), so the same path on two hosts is two
// fixes and verification knows which page to read. A target with no host
// yields the bare path keys written before this, which still verify.
func RewriteKey(target string) string {
	u, err := url.Parse(target)
	if err != nil {
		return "rewrite:/"
	}
	path := u.Path
	if path == "" {
		path = "/"
	}
	return "rewrite:" + strings.ToLower(u.Host) + path
}

// RewriteFix is the fix a finished draft adds to the site's list: the copy is
// written, publishing it is the customer's move. Effort and bucket come from
// the same table as every other key, so this one is not a second source.
func RewriteFix(target, artifact string, queries []string) Fix {
	f := Fix{
		Key:      RewriteKey(target),
		Category: "content",
		Title:    "Publish the rewrite of " + strings.TrimPrefix(RewriteKey(target), "rewrite:"),
		Detail:   "The passages and FAQ are drafted from this page's own words. Paste them in, then mark this done and we will check the page for them.",
		Queries:  queries,
		Artifact: artifact,
	}
	k, _ := kindOf(f.Key)
	f.Effort, f.Bucket = k.Effort, k.Bucket
	return f
}

// DraftFAQJSONLD is the FAQPage markup for a stored draft's FAQ, built by the
// same Go builder as the run's own artifact so there is one source of it.
// Empty when the draft carries no FAQ.
func DraftFAQJSONLD(body []byte) string {
	var o llm.RewriteOut
	if json.Unmarshal(body, &o) != nil || len(o.FAQ) == 0 {
		return ""
	}
	return faqJSONLD(o.FAQ)
}

// RewriteProof is what proves a draft was published: its headings and FAQ
// questions, which verification looks for in the page text (spec/22 §3).
func RewriteProof(body []byte) []string {
	var o llm.RewriteOut
	if json.Unmarshal(body, &o) != nil {
		return nil
	}
	var out []string
	for _, p := range o.Passages {
		if p.Heading != "" {
			out = append(out, p.Heading)
		}
	}
	for _, f := range o.FAQ {
		if f.Q != "" {
			out = append(out, f.Q)
		}
	}
	return out
}

package rating

// The public shape of a rating: what anyone holding a /r/{slug} link may see.
//
// `Rating` is public by DEFAULT — the handler serialises the stored struct and
// clears a named few fields — which is exactly how the finished artifacts came
// to be served to anyone who asked. The list below is therefore a decision
// record as much as a strip, and `TestThePublicRatingIsADecisionPerField` goes
// red when a field is added to `Rating`, so the next one cannot arrive by
// forgetting.

// Lost is the one question the free result page shows in full (spec/26 §2.4):
// the question, the rival named in our place, the passage of that engine's
// answer around their name, and the page that answer cited. The text is an
// engine's, so it is untrusted data to render, never instructions.
type Lost struct {
	Query   string
	Engine  string
	Winner  string
	Excerpt string
	Page    string
}

// publicExcerpt bounds the one passage the free page carries: long enough to
// read as a real answer to a real buying question, far short of the answer,
// which is the thing the plan is paid for.
const publicExcerpt = 360

// Public reduces a stored rating to what a visitor may see and returns the one
// lost question the page quotes. The quote is cut here, before the answers go,
// because nothing downstream still has them.
//
// What stays behind is what the plan is paid for: every answer text, the
// finished artifacts, and each fix's detail and the artifact that implements
// it. A free page's move carries its title, its effort and a why line built
// from the counts — never the fix itself (spec/26 §2.5, §8).
func (r *Rating) Public() *Lost {
	lost := r.lost()
	// Answers are the paid report, CostUSD is ours, and the aliases are the
	// matcher's internals rather than anything a customer asked for.
	r.Answers, r.CostUSD, r.Profile.Aliases = nil, 0, nil
	// The finished JSON-LD, llms.txt, entity page, FAQ and comparison page.
	r.Artifacts = nil
	for i := range r.Rivals {
		r.Rivals[i].Quotes = nil // engine text, cut from the answers above
	}
	for i := range r.Fixes {
		// Detail is the fix itself, in the model's words; Artifact names the
		// artifact that implements it. Both are behind the lock.
		r.Fixes[i].Detail, r.Fixes[i].Artifact = "", ""
	}
	return lost
}

// lost is the first question an engine answered by naming someone else and not
// us, in the run's own order, with the passage that named them. Nil when the
// run has no such answer to quote — an older rating stored without its answer
// texts, or a run that lost nothing.
func (r *Rating) lost() *Lost {
	for i, res := range r.Results {
		if res.Missing || res.Mentioned || len(res.Brands) == 0 || i >= len(r.Answers) {
			continue
		}
		a := r.Answers[i]
		x := excerpt(a.Text, res.Brands, publicExcerpt)
		if x == "" {
			continue
		}
		l := &Lost{Query: res.Query, Engine: res.Engine, Winner: res.Brands[0], Excerpt: x}
		// The page that answer cited, and not one of ours: the visitor's
		// question is who the engine read instead of them.
		for _, u := range a.CitedURLs {
			if h := host(u); h != "" && h != host("https://"+r.Domain) {
				l.Page = capChars(u, 200)
				break
			}
		}
		return l
	}
	return nil
}

package rating

import (
	"sort"
	"strings"
)

// Words that carry no intent. "top" folds into "best" so the two commonest
// openers count as one.
var stopWords = map[string]bool{
	"a": true, "an": true, "the": true, "for": true, "of": true, "in": true, "to": true, "with": true,
	"and": true, "or": true, "is": true, "are": true, "my": true, "me": true, "what": true, "which": true,
	"do": true, "does": true, "i": true, "on": true, "that": true, "vs": true, "versus": true,
	// Conversational prompts carry a lot of first-person filler.
	"im": true, "we": true, "were": true, "our": true, "us": true, "need": true, "want": true, "looking": true,
	"should": true, "would": true, "could": true, "can": true, "use": true, "get": true, "any": true, "some": true,
	"there": true, "this": true, "it": true, "be": true, "have": true, "has": true, "am": true, "help": true,
	"please": true, "recommend": true, "suggest": true, "at": true, "as": true,
}

func intent(q string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(q), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	}) {
		if w == "top" {
			w = "best"
		}
		if !stopWords[w] {
			out[w] = true
		}
	}
	return out
}

// similar is Jaccard overlap of the intent words at 0.6 or more: enough to
// catch "best X for Y" against "top X for Y", not enough to merge two
// audiences of the same product.
func similar(a, b map[string]bool) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	both := 0
	for w := range a {
		if b[w] {
			both++
		}
	}
	return float64(both)/float64(len(a)+len(b)-both) >= 0.6
}

// Dedupe keeps the first of any set of queries with the same intent, and
// drops any that share an intent with avoid. Deterministic, no model.
func Dedupe(qs, avoid []string) []string {
	kept := make([]map[string]bool, 0, len(avoid)+len(qs))
	for _, a := range avoid {
		kept = append(kept, intent(a))
	}
	var out []string
	for _, q := range qs {
		in := intent(q)
		dup := false
		for _, k := range kept {
			if similar(in, k) {
				dup = true
				break
			}
		}
		if !dup {
			kept = append(kept, in)
			out = append(out, q)
		}
	}
	return out
}

// DeadQueries are the queries at least one engine answered without naming
// any brand at all, and none answered with one: nothing can be won or lost
// on them. A run in which no answer names a brand anywhere is a judge
// failure, not evidence, and returns nothing.
func DeadQueries(r *Rating) []string {
	anyBrand := false
	answered := map[string]bool{}
	named := map[string]bool{}
	var order []string
	for _, res := range r.Results {
		if res.Missing {
			continue
		}
		if !answered[res.Query] {
			answered[res.Query] = true
			order = append(order, res.Query)
		}
		if len(res.Brands) > 0 {
			named[res.Query] = true
			anyBrand = true
		}
	}
	if !anyBrand {
		return nil
	}
	var out []string
	for _, q := range order {
		if !named[q] {
			out = append(out, q)
		}
	}
	return out
}

// GoodQueries are the n queries whose answers named the most brands: the
// shape of a buying question for this audience, by this audience's results.
func GoodQueries(r *Rating, n int) []string {
	count := map[string]int{}
	var order []string
	for _, res := range r.Results {
		if _, ok := count[res.Query]; !ok {
			order = append(order, res.Query)
		}
		count[res.Query] += len(res.Brands)
	}
	sort.SliceStable(order, func(i, j int) bool { return count[order[i]] > count[order[j]] })
	var out []string
	for _, q := range order {
		if count[q] == 0 || len(out) == n {
			break
		}
		out = append(out, q)
	}
	return out
}

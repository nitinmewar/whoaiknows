package rating

import (
	"context"
	"sort"

	"geo/internal/engine"
	"geo/internal/llm"
	"geo/internal/match"
)

// Scout is a fresh question asked beside the tracked list, never inside it:
// the customer sees what the engines do with it and promotes the ones rivals
// are winning (spec/25 §2). Nothing here reaches the score.
type Scout struct {
	Query    string
	Named    int      // engines naming the customer
	Brands   []string // rivals named, most engines first, capped at 5
	Rivals   int      // engines whose answer named a rival
	Engines  int      // engines that answered
	Searched int
}

// maxScoutBrands is how many rivals a scout row carries: the crowd, not a
// directory.
const maxScoutBrands = 5

// askScouts asks the scout questions on every engine after the tracked ones,
// with whatever is left of the run's budget, so a cost cap drops scouts
// first. It judges them on their own, so no scout judgment can reach Results.
// Returns the rows, the answers (flagged) for the full report, and the spend.
func askScouts(ctx context.Context, d Deps, p llm.Profile, qs []string, o Options, m *match.Matcher, spent float64) ([]Scout, []engine.Answer, float64) {
	left := o.MaxUSD - spent // negative with no cap, which RunBudget reads as none
	if o.MaxUSD > 0 && left <= 0 {
		return nil, nil, 0
	}
	as := engine.RunBudget(ctx, d.Engines, qs, d.Concurrency, left, o.Market, nil)
	cost := 0.0
	byEngine := map[string][]int{}
	for i := range as {
		as[i].Scout = true
		cost += as[i].CostUSD
		if as[i].Err == "" {
			byEngine[as[i].Engine] = append(byEngine[as[i].Engine], i)
		}
	}
	brands := make([][]string, len(as))
	for _, idx := range byEngine {
		texts := make([]string, len(idx))
		for k, i := range idx {
			texts[k] = as[i].Text
		}
		js, c, err := d.LLM.Judge(ctx, p, texts)
		cost += c
		if err != nil {
			continue // the matcher still says whether we were named
		}
		for k, i := range idx {
			brands[i] = js[k].Brands
		}
	}
	return scoutRows(qs, as, brands, m), as, cost
}

// scoutRows folds the answers into one row per question, most contested
// first. brands is the judge's brand list per answer, in as order.
func scoutRows(qs []string, as []engine.Answer, brands [][]string, m *match.Matcher) []Scout {
	out := make([]Scout, 0, len(qs))
	for _, q := range qs {
		s := Scout{Query: q}
		var rs []Result
		for i, a := range as {
			if a.Query != q || a.Err != "" {
				continue
			}
			s.Engines++
			if m.Named(a.Text) {
				s.Named++
			}
			if a.Searched {
				s.Searched++
			}
			rs = append(rs, Result{Brands: brands[i]})
			for _, b := range brands[i] {
				if !m.Mentioned(b, nil) {
					s.Rivals++
					break
				}
			}
		}
		// The same counting as the board's competitors, on the scout's own
		// answers: name variants merged, ours dropped, most engines first.
		for _, c := range competitors(rs, m) {
			if len(s.Brands) == maxScoutBrands {
				break
			}
			s.Brands = append(s.Brands, c.Name)
		}
		// A question no engine answered is not evidence of anything.
		if s.Engines > 0 {
			out = append(out, s)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Rivals > out[j].Rivals })
	return out
}

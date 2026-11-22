// Package rating runs the free-rating pipeline: crawl → profile → queries →
// engines → judge → match → score → competitors, sources, fixes.
package rating

import (
	"context"
	"fmt"
	"log"
	"math"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"geo/internal/crawl"
	"geo/internal/engine"
	"geo/internal/llm"
	"geo/internal/match"
	"geo/internal/score"
)

type Deps struct {
	Crawler *crawl.Client
	LLM     *llm.Client
	Engines []engine.Engine
	// Concurrency is the cap per engine, not shared across them: with five
	// engines, up to five times this many calls run together (spec/27).
	Concurrency int
}

type Options struct {
	BaseURL string // tests; empty means https://domain with http fallback
	Queries int    // target number of queries
	Pages   int
	// Fixed is the customer's own query list on a tracked run. Anything short
	// of Queries is topped up by the generator; a full list skips it entirely.
	Fixed []string
	// Competitors the customer tracks. They stay on the board and in share of
	// voice even in a week where no engine names them.
	Competitors []string
	// MaxUSD stops the engine calls once the run has spent this much; zero
	// means no cap. Free ratings run uncapped because their size is fixed.
	MaxUSD float64
	// Scouts is how many fresh questions are asked beside the tracked list,
	// after it and out of what is left of the budget (spec/25 §2). Weekly
	// runs only: zero, the free rating's value, asks none.
	Scouts int

	// Market is the country and language the buyer is in. Zero is unlocated.
	Market engine.Market
	// InferMarket fills an unstated Market from the homepage and domain.
	InferMarket bool
	// OnProgress, when set, gets a snapshot at every stage change and every
	// engine answer, so a page can show the run as it happens.
	OnProgress func(Progress)
	// Good and Avoid steer the query top-up from the site's own history:
	// queries that drew recommendations, and retired ones (spec/09).
	Good, Avoid []string
	// ReadPages reads the most-cited pages (spec/16). Tracked runs only: the
	// free rating counts citations and leaves the reading to the plan.
	ReadPages bool
	// KnownPages are notes from the previous runs; a page read recently is
	// reused with fresh counts and not fetched again.
	KnownPages []PageNote
	// BotAudit is what each AI crawler got when the worker visited the site
	// just before this run (spec/22 §5). Tracked runs only: we fetch under a
	// crawler's name on a claimed site, never on a free rating.
	BotAudit *crawl.BotAudit
	// Lite is the free rating: the public page hides the artifacts and the
	// per-rival notes (Public), so neither writer is paid for. The analysis
	// still runs; the headline and each diagnosis's why are shown.
	Lite bool
}

// BudgetHit reports whether the run stopped asking engines at its cost cap.
// Scouts are what the cap drops first, so losing them is not a failed run.
func BudgetHit(r *Rating) bool {
	for _, a := range r.Answers {
		if a.Err == engine.BudgetExceeded && !a.Scout {
			return true
		}
	}
	return false
}

type Result struct {
	Engine, Query string
	Missing       bool
	Mentioned     bool // Named or Cited: what the score counts
	Named         bool // an alias appears in the answer text
	Recommended   bool // named first: no other brand before us (spec/21)
	Cited         bool // our own host appears in the cited sources
	Searched      bool // the engine read the web; false means a memory answer
	Position      int
	Sentiment     string
	Accuracy      string
	Brands        []string
	Claims        []llm.Claim // wrong statements about us, from the judge
	// Decisions is the decider's per-brand probabilities and its recommends
	// noul: public — labels and probabilities, no text (spec/28).
	Decisions llm.Decisions
	// Citations is how many sources this answer cited and OwnCitations how many
	// of those are ours: the two halves of Overall.ExternalShare.
	Citations, OwnCitations int
}

type EngineScore struct {
	Engine string
	score.Breakdown
}

type Competitor struct {
	Name     string
	Mentions int
	Wins     []string // queries it is named on in an answer that leaves us out, most engines first
	Absent   []string // queries no engine named it on
	Engines  []string // engines that named it at least once, in run order
}

type Source struct {
	Host  string
	Count int
	Own   bool
	Type  string // review_site|forum|listicle|competitor|docs|news|directory|other
	Rival bool   // a rival's own site: nobody gets listed there (spec/31 §1)
	// URLs are the actual pages cited on this host, most recently seen first,
	// capped. A host is a fact; the page is where the work happens.
	URLs   []string
	Action string
}

// RivalSource is a page the engines read when they chose a rival over us.
type RivalSource struct {
	Host  string
	URL   string // one page actually cited on that host
	Count int
	Own   bool `json:",omitempty"` // the rival's own site, marked when served
}

// Rival is one competitor's board row: how often the engines name them, where
// they take a prompt we are absent from, where an assistant listed us both and
// who came first, the pages that drove it, and the writer model's read of why.
// Built from ShareOfVoice, so Mentions and ByEngine agree with that table by
// construction. The copy fields are empty when the model call failed or the
// rival fell outside maxRivalNotes.
type Rival struct {
	Name     string         // canonical display name, as in ShareOfVoice
	Tracked  bool           // on the customer's list at run time
	Mentions int            // answers naming them
	ByEngine map[string]int // answers naming them, per engine
	ByPrompt map[string]int // engines naming them, per query
	AvgRank  float64        // mean position in the answer's brand list; 1 is first
	Prompts  int            // queries at least one engine named them on
	Takes    []string       // of those, the queries no engine named us on
	Both     []string       // queries where one answer named both of us
	HeadWins int            // of Both, queries where they were listed first
	Sources  []RivalSource
	Credited string  // what assistants credit them with
	Edge     string  // how we stand where an assistant named us both
	Move     string  // the one thing to publish to take a slot
	Quotes   []Quote `json:",omitempty"` // filled when served, never stored (spec/43 §2)
}

// Quote is one engine's words about a rival. Engine text: shown as plain text.
type Quote struct{ Engine, Query, Text string }

type Rating struct {
	Domain       string
	Profile      llm.Profile
	Queries      []string
	Answers      []engine.Answer
	Scouts       []Scout // asked beside the tracked list, never in Results
	Results      []Result
	Overall      score.Breakdown
	PerEngine    []EngineScore
	Competitors  []Competitor
	Sources      []Source
	Headline     string
	Diagnoses    []Diagnosis
	Fixes        []Fix
	Artifacts    []Artifact
	Claims       []ClaimRow
	ShareOfVoice []SOVRow
	Rivals       []Rival
	Races        []Race `json:",omitempty"` // filled when served, never stored (spec/43 §1)
	// Opportunities are the external pages cited beside a rival and not us
	// (spec/22 §4.1); the free rating shows the first three.
	Opportunities []Opportunity
	Pages         []PageNote // the cited pages this run read; nil on the free rating
	// BotAudit is what each AI crawler got the moment this run started; nil
	// on the free rating, which is never visited under a crawler's name.
	BotAudit *crawl.BotAudit
	// Models is engine to model slug for this run, so a trend can mark the
	// run where one changed. Only engines that answered are listed.
	Models        map[string]string
	Signals       score.Signals
	Detail        crawl.SignalDetail
	BlockedAIBots []string
	CostUSD       float64
	Duration      time.Duration
	// Stages is where the minutes went: one entry per pipeline stage that
	// ran, in the order it ran, timed (spec/27).
	Stages []Stage
}

func Run(ctx context.Context, d Deps, domain string, o Options) (*Rating, error) {
	start := time.Now()
	if o.Queries == 0 {
		o.Queries = 10
	}
	if o.Pages == 0 {
		o.Pages = 11
	}
	o.Scouts = max(o.Scouts, 0) // a nonsense env must not shrink the tracked ask
	r := &Rating{Domain: domain, BotAudit: o.BotAudit}
	prog := Progress{Stage: "crawl"}
	report := func() {
		if o.OnProgress != nil {
			o.OnProgress(prog)
		}
	}
	report()
	// stageStart marks the beginning of whatever stage is running; finishStage
	// closes it out, records it on the rating and the live progress, and
	// starts the clock on the next one.
	stageStart := start
	finishStage := func(name string, calls int) {
		s := Stage{Name: name, Seconds: time.Since(stageStart).Seconds(), Calls: calls}
		r.Stages = append(r.Stages, s)
		prog.Stages = append(prog.Stages, s)
		stageStart = time.Now()
		report()
	}

	site, err := crawlSite(ctx, d.Crawler, domain, o)
	if err != nil {
		return nil, fmt.Errorf("crawl: %w", err)
	}
	finishStage("crawl", 0)
	if o.InferMarket && o.Market == (engine.Market{}) && len(site.Pages) > 0 {
		o.Market = inferMarket(domain, site.Pages[0].Lang)
	}
	r.Signals, r.BlockedAIBots = site.Signals, site.BlockedAIBots
	prog.Stage, prog.Pages, prog.Signals = "profile", len(site.Pages), &r.Signals
	report()

	if r.Profile, err = d.LLM.Profile(ctx, site); err != nil {
		return nil, fmt.Errorf("profile: %w", err)
	}
	finishStage("profile", 1)
	r.CostUSD += r.Profile.CostUSD
	// The market is recorded on the profile, so it is stored with the rating
	// and reaches the query writer without another parameter.
	r.Profile.Country, r.Profile.Language = o.Market.Country, o.Market.Language
	if len(site.Pages) > 0 {
		r.Signals.Definition = crawl.HasDefinition(site.Pages[0].Text, match.Aliases(r.Profile.Name, domain, r.Profile.Aliases))
	}
	r.Detail = site.Detail
	prog.Stage, prog.Name, prog.What = "queries", r.Profile.Name, r.Profile.What
	report()
	var scoutQs []string
	var qCalls int
	if r.Queries, scoutQs, qCalls, err = queries(ctx, d, r.Profile, o); err != nil {
		return nil, fmt.Errorf("queries: %w", err)
	}
	finishStage("queries", qCalls)

	// The live grid is matched with the same matcher as the final result, so
	// the ticks a buyer watches land are the ticks the score is made of.
	m := match.New(r.Profile.Name, domain, r.Profile.Aliases)
	prog.Stage, prog.Queries, prog.Engines = "engines", r.Queries, engineNames(d.Engines)
	report()
	engineStart := stageStart // RunBudget dispatches every engine's jobs together
	var pmu sync.Mutex
	r.Answers = engine.RunBudget(ctx, d.Engines, r.Queries, d.Concurrency, o.MaxUSD, o.Market, func(a engine.Answer) {
		pmu.Lock()
		defer pmu.Unlock()
		prog.Answers = append(prog.Answers, Cell{Engine: a.Engine, Query: a.Query, Missing: a.Err != "", Mentioned: a.Err == "" && m.Mentioned(a.Text, a.CitedURLs)})
		report()
	})
	finishStage("engines", len(r.Answers))
	// Per engine, the simplest honest measure without threading dispatch
	// timestamps through RunBudget: dispatch start to that engine's last
	// answer (RanAt), which is its slowest call's finish.
	for _, e := range d.Engines {
		var last time.Time
		calls := 0
		for _, a := range r.Answers {
			if a.Engine != e.Name() {
				continue
			}
			calls++
			if a.RanAt.After(last) {
				last = a.RanAt
			}
		}
		if calls == 0 {
			continue
		}
		s := Stage{Name: "engines/" + e.Name(), Seconds: last.Sub(engineStart).Seconds(), Calls: calls}
		r.Stages = append(r.Stages, s)
		prog.Stages = append(prog.Stages, s)
	}
	report()
	r.Models = map[string]string{}
	for _, a := range r.Answers {
		r.CostUSD += a.CostUSD
		if a.Err == "" && a.Model != "" {
			r.Models[a.Engine] = a.Model
		}
	}
	// The cited pages are read while the judge works, so the stage costs no
	// wall time unless the web is slower than the model.
	var cands []PageNote
	var got map[string]crawl.PageResult
	pagesDone := make(chan struct{})
	if o.ReadPages {
		cands = pageCandidates(r.Answers, m)
		go func() {
			defer close(pagesDone)
			got = fetchPages(ctx, d.Crawler, cands, o.KnownPages)
		}()
	} else {
		close(pagesDone)
	}
	prog.Stage = "judge"
	report()

	var costMu sync.Mutex // guards r.CostUSD: the judge and the scouts spend concurrently

	// Scouts start the moment the tracked answers are in, beside the judge
	// rather than after it, on what is left of the budget once the tracked
	// answers are paid for (r.CostUSD right now). Timed on its own start
	// stamp and joined before scoring, so no scout judgment ever reaches
	// Results (spec/25 §2, spec/27).
	scoutBudget := r.CostUSD
	scoutsStart := time.Now()
	var scoutsWG sync.WaitGroup
	var scoutAnswers []engine.Answer
	if len(scoutQs) > 0 {
		scoutsWG.Add(1)
		go func() {
			defer scoutsWG.Done()
			scouts, answers, cost := askScouts(ctx, d, r.Profile, scoutQs, o, m, scoutBudget)
			costMu.Lock()
			r.CostUSD += cost
			costMu.Unlock()
			r.Scouts, scoutAnswers = scouts, answers
		}()
	}

	r.Results = make([]Result, len(r.Answers))
	byEngine := map[string][]int{}
	for i, a := range r.Answers {
		r.Results[i] = Result{Engine: a.Engine, Query: a.Query, Missing: a.Err != "", Searched: a.Err == "" && a.Searched}
		if a.Err == "" {
			byEngine[a.Engine] = append(byEngine[a.Engine], i)
		}
	}
	// One judge call per engine covers all its answers; engines run
	// concurrently, each writing only its own answers' indices, so a
	// Company run's judge calls fan out instead of queueing behind each
	// other (spec/27).
	var judgeWG sync.WaitGroup
	for _, idx := range byEngine {
		judgeWG.Add(1)
		go func(idx []int) {
			defer judgeWG.Done()
			texts := make([]string, len(idx))
			for k, i := range idx {
				texts[k] = r.Answers[i].Text
			}
			js, cost, err := d.LLM.Judge(ctx, r.Profile, texts)
			costMu.Lock()
			r.CostUSD += cost
			costMu.Unlock()
			if err != nil {
				return // matcher still decides mentions; position/accuracy default
			}
			for k, i := range idx {
				r.Results[i].Brands, r.Results[i].Sentiment, r.Results[i].Accuracy, r.Results[i].Claims, r.Results[i].Decisions =
					js[k].Brands, js[k].Sentiment, js[k].Accuracy, js[k].WrongClaims, js[k].Decisions
			}
		}(idx)
	}
	judgeWG.Wait()
	for i, a := range r.Answers {
		res := &r.Results[i]
		if res.Missing {
			continue
		}
		res.Named, res.Cited = m.Named(a.Text), m.Cited(a.CitedURLs)
		res.Mentioned = res.Named || res.Cited
		res.Citations = len(a.CitedURLs)
		for _, u := range a.CitedURLs {
			if m.Cited([]string{u}) {
				res.OwnCitations++
			}
		}
		if res.Mentioned {
			res.Position = m.Position(res.Brands)
			res.Recommended = res.Named && res.Position == 1
			if res.Accuracy == "" {
				res.Accuracy = "ok"
			}
		} else {
			res.Accuracy, res.Claims = "", nil
		}
	}
	finishStage("judge", len(byEngine))

	// Scouts may still be running past the judge; join before scoring so no
	// scout judgment can reach Results, and time them on their own stamps so
	// neither stage's clock borrows from the other.
	scoutsWG.Wait()
	if len(scoutQs) > 0 {
		s := Stage{Name: "scouts", Seconds: time.Since(scoutsStart).Seconds(), Calls: len(scoutAnswers)}
		r.Stages = append(r.Stages, s)
		prog.Stages = append(prog.Stages, s)
		stageStart = time.Now() // the next stage starts its clock after the join, not after the judge
		report()
	}

	r.Overall = score.Compute(toScore(r.Results, ""), r.Signals)
	for _, e := range d.Engines {
		es := EngineScore{e.Name(), score.Compute(toScore(r.Results, e.Name()), r.Signals)}
		if es.Attempted == 0 {
			es.Score = 0 // no answers, no score; the UI shows n/a
		}
		r.PerEngine = append(r.PerEngine, es)
	}
	r.Competitors = capCompetitors(pinCompetitors(competitors(r.Results, m), o.Competitors, r.Queries))
	r.Sources = sources(r.Answers, m)
	r.Fixes = fixCandidates(r, m)
	r.Diagnoses = diagnoses(r, m)
	r.ShareOfVoice = shareOfVoice(r, m, o.Competitors)
	r.Rivals = rivals(r, o.Competitors)
	r.Claims = claims(r)
	r.Headline = fallbackHeadline(r)
	if o.ReadPages {
		prog.Stage = "pages"
		report()
		<-pagesDone
		r.Pages = pageNotes(r, cands, got, o.KnownPages, m)
		linkPages(r)
		finishStage("pages", len(got))
	}
	// Ranked once the diagnoses know which pages were read, and before the
	// writer sees the candidates, so its copy lands on the ranked ids.
	r.Fixes = rankFixes(r.Fixes, o.Fixed, r.Diagnoses)
	prog.Stage = "analyze"
	report()

	// The analysis (copy) and the artifacts (deliverables) are independent LLM
	// calls; neither is fatal, the Go-built fallbacks stand if one fails.
	var wg sync.WaitGroup
	var analysis llm.Analysis
	var arts llm.Artifacts
	var notes []llm.RivalNote
	var rivalCost float64
	var aErr, wErr, rErr error
	analyzeCalls := 1
	in := analysisInput(r, m)
	if o.Lite {
		// Fix details are behind the lock (Public); not asking for them cuts
		// the free rating's analysis from about 50s to 35s (2026-10-20).
		in.FixCandidates = nil
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		analysis, aErr = d.LLM.Analyze(ctx, r.Profile, in)
	}()
	if !o.Lite {
		analyzeCalls += 2
		wg.Add(2)
		go func() {
			defer wg.Done()
			notes, rivalCost, rErr = d.LLM.Rivals(ctx, r.Profile, rivalEvidence(r), r.Overall.Mentioned, r.Overall.Attempted)
		}()
		go func() {
			defer wg.Done()
			var pages []llm.PageRef
			for _, p := range site.Pages {
				pages = append(pages, llm.PageRef{URL: p.URL, Title: p.Title})
			}
			var comps []string
			for i, c := range r.Competitors {
				if i == 5 { // the comparison table's rival rows (spec/32 §3)
					break
				}
				comps = append(comps, c.Name)
			}
			// The FAQ answers the queries we lose first: those are the ones a
			// citable passage can win back.
			arts, wErr = d.LLM.WriteArtifacts(ctx, r.Profile, pages, losingFirst(r.Queries, r.Diagnoses), comps, r.Profile.Facts)
		}()
	}
	wg.Wait()
	// Every call is charged per attempt, so the spend is added whether or not
	// the reply parsed.
	r.CostUSD += analysis.CostUSD + arts.CostUSD + rivalCost
	if rErr != nil {
		log.Printf("rating %s: rivals: %v", domain, rErr)
	} else if !o.Lite {
		applyRivalNotes(r, notes)
	}
	if aErr != nil {
		log.Printf("rating %s: analysis: %v", domain, aErr)
	} else {
		applyAnalysis(r, analysis)
	}
	// After the analysis, because the host type comes from it.
	MarkRivals(r)
	// After the pages, because a read page's title is what tells a ranked list
	// from an ordinary page when the path says nothing (spec/22 §4.1), and
	// after the rivals, so the cap never counts a rival's page (spec/41 §1).
	r.Opportunities = opportunities(r, m)
	if o.ReadPages {
		advertiseLinks(ctx, r, got, d.Crawler.Pages)
	}
	// The earn fix reads the ranking and its advertise flags, so it joins
	// here, after the writer: no copy can contradict it, and the writer's ids
	// have already landed. It competes for the cap and the rank like any other
	// fix, so the list is kept and ranked again (spec/42 §1).
	if f, ok := earnFix(r); ok {
		r.Fixes = rankFixes(keepFixes(append(r.Fixes, f)), o.Fixed, r.Diagnoses)
	}
	if wErr != nil {
		log.Printf("rating %s: artifacts: %v", domain, wErr)
	}
	r.Artifacts = buildArtifacts(r, arts)
	// The pages are written up after the analysis, because the move each
	// note is written against comes from the host type the analysis assigns.
	// Only pages read this run and not yet written up are sent.
	if ev := pageEvidence(r); len(ev) > 0 {
		notes, cost, err := d.LLM.Pages(ctx, r.Profile, ev)
		r.CostUSD += cost
		analyzeCalls++
		if err != nil {
			log.Printf("rating %s: pages: %v", domain, err)
		} else {
			applyPageNotes(r, notes)
		}
	}
	finishStage("analyze", analyzeCalls)
	// Last, so nothing in the run above can read a scout by walking Answers:
	// every index into Answers is a Results index until here.
	r.Answers = append(r.Answers, scoutAnswers...)
	r.Duration = time.Since(start)
	log.Print(stageLine(domain, r.Stages, r.Duration))
	return r, nil
}

// stageLine is the before-and-after evidence for spec/27: one line naming
// every stage the run went through and where the minutes went.
func stageLine(domain string, stages []Stage, total time.Duration) string {
	parts := make([]string, 0, len(stages)+1)
	for _, s := range stages {
		secs := int(math.Round(s.Seconds))
		if s.Calls != 0 {
			parts = append(parts, fmt.Sprintf("%s %ds/%d calls", s.Name, secs, s.Calls))
		} else {
			parts = append(parts, fmt.Sprintf("%s %ds", s.Name, secs))
		}
	}
	parts = append(parts, fmt.Sprintf("total %ds", int(math.Round(total.Seconds()))))
	return fmt.Sprintf("rating %s: %s", domain, strings.Join(parts, " · "))
}

func fallbackHeadline(r *Rating) string {
	if r.Overall.Attempted == 0 {
		return "No engine answers could be collected for " + r.Domain + "."
	}
	s := fmt.Sprintf("%s is named in %d of %d AI answers", r.Profile.Name, r.Overall.Mentioned, r.Overall.Attempted)
	if len(r.Competitors) > 0 {
		s += fmt.Sprintf("; %s is named most often instead", r.Competitors[0].Name)
	}
	return s + "."
}

// queries keeps the customer's list and only asks the model for the
// shortfall. Generated queries that share an intent with the customer's own,
// with a retired one, or with each other are dropped; the customer's rows
// are never dropped.
// Scouts, when asked for, come out of the same generation as the top-up:
// the survivors past the tracked list are the ones nobody is measuring yet.
func queries(ctx context.Context, d Deps, p llm.Profile, o Options) (qs, scouts []string, calls int, err error) {
	seen := map[string]bool{}
	var out []string
	add := func(q string) {
		q = strings.TrimSpace(q)
		if k := strings.ToLower(q); q != "" && !seen[k] {
			seen[k] = true
			out = append(out, q)
		}
	}
	for _, q := range o.Fixed {
		add(q)
	}
	need := max(o.Queries-len(out), 0)
	if need+o.Scouts == 0 {
		return out, nil, 0, nil
	}
	calls = 1
	gen, err := d.LLM.Queries(ctx, p, need+o.Scouts, o.Good, o.Avoid)
	if err != nil {
		// A tracked run still has the customer's own list; only a run with
		// nothing to ask is a failure.
		if len(out) > 0 {
			log.Printf("rating %s: query top-up: %v", p.Domain, err)
			return out, nil, calls, nil
		}
		return nil, nil, calls, err
	}
	// The tracked list is filled first: the ruler before anything beside it.
	for _, q := range Dedupe(gen, append(append([]string{}, out...), o.Avoid...)) {
		if len(out) < o.Queries {
			add(q)
		} else if len(scouts) < o.Scouts {
			scouts = append(scouts, strings.TrimSpace(q))
		}
	}
	return out, scouts, calls, nil
}

// pinCompetitors puts the tracked names first, keeping their measured counts,
// and adds any that were not named at all this week.
func pinCompetitors(found []Competitor, tracked, queries []string) []Competitor {
	if len(tracked) == 0 {
		return found
	}
	byKey := map[string]int{}
	for i, c := range found {
		byKey[brandKey(c.Name)] = i
	}
	out := make([]Competitor, 0, len(found)+len(tracked))
	used := map[int]bool{}
	for _, name := range tracked {
		if i, ok := byKey[brandKey(name)]; ok {
			c := found[i]
			c.Name = name
			out = append(out, c)
			used[i] = true
			continue
		}
		out = append(out, Competitor{Name: name, Absent: capList(queries, maxWinsShown)})
	}
	for i, c := range found {
		if !used[i] {
			out = append(out, c)
		}
	}
	return out
}

// maxCompetitors is a board a customer can act on, not every name the
// decider ever calls a competitor (spec/28).
const maxCompetitors = 20

func capCompetitors(cs []Competitor) []Competitor {
	if len(cs) > maxCompetitors {
		return cs[:maxCompetitors]
	}
	return cs
}

func crawlSite(ctx context.Context, c *crawl.Client, domain string, o Options) (*crawl.Site, error) {
	if o.BaseURL != "" {
		return c.Site(ctx, o.BaseURL, o.Pages)
	}
	site, err := c.Site(ctx, "https://"+domain, o.Pages)
	if err == nil {
		return site, nil
	}
	site, err2 := c.Site(ctx, "http://"+domain, o.Pages)
	if err2 == nil {
		return site, nil
	}
	// The customer reads this on the runs page; the Go errors go to the log.
	log.Printf("rating %s: crawl failed twice: %v; %v", domain, err, err2)
	return nil, fmt.Errorf("%s did not answer on https or http. Either the address is wrong, the site is down, or it blocks automated readers", domain)
}

func toScore(rs []Result, eng string) []score.Result {
	var out []score.Result
	for _, r := range rs {
		if eng == "" || r.Engine == eng {
			out = append(out, score.Result{Missing: r.Missing, Mentioned: r.Mentioned, Named: r.Named, Recommended: r.Recommended, Cited: r.Cited, Searched: r.Searched, Position: r.Position, Accuracy: r.Accuracy, Citations: r.Citations, OwnCitations: r.OwnCitations})
		}
	}
	return out
}

// competitors counts every brand named beside us, then decides once per run
// whether each one stays on the board: the mean of its P(alternative) over
// every answer that named it and carried a decision, kept at 0.5 or above,
// dropped below it. A brand with no decisions at all (decider off or
// failed) is kept, the board unchanged from before the decider existed. The
// verdict is a run-level mean rather than a per-answer read because asking
// the same brand about the same answer's relationship can read differently
// answer to answer, and a single noisy read used to be able to drop a real
// rival from the whole run (spec/28 revision).
func competitors(rs []Result, m *match.Matcher) []Competitor {
	counts := map[string]int{}
	// rawSum/rawN are keyed by the brand string as the judge extracted it,
	// before name variants are folded together.
	rawSum, rawN := map[string]float64{}, map[string]int{}
	for _, r := range rs {
		seen := map[string]bool{}
		for _, b := range r.Brands {
			k := brandKey(b)
			if k == "" || seen[k] || m.Mentioned(b, nil) {
				continue
			}
			seen[k] = true
			counts[b]++
			if probs, ok := r.Decisions.Brands[b]; ok {
				rawSum[b] += probs["alternative"]
				rawN[b]++
			}
		}
	}
	merged := mergeBrands(counts)

	// Fold the per-answer probabilities onto the same canonical name
	// mergeBrands folded the counts onto, so a name variant's evidence is
	// never lost.
	sum, n := map[string]float64{}, map[string]int{}
	for b, s := range rawSum {
		cb := canonicalBrand(b, merged)
		sum[cb] += s
		n[cb] += rawN[b]
	}

	var out []Competitor
	var dropped []string
	for name, c := range merged {
		if cnt := n[name]; cnt > 0 {
			if mean := sum[name] / float64(cnt); mean < 0.5 {
				dropped = append(dropped, fmt.Sprintf("%s(mean=%.2f)", name, mean))
				continue
			}
		}
		out = append(out, Competitor{Name: name, Mentions: c})
	}
	countWins(out, rs, m, merged)
	if len(dropped) > 0 {
		sort.Strings(dropped)
		log.Printf("competitors: decider dropped %v", dropped)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Mentions > out[j].Mentions || out[i].Mentions == out[j].Mentions && out[i].Name < out[j].Name
	})
	return out
}

// maxWinsShown caps Wins and Absent: a card line, not the tracked list.
const maxWinsShown = 5

// countWins fills Wins, Absent and Engines on the canonical names, so a name
// variant's answer counts for the brand it was folded into.
func countWins(cs []Competitor, rs []Result, m *match.Matcher, merged map[string]int) {
	var queries, engines []string
	seenQ, seenE := map[string]bool{}, map[string]bool{}
	named := map[string]map[string]bool{}    // rival -> query -> named there
	without := map[string]map[string]int{}   // rival -> query -> answers naming it and not us
	byEngine := map[string]map[string]bool{} // rival -> engine -> named it
	for _, r := range rs {
		if !seenQ[r.Query] {
			seenQ[r.Query] = true
			queries = append(queries, r.Query)
		}
		if !seenE[r.Engine] {
			seenE[r.Engine] = true
			engines = append(engines, r.Engine)
		}
		if r.Missing {
			continue
		}
		seen := map[string]bool{}
		for _, b := range r.Brands {
			if brandKey(b) == "" || m.Mentioned(b, nil) {
				continue
			}
			name := canonicalBrand(b, merged)
			if seen[name] {
				continue
			}
			seen[name] = true
			if named[name] == nil {
				named[name], without[name], byEngine[name] = map[string]bool{}, map[string]int{}, map[string]bool{}
			}
			named[name][r.Query] = true
			byEngine[name][r.Engine] = true
			if !r.Mentioned {
				without[name][r.Query]++
			}
		}
	}
	for i := range cs {
		c := &cs[i]
		for _, q := range queries {
			if without[c.Name][q] > 0 {
				c.Wins = append(c.Wins, q)
			} else if !named[c.Name][q] {
				c.Absent = append(c.Absent, q)
			}
		}
		sort.SliceStable(c.Wins, func(a, b int) bool { return without[c.Name][c.Wins[a]] > without[c.Name][c.Wins[b]] })
		c.Wins, c.Absent = capList(c.Wins, maxWinsShown), capList(c.Absent, maxWinsShown)
		for _, e := range engines {
			if byEngine[c.Name][e] {
				c.Engines = append(c.Engines, e)
			}
		}
	}
}

func brandKey(b string) string {
	return strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(b))), " ")
}

// mergeBrands folds name variants together: "Plausible" and "Plausible
// Analytics" are one brand. The shorter name is the key, the count sums.
func mergeBrands(counts map[string]int) map[string]int {
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return len(keys[i]) < len(keys[j]) })
	canon := map[string]string{} // brandKey -> display name
	out := map[string]int{}
	for _, name := range keys {
		k := brandKey(name)
		target := name
		for ck, cname := range canon {
			if len(ck) >= 4 && strings.HasPrefix(k, ck+" ") {
				target = cname
				break
			}
		}
		if target == name {
			canon[k] = name
		}
		out[target] += counts[name]
	}
	return out
}

// canonicalBrand returns the merged display name for b given the merged set.
func canonicalBrand(b string, merged map[string]int) string {
	k := brandKey(b)
	best := b
	for name := range merged {
		nk := brandKey(name)
		if nk == k || len(nk) >= 4 && strings.HasPrefix(k, nk+" ") {
			if best == b || len(nk) < len(brandKey(best)) {
				best = name
			}
		}
	}
	return best
}

// maxSourceURLs is how many pages we show per host: enough to act on, short
// of a list nobody reads.
const maxSourceURLs = 3

func sources(as []engine.Answer, m *match.Matcher) []Source {
	counts := map[string]int{}
	pages := map[string][]string{}
	seen := map[string]bool{}
	for _, a := range as {
		for _, u := range a.CitedURLs {
			p, err := url.Parse(u)
			if err != nil || p.Hostname() == "" || p.Scheme != "http" && p.Scheme != "https" {
				continue
			}
			h := strings.TrimPrefix(strings.ToLower(p.Hostname()), "www.")
			counts[h]++
			// Engine text is untrusted, so only well-formed http(s) URLs of a
			// sane length are ever handed to the page as links.
			if !seen[u] && len(pages[h]) < maxSourceURLs && len(u) <= 300 {
				seen[u] = true
				pages[h] = append(pages[h], u)
			}
		}
	}
	var out []Source
	for h, c := range counts {
		out = append(out, Source{Host: h, Count: c, URLs: pages[h], Own: m.Mentioned("", []string{"https://" + h + "/"})})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Count > out[j].Count || out[i].Count == out[j].Count && out[i].Host < out[j].Host
	})
	return out
}

// losingFirst orders the tracked queries so the ones at least one engine
// answered without naming us come first, in diagnosis order, then the rest
// in their own order. Nothing is added or dropped.
func losingFirst(queries []string, diagnoses []Diagnosis) []string {
	tracked := map[string]bool{}
	for _, q := range queries {
		tracked[q] = true
	}
	out := make([]string, 0, len(queries))
	seen := map[string]bool{}
	for _, d := range diagnoses {
		if tracked[d.Query] && !seen[d.Query] {
			seen[d.Query] = true
			out = append(out, d.Query)
		}
	}
	for _, q := range queries {
		if !seen[q] {
			seen[q] = true
			out = append(out, q)
		}
	}
	return out
}

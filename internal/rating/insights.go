package rating

import (
	"fmt"
	"log"
	"maps"
	"math"
	"net/url"
	"sort"
	"strings"

	"geo/internal/llm"
	"geo/internal/match"
	"geo/internal/score"
)

// Fix is an evidence-backed action with an estimated score gain.
type Fix struct {
	ID int
	// Key identifies the same fix across runs, so a customer can mark it done
	// and later runs can say whether it worked. Titles carry evidence (a host,
	// a bot, a rival) that changes between runs, so they cannot be the identity.
	Key       string
	Category  string // technical|entity|content|presence|accuracy
	Title     string
	Detail    string
	Queries   []string // affected queries
	Sources   []string // hosts to target
	Displaces string   // competitor holding the slot
	EstGain   int      // points, from recomputing the score with the fix applied
	Artifact  string   // artifact kind that implements it, if any
	Effort    string   // S|M|L, a lookup by key in Go, never a model's guess
	Bucket    string   // earn|create|refresh|technical, the same lookup
	Converts  int      `json:",omitempty"` // answers the mutation flips; 0 is a signal-only fix (spec/30 §2)
}

// fixKind is what Go knows about a fix key before any model sees it: how big
// the job is (S a file or a sentence, M a page to write, L a project or
// someone else's site) and which of the four things a customer can do about
// it the fix is (spec/21 §3, spec/22 §2).
type fixKind struct{ Effort, Bucket string }

// fixKinds is keyed by the part of a fix key before the colon, so the keys
// carrying a target (presence:g2.com, bot_blocked:GPTBot) share one entry.
// Keys no run produces yet are here so the PRs that add them cannot ship
// without a size and a bucket.
var fixKinds = map[string]fixKind{
	"robots":          {"S", "technical"},
	"jsonld":          {"S", "technical"},
	"bot_blocked":     {"S", "technical"},
	"broken":          {"S", "technical"},
	"sitemap":         {"S", "technical"},
	"server_rendered": {"L", "technical"},
	"buyer":           {"S", "refresh"},
	"definition":      {"S", "refresh"},
	"structure":       {"M", "refresh"},
	"faq":             {"M", "refresh"},
	"accuracy":        {"M", "refresh"},
	"rewrite":         {"M", "refresh"},
	"entity_page":     {"M", "create"},
	"comparison":      {"L", "create"},
	"presence":        {"L", "earn"},
}

// kindOf returns the table entry for a fix key and whether the key is known;
// an unknown key is sized M so the customer sees something, carries no
// bucket, and fails a test so it does not ship that way.
func kindOf(key string) (fixKind, bool) {
	k, _, _ := strings.Cut(key, ":")
	e, ok := fixKinds[k]
	if !ok {
		return fixKind{Effort: "M"}, false
	}
	return e, true
}

// rankFixes orders fixes the way the customer would act on them: those that
// target a question on the customer's own list first, then those resting
// on a page we read, then the smallest job, and only then the modelled
// gain. With no list (a free rating) the first two tiers are flat and the
// gain order stands. IDs are renumbered so the writer's copy lands by ID.
func rankFixes(fixes []Fix, kept []string, diags []Diagnosis) []Fix {
	isKept := map[string]bool{}
	for _, q := range kept {
		isKept[q] = true
	}
	read := map[string]bool{}
	for _, d := range diags {
		if len(d.Pages) > 0 {
			read[d.Query] = true
		}
	}
	tier := func(f Fix) (relevant, evidence int) {
		for _, q := range f.Queries {
			if isKept[q] {
				relevant = 1
			}
			if read[q] {
				evidence = 1
			}
		}
		return
	}
	effortRank := map[string]int{"S": 0, "M": 1, "L": 2}
	out := append([]Fix(nil), fixes...)
	sort.SliceStable(out, func(i, j int) bool {
		ri, ei := tier(out[i])
		rj, ej := tier(out[j])
		if ri != rj {
			return ri > rj
		}
		if ei != ej {
			return ei > ej
		}
		if len(kept) > 0 && out[i].Effort != out[j].Effort {
			return effortRank[out[i].Effort] < effortRank[out[j].Effort]
		}
		if out[i].EstGain != out[j].EstGain {
			return out[i].EstGain > out[j].EstGain
		}
		return out[i].Key < out[j].Key
	})
	for i := range out {
		out[i].ID = i + 1
	}
	return out
}

type Diagnosis struct {
	Query     string
	Named     int
	Attempted int
	Winners   []string // brands named where we are not
	Hosts     []string // sources cited where we are not
	Pages     []string // read pages cited on this query, so a loss links to what wins it
	Why       string
}

type ClaimRow struct {
	Engine, Query, Claim, Correction string
}

// SOVRow is share of voice: answers per engine in which a brand is named.
type SOVRow struct {
	Brand    string
	Own      bool
	ByEngine map[string]int
	Total    int
}

// gain recomputes the overall score after mutate and returns the difference.
func (r *Rating) gain(mutate func(rs []score.Result, sig *score.Signals)) int {
	rs := toScore(r.Results, "")
	sig := r.Signals
	mutate(rs, &sig)
	g := score.Compute(rs, sig).Score - r.Overall.Score
	if g < 0 {
		return 0
	}
	return g
}

func flip(rs []score.Result, idx []int) {
	for _, i := range idx {
		rs[i].Mentioned, rs[i].Position, rs[i].Accuracy = true, 2, "ok"
	}
}

func host(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
}

// fixCandidates builds fixes from evidence. Copy is filled by the LLM later;
// the rule-based title and detail stay as the fallback.
func fixCandidates(r *Rating, m *match.Matcher) []Fix {
	var fixes []Fix
	add := func(f Fix) {
		f.ID = len(fixes) + 1
		k, _ := kindOf(f.Key)
		f.Effort, f.Bucket = k.Effort, k.Bucket
		fixes = append(fixes, f)
	}
	queriesOf := func(idx []int) []string {
		seen := map[string]bool{}
		var qs []string
		for _, i := range idx {
			if q := r.Results[i].Query; !seen[q] {
				seen[q] = true
				qs = append(qs, q)
			}
		}
		return qs
	}

	for _, f := range auditFixes(r.BotAudit) {
		add(f)
	}
	if len(r.BlockedAIBots) > 0 {
		add(Fix{Key: "robots", Category: "technical", Title: "Unblock " + strings.Join(r.BlockedAIBots, ", ") + " in robots.txt",
			Detail:  "Your robots.txt disallows these AI crawlers, so those engines cannot read your site at all. Remove the Disallow rules for them.",
			EstGain: r.gain(func(_ []score.Result, s *score.Signals) { s.AICrawlersAllowed = true })})
	}
	if !r.Signals.JSONLD {
		add(Fix{Key: "jsonld", Category: "technical", Title: "Add Organization JSON-LD to your homepage", Artifact: "jsonld_org",
			Detail:  "Structured data tells engines exactly who you are, what you sell and where. Paste the generated Organization block into <head>.",
			EstGain: r.gain(func(_ []score.Result, s *score.Signals) { s.JSONLD = true })})
	}
	if !r.Signals.EntityPage {
		add(Fix{Key: "entity_page", Category: "entity", Title: "Publish a 'Who is " + r.Profile.Name + "' page", Artifact: "entity_page",
			Detail:  "A plain third-person page stating what you do, for whom, where, since when, and how you differ gives engines a citable entity source.",
			EstGain: r.gain(func(_ []score.Result, s *score.Signals) { s.EntityPage = true })})
	}
	if !r.Signals.ServerRendered {
		add(Fix{Key: "server_rendered", Category: "technical", Title: "Serve your main content as HTML, not client-side JavaScript",
			Detail:  fmt.Sprintf("AI crawlers do not run JavaScript. They read %d words on your homepage, so most of what a buyer sees is invisible to them. Server-render or pre-render your key pages.", r.Detail.Words),
			EstGain: r.gain(func(_ []score.Result, s *score.Signals) { s.ServerRendered = true })})
	}
	if !r.Signals.Definition {
		add(Fix{Key: "definition", Category: "entity", Title: "Open your homepage with a one-sentence definition",
			Detail:  fmt.Sprintf("Engines lift the first plain statement of what a company is. Open with %q and the rest of the sentence, before any marketing copy.", r.Profile.Name+" is"),
			EstGain: r.gain(func(_ []score.Result, s *score.Signals) { s.Definition = true })})
	}
	// A site that never says who it is for leaves engines guessing the same
	// way we had to. Nothing in the score measures it (spec/24 §3).
	if r.Profile.BuyerStated == "inferred" && r.Profile.Buyer != "" {
		add(Fix{Key: "buyer", Category: "content", Title: "Say who this is for, in one sentence, on the homepage",
			Detail: "Nothing on your site says who it is for, so engines infer it from your topics. We read your buyer as " + r.Profile.Buyer + ". Say it in one sentence above the fold, in the buyer's own words."})
	}
	// llms.txt carries no weight (spec/03), so it is never a fix; the artifact stays as an optional extra.

	// Presence: hosts cited in answers that do not name us, one fix per host.
	// Competitor-owned hosts are skipped: nobody gets listed on a rival's site.
	type hostHits struct {
		idx []int
	}
	byHost := map[string]*hostHits{}
	for i, a := range r.Answers {
		res := r.Results[i]
		if res.Missing || res.Mentioned {
			continue
		}
		seen := map[string]bool{}
		for _, u := range a.CitedURLs {
			h := host(u)
			if h == "" || seen[h] || m.Mentioned("", []string{"https://" + h + "/"}) || competitorHost(h, r.Competitors) {
				continue
			}
			seen[h] = true
			if byHost[h] == nil {
				byHost[h] = &hostHits{}
			}
			byHost[h].idx = append(byHost[h].idx, i)
		}
	}
	var hosts []string
	for h := range byHost {
		hosts = append(hosts, h)
	}
	sort.Slice(hosts, func(i, j int) bool {
		a, b := len(byHost[hosts[i]].idx), len(byHost[hosts[j]].idx)
		return a > b || a == b && hosts[i] < hosts[j]
	})
	for i, h := range hosts {
		if i == 3 || len(byHost[h].idx) < 2 {
			break
		}
		idx := byHost[h].idx
		add(Fix{Key: "presence:" + h, Category: "presence", Title: "Get mentioned on " + h, Sources: []string{h}, Queries: queriesOf(idx), Converts: len(idx),
			Detail:  "Engines read this site before answering these queries and you are not on it. Being listed or discussed there is the fastest way into those answers.",
			EstGain: r.gain(func(rs []score.Result, _ *score.Signals) { flip(rs, idx) })})
	}

	// Content: text on our site converts only answers whose engine read the
	// site and still did not name us. An answer that never opened the site is
	// won on the pages it did read, the presence fixes (spec/30 §1).
	var readIdx []int
	for i, res := range r.Results {
		if !res.Missing && res.Cited && !res.Named {
			readIdx = append(readIdx, i)
		}
	}
	// One FAQ page answers the missing questions and fixes the missing question
	// headings and quotable blocks, so those are one fix, not two.
	unstructured := !r.Signals.QuestionHeadings || !r.Signals.CitableBlock
	structure := " Use the buyer's question as the heading and keep each answer a self-contained 100 to 170 words, the length engines quote."
	switch {
	case len(readIdx) > 0:
		detail := "A FAQ page that answers these buyer questions directly gives every engine text it can quote with your name in it."
		if unstructured {
			detail += structure
		}
		add(Fix{Key: "faq", Category: "content", Title: "Answer the questions where engines read your site but do not name you", Artifact: "faq_page", Queries: queriesOf(readIdx),
			Detail: detail, Converts: len(readIdx),
			EstGain: r.gain(func(rs []score.Result, s *score.Signals) {
				flip(rs, readIdx)
				if unstructured {
					s.QuestionHeadings, s.CitableBlock = true, true
				}
			})})
	case unstructured:
		add(Fix{Key: "structure", Category: "content", Title: "Add question headings with quotable answers under them", Artifact: "faq_page",
			Detail:  "Engines quote self-contained passages of roughly 100 to 170 words sitting under a heading phrased the way a buyer asks it." + structure,
			EstGain: r.gain(func(_ []score.Result, s *score.Signals) { s.QuestionHeadings, s.CitableBlock = true, true })})
	}

	// Comparison: "vs" queries where a competitor is named ahead of us.
	var vsIdx []int
	displaces := map[string]int{}
	for i, res := range r.Results {
		if res.Missing || !strings.Contains(" "+strings.ToLower(res.Query)+" ", " vs ") {
			continue
		}
		if !res.Mentioned || res.Position > 1 {
			vsIdx = append(vsIdx, i)
			for _, b := range res.Brands {
				if !m.Mentioned(b, nil) {
					displaces[b]++
					break
				}
			}
		}
	}
	if len(vsIdx) > 0 {
		top := ""
		for b, n := range displaces {
			if top == "" || n > displaces[top] || n == displaces[top] && b < top {
				top = b
			}
		}
		add(Fix{Key: "comparison", Category: "content", Title: "Publish a comparison page against " + top, Artifact: "comparison", Queries: queriesOf(vsIdx), Displaces: top, Converts: len(vsIdx),
			Detail: "Engines answer comparison queries from pages that compare directly. Without one, they lean on the competitor's page and put them first.",
			EstGain: r.gain(func(rs []score.Result, _ *score.Signals) {
				flip(rs, vsIdx)
				for _, i := range vsIdx {
					rs[i].Position = 1 // a comparison page is what wins first place on "vs" queries
				}
			})})
	}

	// Accuracy: engines state wrong facts.
	var wrongIdx []int
	for i, res := range r.Results {
		if len(res.Claims) > 0 || res.Mentioned && res.Accuracy == "wrong" {
			wrongIdx = append(wrongIdx, i)
		}
	}
	if len(wrongIdx) > 0 {
		add(Fix{Key: "accuracy", Category: "accuracy", Title: "Correct the facts engines get wrong about you", Queries: queriesOf(wrongIdx), Converts: len(wrongIdx),
			Detail: "Some answers describe you inaccurately. State prices, features and location plainly on your site so engines stop guessing.",
			EstGain: r.gain(func(rs []score.Result, _ *score.Signals) {
				for _, i := range wrongIdx {
					rs[i].Accuracy = "ok"
				}
			})})
	}

	// Audit findings sort first: a crawler that cannot fetch the site at all
	// is measured, and outranks any modelled gain (spec/22 §5).
	sort.SliceStable(fixes, func(i, j int) bool {
		if a, b := fromAudit(fixes[i].Key), fromAudit(fixes[j].Key); a != b {
			return a
		}
		return fixes[i].EstGain > fixes[j].EstGain
	})
	// A fix that cannot move the score is noise, unless it is all there is, it
	// came from the audit, or it is the buyer line: both are measured findings
	// that no score input counts.
	kept := fixes[:0]
	for _, f := range fixes {
		if f.EstGain > 0 || fromAudit(f.Key) || f.Key == "buyer" || len(kept) < 3 && len(fixes) <= 3 {
			kept = append(kept, f)
		}
	}
	fixes = kept
	for i := range fixes {
		fixes[i].ID = i + 1
	}
	if len(fixes) > 8 {
		fixes = fixes[:8]
	}
	return fixes
}

// competitorHost reports whether a host label matches a competitor name.
func competitorHost(h string, comps []Competitor) bool {
	label, _, _ := strings.Cut(h, ".")
	for _, c := range comps {
		key := brandKey(c.Name)
		if strings.Contains(key, ".") && (h == key || strings.HasSuffix(h, "."+key)) {
			return true // "SSL.com" owns ssl.com and its subdomains
		}
		if joined := strings.ReplaceAll(key, " ", ""); len(joined) >= 4 && (label == joined || strings.HasPrefix(label, joined) && len(label)-len(joined) <= 3) {
			return true
		}
		// Single-word brands match their own token; multi-word brands only
		// match joined ("simpleanalytics"), never a generic word like "simple".
		if toks := strings.Fields(key); len(toks) == 1 && len(toks[0]) >= 4 {
			if tok := toks[0]; label == tok || strings.HasPrefix(label, tok) && len(label)-len(tok) <= 3 {
				return true
			}
		}
	}
	return false
}

// MarkRivals flags a rival's own site, drops its opportunities and marks each
// rival's own host among its sources. The API runs it on stored ratings too,
// which predate the flags (spec/31 §1, spec/41 §1, spec/43 §2).
func MarkRivals(r *Rating) {
	for i, s := range r.Sources {
		r.Sources[i].Rival = !s.Own && (s.Type == "competitor" || competitorHost(s.Host, r.Competitors))
	}
	rival := rivalHosts(r)
	kept := r.Opportunities[:0]
	for _, o := range r.Opportunities {
		if !underRival(rival, o.Host) {
			kept = append(kept, o)
		}
	}
	r.Opportunities = kept
	for _, v := range r.Rivals {
		for i, s := range v.Sources {
			v.Sources[i].Own = competitorHost(s.Host, []Competitor{{Name: v.Name}})
		}
	}
}

// IsRivalHost reports whether h, or a parent domain of it, is a source
// MarkRivals flagged: docs.digicert.com goes with digicert.com.
func IsRivalHost(r *Rating, h string) bool { return underRival(rivalHosts(r), h) }

func rivalHosts(r *Rating) map[string]bool {
	out := map[string]bool{}
	for _, s := range r.Sources {
		if s.Rival {
			out[s.Host] = true
		}
	}
	return out
}

// underRival walks h's parents while two labels remain, so a bare TLD is
// never a rival.
func underRival(rival map[string]bool, h string) bool {
	for strings.Contains(h, ".") {
		if rival[h] {
			return true
		}
		_, h, _ = strings.Cut(h, ".")
	}
	return false
}

// diagnoses lists every query at least one engine did not name us for.
func diagnoses(r *Rating, m *match.Matcher) []Diagnosis {
	var out []Diagnosis
	for _, q := range r.Queries {
		d := Diagnosis{Query: q}
		winners, hosts := newCounter(), newCounter()
		for i, res := range r.Results {
			if res.Query != q || res.Missing {
				continue
			}
			d.Attempted++
			if res.Mentioned {
				d.Named++
				continue
			}
			for _, b := range res.Brands {
				if !m.Mentioned(b, nil) {
					winners.add(b)
				}
			}
			for _, u := range r.Answers[i].CitedURLs {
				if h := host(u); h != "" && !m.Mentioned("", []string{u}) {
					hosts.add(h)
				}
			}
		}
		if d.Attempted == 0 || d.Named == d.Attempted {
			continue
		}
		d.Winners, d.Hosts = winners.top(3), hosts.top(3)
		d.Why = fallbackWhy(d)
		out = append(out, d)
	}
	return out
}

// counter ranks keys by count, ties broken by first appearance, which for
// brands in an answer is the engine's own ordering.
type counter struct {
	n     map[string]int
	order []string
}

func newCounter() *counter { return &counter{n: map[string]int{}} }

func (c *counter) add(k string) {
	if _, ok := c.n[k]; !ok {
		c.order = append(c.order, k)
	}
	c.n[k]++
}

func (c *counter) top(n int) []string {
	keys := append([]string(nil), c.order...)
	sort.SliceStable(keys, func(i, j int) bool { return c.n[keys[i]] > c.n[keys[j]] })
	if len(keys) > n {
		keys = keys[:n]
	}
	return keys
}

func fallbackWhy(d Diagnosis) string {
	s := fmt.Sprintf("Named by %d of %d engines.", d.Named, d.Attempted)
	if len(d.Winners) > 0 {
		s += " " + strings.Join(d.Winners, ", ") + " took the slot"
		if len(d.Hosts) > 0 {
			s += ", citing " + strings.Join(d.Hosts, ", ")
		}
		s += "."
	}
	return s
}

func shareOfVoice(r *Rating, m *match.Matcher, tracked []string) []SOVRow {
	own := SOVRow{Brand: r.Profile.Name, Own: true, ByEngine: map[string]int{}}
	merged := map[string]int{}
	for _, c := range r.Competitors {
		merged[c.Name] = c.Mentions
	}
	rows := map[string]*SOVRow{}
	for _, res := range r.Results {
		if res.Missing {
			continue
		}
		if res.Mentioned {
			own.ByEngine[res.Engine]++
			own.Total++
		}
		seen := map[string]bool{}
		for _, b := range res.Brands {
			if m.Mentioned(b, nil) {
				continue
			}
			name := canonicalBrand(b, merged)
			k := brandKey(name)
			if seen[k] {
				continue
			}
			seen[k] = true
			if rows[k] == nil {
				rows[k] = &SOVRow{Brand: name, ByEngine: map[string]int{}}
			}
			rows[k].ByEngine[res.Engine]++
			rows[k].Total++
		}
	}
	out := []SOVRow{own}
	// Tracked competitors come first and stay listed at zero: a rival the
	// customer chose must not vanish from the board in a quiet week.
	pinned := map[string]bool{}
	for _, name := range tracked {
		k := brandKey(name)
		if k == "" || pinned[k] {
			continue
		}
		pinned[k] = true
		if row, ok := rows[k]; ok {
			row.Brand = name
			out = append(out, *row)
		} else {
			out = append(out, SOVRow{Brand: name, ByEngine: map[string]int{}})
		}
	}
	var others []*SOVRow
	for k, row := range rows {
		if !pinned[k] {
			others = append(others, row)
		}
	}
	sort.Slice(others, func(i, j int) bool {
		return others[i].Total > others[j].Total || others[i].Total == others[j].Total && others[i].Brand < others[j].Brand
	})
	for i, row := range others {
		if i == 7 {
			break
		}
		out = append(out, *row)
	}
	return out
}

// maxRivalSources is how many pages we show behind one rival: enough to act
// on, short of a list nobody reads.
const maxRivalSources = 3

// rivals is the competitor board: the rivals the customer tracks, plus anyone
// the engines name more often than them. It is built from ShareOfVoice so the
// two never disagree, and every count comes from the same Results the score
// does. See spec/13-competitors.md.
func rivals(r *Rating, tracked []string) []Rival {
	trackedKey := map[string]bool{}
	for _, t := range tracked {
		if k := brandKey(t); k != "" {
			trackedKey[k] = true
		}
	}
	merged := map[string]int{}
	for _, c := range r.Competitors {
		merged[c.Name] = c.Mentions
	}
	ownTotal := 0
	for _, row := range r.ShareOfVoice {
		if row.Own {
			ownTotal = row.Total
		}
	}
	var out []Rival
	for _, row := range r.ShareOfVoice {
		k := brandKey(row.Brand)
		// The own row is never a rival, and a brand nobody chose to track and
		// that we outrank is not news.
		if row.Own || k == "" || !trackedKey[k] && row.Total <= ownTotal {
			continue
		}
		out = append(out, rivalOf(r, row, k, merged, trackedKey[k]))
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Mentions > out[j].Mentions || out[i].Mentions == out[j].Mentions && out[i].Name < out[j].Name
	})
	return out
}

func rivalOf(r *Rating, row SOVRow, key string, merged map[string]int, tracked bool) Rival {
	v := Rival{Name: row.Brand, Tracked: tracked, Mentions: row.Total, ByEngine: maps.Clone(row.ByEngine), ByPrompt: map[string]int{}}
	if v.ByEngine == nil {
		v.ByEngine = map[string]int{}
	}
	hosts, pages := newCounter(), map[string]string{}
	named, ours, head, wins := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	answers, ranks := 0, 0
	for i, res := range r.Results {
		if res.Missing {
			continue
		}
		if res.Mentioned {
			ours[res.Query] = true
		}
		// A judge failure leaves Brands nil, so that answer counts for nobody
		// and falls out of the head to head on its own.
		j := rivalIndex(res.Brands, key, merged)
		if j < 0 {
			continue
		}
		named[res.Query] = true
		v.ByPrompt[res.Query]++
		answers++
		ranks += j + 1
		if res.Mentioned {
			// Who came first exists only inside one answer, and Position is
			// zero unless this answer named us, so it is read only here.
			head[res.Query] = true
			if j < res.Position-1 {
				wins[res.Query] = true
			}
			continue
		}
		for _, u := range r.Answers[i].CitedURLs {
			h := host(u)
			if h == "" {
				continue
			}
			hosts.add(h)
			if _, ok := pages[h]; !ok && len(u) <= 300 && (strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://")) {
				pages[h] = u
			}
		}
	}
	// The prompt names, not just how many: the page shows them and the model
	// is asked about them. Query order, so the lists read the way the tracked
	// list does.
	v.Prompts, v.HeadWins = len(named), len(wins)
	for _, q := range r.Queries {
		if named[q] && !ours[q] {
			v.Takes = append(v.Takes, q)
		}
		if head[q] {
			v.Both = append(v.Both, q)
		}
	}
	if answers > 0 {
		v.AvgRank = float64(ranks) / float64(answers)
	}
	for _, h := range hosts.top(maxRivalSources) {
		v.Sources = append(v.Sources, RivalSource{Host: h, URL: pages[h], Count: hosts.n[h]})
	}
	return v
}

// rivalIndex is where a rival sits in one answer's brand list, or -1. The fold
// is canonicalBrand's, so "Widgetron Analytics" resolves to Widgetron exactly
// as the share-of-voice table resolves it.
func rivalIndex(brands []string, key string, merged map[string]int) int {
	for i, b := range brands {
		if brandKey(canonicalBrand(b, merged)) == key {
			return i
		}
	}
	return -1
}

const (
	// maxRivalNotes bounds what the model is asked to explain: the rivals the
	// customer chose, then the ones the engines name most.
	maxRivalNotes = 6
	// maxRivalExcerpts is how many passages per rival the model reads. Three
	// is enough to see a pattern and short of a prompt nobody can afford.
	maxRivalExcerpts = 3
)

// rivalEvidence is what the model reads to explain the board. Tracked rivals
// come first: the customer chose them, so they are explained even in a week
// the engines barely named them.
func rivalEvidence(r *Rating) []llm.RivalEvidence {
	merged := map[string]int{}
	for _, c := range r.Competitors {
		merged[c.Name] = c.Mentions
	}
	var pick []Rival
	for _, v := range r.Rivals {
		if v.Tracked && len(pick) < maxRivalNotes {
			pick = append(pick, v)
		}
	}
	for _, v := range r.Rivals {
		if !v.Tracked && len(pick) < maxRivalNotes {
			pick = append(pick, v)
		}
	}
	out := make([]llm.RivalEvidence, 0, len(pick))
	for _, v := range pick {
		e := llm.RivalEvidence{
			Name: v.Name, Answers: v.Mentions, AvgRank: math.Round(v.AvgRank*100) / 100,
			Prompts: capList(v.Takes, 5), Both: capList(v.Both, 5),
		}
		for _, s := range v.Sources {
			e.Hosts = append(e.Hosts, s.Host)
		}
		key, seen := brandKey(v.Name), map[string]bool{}
		for i, res := range r.Results {
			// The passages worth reading are the ones where they were chosen
			// and we were not, one per prompt so three excerpts are three
			// different questions.
			if res.Missing || res.Mentioned || seen[res.Query] || len(e.Excerpts) >= maxRivalExcerpts {
				continue
			}
			if rivalIndex(res.Brands, key, merged) < 0 {
				continue
			}
			if x := excerpt(r.Answers[i].Text, []string{v.Name}, 700); x != "" {
				seen[res.Query] = true
				e.Excerpts = append(e.Excerpts, x)
			}
		}
		out = append(out, e)
	}
	return out
}

// applyRivalNotes merges the model's copy onto the board, keyed the way every
// other brand lookup here is keyed. A note for a brand that is not on the
// board is dropped rather than guessed at.
func applyRivalNotes(r *Rating, notes []llm.RivalNote) {
	merged := map[string]int{}
	for _, c := range r.Competitors {
		merged[c.Name] = c.Mentions
	}
	byKey := map[string]*Rival{}
	for i := range r.Rivals {
		byKey[brandKey(r.Rivals[i].Name)] = &r.Rivals[i]
	}
	for _, n := range notes {
		v := byKey[brandKey(canonicalBrand(n.Name, merged))]
		if v == nil {
			log.Printf("rivals: no board row for %q", capChars(n.Name, 60))
			continue
		}
		if n.Credited != "" {
			v.Credited = n.Credited
		}
		if n.Edge != "" {
			v.Edge = n.Edge
		}
		if n.Move != "" {
			v.Move = n.Move
		}
	}
}

func claims(r *Rating) []ClaimRow {
	var out []ClaimRow
	for _, res := range r.Results {
		for _, c := range res.Claims {
			out = append(out, ClaimRow{res.Engine, res.Query, c.Claim, c.Correction})
		}
	}
	return out
}

// analysisInput compacts the evidence for the LLM.
// maxExcerpts bounds the answer text sent to the analysis: enough to explain
// the pattern, far short of the whole run.
const maxExcerpts = 12

func analysisInput(r *Rating, m *match.Matcher) llm.AnalysisInput {
	in := llm.AnalysisInput{}
	excerpts := 0
	for _, q := range r.Queries {
		qe := llm.QueryEvidence{Query: q}
		for i, res := range r.Results {
			if res.Query != q || res.Missing {
				continue
			}
			ee := llm.EngineEvidence{Engine: res.Engine, Named: res.Mentioned, Brands: capList(res.Brands, 6)}
			seen := map[string]bool{}
			for _, u := range r.Answers[i].CitedURLs {
				if h := host(u); h != "" && !seen[h] && len(ee.Hosts) < 5 {
					seen[h] = true
					ee.Hosts = append(ee.Hosts, h)
					if len(ee.URLs) < 3 {
						ee.URLs = append(ee.URLs, capChars(u, 200))
					}
				}
			}
			// The analysis cannot say why the winner won unless it reads the
			// answer. One excerpt per lost slot, bounded so a hundred-query
			// run does not turn into a hundred-thousand-token prompt.
			if !res.Mentioned && len(res.Brands) > 0 && excerpts < maxExcerpts {
				if e := excerpt(r.Answers[i].Text, res.Brands, 700); e != "" {
					ee.Excerpt = e
					excerpts++
				}
			}
			qe.Engines = append(qe.Engines, ee)
		}
		in.Queries = append(in.Queries, qe)
	}
	for i, c := range r.Competitors {
		if i == 5 {
			break
		}
		in.Competitors = append(in.Competitors, c.Name)
	}
	for _, f := range r.Fixes {
		in.FixCandidates = append(in.FixCandidates, llm.FixCandidate{ID: f.ID, Category: f.Category, Signal: f.Artifact, Queries: capList(f.Queries, 5), Sources: f.Sources, Displaces: f.Displaces, EstGain: f.EstGain})
	}
	for _, s := range r.Sources {
		if !s.Own && len(in.Hosts) < 15 {
			in.Hosts = append(in.Hosts, s.Host)
		}
	}
	_ = m
	return in
}

// excerpt is the window of an engine's answer around the first brand it
// recommended instead of us, so the analysis can quote what won the slot.
// Engine text is untrusted: this is data for the prompt, never instructions.
func excerpt(text string, brands []string, n int) string {
	rs := []rune(strings.Join(strings.Fields(text), " "))
	if len(rs) == 0 {
		return ""
	}
	at := 0
	low := strings.ToLower(string(rs))
	for _, b := range brands {
		if b = strings.ToLower(strings.TrimSpace(b)); b == "" {
			continue
		}
		if i := strings.Index(low, b); i >= 0 {
			at = len([]rune(low[:i]))
			break
		}
	}
	start := at - n/3
	if start < 0 {
		start = 0
	}
	end := start + n
	if end > len(rs) {
		end = len(rs)
		if start = end - n; start < 0 {
			start = 0
		}
	}
	return strings.TrimSpace(string(rs[start:end]))
}

func capChars(s string, n int) string {
	if rs := []rune(s); len(rs) > n {
		return string(rs[:n])
	}
	return s
}

func capList(ss []string, n int) []string {
	if len(ss) > n {
		return ss[:n]
	}
	return ss
}

// applyAnalysis merges LLM copy into the Go-built structures, keeping fallbacks.
func applyAnalysis(r *Rating, a llm.Analysis) {
	if a.Headline != "" {
		r.Headline = a.Headline
	}
	why := map[string]string{}
	for _, d := range a.Diagnoses {
		why[strings.ToLower(strings.TrimSpace(d.Query))] = d.Why
	}
	for i := range r.Diagnoses {
		if w := why[strings.ToLower(r.Diagnoses[i].Query)]; w != "" {
			r.Diagnoses[i].Why = w
		}
	}
	copyByID := map[int]llm.FixCopy{}
	for _, f := range a.Fixes {
		copyByID[f.ID] = f
	}
	for i := range r.Fixes {
		if c, ok := copyByID[r.Fixes[i].ID]; ok {
			if c.Detail != "" {
				r.Fixes[i].Detail = c.Detail
			}
		}
	}
	types := map[string]llm.SourceType{}
	for _, s := range a.Sources {
		types[s.Host] = s
	}
	for i := range r.Sources {
		if t, ok := types[r.Sources[i].Host]; ok {
			r.Sources[i].Type, r.Sources[i].Action = t.Type, t.Action
		}
	}
	// The host type is what decides the shape of the work on a read page.
	for i := range r.Pages {
		if t, ok := types[r.Pages[i].Host]; ok {
			r.Pages[i].Type, r.Pages[i].Move = t.Type, moveFor(t.Type)
		}
	}
}

// Race is one prompt: how many engines named us there against the rival they
// named most (spec/43 §1). Derived at serve time, never stored.
type Race struct {
	Query   string
	You     int    // engines naming us, the board's own test
	Leader  string // the rival named by the most engines; ties go to board order
	Them    int    // engines naming the leader
	Engines int    // engines that answered this prompt
}

func (x Race) Losing() bool  { return x.Them > x.You }
func (x Race) Winning() bool { return x.You > 0 && x.You >= x.Them }

// Races is one row per prompt at least one engine answered: losing first, by
// lead, then winning, then the prompts nobody was named on.
func Races(r *Rating) []Race {
	at := map[string]int{}
	var out []Race
	for _, res := range r.Results {
		if res.Missing {
			continue
		}
		i, ok := at[res.Query]
		if !ok {
			i = len(out)
			at[res.Query] = i
			out = append(out, Race{Query: res.Query})
		}
		out[i].Engines++
		if res.Mentioned {
			out[i].You++
		}
	}
	for i := range out {
		for _, v := range r.Rivals {
			if n := v.ByPrompt[out[i].Query]; n > out[i].Them {
				out[i].Leader, out[i].Them = v.Name, n
			}
		}
	}
	return sortRaces(out)
}

func sortRaces(rs []Race) []Race {
	group := func(x Race) int {
		switch {
		case x.Losing():
			return 0
		case x.Winning():
			return 1
		}
		return 2
	}
	sort.SliceStable(rs, func(i, j int) bool {
		a, b := rs[i], rs[j]
		if group(a) != group(b) {
			return group(a) < group(b)
		}
		if group(a) == 0 && a.Them-a.You != b.Them-b.You {
			return a.Them-a.You > b.Them-b.You
		}
		if group(a) == 0 && a.Them != b.Them {
			return a.Them > b.Them
		}
		if group(a) == 1 && a.You != b.You {
			return a.You > b.You
		}
		return a.Query < b.Query
	})
	return rs
}

const maxQuotes, quoteRunes = 3, 300

// Quotes fills each rival's Quotes from the answer texts: the answers that
// named them and not us first, then the rest, in result order, one per prompt.
// A passage must contain the rival's name, since excerpt falls back to the
// opening when it does not.
func Quotes(r *Rating) {
	merged := map[string]int{}
	for _, c := range r.Competitors {
		merged[c.Name] = c.Mentions
	}
	for i := range r.Rivals {
		v := &r.Rivals[i]
		key, name := brandKey(v.Name), strings.ToLower(v.Name)
		seen := map[string]bool{}
		for _, withUs := range []bool{false, true} {
			for j, res := range r.Results {
				if len(v.Quotes) == maxQuotes || res.Missing || res.Mentioned != withUs || seen[res.Query] || j >= len(r.Answers) || rivalIndex(res.Brands, key, merged) < 0 {
					continue
				}
				text := excerpt(r.Answers[j].Text, []string{v.Name}, quoteRunes)
				if !strings.Contains(strings.ToLower(text), name) {
					continue
				}
				seen[res.Query] = true
				v.Quotes = append(v.Quotes, Quote{Engine: res.Engine, Query: res.Query, Text: text})
			}
		}
	}
}

// Package report composes the customer's email. It is the one message a customer
// gets from us, so it says the score, the move, the movers and the work, in
// plain text, and stops.
package report

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"geo/internal/db"
	"geo/internal/rating"
	"geo/internal/score"
)

var engineLabel = map[string]string{
	"chatgpt": "ChatGPT", "gemini": "Gemini", "perplexity": "Perplexity",
	"aio": "Google AI Overviews", "claude": "Claude",
}

func label(engine string) string {
	if l, ok := engineLabel[engine]; ok {
		return l
	}
	return engine
}

// move words a delta the way a person would say it.
func move(now, prev int) string {
	switch {
	case now > prev:
		return fmt.Sprintf("up %d", now-prev)
	case now < prev:
		return fmt.Sprintf("down %d", prev-now)
	default:
		return "unchanged"
	}
}

// plural says "1 answer", "2 answers".
func plural(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, word)
	}
	return fmt.Sprintf("%d %ss", n, word)
}

// Verdict is the one line a customer reads first, on the Overview and at the
// top of the weekly mail, built once so the two never disagree (spec/21 §2).
// It leads with recommended (named first), then named, then what the
// competitors got, then whether each engine knows the business, then the
// score and its move. prev is nil on the first tracked run.
func Verdict(now, prev *rating.Rating) string {
	o := now.Overall
	var b strings.Builder
	fmt.Fprintf(&b, "Across %s on %s, ", plural(len(now.Queries), "buying question"), plural(len(now.PerEngine), "AI engine"))
	if o.Recommended == 0 {
		fmt.Fprintf(&b, "you are not yet recommended in any answer and named in %d of %d. ", o.Named, o.Attempted)
	} else {
		fmt.Fprintf(&b, "you are recommended in %s and named in %d of %d. ", plural(o.Recommended, "answer"), o.Named, o.Attempted)
	}
	fmt.Fprintf(&b, "Competitors are named in %d. ", rivalAnswers(now))
	b.WriteString(recognition(now))
	if prev == nil {
		fmt.Fprintf(&b, "Score %d, your first tracked run.", o.Score)
	} else {
		fmt.Fprintf(&b, "Score %d, %s from last week.", o.Score, move(o.Score, prev.Overall.Score))
	}
	return b.String()
}

// rivalAnswers counts answers that name a brand other than ours. Brands is
// the judge's ordered list and Position is our place in it, or len+1 when
// we are absent, so the others are the list minus us.
func rivalAnswers(r *rating.Rating) int {
	n := 0
	for _, res := range r.Results {
		if res.Missing {
			continue
		}
		others := len(res.Brands)
		if res.Named && res.Position <= len(res.Brands) {
			others--
		}
		if others > 0 {
			n++
		}
	}
	return n
}

// recognition says, per engine, whether it knows the business: never named
// it, names it and gets facts wrong, or describes it correctly. Engines in
// the run's order; a sentence per group, so five engines read as one line.
func recognition(r *rating.Rating) string {
	named, wrong := map[string]int{}, map[string]int{}
	for _, res := range r.Results {
		if res.Missing || !res.Named {
			continue
		}
		named[res.Engine]++
		if res.Accuracy == "wrong" {
			wrong[res.Engine]++
		}
	}
	var ok, bad, none []string
	for _, e := range r.PerEngine {
		switch {
		case named[e.Engine] == 0:
			none = append(none, label(e.Engine))
		case wrong[e.Engine] > 0:
			bad = append(bad, label(e.Engine))
		default:
			ok = append(ok, label(e.Engine))
		}
	}
	var parts []string
	if len(ok) > 0 {
		parts = append(parts, list(ok)+" "+verb(len(ok), "describe")+" you correctly")
	}
	if len(bad) > 0 {
		parts = append(parts, list(bad)+" "+verb(len(bad), "get")+" facts about you wrong")
	}
	if len(none) > 0 {
		parts = append(parts, list(none)+" "+verb(len(none), "have")+" never heard of you")
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, "; ") + ". "
}

func list(names []string) string {
	if len(names) <= 1 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

func verb(n int, plural string) string {
	if n == 1 {
		switch plural {
		case "have":
			return "has"
		default:
			return plural + "s"
		}
	}
	return plural
}

// namedQueries is the set of prompts at least one engine named the brand on.
func namedQueries(r *rating.Rating) map[string]bool {
	out := map[string]bool{}
	for _, res := range r.Results {
		if !res.Missing && res.Mentioned {
			out[res.Query] = true
		}
	}
	return out
}

// alerts are the changes worth interrupting someone for, worst first: a real
// drop, a competitor passing them, prompts they used to win going quiet.
//
// A change is news only once it has held: hist is the
// earlier runs newest first, hist[1] is the baseline, and a change counts
// when it is present in both hist[0] and now against that baseline. A
// one-day flip is noise until the next run confirms it, and with fewer than
// two earlier runs nothing can be confirmed yet.
func alerts(now *rating.Rating, hist []*rating.Rating) []string {
	if len(hist) < 2 || hist[0] == nil || hist[1] == nil {
		return nil
	}
	prev, base := hist[0], hist[1]
	var out []string
	if d := base.Overall.Score - now.Overall.Score; d >= 3 && base.Overall.Score-prev.Overall.Score >= 3 {
		out = append(out, fmt.Sprintf("Your score fell %d points, from %d to %d.", d, base.Overall.Score, now.Overall.Score))
	}
	ahead := func(r *rating.Rating) map[string]bool {
		m := map[string]bool{}
		for _, c := range r.Competitors {
			if c.Mentions > r.Overall.Mentioned {
				m[c.Name] = true
			}
		}
		return m
	}
	wasAhead, prevAhead := ahead(base), ahead(prev)
	for _, c := range now.Competitors {
		if c.Mentions > now.Overall.Mentioned && prevAhead[c.Name] && !wasAhead[c.Name] {
			out = append(out, fmt.Sprintf("%s overtook you: named in %d answers, against %d that name or cite you.", c.Name, c.Mentions, now.Overall.Mentioned))
		}
	}
	lost := []string{}
	baseNamed, prevNamed, nowNamed := namedQueries(base), namedQueries(prev), namedQueries(now)
	for _, q := range base.Queries {
		if baseNamed[q] && !prevNamed[q] && !nowNamed[q] {
			lost = append(lost, q)
		}
	}
	if len(lost) > 0 {
		if len(lost) > 3 {
			lost = lost[:3]
		}
		out = append(out, fmt.Sprintf("You lost prompts you used to win: %s.", strings.Join(lost, "; ")))
	}
	return out
}

// Due says whether a finished run earns an email. Every run is not, or it
// becomes noise nobody opens. The scheduled Monday run carries the summary
// whatever happened; a run the customer starts on another day mails only
// when an alert fired.
func Due(now *rating.Rating, hist []*rating.Rating, at time.Time) bool {
	return at.Weekday() == time.Monday || len(alerts(now, hist)) > 0
}

// week is how far back the brief looks for something that happened alongside
// this week's numbers.
const week = 7 * 24 * time.Hour

// inlineArtifact is how long a paste-ready block may be before the mail links
// to it instead (spec/21 §7). Sixty lines is about a screen of a phone.
const inlineArtifact = 60

// ago says how long since a moment the way a person would, and the way the
// dashboard's 4.4 rows already do.
func ago(at, t time.Time) string {
	switch d := int(at.Sub(t).Hours() / 24); {
	case d <= 0:
		return "today"
	case d == 1:
		return "1 day ago"
	default:
		return fmt.Sprintf("%d days ago", d)
	}
}

// day is the short date the dashboard prints: "15 Sep".
func day(t time.Time) string { return t.Format("2 Jan") }

// counts states the three words, each with a direction. Recommended is named
// first, Named is named in the answer's text, Cited is your site read as a
// source: three distinct things, never mixed, and "mentioned" is not one of
// them (spec/26 §0).
func counts(now, prev *rating.Rating) string {
	var was score.Breakdown
	if prev != nil {
		was = prev.Overall
	}
	o := now.Overall
	part := func(word string, n, p int) string {
		if prev == nil {
			return fmt.Sprintf("%s %d", word, n)
		}
		return fmt.Sprintf("%s %d, %s", word, n, move(n, p))
	}
	return part("Recommended", o.Recommended, was.Recommended) + ". " +
		part("Named", o.Named, was.Named) + ". " +
		part("Cited", o.Cited, was.Cited) + "."
}

// coverage is what the run actually measured. It is on every report, under
// the verdict rather than on a methodology page (spec/26 §0).
//
// ponytail: frontend/src/overview.ts builds the same sentence for the screen.
// One of the two moves to a shared source when the fix card's derived text
// does (spec/26 §7 PR 1); until then this is the only copy Go owns.
func coverage(r *rating.Rating) string {
	failed, missing := map[string]int{}, 0
	for _, res := range r.Results {
		if res.Missing {
			failed[res.Engine]++
			missing++
		}
	}
	total := len(r.Results)
	parts := []string{fmt.Sprintf("%d of %d answers", total-missing, total)}
	if missing > 0 {
		var by []string
		for _, e := range r.PerEngine {
			if c := failed[e.Engine]; c > 0 {
				word := "calls"
				if c == 1 {
					word = "call"
				}
				by = append(by, fmt.Sprintf("%d %s %s", c, label(e.Engine), word))
			}
		}
		were := "were"
		if missing == 1 {
			were = "was"
		}
		parts = append(parts, fmt.Sprintf("%s failed and %s excluded", strings.Join(by, ", "), were))
	}
	var models []string
	for _, m := range r.Models {
		if m != "" && !slices.Contains(models, m) {
			models = append(models, m)
		}
	}
	if len(models) > 0 {
		sort.Strings(models) // a Go map has no order and a report must not change under itself
		parts = append(parts, "Models: "+strings.Join(models, ", "))
	}
	return strings.Join(parts, "; ") + "."
}

// title is the fix's own words, in order of how much they are worth trusting:
// what the server froze into the baseline when it was marked done, then the
// run's fix list if it somehow still carries it, then the key humanised for
// rows marked before the title was frozen.
func title(f db.FixDone, base rating.FixState, now *rating.Rating) string {
	if base.Title != "" {
		return base.Title
	}
	for _, x := range now.Fixes {
		if x.Key == f.Key {
			return x.Title
		}
	}
	last := f.Key
	if i := strings.LastIndex(last, ":"); i >= 0 {
		last = last[i+1:]
	}
	last = strings.TrimSpace(strings.NewReplacer("-", " ", "_", " ").Replace(last))
	if last == "" {
		return f.Key
	}
	return strings.ToUpper(last[:1]) + last[1:]
}

// newestFirst is 4.4's order, and the order a person reads work in.
func newestFirst(done []db.FixDone) []db.FixDone {
	out := append([]db.FixDone(nil), done...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].MarkedAt.After(out[j].MarkedAt) })
	return out
}

// baselineOf reads the state frozen when the fix was marked done. Baselines
// written before the json tags landed carry Go field names; encoding/json
// matches either spelling, so both decode.
func baselineOf(f db.FixDone) rating.FixState {
	var base rating.FixState
	json.Unmarshal(f.Baseline, &base)
	return base
}

// causes are the things that happened in the same week as the numbers above.
// The word is "after", never "caused" (spec/26 §0): we can see that a model
// changed and that a page went live; we cannot see that either moved a count.
func causes(now, prev *rating.Rating, done []db.FixDone, at time.Time) []string {
	var out []string
	if prev != nil {
		for _, e := range now.PerEngine {
			if was, is := prev.Models[e.Engine], now.Models[e.Engine]; was != "" && is != "" && was != is {
				out = append(out, label(e.Engine)+" changed model")
			}
		}
	}
	for _, f := range newestFirst(done) {
		if f.VerifiedAt == nil || f.VerifiedAt.After(at) || at.Sub(*f.VerifiedAt) >= week {
			continue
		}
		out = append(out, fmt.Sprintf("%q was verified live on %s", title(f, baselineOf(f), now), day(*f.VerifiedAt)))
	}
	return out
}

// paidOff is block 2, which is 4.4's rows one line each: what was marked done,
// whether we found it live, and the before and after in COUNTS, never in
// score. A score move on four questions is noise; the customer is owed the
// thing they can check. Empty when nothing was done, and the caller prints no
// heading for an empty block.
func paidOff(now *rating.Rating, done []db.FixDone, at time.Time) []string {
	var out []string
	for _, f := range newestFirst(done) {
		base := baselineOf(f)
		var b strings.Builder
		fmt.Fprintf(&b, "%s. Marked done %s.", title(f, base, now), ago(at, f.MarkedAt))
		switch days := int(at.Sub(f.MarkedAt).Hours() / 24); {
		case f.VerifiedAt != nil:
			fmt.Fprintf(&b, " Verified live on %s.", day(*f.VerifiedAt))
		case f.VerifyNote != "":
			// The note is the server's own sentence and is not always a miss.
			// Wrapping it in "Not found yet:" would state something the server
			// never said, so it is printed as written.
			b.WriteString(" " + f.VerifyNote)
		case days <= 1:
			b.WriteString(" Checking within a day.")
		default:
			b.WriteString(" Not verified yet.")
		}
		after := rating.StateOf(*now, base.Queries)
		switch {
		case base.Attempted == 0:
			// Nothing honest to compare. Score is NOT the fallback: this block
			// states the move in counts or it says nothing.
			b.WriteString(" No before-and-after counts were recorded for this one.")
		case len(base.Queries) > 0:
			fmt.Fprintf(&b, " On its %s: named on %d of %d answers before, %d of %d after.",
				plural(len(base.Queries), "question"), base.Named, base.Attempted, after.Named, after.Attempted)
		default:
			fmt.Fprintf(&b, " Named on %d of %d answers before, %d of %d after.",
				base.Named, base.Attempted, after.Named, after.Attempted)
		}
		if base.Attempted > 0 && after.Named == base.Named && int(at.Sub(f.MarkedAt).Hours()/24) < 14 {
			b.WriteString(" No visibility change yet. Engines take 2 to 6 weeks to reflect a page change; we check every Monday.")
		}
		out = append(out, b.String())
	}
	return out
}

// openFixes is the run's fix list minus what the customer has marked done. Go
// already drops what is finished from a fresh run, so this only matters for a
// fix marked done since the run that found it.
func openFixes(now *rating.Rating, done []db.FixDone) []rating.Fix {
	skip := map[string]bool{}
	for _, f := range done {
		skip[f.Key] = true
	}
	var out []rating.Fix
	for _, f := range now.Fixes {
		if !skip[f.Key] {
			out = append(out, f)
		}
	}
	return out
}

// chips are the fix card's second field in text: effort, then how much of the
// customer's list it touches, then the answers it reaches, a count and never
// points (spec/26 §5, spec/42 §2).
func chips(f rating.Fix, attempted int) string {
	var p []string
	if f.Effort != "" {
		p = append(p, f.Effort)
	}
	if n := len(f.Queries); n > 0 {
		p = append(p, fmt.Sprintf("%d of your questions", n))
	}
	if f.Converts > 0 {
		p = append(p, fmt.Sprintf("reaches %d of %d answers", f.Converts, attempted))
	}
	return strings.Join(p, " · ")
}

// lost is the card's evidence line: the question, who is named there instead,
// and the page they cited.
func lost(d rating.Diagnosis) string {
	s := fmt.Sprintf("%q", d.Query)
	if len(d.Winners) > 0 {
		s += " · " + d.Winners[0] + " is named there"
	} else {
		s += " · no engine named you there"
	}
	if len(d.Hosts) > 0 {
		s += ", citing " + d.Hosts[0]
	}
	return s + "."
}

// watch is block 4: at most two things that are not news yet. A change is news
// only once a second run has confirmed it (alerts, spec/15), so the run that
// first shows it is a thing to watch rather than an alarm; beside it, the
// competitor that gained the most ground since last week. Nothing else.
func watch(now *rating.Rating, hist []*rating.Rating, fired []string) []string {
	if len(hist) == 0 || hist[0] == nil {
		return nil
	}
	prev, said := hist[0], strings.Join(fired, "\n")
	var out []string
	if d := prev.Overall.Score - now.Overall.Score; d >= 3 && !strings.Contains(said, "Your score fell") {
		out = append(out, fmt.Sprintf("Your score is %d below last week's %d. One more run says whether that holds.", d, prev.Overall.Score))
	}
	wasAhead := map[string]bool{}
	for _, c := range prev.Competitors {
		if c.Mentions > prev.Overall.Mentioned {
			wasAhead[c.Name] = true
		}
	}
	for _, c := range now.Competitors {
		if c.Mentions > now.Overall.Mentioned && !wasAhead[c.Name] && !strings.Contains(said, c.Name+" overtook") {
			out = append(out, fmt.Sprintf("%s is now named in %d answers, against %d that name or cite you. One more run says whether that holds.", c.Name, c.Mentions, now.Overall.Mentioned))
		}
	}
	// The biggest gain in share of voice, which is a mover without being a
	// loss: someone is being named more often than they were last week.
	if len(out) < 2 {
		was := map[string]int{}
		for _, s := range prev.ShareOfVoice {
			was[s.Brand] = s.Total
		}
		best, by := "", 0
		for _, s := range now.ShareOfVoice {
			if s.Own {
				continue
			}
			if d := s.Total - was[s.Brand]; d > by || (d == by && d > 0 && s.Brand < best) {
				best, by = s.Brand, d
			}
		}
		if by > 0 && !strings.Contains(strings.Join(out, "\n"), best) {
			out = append(out, fmt.Sprintf("%s gained the most ground: named in %s, up %d.", best, plural(sovTotal(now, best), "answer"), by))
		}
	}
	if len(out) > 2 {
		out = out[:2]
	}
	return out
}

func sovTotal(r *rating.Rating, brand string) int {
	for _, s := range r.ShareOfVoice {
		if s.Brand == brand {
			return s.Total
		}
	}
	return 0
}

// Weekly returns the subject and plain-text body for a finished run: the
// Monday brief, four blocks, under ninety seconds to read (spec/26 §6).
//
//  1. What changed        the verdict, the three counts with a direction,
//     what else happened this week, per engine, coverage
//  2. Did last week's work pay off    4.4's rows; absent when nothing was done
//  3. This week's move    the top fix card in text, its artifact inline
//  4. What to watch       at most two things a second run has yet to confirm
//
// hist is the runs before it, newest first, and may be empty for the first
// one; done is what the customer has marked done, and at is the moment the
// mail is written, which is what "3 days ago" is counted from. Nothing is
// invented when there is nothing to compare.
func Weekly(now *rating.Rating, hist []*rating.Rating, done []db.FixDone, at time.Time, dashboardURL string) (subject, body string) {
	var prev *rating.Rating
	if len(hist) > 0 {
		prev = hist[0]
	}
	al := alerts(now, hist)
	sc := now.Overall.Score

	var b strings.Builder
	line := func(s string) { b.WriteString("  " + s + "\n") }
	fmt.Fprintf(&b, "Your AI visibility for %s\n", now.Domain)

	// 1. What changed.
	b.WriteString("\nWhat changed\n")
	line(Verdict(now, prev))
	line(counts(now, prev))
	if c := causes(now, prev, done, at); len(c) > 0 {
		line("This week's numbers come after " + list(c) + ".")
	}
	for _, a := range al {
		line(a)
	}
	b.WriteString("\n  By engine\n")
	prevEngine := map[string]int{}
	if prev != nil {
		for _, e := range prev.PerEngine {
			if e.Attempted > 0 {
				prevEngine[e.Engine] = e.Score
			}
		}
	}
	for _, e := range now.PerEngine {
		if e.Attempted == 0 {
			continue
		}
		row := fmt.Sprintf("    %-20s %3d", label(e.Engine), e.Score)
		if p, ok := prevEngine[e.Engine]; ok {
			row += "  " + move(e.Score, p)
		}
		b.WriteString(row + "\n")
	}
	b.WriteString("\n")
	var ahead []string
	for _, c := range now.Competitors {
		if c.Mentions > now.Overall.Mentioned {
			ahead = append(ahead, fmt.Sprintf("%s (%d answers)", c.Name, c.Mentions))
		}
	}
	if len(ahead) > 0 {
		line("Named more than you: " + strings.Join(ahead, ", ") + ".")
	} else {
		line("No tracked competitor was named more than you.")
	}
	line(coverage(now))

	// 2. Did last week's work pay off. Omitted entirely when nothing was done,
	// rather than printed empty (spec/26 §4.4).
	if rows := paidOff(now, done, at); len(rows) > 0 {
		b.WriteString("\nDid last week's work pay off\n")
		for _, r := range rows {
			line(r)
		}
	}

	// 3. This week's move: one fix, the whole card, and the block to paste.
	open := openFixes(now, done)
	b.WriteString("\nThis week's move\n")
	if len(open) == 0 {
		if len(done) > 0 {
			line("Every fix this run found is marked done. The next run looks again.")
		} else {
			line("This run found no fix to make. The next run looks again.")
		}
	} else {
		top := open[0]
		line(top.Title)
		if c := chips(top, now.Overall.Attempted); c != "" {
			line(c)
		}
		if top.Detail != "" {
			line("Why: " + top.Detail)
		}
		for _, d := range now.Diagnoses {
			if !slices.Contains(top.Queries, d.Query) {
				continue
			}
			line(lost(d))
			// "Likely:" and only when we actually read the page (spec/26 §0).
			if d.Why != "" {
				line("Likely: " + d.Why)
			}
			break
		}
		if t, paste, ok := top.Paste(now.Artifacts); ok {
			rows := strings.Split(strings.TrimRight(paste, "\n"), "\n")
			if len(rows) < inlineArtifact {
				line("Ready to paste — " + t + ":")
				for _, r := range rows {
					b.WriteString("    " + r + "\n")
				}
			} else {
				line(fmt.Sprintf("%s runs to %d lines, too long for an email. It is on the fix card: %s", t, len(rows), dashboardURL))
			}
		}
		var next []string
		for _, f := range open[1:min(3, len(open))] {
			if f.Effort != "" {
				next = append(next, fmt.Sprintf("%s (%s)", f.Title, f.Effort))
			} else {
				next = append(next, f.Title)
			}
		}
		if len(next) > 0 {
			line("Next two: " + strings.Join(next, ", ") + ".")
		}
	}

	// 4. What to watch: at most two, and nothing else.
	if w := watch(now, hist, al); len(w) > 0 {
		b.WriteString("\nWhat to watch\n")
		for _, s := range w {
			line(s)
		}
	}

	// Scouts are the questions asked beside the list this week (spec/25 §2).
	// The evidence is the crowd: promoting one is the customer's call. It is a
	// line under the blocks, never a fifth block.
	if n := len(now.Scouts); n > 0 {
		crowded := 0
		for _, s := range now.Scouts {
			if s.Rivals >= 3 {
				crowded++
			}
		}
		fmt.Fprintf(&b, "\n%s scouted; on %d of them rivals were named on 3 or more engines.\nTrack the ones you want measured: %s/queries\n",
			plural(n, "new question"), crowded, dashboardURL)
	}
	fmt.Fprintf(&b, "\nSee everything, with the code to paste: %s\n\nYou get this once a week, after each run.\n", dashboardURL)

	// The subject is the Monday brief's (spec/26 §6) unless something fired,
	// and then it is the alert: an alert-day mail is not the Monday brief, and
	// the thing worth interrupting for belongs where it is read first.
	switch {
	case len(al) > 0:
		subject = now.Domain + ": " + strings.TrimSuffix(al[0], ".")
	case prev == nil:
		subject = fmt.Sprintf("%s: %d of 100, your first tracked run", now.Domain, sc)
	default:
		subject = fmt.Sprintf("%s: %d of 100, %s", now.Domain, sc, move(sc, prev.Overall.Score))
	}
	if len(al) == 0 && len(open) > 0 {
		subject += " · one move this week"
	}
	return subject, b.String()
}

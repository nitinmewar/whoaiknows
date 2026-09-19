// Package report composes the customer's email. It is the one message a customer
// gets from us, so it says the score, the move, the movers and the work, in
// plain text, and stops.
package report

import (
	"fmt"
	"strings"
	"time"

	"geo/internal/rating"
)

var engineLabel = map[string]string{
	"chatgpt": "ChatGPT", "gemini": "Gemini", "perplexity": "Perplexity",
	"aio": "Google AI Overviews", "claude": "Claude", "grok": "Grok",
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
			out = append(out, fmt.Sprintf("%s overtook you: named in %d answers to your %d.", c.Name, c.Mentions, now.Overall.Mentioned))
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

// Weekly returns the subject and plain-text body for a finished run. hist is
// the runs before it, newest first, and may be empty for the first one;
// nothing is invented when there is nothing to compare. The score move is
// against the previous run; alerts need the run before that to confirm.
func Weekly(now *rating.Rating, hist []*rating.Rating, dashboardURL string) (subject, body string) {
	score := now.Overall.Score
	var b strings.Builder
	al := alerts(now, hist)
	var prev *rating.Rating
	if len(hist) > 0 {
		prev = hist[0]
	}

	switch {
	case prev == nil:
		subject = fmt.Sprintf("%s: %d out of 100, your first tracked run", now.Domain, score)
		fmt.Fprintf(&b, "Your AI visibility for %s\n\nScore: %d out of 100. This is your first tracked run, so there is no move to report yet.\n",
			now.Domain, score)
	default:
		subject = fmt.Sprintf("%s: %d out of 100, %s since the last run", now.Domain, score, move(score, prev.Overall.Score))
		if score == prev.Overall.Score {
			fmt.Fprintf(&b, "Your AI visibility for %s\n\nScore: %d out of 100, unchanged since the last run.\n", now.Domain, score)
		} else {
			fmt.Fprintf(&b, "Your AI visibility for %s\n\nScore: %d out of 100, %s from %d.\n", now.Domain, score, move(score, prev.Overall.Score), prev.Overall.Score)
		}
	}
	fmt.Fprintf(&b, "Named in %d of %d answers.\n", now.Overall.Mentioned, now.Overall.Attempted)

	// The one thing a customer wants at the top of a weekly mail is what went
	// wrong, if anything did.
	if len(al) > 0 {
		subject = now.Domain + ": " + strings.TrimSuffix(al[0], ".")
		b.WriteString("\nWhat changed\n")
		for _, a := range al {
			b.WriteString("  " + a + "\n")
		}
	}

	b.WriteString("\nBy engine\n")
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
		line := fmt.Sprintf("  %-20s %3d", label(e.Engine), e.Score)
		if p, ok := prevEngine[e.Engine]; ok {
			line += "  " + move(e.Score, p)
		}
		b.WriteString(line + "\n")
	}

	var ahead []string
	for _, c := range now.Competitors {
		if c.Mentions > now.Overall.Mentioned {
			ahead = append(ahead, fmt.Sprintf("%s (%d answers)", c.Name, c.Mentions))
		}
	}
	if len(ahead) > 0 {
		fmt.Fprintf(&b, "\nNamed more than you: %s.\n", strings.Join(ahead, ", "))
	} else {
		b.WriteString("\nNo tracked competitor was named more than you.\n")
	}

	if len(now.Fixes) > 0 {
		b.WriteString("\nTop fixes, by expected gain\n")
		for i, f := range now.Fixes {
			if i == 3 {
				break
			}
			fmt.Fprintf(&b, "  +%d  %s\n", f.EstGain, f.Title)
		}
	}

	// Scouts are the questions asked beside the list this week (spec/25 §2).
	// The evidence is the crowd: promoting one is the customer's call.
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
	return subject, b.String()
}

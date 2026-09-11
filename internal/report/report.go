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

func label(engine string) string { return rating.Label(engine) }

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
	// An engine that knew the business by name and has not for two runs.
	knows := func(r *rating.Rating) map[string]bool {
		m := map[string]bool{}
		for _, x := range r.Recognition {
			if x.Verdict == "known" || x.Verdict == "partial" {
				m[x.Engine] = true
			}
		}
		return m
	}
	baseKnows, prevKnows, nowKnows := knows(base), knows(prev), knows(now)
	for _, x := range now.Recognition {
		if baseKnows[x.Engine] && !prevKnows[x.Engine] && !nowKnows[x.Engine] && !x.Missing && x.Verdict != "" {
			out = append(out, fmt.Sprintf("%s no longer knows you by name.", label(x.Engine)))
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
	if h := rating.RecognitionHeadline(now); h != "" {
		b.WriteString(h + "\n")
	}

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

	fmt.Fprintf(&b, "\nSee everything, with the code to paste: %s\n\nYou get this once a week, after each run.\n", dashboardURL)
	return subject, b.String()
}

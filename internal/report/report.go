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
// Everything else is in the report and does not need announcing.
func alerts(now, prev *rating.Rating) []string {
	if prev == nil {
		return nil
	}
	var out []string
	if d := prev.Overall.Score - now.Overall.Score; d >= 3 {
		out = append(out, fmt.Sprintf("Your score fell %d points, from %d to %d.", d, prev.Overall.Score, now.Overall.Score))
	}
	was := map[string]int{}
	for _, c := range prev.Competitors {
		was[c.Name] = c.Mentions
	}
	for _, c := range now.Competitors {
		if c.Mentions > now.Overall.Mentioned && was[c.Name] <= prev.Overall.Mentioned {
			out = append(out, fmt.Sprintf("%s overtook you: named in %d answers to your %d.", c.Name, c.Mentions, now.Overall.Mentioned))
		}
	}
	lost := []string{}
	nowNamed := namedQueries(now)
	for _, q := range prev.Queries {
		if namedQueries(prev)[q] && !nowNamed[q] {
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

// Due says whether a finished run earns an email. Runs are daily; mail is
// not, or it becomes noise nobody opens. Monday carries the summary whatever
// happened; any other day mails only when an alert fired.
func Due(now, prev *rating.Rating, at time.Time) bool {
	return at.Weekday() == time.Monday || len(alerts(now, prev)) > 0
}

// Weekly returns the subject and plain-text body for a finished run. prev is
// the run before it, or nil for the first one; nothing is invented when
// there is nothing to compare.
func Weekly(now, prev *rating.Rating, dashboardURL string) (subject, body string) {
	score := now.Overall.Score
	var b strings.Builder
	al := alerts(now, prev)

	switch {
	case prev == nil:
		subject = fmt.Sprintf("%s: %d out of 100, your first tracked run", now.Domain, score)
		fmt.Fprintf(&b, "Your AI visibility for %s\n\nScore: %d out of 100. This is your first tracked run, so there is no move to report yet.\n",
			now.Domain, score)
	default:
		subject = fmt.Sprintf("%s: %d out of 100, %s this week", now.Domain, score, move(score, prev.Overall.Score))
		if score == prev.Overall.Score {
			fmt.Fprintf(&b, "Your AI visibility for %s\n\nScore: %d out of 100, unchanged since last week.\n", now.Domain, score)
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

	fmt.Fprintf(&b, "\nSee everything, with the code to paste: %s\n\nYou get this once a week, after each run.\n", dashboardURL)
	return subject, b.String()
}

package report

import (
	"sort"
	"strings"
	"testing"
	"time"

	"geo/internal/rating"
	"geo/internal/score"
)

func sample(scoreNow int, engines map[string]int) *rating.Rating {
	r := &rating.Rating{
		Domain:  "acme.com",
		Overall: score.Breakdown{Score: scoreNow, Mentioned: 12, Attempted: 40},
		Fixes: []rating.Fix{
			{ID: 1, Title: "Get listed on G2", EstGain: 9},
			{ID: 2, Title: "Add Organization JSON-LD", EstGain: 4},
			{ID: 3, Title: "Publish a comparison page", EstGain: 3},
			{ID: 4, Title: "Unblock GPTBot", EstGain: 2},
		},
		Competitors: []rating.Competitor{{Name: "Widgetron", Mentions: 20}, {Name: "Gizmo", Mentions: 5}},
	}
	for e, s := range engines {
		r.PerEngine = append(r.PerEngine, rating.EngineScore{Engine: e, Breakdown: score.Breakdown{Score: s, Attempted: 10, Mentioned: s / 10}})
	}
	return r
}

func TestWeeklyReportNamesTheMoveAndTheWork(t *testing.T) {
	now := sample(58, map[string]int{"chatgpt": 71, "gemini": 44, "perplexity": 62})
	prev := sample(52, map[string]int{"chatgpt": 66, "gemini": 50, "perplexity": 60})

	subject, body := Weekly(now, prev, "https://app.example/app")

	if !strings.Contains(subject, "acme.com") || !strings.Contains(subject, "58") || !strings.Contains(subject, "up 6") {
		t.Fatalf("subject carries the domain, the score and the move: %q", subject)
	}
	for _, want := range []string{
		"58 out of 100", "up 6 from 52",
		"ChatGPT", "71", "up 5",
		"Gemini", "44", "down 6",
		"Get listed on G2", "+9",
		"Add Organization JSON-LD", "Publish a comparison page",
		"Widgetron", "https://app.example/app",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("body missing %q:\n%s", want, body)
		}
	}
	// Three fixes, not four: the email is a nudge, the app is the list.
	if strings.Contains(body, "Unblock GPTBot") {
		t.Fatalf("only the top three fixes belong in the email:\n%s", body)
	}
	// Plain text: no markup, no secrets, nothing a mail client will mangle.
	if strings.Contains(body, "<") {
		t.Fatalf("plain text only:\n%s", body)
	}
}

func TestWeeklyReportFirstRunHasNothingToCompare(t *testing.T) {
	now := sample(58, map[string]int{"chatgpt": 71})
	subject, body := Weekly(now, nil, "https://app.example/app")
	if strings.Contains(subject, "up") || strings.Contains(subject, "down") {
		t.Fatalf("no move without a previous run: %q", subject)
	}
	if !strings.Contains(body, "first tracked run") || strings.Contains(body, "from ") {
		t.Fatalf("first run says so instead of inventing a delta:\n%s", body)
	}
}

func TestWeeklyReportUnchangedScoreSaysSo(t *testing.T) {
	now := sample(58, map[string]int{"chatgpt": 71})
	prev := sample(58, map[string]int{"chatgpt": 71})
	subject, body := Weekly(now, prev, "https://app.example/app")
	if !strings.Contains(subject, "unchanged") || !strings.Contains(body, "unchanged") {
		t.Fatalf("an unchanged score is reported as such: %q\n%s", subject, body)
	}
}

func withQueries(r *rating.Rating, named map[string]bool) *rating.Rating {
	for q, ok := range named {
		r.Queries = append(r.Queries, q)
		r.Results = append(r.Results, rating.Result{Engine: "chatgpt", Query: q, Mentioned: ok})
	}
	sort.Strings(r.Queries)
	return r
}

// The weekly mail leads with what went wrong, because that is the only part
// worth interrupting someone for.
func TestWeeklyLeadsWithWhatWentWrong(t *testing.T) {
	prev := withQueries(sample(58, map[string]int{"chatgpt": 71}), map[string]bool{"best widgets": true, "widgets for teams": true})
	now := withQueries(sample(49, map[string]int{"chatgpt": 60}), map[string]bool{"best widgets": true, "widgets for teams": false})
	now.Overall.Mentioned, prev.Overall.Mentioned = 8, 12
	now.Competitors = []rating.Competitor{{Name: "Widgetron", Mentions: 20}, {Name: "Gizmo", Mentions: 9}}
	prev.Competitors = []rating.Competitor{{Name: "Widgetron", Mentions: 20}, {Name: "Gizmo", Mentions: 4}}

	subject, body := Weekly(now, prev, "https://app.example/app")
	if !strings.Contains(subject, "acme.com") || !strings.Contains(subject, "fell 9 points") {
		t.Fatalf("the subject leads with the drop: %q", subject)
	}
	for _, want := range []string{
		"What changed",
		"Your score fell 9 points, from 58 to 49.",
		"Gizmo overtook you: named in 9 answers to your 8.",
		"You lost prompts you used to win: widgets for teams.",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("body missing %q:\n%s", want, body)
		}
	}
	// Widgetron was already ahead last week, so it is not news.
	if strings.Contains(body, "Widgetron overtook") {
		t.Fatalf("only a new overtake is an alert:\n%s", body)
	}

	// A good week says so and raises no alarm.
	up := withQueries(sample(62, map[string]int{"chatgpt": 75}), map[string]bool{"best widgets": true, "widgets for teams": true})
	up.Overall.Mentioned = 14
	up.Competitors = prev.Competitors
	subject, body = Weekly(up, prev, "https://app.example/app")
	if strings.Contains(body, "What changed") || !strings.Contains(subject, "up 4") {
		t.Fatalf("a good week has no alerts: %q\n%s", subject, body)
	}
	// A one-point wobble is noise, not an alert.
	small := withQueries(sample(57, map[string]int{"chatgpt": 70}), map[string]bool{"best widgets": true, "widgets for teams": true})
	small.Overall.Mentioned, small.Competitors = 12, prev.Competitors
	if _, body := Weekly(small, prev, "u"); strings.Contains(body, "What changed") {
		t.Fatalf("a one-point move is not an alert:\n%s", body)
	}
}

// Runs are daily but mail is not: the Monday summary always goes, and any
// other day only when something changed that is worth interrupting for.
func TestDueSendsTheMondaySummaryAndAlertDaysOnly(t *testing.T) {
	monday := time.Date(2026, 9, 7, 6, 30, 0, 0, time.UTC)
	tuesday := monday.AddDate(0, 0, 1)

	prev := withQueries(sample(58, map[string]int{"chatgpt": 71}), map[string]bool{"best widgets": true})
	quiet := withQueries(sample(58, map[string]int{"chatgpt": 71}), map[string]bool{"best widgets": true})
	quiet.Overall.Mentioned, quiet.Competitors = prev.Overall.Mentioned, prev.Competitors
	dropped := withQueries(sample(49, map[string]int{"chatgpt": 60}), map[string]bool{"best widgets": true})
	dropped.Overall.Mentioned, dropped.Competitors = prev.Overall.Mentioned, prev.Competitors

	if !Due(quiet, prev, monday) {
		t.Fatal("the Monday summary goes out even when nothing changed")
	}
	if Due(quiet, prev, tuesday) {
		t.Fatal("a quiet Tuesday run must not mail: that is the daily spam")
	}
	if !Due(dropped, prev, tuesday) {
		t.Fatal("a nine-point drop on a Tuesday is worth an interruption")
	}
	// A first run has nothing to compare, so it waits for its Monday.
	if Due(quiet, nil, tuesday) || !Due(quiet, nil, monday) {
		t.Fatal("a first run mails on Monday only")
	}
}

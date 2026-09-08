package report

import (
	"strings"
	"testing"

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

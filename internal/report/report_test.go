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

	subject, body := Weekly(now, []*rating.Rating{prev}, "https://app.example/app")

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
	subject, body := Weekly(now, []*rating.Rating{prev}, "https://app.example/app")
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

// The mail leads with what went wrong, because that is the only part worth
// interrupting someone for. Runs are daily, so a change is news only once it
// has held for a second run: the level shifted yesterday and is still shifted
// today. A one-day flip is noise until the next run confirms it.
func TestWeeklyLeadsWithWhatWentWrongOnceItHasHeld(t *testing.T) {
	// The baseline: winning both prompts, Gizmo well behind.
	base := withQueries(sample(58, map[string]int{"chatgpt": 71}), map[string]bool{"best widgets": true, "widgets for teams": true})
	base.Overall.Mentioned = 12
	base.Competitors = []rating.Competitor{{Name: "Widgetron", Mentions: 20}, {Name: "Gizmo", Mentions: 4}}
	// The drop, twice running: yesterday and today look the same.
	dropped := func() *rating.Rating {
		r := withQueries(sample(49, map[string]int{"chatgpt": 60}), map[string]bool{"best widgets": true, "widgets for teams": false})
		r.Overall.Mentioned = 8
		r.Competitors = []rating.Competitor{{Name: "Widgetron", Mentions: 20}, {Name: "Gizmo", Mentions: 9}}
		return r
	}
	now, yesterday := dropped(), dropped()

	subject, body := Weekly(now, []*rating.Rating{yesterday, base}, "https://app.example/app")
	if !strings.Contains(subject, "acme.com") || !strings.Contains(subject, "fell 9 points") {
		t.Fatalf("the subject leads with the confirmed drop: %q", subject)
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
	// Widgetron was already ahead in the baseline, so it is not news.
	if strings.Contains(body, "Widgetron overtook") {
		t.Fatalf("only a new overtake is an alert:\n%s", body)
	}

	// The same drop on its first day: yesterday still looked like the
	// baseline. Nothing is confirmed, so nothing is announced, and the
	// subject reports the move without alarm.
	subject, body = Weekly(now, []*rating.Rating{base, base}, "https://app.example/app")
	if strings.Contains(body, "What changed") || strings.Contains(subject, "fell") {
		t.Fatalf("a one-day drop is noise until tomorrow confirms it: %q\n%s", subject, body)
	}
	// Two runs in all is not enough history to confirm anything.
	if _, body := Weekly(now, []*rating.Rating{base}, "u"); strings.Contains(body, "What changed") {
		t.Fatalf("no alerts with only one earlier run:\n%s", body)
	}

	// A good day says so and raises no alarm.
	up := withQueries(sample(62, map[string]int{"chatgpt": 75}), map[string]bool{"best widgets": true, "widgets for teams": true})
	up.Overall.Mentioned = 14
	up.Competitors = base.Competitors
	subject, body = Weekly(up, []*rating.Rating{base, base}, "https://app.example/app")
	if strings.Contains(body, "What changed") || !strings.Contains(subject, "up 4") {
		t.Fatalf("a good day has no alerts: %q\n%s", subject, body)
	}
	// A one-point wobble, however long it holds, is not an alert.
	small := withQueries(sample(57, map[string]int{"chatgpt": 70}), map[string]bool{"best widgets": true, "widgets for teams": true})
	small.Overall.Mentioned, small.Competitors = 12, base.Competitors
	if _, body := Weekly(small, []*rating.Rating{small, base}, "u"); strings.Contains(body, "What changed") {
		t.Fatalf("a one-point move is not an alert:\n%s", body)
	}
	// A drop that bounced back is not news either: today is fine.
	if _, body := Weekly(base, []*rating.Rating{yesterday, base}, "u"); strings.Contains(body, "What changed") {
		t.Fatalf("a recovered drop is not an alert:\n%s", body)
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

	hist := []*rating.Rating{prev, prev}
	if !Due(quiet, hist, monday) {
		t.Fatal("the Monday summary goes out even when nothing changed")
	}
	if Due(quiet, hist, tuesday) {
		t.Fatal("a quiet Tuesday run must not mail: that is the daily spam")
	}
	// The first day of a drop waits: tomorrow either confirms it or it was
	// noise. The second day mails.
	if Due(dropped, []*rating.Rating{prev, prev}, tuesday) {
		t.Fatal("a drop seen once is not yet worth an interruption")
	}
	if !Due(dropped, []*rating.Rating{dropped, prev}, tuesday) {
		t.Fatal("a nine-point drop that held for two runs is worth an interruption")
	}
	// A first run has nothing to compare, so it waits for its Monday.
	if Due(quiet, nil, tuesday) || !Due(quiet, nil, monday) {
		t.Fatal("a first run mails on Monday only")
	}
}

// verdictSample is a run with results the verdict line can count: three
// questions, two engines, six answers.
func verdictSample(sc int) *rating.Rating {
	r := &rating.Rating{Domain: "acme.com", Queries: []string{"q1", "q2", "q3"},
		PerEngine: []rating.EngineScore{{Engine: "chatgpt"}, {Engine: "claude"}}}
	add := func(eng string, named, rec bool, acc string, brands ...string) {
		r.Results = append(r.Results, rating.Result{Engine: eng, Named: named, Mentioned: named, Recommended: rec, Accuracy: acc, Brands: brands})
	}
	add("chatgpt", true, true, "ok", "Acme", "Widgetron")
	add("chatgpt", true, false, "ok", "Widgetron", "Acme")
	add("chatgpt", false, false, "", "Widgetron")
	add("claude", false, false, "", "Widgetron", "Gizmo")
	add("claude", false, false, "")
	add("claude", false, false, "", "Gizmo")
	r.Overall = score.Breakdown{Score: sc, Attempted: 6, Mentioned: 2, Named: 2, Recommended: 1}
	return r
}

func TestVerdict(t *testing.T) {
	now := verdictSample(41)
	got := Verdict(now, nil)
	for _, want := range []string{
		"Across 3 buying questions on 2 AI engines",
		"recommended in 1 answer and named in 2 of 6",
		"Competitors are named in 5",
		"ChatGPT describes you correctly",
		"Claude has never heard of you",
		"Score 41, your first tracked run.",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("verdict %q lacks %q", got, want)
		}
	}
	prev := verdictSample(37)
	if got := Verdict(now, prev); !strings.Contains(got, "Score 41, up 4 from last week.") {
		t.Fatalf("second run: %q", got)
	}
	if got := Verdict(verdictSample(30), now); !strings.Contains(got, "down 11") {
		t.Fatalf("a drop: %q", got)
	}
	none := verdictSample(20)
	none.Overall.Recommended = 0
	if got := Verdict(none, nil); !strings.Contains(got, "not yet recommended in any answer") || strings.Contains(got, "in 0 answer") {
		t.Fatalf("zero: %q", got)
	}
	for i := range now.Results {
		if now.Results[i].Named {
			now.Results[i].Accuracy = "wrong"
		}
	}
	if got := Verdict(now, nil); !strings.Contains(got, "ChatGPT gets facts about you wrong") {
		t.Fatalf("wrong facts: %q", got)
	}
}

// The three lead mails each carry the domain, what was measured, the one
// link that step is for, and the way out; nothing is invented and nothing
// is markup.
func TestLeadMailsCarryTheScoreTheLinkAndTheWayOut(t *testing.T) {
	r := sample(41, nil)
	r.Headline = "Named in 3 of 40 answers."
	r.Diagnoses = []rating.Diagnosis{
		{Query: "best widget tool for small teams", Winners: []string{"Widgetron", "Gizmo"}},
		{Query: "is a widget subscription worth it", Winners: []string{"Gizmo"}},
		{Query: "widgets with an api", Named: 2},
	}
	l := LeadLinks{Result: "https://w/r/acme-com-1", Plan: "https://w/#pricing", Rate: "https://w/", Unsubscribe: "https://w/unsubscribe?e=a&t=b"}

	subject, body := Lead(0, r, l)
	if subject != "acme.com scores 41: who AI recommends instead" {
		t.Fatalf("finish subject: %q", subject)
	}
	for _, want := range []string{"41 out of 100", "Named in 3 of 40 answers.", "Widgetron (20 answers)", "Gizmo (5 answers)", l.Result, l.Unsubscribe} {
		if !strings.Contains(body, want) {
			t.Fatalf("finish body missing %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, l.Plan) {
		t.Fatalf("the finish mail shows the rating, it does not sell:\n%s", body)
	}

	subject, body = Lead(1, r, l)
	if subject != "The 2 questions acme.com is losing" {
		t.Fatalf("follow-up subject: %q", subject)
	}
	for _, want := range []string{"best widget tool for small teams", "Widgetron, Gizmo", "is a widget subscription worth it", "Get listed on G2 (+9 points)", l.Plan, l.Unsubscribe} {
		if !strings.Contains(body, want) {
			t.Fatalf("follow-up body missing %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, "widgets with an api") {
		t.Fatalf("a question that was won is not a loss:\n%s", body)
	}

	subject, body = Lead(2, r, l)
	if subject != "Rate acme.com again" || !strings.Contains(body, l.Rate) || !strings.Contains(body, l.Unsubscribe) {
		t.Fatalf("rate-again mail: %q\n%s", subject, body)
	}
	for _, step := range []int{0, 1, 2} {
		if _, b := Lead(step, r, l); strings.Contains(b, "<") {
			t.Fatalf("plain text only at step %d:\n%s", step, b)
		}
	}
}

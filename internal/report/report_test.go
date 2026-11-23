package report

import (
	"encoding/json"
	"sort"
	"strings"
	"testing"
	"time"

	"geo/internal/db"
	"geo/internal/rating"
	"geo/internal/score"
)

// mailedAt is the moment every test writes its brief from, so "3 days ago" is
// a fact and not a clock reading.
var mailedAt = time.Date(2026, 9, 21, 7, 0, 0, 0, time.UTC)

// weekly is the old three-argument call the pre-brief tests were written
// against: no work marked done, written at mailedAt.
func weekly(now *rating.Rating, hist []*rating.Rating, url string) (string, string) {
	return Weekly(now, hist, nil, mailedAt, url)
}

func sample(scoreNow int, engines map[string]int) *rating.Rating {
	r := &rating.Rating{
		Domain:  "acme.com",
		Overall: score.Breakdown{Score: scoreNow, Mentioned: 12, Attempted: 40, Named: 11, Recommended: 3, Cited: 4},
		Fixes: []rating.Fix{
			{ID: 1, Title: "Get listed on G2", EstGain: 9, Converts: 7},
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

	subject, body := weekly(now, []*rating.Rating{prev}, "https://app.example/app")

	if !strings.Contains(subject, "acme.com") || !strings.Contains(subject, "58") || !strings.Contains(subject, "up 6") {
		t.Fatalf("subject carries the domain, the score and the move: %q", subject)
	}
	for _, want := range []string{
		// The score and its move are the verdict's, built once so the mail and
		// the Overview never disagree (spec/21 §2); the mail no longer says it
		// a second time in its own words.
		"Score 58, up 6 from last week.",
		"ChatGPT", "71", "up 5",
		"Gemini", "44", "down 6",
		"Get listed on G2", "reaches 7 of 40 answers",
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
	subject, body := weekly(now, nil, "https://app.example/app")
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
	subject, body := weekly(now, []*rating.Rating{prev}, "https://app.example/app")
	if !strings.Contains(subject, "unchanged") || !strings.Contains(body, "unchanged") {
		t.Fatalf("an unchanged score is reported as such: %q\n%s", subject, body)
	}
}

// alarmed says whether an alert actually fired. "What changed" is the first
// block's heading now and is on every brief, so the heading stopped being the
// signal the way it was before spec/26 §6.
func alarmed(body string) bool {
	return strings.Contains(body, "Your score fell") ||
		strings.Contains(body, "overtook you") ||
		strings.Contains(body, "You lost prompts")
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

	subject, body := weekly(now, []*rating.Rating{yesterday, base}, "https://app.example/app")
	if !strings.Contains(subject, "acme.com") || !strings.Contains(subject, "fell 9 points") {
		t.Fatalf("the subject leads with the confirmed drop: %q", subject)
	}
	for _, want := range []string{
		"What changed",
		"Your score fell 9 points, from 58 to 49.",
		"Gizmo overtook you: named in 9 answers, against 8 that name or cite you.",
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
	subject, body = weekly(now, []*rating.Rating{base, base}, "https://app.example/app")
	if alarmed(body) || strings.Contains(subject, "fell") {
		t.Fatalf("a one-day drop is noise until tomorrow confirms it: %q\n%s", subject, body)
	}
	// Two runs in all is not enough history to confirm anything.
	if _, body := weekly(now, []*rating.Rating{base}, "u"); alarmed(body) {
		t.Fatalf("no alerts with only one earlier run:\n%s", body)
	}

	// A good day says so and raises no alarm.
	up := withQueries(sample(62, map[string]int{"chatgpt": 75}), map[string]bool{"best widgets": true, "widgets for teams": true})
	up.Overall.Mentioned = 14
	up.Competitors = base.Competitors
	subject, body = weekly(up, []*rating.Rating{base, base}, "https://app.example/app")
	if alarmed(body) || !strings.Contains(subject, "up 4") {
		t.Fatalf("a good day has no alerts: %q\n%s", subject, body)
	}
	// A one-point wobble, however long it holds, is not an alert.
	small := withQueries(sample(57, map[string]int{"chatgpt": 70}), map[string]bool{"best widgets": true, "widgets for teams": true})
	small.Overall.Mentioned, small.Competitors = 12, base.Competitors
	if _, body := weekly(small, []*rating.Rating{small, base}, "u"); alarmed(body) {
		t.Fatalf("a one-point move is not an alert:\n%s", body)
	}
	// A drop that bounced back is not news either: today is fine.
	if _, body := weekly(base, []*rating.Rating{yesterday, base}, "u"); alarmed(body) {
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

// Scouts are a line, not a section: how many fresh questions the run asked
// beside the list, how many of them the rivals are crowding, and where to go
// (spec/25 §2). A run without scouts says nothing about them.
func TestWeeklyScoutLineOnlyWhenScoutsRan(t *testing.T) {
	now := sample(58, map[string]int{"chatgpt": 71})
	if _, body := weekly(now, nil, "https://app.example/app"); strings.Contains(body, "scouted") {
		t.Fatalf("no scouts, no line:\n%s", body)
	}
	now.Scouts = []rating.Scout{
		{Query: "a", Rivals: 4}, {Query: "b", Rivals: 3}, {Query: "c", Rivals: 2},
		{Query: "d", Rivals: 0}, {Query: "e", Rivals: 3},
	}
	_, body := weekly(now, nil, "https://app.example/app")
	for _, want := range []string{
		"5 new questions scouted",
		"on 3 of them rivals were named on 3 or more engines",
		"https://app.example/app/queries",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("body missing %q:\n%s", want, body)
		}
	}
}

// brief is a week of a real tracked account: four buying questions on three
// engines with one call lost, two rivals, a page the run read, and a top fix
// that carries a block to paste. The Monday brief tests read from this rather
// than from `sample`, which predates the blocks and carries no answers.
func brief() *rating.Rating {
	qs := []string{"best crm for agencies", "crm with client portal", "hubspot alternative for agencies", "crm pricing for small teams"}
	r := &rating.Rating{
		Domain:  "acme.com",
		Queries: qs,
		PerEngine: []rating.EngineScore{
			{Engine: "chatgpt", Breakdown: score.Breakdown{Score: 44, Attempted: 4, Mentioned: 3}},
			{Engine: "gemini", Breakdown: score.Breakdown{Score: 26, Attempted: 3, Mentioned: 1}},
			{Engine: "perplexity", Breakdown: score.Breakdown{Score: 31, Attempted: 4, Mentioned: 1}},
		},
		Models:       map[string]string{"chatgpt": "openai/gpt-5", "gemini": "google/gemini-2.5-flash", "perplexity": "perplexity/sonar-pro"},
		Competitors:  []rating.Competitor{{Name: "Rivalco", Mentions: 9}, {Name: "Gizmo", Mentions: 2}},
		ShareOfVoice: []rating.SOVRow{{Brand: "Rivalco", Total: 9}, {Brand: "Acme", Own: true, Total: 5}, {Brand: "Gizmo", Total: 2}},
		Diagnoses: []rating.Diagnosis{{
			Query: "crm pricing for small teams", Winners: []string{"Rivalco"}, Hosts: []string{"rivalco.com"},
			Why: "Rivalco's pricing page answers this in the first paragraph; acme.com has no pricing page.",
		}},
		Fixes: []rating.Fix{
			{ID: 1, Key: "faq", Category: "content", Title: "Publish a pricing page at /pricing",
				Detail:  "Three of your questions ask what it costs, and no page on acme.com states a price.",
				Queries: []string{"crm pricing for small teams", "best crm for agencies", "crm with client portal"},
				EstGain: 6, Effort: "S", Bucket: "create", Artifact: "faq_page", Converts: 4},
			{ID: 2, Key: "jsonld", Title: "Add Organization JSON-LD", EstGain: 4, Effort: "S", Bucket: "technical"},
			{ID: 3, Key: "llms_txt", Title: "Publish llms.txt", EstGain: 2, Effort: "S", Bucket: "technical"},
		},
		Artifacts: []rating.Artifact{{Kind: "faq_page", Title: "Your pricing FAQ", Lang: "markdown",
			Content: "## What does Acme cost?\n\nAcme is $49 per seat per month, billed monthly."}},
		Overall: score.Breakdown{Score: 34, Attempted: 11, Mentioned: 5, Named: 4, Recommended: 1, Cited: 2},
	}
	add := func(q, eng string, missing, named, rec, cited bool, acc string, brands ...string) {
		r.Results = append(r.Results, rating.Result{Engine: eng, Query: q, Missing: missing,
			Named: named, Mentioned: named || cited, Recommended: rec, Cited: cited, Accuracy: acc, Brands: brands})
	}
	add(qs[0], "chatgpt", false, true, true, false, "ok", "Acme", "Rivalco")
	add(qs[0], "gemini", false, false, false, false, "", "Rivalco")
	add(qs[0], "perplexity", false, true, false, false, "ok", "Rivalco", "Acme")
	add(qs[1], "chatgpt", false, true, false, true, "ok", "Rivalco", "Acme")
	add(qs[1], "gemini", true, false, false, false, "")
	add(qs[1], "perplexity", false, false, false, false, "", "Rivalco", "Gizmo")
	add(qs[2], "chatgpt", false, false, false, false, "", "Rivalco")
	add(qs[2], "gemini", false, true, false, true, "wrong", "Acme", "Rivalco")
	add(qs[2], "perplexity", false, false, false, true, "", "Rivalco")
	add(qs[3], "chatgpt", false, false, false, false, "", "Rivalco", "Gizmo")
	add(qs[3], "gemini", false, false, false, false, "", "Rivalco")
	add(qs[3], "perplexity", false, false, false, false, "", "Rivalco")
	return r
}

// lastWeek is the run before: a lower score, one engine on a different model,
// and Rivalco with less share of voice than it has now.
func lastWeek() *rating.Rating {
	r := brief()
	r.Overall = score.Breakdown{Score: 31, Attempted: 12, Mentioned: 3, Named: 3, Recommended: 0, Cited: 3}
	r.Models = map[string]string{"chatgpt": "openai/gpt-5", "gemini": "google/gemini-2.0-flash", "perplexity": "perplexity/sonar-pro"}
	r.PerEngine = []rating.EngineScore{
		{Engine: "chatgpt", Breakdown: score.Breakdown{Score: 40, Attempted: 4, Mentioned: 2}},
		{Engine: "gemini", Breakdown: score.Breakdown{Score: 26, Attempted: 4, Mentioned: 1}},
		{Engine: "perplexity", Breakdown: score.Breakdown{Score: 27, Attempted: 4, Mentioned: 1}},
	}
	r.ShareOfVoice = []rating.SOVRow{{Brand: "Rivalco", Total: 3}, {Brand: "Acme", Own: true, Total: 3}, {Brand: "Gizmo", Total: 2}}
	r.Competitors = []rating.Competitor{{Name: "Rivalco", Mentions: 3}, {Name: "Gizmo", Mentions: 2}}
	return r
}

func done(key, title string, queries []string, named, attempted int, marked time.Duration, verified *time.Time, note string) db.FixDone {
	b, _ := json.Marshal(rating.FixState{Title: title, Queries: queries, Named: named, Attempted: attempted, Score: 31, Mentioned: named})
	return db.FixDone{Key: key, MarkedAt: mailedAt.Add(-marked), Baseline: b, VerifiedAt: verified, VerifyNote: note}
}

func at(d time.Duration) *time.Time { t := mailedAt.Add(-d); return &t }

const day3 = 3 * 24 * time.Hour

// donePricing is the fix in `brief` marked done three days ago and found live
// two days ago, with the counts frozen at the moment it was marked.
func donePricing() []db.FixDone {
	return []db.FixDone{done("faq", "Publish a pricing page at /pricing",
		[]string{"best crm for agencies", "crm with client portal"}, 0, 11, day3, at(2*24*time.Hour), "")}
}

// watched are the indented lines of the fourth block, and nothing after it.
func watched(body string) []string {
	i := strings.Index(body, "\nWhat to watch\n")
	if i < 0 {
		return nil
	}
	var out []string
	for _, l := range strings.Split(body[i+len("\nWhat to watch\n"):], "\n") {
		if !strings.HasPrefix(l, "  ") {
			break
		}
		out = append(out, strings.TrimSpace(l))
	}
	return out
}

// order returns where each heading starts, or -1.
func order(body string, headings ...string) []int {
	out := make([]int, len(headings))
	for i, h := range headings {
		out[i] = strings.Index(body, "\n"+h+"\n")
	}
	return out
}

// Spec/26 §6: four blocks, in this order, and the second one is not there at
// all when no work was marked done.
func TestMondayBriefIsFourBlocksInOrder(t *testing.T) {
	_, body := Weekly(brief(), []*rating.Rating{lastWeek(), lastWeek()}, donePricing(), mailedAt, "https://app.example/app")
	got := order(body, "What changed", "Did last week's work pay off", "This week's move", "What to watch")
	for i, h := range []string{"What changed", "Did last week's work pay off", "This week's move", "What to watch"} {
		if got[i] < 0 {
			t.Fatalf("block %q is missing:\n%s", h, body)
		}
	}
	if !sort.IntsAreSorted(got) {
		t.Fatalf("the four blocks are out of order (%v):\n%s", got, body)
	}
}

func TestMondayBriefOmitsThePayoffBlockWhenNothingWasDone(t *testing.T) {
	hist := []*rating.Rating{lastWeek(), lastWeek()}
	_, none := Weekly(brief(), hist, nil, mailedAt, "https://app.example/app")
	if strings.Contains(none, "Did last week's work pay off") {
		t.Fatalf("nothing was done, so the block is omitted entirely, not printed empty:\n%s", none)
	}
	// And 4.3's card carries the line that says what marking one does.
	if !strings.Contains(none, "This week's move") {
		t.Fatalf("the move is still there with no work done:\n%s", none)
	}
	_, some := Weekly(brief(), hist, donePricing(), mailedAt, "https://app.example/app")
	for _, want := range []string{
		"Did last week's work pay off",
		"Publish a pricing page at /pricing. Marked done 3 days ago. Verified live on 19 Sep.",
		"On its 2 questions: named on 0 of 11 answers before, 2 of 11 after.",
	} {
		if !strings.Contains(some, want) {
			t.Fatalf("payoff block missing %q:\n%s", want, some)
		}
	}
	// Counts, never score: a score move on two questions is noise.
	i := strings.Index(some, "Did last week's work pay off")
	j := strings.Index(some[i:], "\nThis week's move")
	if block := some[i : i+j]; strings.Contains(block, "Score") || strings.Contains(block, "points") {
		t.Fatalf("4.4 states the move in counts, never in score:\n%s", block)
	}
}

// A fix that was marked done and has not moved anything yet says so, with the
// horizon, rather than reporting a flat line as a result.
func TestMondayBriefSaysWhenItIsTooEarlyToTell(t *testing.T) {
	rows := []db.FixDone{done("jsonld", "Add Organization JSON-LD", []string{"crm pricing for small teams"}, 0, 11, day3, nil, "")}
	_, body := Weekly(brief(), []*rating.Rating{lastWeek()}, rows, mailedAt, "u")
	for _, want := range []string{
		"Add Organization JSON-LD. Marked done 3 days ago. Not verified yet.",
		"named on 0 of 11 answers before, 0 of 11 after.",
		"No visibility change yet. Engines take 2 to 6 weeks to reflect a page change; we check every Monday.",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("body missing %q:\n%s", want, body)
		}
	}
	// A row marked yesterday is still being checked, and the server's own
	// note is printed as written rather than wrapped in a verdict.
	rows = []db.FixDone{done("jsonld", "Add Organization JSON-LD", nil, 0, 11, 2*time.Hour, nil, "No pricing page at the URL we checked."),
		done("llms_txt", "Publish llms.txt", nil, 0, 11, time.Hour, nil, "")}
	_, body = Weekly(brief(), nil, rows, mailedAt, "u")
	if !strings.Contains(body, "Marked done today. No pricing page at the URL we checked.") {
		t.Fatalf("the note is the server's sentence, printed as written:\n%s", body)
	}
	if !strings.Contains(body, "Publish llms.txt. Marked done today. Checking within a day.") {
		t.Fatalf("a fresh mark is being checked:\n%s", body)
	}
	// Newest first.
	if strings.Index(body, "Publish llms.txt") > strings.Index(body, "Add Organization JSON-LD") {
		t.Fatalf("4.4's rows are newest first:\n%s", body)
	}
}

// Spec/26 §0: Recommended, Named and Cited are three distinct things and are
// never mixed. Each carries a direction once there is something to compare.
func TestMondayBriefStatesTheThreeCountsWithADirection(t *testing.T) {
	_, body := Weekly(brief(), []*rating.Rating{lastWeek()}, nil, mailedAt, "u")
	if !strings.Contains(body, "Recommended 1, up 1. Named 4, up 1. Cited 2, down 1.") {
		t.Fatalf("the three counts, each with a direction:\n%s", body)
	}
	_, first := Weekly(brief(), nil, nil, mailedAt, "u")
	if !strings.Contains(first, "Recommended 1. Named 4. Cited 2.") || strings.Contains(first, "Named 4, ") {
		t.Fatalf("a first run has nothing to compare, so it states no direction:\n%s", first)
	}
}

// Spec/26 §0: "Caused" is banned; the word is "after". What we can see is
// that a model changed and a page went live in the same week as the numbers.
func TestMondayBriefSaysWhatElseHappenedWithoutClaimingItCausedAnything(t *testing.T) {
	_, body := Weekly(brief(), []*rating.Rating{lastWeek()}, donePricing(), mailedAt, "u")
	want := `This week's numbers come after Gemini changed model and "Publish a pricing page at /pricing" was verified live on 19 Sep.`
	if !strings.Contains(body, want) {
		t.Fatalf("body missing %q:\n%s", want, body)
	}
	// A fix verified a month ago is not this week's news.
	old := []db.FixDone{done("faq", "Publish a pricing page at /pricing", nil, 0, 11, 40*24*time.Hour, at(30*24*time.Hour), "")}
	if _, body := Weekly(brief(), []*rating.Rating{lastWeek()}, old, mailedAt, "u"); strings.Contains(body, "was verified live on") {
		t.Fatalf("a verification from a month ago is not this week's news:\n%s", body)
	}
	// No model moved and nothing went live: nothing is claimed at all.
	same := lastWeek()
	same.Models = brief().Models
	if _, body := Weekly(brief(), []*rating.Rating{same}, nil, mailedAt, "u"); strings.Contains(body, "come after") {
		t.Fatalf("nothing happened, so nothing is offered as a reason:\n%s", body)
	}
}

// Spec/26 §6 block 3: the top fix card in text, artifact inline under 60
// lines and a link over it.
func TestMondayBriefMoveIsOneCardWithItsBlockToPaste(t *testing.T) {
	_, body := Weekly(brief(), []*rating.Rating{lastWeek()}, nil, mailedAt, "https://app.example/app")
	for _, want := range []string{
		"This week's move",
		"Publish a pricing page at /pricing",
		"S \u00b7 3 of your questions \u00b7 reaches 4 of 11 answers",
		"Why: Three of your questions ask what it costs, and no page on acme.com states a price.",
		`"crm pricing for small teams" \u00b7 Rivalco is named there, citing rivalco.com.`,
		"Likely: Rivalco's pricing page answers this in the first paragraph; acme.com has no pricing page.",
		"Ready to paste \u2014 Your pricing FAQ:",
		"    Acme is $49 per seat per month, billed monthly.",
		"Next two: Add Organization JSON-LD (S), Publish llms.txt (S).",
	} {
		want = strings.NewReplacer(`\u00b7`, "\u00b7", `\u2014`, "\u2014").Replace(want)
		if !strings.Contains(body, want) {
			t.Fatalf("the move is missing %q:\n%s", want, body)
		}
	}
	// A fix already marked done is not offered again as this week's move.
	_, body = Weekly(brief(), []*rating.Rating{lastWeek()}, donePricing(), mailedAt, "u")
	i := strings.Index(body, "This week's move")
	if !strings.Contains(body[i:], "Add Organization JSON-LD") || strings.Contains(body[i:], "pricing page at /pricing") {
		t.Fatalf("the move skips what is already done:\n%s", body[i:])
	}
	// A long block is a link, not sixty lines of mail.
	long := brief()
	long.Artifacts[0].Content = strings.TrimRight(strings.Repeat("row\n", 60), "\n")
	_, body = Weekly(long, nil, nil, mailedAt, "https://app.example/app")
	if strings.Contains(body, "Ready to paste") || !strings.Contains(body, "Your pricing FAQ runs to 60 lines, too long for an email. It is on the fix card: https://app.example/app") {
		t.Fatalf("a 60-line block is linked, not inlined:\n%s", body)
	}
	long.Artifacts[0].Content = strings.TrimRight(strings.Repeat("row\n", 59), "\n")
	if _, body := Weekly(long, nil, nil, mailedAt, "u"); !strings.Contains(body, "Ready to paste") {
		t.Fatalf("59 lines is under the limit and goes inline:\n%s", body)
	}
	// Nothing left to do says so rather than leaving a blank block.
	empty := brief()
	empty.Fixes = nil
	if _, body := Weekly(empty, nil, nil, mailedAt, "u"); !strings.Contains(body, "This run found no fix to make.") {
		t.Fatalf("an empty block says what is missing:\n%s", body)
	}
}

// Spec/21 §7 block 4: at most two, and never a third.
func TestMondayBriefWatchesAtMostTwoThingsThatAreNotNewsYet(t *testing.T) {
	// Rivalco passed us this week for the first time, and gained the most
	// share of voice. One run is not confirmation, so both are to watch.
	_, body := Weekly(brief(), []*rating.Rating{lastWeek()}, nil, mailedAt, "u")
	items := watched(body)
	if len(items) == 0 {
		t.Fatalf("no watch block:\n%s", body)
	}
	block := strings.Join(items, "\n")
	if !strings.Contains(block, "Rivalco is now named in 9 answers, against 5 that name or cite you. One more run says whether that holds.") {
		t.Fatalf("an unconfirmed overtake is watched, not announced:\n%s", block)
	}
	if len(items) > 2 {
		t.Fatalf("at most two items, got %d:\n%s", len(items), block)
	}
	// Once it has held for a second run it is an alert, and the watch block
	// does not say the same thing twice.
	_, body = Weekly(brief(), []*rating.Rating{brief(), lastWeek()}, nil, mailedAt, "u")
	if !strings.Contains(body, "Rivalco overtook you") {
		t.Fatalf("a confirmed overtake is an alert:\n%s", body)
	}
	if w := strings.Join(watched(body), "\n"); strings.Contains(w, "Rivalco is now named") {
		t.Fatalf("a thing already announced is not also watched:\n%s", w)
	}
	// A first run has nothing that could be unconfirmed.
	if _, body := Weekly(brief(), nil, nil, mailedAt, "u"); strings.Contains(body, "What to watch") {
		t.Fatalf("a first run has nothing to watch yet:\n%s", body)
	}
}

// Spec/26 §0: coverage on every report, under the verdict, never on a
// methodology page.
func TestMondayBriefCarriesCoverage(t *testing.T) {
	_, body := Weekly(brief(), nil, nil, mailedAt, "u")
	want := "11 of 12 answers; 1 Gemini call failed and was excluded; Models: google/gemini-2.5-flash, openai/gpt-5, perplexity/sonar-pro."
	if !strings.Contains(body, want) {
		t.Fatalf("coverage line missing %q:\n%s", want, body)
	}
	if i, j := strings.Index(body, want), strings.Index(body, "\nDid last week"); j >= 0 && i > j {
		t.Fatalf("coverage belongs under the verdict, in the first block:\n%s", body)
	}
	clean := brief()
	clean.Results = clean.Results[:4]
	for i := range clean.Results {
		clean.Results[i].Missing = false
	}
	if _, body := Weekly(clean, nil, nil, mailedAt, "u"); !strings.Contains(body, "4 of 4 answers; Models:") {
		t.Fatalf("a clean run still carries its coverage:\n%s", body)
	}
}

func TestMondayBriefSubject(t *testing.T) {
	subject, _ := Weekly(brief(), []*rating.Rating{lastWeek()}, nil, mailedAt, "u")
	if subject != "acme.com: 34 of 100, up 3 \u00b7 one move this week" {
		t.Fatalf("subject: %q", subject)
	}
	subject, _ = Weekly(brief(), nil, nil, mailedAt, "u")
	if subject != "acme.com: 34 of 100, your first tracked run \u00b7 one move this week" {
		t.Fatalf("first run subject: %q", subject)
	}
	// Nothing left to do, so nothing is promised.
	empty := brief()
	empty.Fixes = nil
	if subject, _ := Weekly(empty, nil, nil, mailedAt, "u"); strings.Contains(subject, "one move") {
		t.Fatalf("no fix, no promise of a move: %q", subject)
	}
}

// Spec/26 §0 and §8, on the one message a customer actually reads: the three
// words are never mixed, "Mentioned" is not one of them, and "caused" is not
// a word we use about an engine.
func TestMondayBriefUsesNoneOfTheBannedWords(t *testing.T) {
	for _, body := range []string{
		mustBody(Weekly(brief(), []*rating.Rating{lastWeek(), lastWeek()}, donePricing(), mailedAt, "u")),
		mustBody(Weekly(brief(), nil, nil, mailedAt, "u")),
		mustBody(Weekly(brief(), []*rating.Rating{brief(), lastWeek()}, donePricing(), mailedAt, "u")),
	} {
		low := strings.ToLower(body)
		for _, banned := range []string{"mention", "caused"} {
			if strings.Contains(low, banned) {
				t.Fatalf("%q appears in a customer-facing string:\n%s", banned, body)
			}
		}
	}
}

func mustBody(_ string, body string) string { return body }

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
	for _, want := range []string{"best widget tool for small teams", "Widgetron, Gizmo", "is a widget subscription worth it", "The fix that reaches the most answers: Get listed on G2 (7 of 40).", l.Plan, l.Unsubscribe} {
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

// A fix's points were a forecast nobody believed; the count is what a reader
// gets now, in the brief and the lead mail alike (spec/42 §2).
func TestNoFixIsSoldInPoints(t *testing.T) {
	_, body := Weekly(brief(), nil, nil, mailedAt, "u")
	if strings.Contains(body, "points") {
		t.Fatalf("the brief prices a fix in points:\n%s", body)
	}
	l := LeadLinks{Plan: "p", Unsubscribe: "u"}
	r := sample(41, nil)
	r.Diagnoses = []rating.Diagnosis{{Query: "q", Winners: []string{"Widgetron"}}}
	if _, body := Lead(1, r, l); strings.Contains(body, "points") || !strings.Contains(body, "(7 of 40)") {
		t.Fatalf("the lead line carries the count, not points:\n%s", body)
	}
	r.Fixes[0].Converts = 0
	if _, body := Lead(1, r, l); !strings.Contains(body, "The fix to start with: Get listed on G2.\n") || strings.Contains(body, "points") {
		t.Fatalf("a fix with no count is named by its title alone:\n%s", body)
	}
}

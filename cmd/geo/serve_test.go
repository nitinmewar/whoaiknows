package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"geo/internal/billing"
	"geo/internal/crawl"
	"geo/internal/db"
	"geo/internal/llm"
	"geo/internal/rating"
)

func testDB(t *testing.T) *db.DB {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://geo:geo@localhost:5433/geo_test"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Skipf("postgres not available: %v", err)
	}
	// free_ratings is referenced by sites, so a plain TRUNCATE fails.
	if _, err := d.Exec(ctx, "TRUNCATE free_ratings, jobs, users, magic_links, billing_events, sites, mail_optouts CASCADE"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	return d
}

// draftSite is an account with one tracked site and nothing else.
func draftSite(t *testing.T, d *db.DB) db.Site {
	t.Helper()
	ctx := context.Background()
	u, err := d.CreateUser(ctx, "owner@b.co", "hash")
	if err != nil {
		t.Fatal(err)
	}
	site, err := d.CreateSite(ctx, u.ID, "acme.com")
	if err != nil {
		t.Fatal(err)
	}
	return site
}

// A rewrite the model could not write is the draft's answer, not the queue's
// to retry: the page polls that row until something lands on it, and one
// click must never become a second bill. A page we could not read keeps its
// own sentence and costs nothing.
func TestAFailedDraftIsFinishedOnceAndNeverRetried(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	site := draftSite(t, d)

	pages := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/shell" {
			fmt.Fprint(w, `<html><head><title>Pricing</title></head><body><div id="root"></div><script>x()</script></body></html>`)
			return
		}
		fmt.Fprint(w, `<html><head><title>Pricing</title></head><body><h1>Pricing</h1>
			<p>Acme Widgets charges twelve dollars a month and ships widgets to teams.</p></body></html>`)
	}))
	defer pages.Close()
	// A model that answers, but never with JSON: llm.jsonTaskOn retries once
	// on its own, and that is the whole budget for one click.
	var calls int
	or := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		fmt.Fprint(w, `{"choices":[{"message":{"content":"sorry, not json"}}],"usage":{"cost":0.02}}`)
	}))
	defer or.Close()
	lc := llm.New("k", "judge")
	lc.BaseURL = or.URL
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	deps := rating.Deps{Crawler: cr, LLM: lc}

	draftID, err := d.CreateRewrite(ctx, site.ID, pages.URL+"/pricing", "faq")
	if err != nil {
		t.Fatal(err)
	}
	job, err := d.ClaimJob(ctx)
	if err != nil || job == nil || job.Kind != "rewrite" {
		t.Fatalf("claim: %v %+v", err, job)
	}
	runJob(ctx, d, deps, job, nil, "", "")

	draft, err := d.DraftByID(ctx, site.ID, draftID)
	if err != nil {
		t.Fatal(err)
	}
	if draft.Error == "" || len(draft.Body) != 0 {
		t.Fatalf("a failed draft says so and has no body: %q %s", draft.Error, draft.Body)
	}
	var attempts int
	var done bool
	if err := d.QueryRow(ctx, "SELECT attempts, done_at IS NOT NULL FROM jobs WHERE id = $1", job.ID).
		Scan(&attempts, &done); err != nil {
		t.Fatal(err)
	}
	if attempts != 1 || !done {
		t.Fatalf("one claim and no retry, got attempts=%d done=%v", attempts, done)
	}
	if next, err := d.ClaimJob(ctx); err != nil || next != nil {
		t.Fatalf("nothing is left to run, got %+v %v", next, err)
	}
	if calls != 2 {
		t.Fatalf("the model was asked %d times; the client retries once and the queue never does", calls)
	}

	// A JavaScript shell is not a failure: the draft keeps the sentence the
	// worker wrote for it and no model is asked.
	calls = 0
	shellID, err := d.CreateRewrite(ctx, site.ID, pages.URL+"/shell", "")
	if err != nil {
		t.Fatal(err)
	}
	job, err = d.ClaimJob(ctx)
	if err != nil || job == nil {
		t.Fatalf("claim: %v %+v", err, job)
	}
	runJob(ctx, d, deps, job, nil, "", "")
	shell, err := d.DraftByID(ctx, site.ID, shellID)
	if err != nil {
		t.Fatal(err)
	}
	if shell.Error != "we could not read this page" || calls != 0 {
		t.Fatalf("javascript shell: %q after %d model calls", shell.Error, calls)
	}
}

// The fix key carries the page's host, but a fix marked done before it did is
// stored as a bare path. Both must find the draft's words, or a customer who
// published one never sees it verified.
func TestRewriteProofIsFoundUnderTheOldPathKeyToo(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	site := draftSite(t, d)
	id, err := d.CreateRewrite(ctx, site.ID, "https://blog.acme.com/pricing", "")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(llm.RewriteOut{FAQ: []llm.FAQ{{Q: "How much does Acme cost?", A: "Twelve dollars."}}})
	if err := d.FinishDraft(ctx, id, body, 0, ""); err != nil {
		t.Fatal(err)
	}
	proof := rewriteProof(ctx, d, site.ID)
	for _, k := range []string{"rewrite:blog.acme.com/pricing", "rewrite:/pricing"} {
		if len(proof[k]) != 1 || proof[k][0] != "How much does Acme cost?" {
			t.Fatalf("proof for %s: %v", k, proof[k])
		}
	}
}

// A job that outlives several heartbeats still holds its lock when it ends:
// the worker refreshes locked_at while the handler works. Without that, a
// rolling deploy landing twelve minutes into a tracked run lets the new
// container claim the run the old one is still paying engines for.
func TestALongJobKeepsItsLockFresh(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	site := draftSite(t, d)
	heartbeat = 40 * time.Millisecond
	t.Cleanup(func() { heartbeat = time.Minute })

	var jobID int64
	var during *time.Time
	pages := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			return
		}
		// The handler outlives several beats, then reads the lock it is under.
		time.Sleep(5 * heartbeat)
		if err := d.QueryRow(ctx, "SELECT locked_at FROM jobs WHERE id = $1", jobID).Scan(&during); err != nil {
			t.Error(err)
		}
		// A JavaScript shell: the draft answers without asking a model.
		fmt.Fprint(w, `<html><head><title>Pricing</title></head><body><div id="root"></div><script>x()</script></body></html>`)
	}))
	defer pages.Close()
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	deps := rating.Deps{Crawler: cr, LLM: llm.New("k", "judge")}

	if _, err := d.CreateRewrite(ctx, site.ID, pages.URL+"/pricing", ""); err != nil {
		t.Fatal(err)
	}
	job, err := d.ClaimJob(ctx)
	if err != nil || job == nil {
		t.Fatalf("claim: %v %+v", err, job)
	}
	jobID = job.ID
	var atClaim time.Time
	if err := d.QueryRow(ctx, "SELECT locked_at FROM jobs WHERE id = $1", jobID).Scan(&atClaim); err != nil {
		t.Fatal(err)
	}
	runJob(ctx, d, deps, job, nil, "", "")

	if during == nil || !during.After(atClaim) {
		t.Fatalf("the lock went unrefreshed for the whole job: claimed %v, mid-job %v", atClaim, during)
	}
}

// The window a lock is honoured for is counted from the last heartbeat, so it
// has to fit several beats with room to miss one. Job deadlines may grow past
// db.LockTTL — a tracked run already does — but this margin may not shrink,
// or a second worker re-claims a job that is still running.
func TestTheLockWindowOutlivesSeveralHeartbeats(t *testing.T) {
	if heartbeat != time.Minute {
		t.Fatalf("the shipped heartbeat is one minute, got %v", heartbeat)
	}
	if 3*heartbeat >= db.LockTTL {
		t.Fatalf("heartbeat %v must beat at least three times inside the %v lock window", heartbeat, db.LockTTL)
	}
}

// A tracked run is watched the way a free rating is. `runTracked` passed no
// OnProgress, so every moving thing spec/07 built was there for the anonymous
// visitor and absent for the customer who paid — and spec/26 §3's onboarding
// ends on a page that has nothing to show until this exists.
//
// The run here fails in the crawl on purpose: what is being proved is that
// the pipeline's snapshots reach runs.progress while the run is in flight,
// and that an attempt with retries left says so on the row the page polls.
func TestATrackedRunReportsItsProgressWhileItRuns(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	u, err := d.CreateUser(ctx, "paid@b.co", "hash")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Exec(ctx, `UPDATE users SET plan_status = 'active' WHERE id = $1`, u.ID); err != nil {
		t.Fatal(err)
	}

	var runID int64
	var seen []string
	pages := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			return
		}
		// What the page would be showing at this moment in the run.
		var raw []byte
		if runID != 0 {
			if err := d.QueryRow(ctx, "SELECT progress FROM runs WHERE id = $1", runID).Scan(&raw); err != nil {
				t.Error(err)
			}
		}
		var p rating.Progress
		if json.Unmarshal(raw, &p) == nil && p.Stage != "" {
			seen = append(seen, p.Stage)
		}
		// Nothing readable comes back, so the crawl fails and the run ends
		// without asking an engine a thing.
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer pages.Close()

	site, err := d.CreateSite(ctx, u.ID, strings.TrimPrefix(pages.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	if runID, err = d.CreateRun(ctx, site.ID, "first"); err != nil {
		t.Fatal(err)
	}
	job, err := d.ClaimJob(ctx)
	if err != nil || job == nil {
		t.Fatalf("claim: %+v %v", job, err)
	}
	cr := crawl.NewClient()
	cr.AllowPrivate = true
	runJob(ctx, d, rating.Deps{Crawler: cr, LLM: llm.New("k", "judge")}, job, nil, "", "")

	if len(seen) == 0 {
		t.Fatal("the page had nothing to show while the run was running: no progress reached runs.progress")
	}
	if seen[len(seen)-1] != "crawl" {
		t.Fatalf("the run says what it is doing as it does it, got %q", seen)
	}
	// Attempt one of three: the row says another attempt is coming, in the
	// same word the free rating's page reads.
	run, err := d.Run(ctx, runID)
	if err != nil {
		t.Fatal(err)
	}
	var p rating.Progress
	if json.Unmarshal(run.Progress, &p) != nil || p.Stage != "retry" || p.Attempt != 1 {
		t.Fatalf("a failed attempt with retries left says so: %q", run.Progress)
	}
	if run.Status != "pending" {
		t.Fatalf("the run is not over yet: %q", run.Status)
	}
}

// A downgrade must not delete what the customer wrote.
//
// Everyone paying today is on what is now Company, with up to fifty
// questions and five competitors saved. When one of them moves to Indie the
// stored list stays exactly as it was — nothing in the plan change touches
// the rows — and the RUN is what shrinks to what Indie pays for. Deleting
// the surplus would destroy a list the customer wrote, for a plan change
// they can reverse next week; leaving the run uncapped would sell fifty
// questions on five engines for $29.
func TestADowngradeCapsTheRunAndKeepsTheList(t *testing.T) {
	saved := make([]string, 50)
	for i := range saved {
		saved[i] = fmt.Sprintf("buying question %d", i)
	}
	rivals := []string{"One", "Two", "Three", "Four", "Five"}

	indieQ, indieC := billing.Limits("indie")
	maxQ, q, c := planCap("indie", saved, rivals)
	if maxQ != indieQ || len(q) != indieQ || len(c) != indieC {
		t.Fatalf("Indie must run %d/%d, got %d/%d (ceiling %d)", indieQ, indieC, len(q), len(c), maxQ)
	}
	// The order the customer set is the order that survives.
	if q[0] != saved[0] || q[indieQ-1] != saved[indieQ-1] {
		t.Fatalf("the run must take the first %d in order: %v", indieQ, q[:3])
	}
	// The stored list is untouched: planCap must not write through the
	// slice it was handed, or the caller's list is truncated in place and
	// whatever it is saved to afterwards loses the rest.
	if len(saved) != 50 || saved[49] != "buying question 49" {
		t.Fatalf("the saved list must be left alone, got %d", len(saved))
	}

	// The same account back on Company runs the lot again, from the same
	// stored list: the downgrade cost them nothing permanent.
	companyQ, companyC := billing.Limits("company")
	if _, q, c = planCap("company", saved, rivals); len(q) != companyQ || len(c) != companyC {
		t.Fatalf("Company must run %d/%d, got %d/%d", companyQ, companyC, len(q), len(c))
	}

	// A list already under the cap is passed through untouched.
	if _, q, c = planCap("company", saved[:3], rivals[:1]); len(q) != 3 || len(c) != 1 {
		t.Fatalf("a short list is not padded or trimmed: %d %d", len(q), len(c))
	}
	// An unrecognised plan gets the smallest plan's ceiling, never the
	// biggest: the same direction billing.Limits falls.
	if _, q, _ = planCap("", saved, rivals); len(q) != indieQ {
		t.Fatalf("an unknown plan must run the smallest allowance, got %d", len(q))
	}
}

// The weekly run re-reads the tracked list against this week's profile
// (spec/29): a generated question the labeller calls off twice is retired
// and the next run does not ask it; a labeller that fails changes nothing.
func TestAnOffMarketQueryLeavesTheNextRunsList(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	site := draftSite(t, d)
	if err := d.SetQueries(ctx, site.ID, []string{"best widgets"}); err != nil {
		t.Fatal(err)
	}
	if err := d.AddQueries(ctx, site.ID, []string{"best payroll app", "widget rental near me"}); err != nil {
		t.Fatal(err)
	}
	failing := false
	or := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body := string(raw)
		if failing || !strings.Contains(body, "label the questions") {
			fmt.Fprint(w, `{"choices":[{"message":{"content":"not json"}}]}`)
			return
		}
		// One label per numbered question, in order: off for payroll and,
		// on the first run, for the rental.
		var labels []string
		for _, line := range strings.Split(body, `\n`) {
			switch {
			case strings.Contains(line, ". best payroll app"), strings.Contains(line, ". widget rental near me"):
				labels = append(labels, `{"shape":"vendors","fit":"off","why":"asks about payroll; the site sells widgets"}`)
			case strings.Contains(line, ". best widgets"):
				labels = append(labels, `{"shape":"vendors","fit":"core"}`)
			}
		}
		content := `{"labels":[` + strings.Join(labels, ",") + `]}`
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}]}`, content)
	}))
	defer or.Close()
	lc := llm.New("k", "judge")
	lc.BaseURL = or.URL
	r := &rating.Rating{Profile: llm.Profile{Name: "Acme", Domain: "acme.com"}}
	fixedList := func() []string {
		qs, err := d.Queries(ctx, site.ID)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, q := range qs {
			out = append(out, q.Text)
		}
		return out
	}
	offRuns := func(text string) int {
		var n int
		if err := d.QueryRow(ctx, `SELECT off_runs FROM queries WHERE site_id = $1 AND text = $2`, site.ID, text).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	learnFromRun(ctx, d, lc, 1, site.ID, r, fixedList())
	if offRuns("best payroll app") != 1 || offRuns("widget rental near me") != 1 {
		t.Fatalf("the first off label counts: %d %d", offRuns("best payroll app"), offRuns("widget rental near me"))
	}
	// A failing labeller: counts are neither incremented nor reset.
	failing = true
	learnFromRun(ctx, d, lc, 2, site.ID, r, fixedList())
	if offRuns("best payroll app") != 1 || offRuns("widget rental near me") != 1 {
		t.Fatalf("a failed labeller leaves off_runs alone: %d %d", offRuns("best payroll app"), offRuns("widget rental near me"))
	}
	failing = false
	learnFromRun(ctx, d, lc, 3, site.ID, r, fixedList())
	if got := strings.Join(fixedList(), "|"); got != "best widgets" {
		t.Fatalf("off twice retires the generated rows; the next run asks: %q", got)
	}
	rs, _ := d.RetiredQueries(ctx, site.ID)
	if len(rs) != 2 || rs[0].Reason != "off your market: asks about payroll; the site sells widgets" {
		t.Fatalf("retired with the why: %+v", rs)
	}
}

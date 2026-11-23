package api

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"geo/internal/auth"
	"geo/internal/db"
	"geo/internal/rating"
	"geo/internal/score"
)

// backdate moves a site's runs one day into the past, so a test can build
// several days of history without waiting for the one-run-a-day rule.
func backdate(t *testing.T, s *Server, siteID int64) {
	t.Helper()
	if _, err := s.DB.Exec(context.Background(), `UPDATE runs SET created_at = created_at - interval '1 day' WHERE site_id = $1`, siteID); err != nil {
		t.Fatal(err)
	}
}

func runWith(t *testing.T, s *Server, siteID int64, r rating.Rating) {
	t.Helper()
	ctx := context.Background()
	backdate(t, s, siteID)
	id, err := s.DB.CreateRun(ctx, siteID, "weekly")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(r)
	if err := s.DB.FinishRun(ctx, id, raw, 1, ""); err != nil {
		t.Fatal(err)
	}
}

func named(q string, yes bool) rating.Result {
	return rating.Result{Engine: "chatgpt", Query: q, Mentioned: yes}
}

// Marking a fix done freezes what the numbers looked like then, so later runs
// can show whether the work moved them. Without this the customer has no
// reason to believe any of it worked.
func TestFixesDoneKeepTheirBaselineAndShowTheMove(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ctx := context.Background()
	slug := finishedRating(t, s, "acme.com", "owner@b.co")
	s.DB.CreateUser(ctx, "owner@b.co", auth.HashPassword("rightpassword"))
	c.post("/api/auth/login", map[string]string{"email": "owner@b.co", "password": "rightpassword"}, true)
	c.post("/api/site", map[string]string{"slug": slug}, true)
	activate(t, s, "owner@b.co")
	site, _ := s.DB.SiteByUser(ctx, mustUser(t, s, "owner@b.co").ID)

	before := rating.Rating{
		Overall: score.Breakdown{Score: 26, Mentioned: 2, Attempted: 8},
		Fixes:   []rating.Fix{{ID: 1, Key: "faq", Category: "content", Queries: []string{"q1", "q2"}}},
		Results: []rating.Result{named("q1", false), named("q2", false)},
	}
	runWith(t, s, site.ID, before)

	if st, out := c.post("/api/site/fixes/done", map[string]string{"key": "nonesuch"}, true); st != 422 || out["field"] != "key" {
		t.Fatalf("a fix that is not in the run: %d %v", st, out)
	}
	// A rating from before fixes had keys carries none; an empty key must not
	// match all of them and pin one baseline to every fix in the run.
	if st, _ := c.post("/api/site/fixes/done", map[string]string{"key": ""}, true); st != 422 {
		t.Fatalf("empty key: %d", st)
	}
	st, out := c.post("/api/site/fixes/done", map[string]string{"key": "faq"}, true)
	fixes, _ := out["fixes"].([]any)
	// Marking done queues one verification and reads the state back.
	var verifyJobs int
	s.DB.QueryRow(ctx, "SELECT count(*) FROM jobs WHERE kind = 'verify'").Scan(&verifyJobs)
	if verifyJobs != 1 {
		t.Fatalf("verify jobs after marking: %d", verifyJobs)
	}
	if row := fixes[0].(map[string]any); row["verified_at"] != nil || row["verify_note"] != "" {
		t.Fatalf("unverified at first: %v", row)
	}
	if st != 200 || len(fixes) != 1 {
		t.Fatalf("mark done: %d %v", st, out)
	}
	base, _ := fixes[0].(map[string]any)["baseline"].(map[string]any)
	if base["named"].(float64) != 0 || base["score"].(float64) != 26 || len(base["queries"].([]any)) != 2 {
		t.Fatalf("baseline: %v", base)
	}

	// A later run names both prompts. The baseline stays where it was; the
	// move is the difference.
	after := before
	after.Overall = score.Breakdown{Score: 41, Mentioned: 6, Attempted: 8}
	after.Results = []rating.Result{named("q1", true), named("q2", true)}
	runWith(t, s, site.ID, after)

	_, out = c.get("/api/site/fixes")
	fixes, _ = out["fixes"].([]any)
	row, _ := fixes[0].(map[string]any)
	base, _ = row["baseline"].(map[string]any)
	now, _ := row["now"].(map[string]any)
	if base["named"].(float64) != 0 || base["score"].(float64) != 26 {
		t.Fatalf("the baseline must not move: %v", base)
	}
	if now["named"].(float64) != 2 || now["score"].(float64) != 41 {
		t.Fatalf("now: %v", now)
	}

	// Pressing the button again is not a way to reset the comparison.
	c.post("/api/site/fixes/done", map[string]string{"key": "faq"}, true)
	_, out = c.get("/api/site/fixes")
	fixes, _ = out["fixes"].([]any)
	base, _ = fixes[0].(map[string]any)["baseline"].(map[string]any)
	if base["score"].(float64) != 26 {
		t.Fatalf("re-marking must keep the first baseline: %v", base)
	}

	req, _ := http.NewRequest("DELETE", c.url+"/api/site/fixes/done/faq", nil)
	req.Header.Set("X-CSRF-Token", c.tok)
	st, out = c.do(req)
	fixes, _ = out["fixes"].([]any)
	if st != 200 || len(fixes) != 0 {
		t.Fatalf("unmark: %d %v", st, out)
	}
	// Another account cannot mark or read anything of this site's. The
	// stranger pays too, so what refuses them is ownership and not money —
	// otherwise the paywall answers first and this proves nothing.
	other := signedIn(t, s, srv, "stranger@b.co")
	activate(t, s, "stranger@b.co")
	if st, _ := other.post("/api/site/fixes/done", map[string]string{"key": "faq"}, true); st != 404 {
		t.Fatalf("stranger: %d", st)
	}
}

// The card's three states are read straight off this endpoint: a date once
// the re-crawl found the change live, a note while it has not, and never a
// date for a key the crawl cannot answer for (spec/21 §4.1).
func TestFixesCarryTheirVerificationBack(t *testing.T) {
	s, srv := testServer(t)
	ctx := context.Background()
	slug := finishedRating(t, s, "acme.com", "owner@v.co")
	c := signedIn(t, s, srv, "owner@v.co")
	c.post("/api/site", map[string]string{"slug": slug}, true)
	activate(t, s, "owner@v.co")
	site, _ := s.DB.SiteByUser(ctx, mustUser(t, s, "owner@v.co").ID)
	runWith(t, s, site.ID, rating.Rating{
		Overall: score.Breakdown{Score: 30},
		Fixes: []rating.Fix{
			{ID: 1, Key: "jsonld", Category: "technical"},
			{ID: 2, Key: "presence:g2.com", Category: "presence"},
		},
	})
	rows := func() map[string]map[string]any {
		t.Helper()
		_, out := c.get("/api/site/fixes")
		fixes, _ := out["fixes"].([]any)
		m := map[string]map[string]any{}
		for _, f := range fixes {
			row, _ := f.(map[string]any)
			m[row["key"].(string)] = row
		}
		return m
	}
	for _, k := range []string{"jsonld", "presence:g2.com"} {
		if st, out := c.post("/api/site/fixes/done", map[string]string{"key": k}, true); st != 200 {
			t.Fatalf("mark %s: %d %v", k, st, out)
		}
	}

	// What the worker writes after a re-crawl: the signal is still false, and
	// a presence fix lives on someone else's site, so it is never verified.
	s.DB.SetFixVerified(ctx, site.ID, "jsonld", false, "the homepage still has no Organization JSON-LD")
	s.DB.SetFixVerified(ctx, site.ID, "presence:g2.com", false, "we can't see this from your site; the Monday runs will show it")
	r := rows()
	if r["jsonld"]["verified_at"] != nil || r["jsonld"]["verify_note"] != "the homepage still has no Organization JSON-LD" {
		t.Fatalf("a miss reads back as a note and no date: %v", r["jsonld"])
	}

	// The next pass finds it live: a date, and the note is gone.
	s.DB.SetFixVerified(ctx, site.ID, "jsonld", true, "")
	r = rows()
	if at, _ := r["jsonld"]["verified_at"].(string); at == "" || r["jsonld"]["verify_note"] != "" {
		t.Fatalf("verified reads back as a date with no note: %v", r["jsonld"])
	}
	if r["presence:g2.com"]["verified_at"] != nil {
		t.Fatalf("an unverifiable key never carries a date: %v", r["presence:g2.com"])
	}
}

func bucketsOf(t *testing.T, out map[string]any, where string) []string {
	t.Helper()
	rt, _ := out["rating"].(map[string]any)
	list, _ := rt["Fixes"].([]any)
	if len(list) == 0 {
		t.Fatalf("%s: no fixes in %v", where, out)
	}
	var got []string
	for _, f := range list {
		b, _ := f.(map[string]any)["Bucket"].(string)
		if b == "" {
			t.Fatalf("%s: a fix reached the app with no bucket: %v", where, f)
		}
		got = append(got, b)
	}
	return got
}

// The Fixes page groups fixes into the four buckets, so every fix the API
// hands it carries one, under the Go field name: rating.Fix has no json tags
// and frontend/src/api.ts mirrors that exactly (spec/22 §2).
func TestFixesCarryTheirBucketToTheApp(t *testing.T) {
	s, srv := testServer(t)
	ctx := context.Background()
	rt := rating.Rating{Domain: "buckets.co", Fixes: []rating.Fix{
		{ID: 1, Key: "robots", Category: "technical", Bucket: "technical", Effort: "S"},
		{ID: 2, Key: "faq", Category: "content", Bucket: "refresh", Effort: "M"},
		{ID: 3, Key: "presence:g2.com", Category: "presence", Bucket: "earn", Effort: "L"},
	}}
	raw, _ := json.Marshal(rt)
	want := []string{"technical", "refresh", "earn"}

	// The public rating result.
	slug, _, _, err := s.DB.CreateRating(ctx, db.RatingReq{Domain: "buckets.co", Email: "owner@bk.co", IPHash: "ip"}, &s.Limits)
	if err != nil {
		t.Fatal(err)
	}
	job, _ := s.DB.ClaimJob(ctx)
	if err := s.DB.FinishRating(ctx, job.Payload.RatingID, raw, 0.4, ""); err != nil {
		t.Fatal(err)
	}
	c := newClient(t, srv)
	_, out := c.get("/api/r/" + slug)
	if got := bucketsOf(t, out, "public rating"); !slices.Equal(got, want) {
		t.Fatalf("public rating buckets %v, want %v", got, want)
	}

	// The site's own latest run: what the Fixes page reads.
	s.DB.CreateUser(ctx, "owner@bk.co", auth.HashPassword("rightpassword"))
	c.post("/api/auth/login", map[string]string{"email": "owner@bk.co", "password": "rightpassword"}, true)
	c.post("/api/site", map[string]string{"slug": slug}, true)
	activate(t, s, "owner@bk.co")
	site, _ := s.DB.SiteByUser(ctx, mustUser(t, s, "owner@bk.co").ID)
	runWith(t, s, site.ID, rt)
	_, out = c.get("/api/site/latest")
	if got := bucketsOf(t, out, "latest run"); !slices.Equal(got, want) {
		t.Fatalf("latest run buckets %v, want %v", got, want)
	}
}

// A checkbox behind `authed` that queues a ten-page crawl is a free job
// generator: mark, let the job finish, unmark, mark again queued a fresh one
// every cycle, unbounded, on the worker paying customers share. Marking also
// has to carry the fix's title forward, because a done fix leaves the run's
// fix list and there is nowhere else left to read it from.
func TestMarkingAFixCarriesItsTitleAndCannotQueueCrawlsOnRepeat(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	ctx := context.Background()
	site := siteOf(t, s, "owner@b.co")
	runWith(t, s, site.ID, rating.Rating{
		Domain:  "acme.com",
		Overall: score.Breakdown{Score: 26, Attempted: 8},
		Fixes:   []rating.Fix{{ID: 1, Key: "technical:publish-llms-txt", Title: "Publish an llms.txt at your domain root", Queries: []string{"q1"}}},
	})
	key := "technical:publish-llms-txt"

	verifyJobs := func() int {
		t.Helper()
		var n int
		if err := s.DB.QueryRow(ctx, `SELECT count(*) FROM jobs WHERE kind = 'verify'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	st, out := c.post("/api/site/fixes/done", map[string]string{"key": key}, true)
	if st != 200 {
		t.Fatalf("mark done: %d %v", st, out)
	}
	// The title, frozen with the baseline, so the card stops printing
	// "Technical publish llms txt" at the customer.
	row := out["fixes"].([]any)[0].(map[string]any)
	if row["title"] != "Publish an llms.txt at your domain root" {
		t.Fatalf("the fixes endpoint must return the title it already knew: %v", row["title"])
	}
	if verifyJobs() != 1 {
		t.Fatalf("marking queues one verification: %d", verifyJobs())
	}

	// The worker finishes it, and the customer starts cycling the checkbox.
	if _, err := s.DB.Exec(ctx, `UPDATE jobs SET done_at = now() WHERE kind = 'verify'`); err != nil {
		t.Fatal(err)
	}
	for range 5 {
		if st, _ := c.del("/api/site/fixes/done/"+key, true); st != 200 {
			t.Fatalf("unmark: %d", st)
		}
		if st, _ := c.post("/api/site/fixes/done", map[string]string{"key": key}, true); st != 200 {
			t.Fatalf("re-mark: %d", st)
		}
	}
	if n := verifyJobs(); n != 1 {
		t.Fatalf("five mark/unmark cycles queued %d crawls; the cooldown bounds it at 1", n)
	}

	// The cooldown is a bound, not a freeze: once it has passed, a genuine
	// re-mark is verified again.
	if _, err := s.DB.Exec(ctx,
		`UPDATE jobs SET run_after = now() - $1::interval - interval '1 minute' WHERE kind = 'verify'`,
		db.VerifyCooldown.String()); err != nil {
		t.Fatal(err)
	}
	c.del("/api/site/fixes/done/"+key, true)
	c.post("/api/site/fixes/done", map[string]string{"key": key}, true)
	if n := verifyJobs(); n != 2 {
		t.Fatalf("after the cooldown a re-mark is verified again: %d", n)
	}
}

// A rating stored before spec 30 has no Converts. Decoded into rating.Rating
// and encoded again, a missing count must stay missing, or the UI reads it as
// a measured 0 and files every old fix under hygiene (spec/31 §2).
func TestAMissingConvertsSurvivesTheRoundTrip(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	ctx := context.Background()
	site, _ := s.DB.SiteByUser(ctx, mustUser(t, s, "owner@b.co").ID)
	backdate(t, s, site.ID)
	id, err := s.DB.CreateRun(ctx, site.ID, "weekly")
	if err != nil {
		t.Fatal(err)
	}
	raw := []byte(`{"Domain":"acme.com","Fixes":[{"ID":1,"Key":"robots","Title":"Unblock"},{"ID":2,"Key":"faq","Title":"FAQ","Converts":4}]}`)
	if err := s.DB.FinishRun(ctx, id, raw, 1, ""); err != nil {
		t.Fatal(err)
	}
	_, out := c.get("/api/site/latest")
	fixes, _ := out["rating"].(map[string]any)["Fixes"].([]any)
	if len(fixes) != 2 {
		t.Fatalf("fixes: %v", out)
	}
	if _, ok := fixes[0].(map[string]any)["Converts"]; ok {
		t.Fatalf("an old fix gained a Converts: %v", fixes[0])
	}
	if n, _ := fixes[1].(map[string]any)["Converts"].(float64); n != 4 {
		t.Fatalf("a measured count is kept: %v", fixes[1])
	}
}

// A rating stored before spec 31 has no Rival on its sources. The latest
// endpoint marks them when it serves the rating, or the Fixes page tells the
// owner to get mentioned on a rival's own site until the next run.
func TestAStoredRatingGetsItsRivalsAtReadTime(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	ctx := context.Background()
	site, _ := s.DB.SiteByUser(ctx, mustUser(t, s, "owner@b.co").ID)
	backdate(t, s, site.ID)
	id, err := s.DB.CreateRun(ctx, site.ID, "weekly")
	if err != nil {
		t.Fatal(err)
	}
	raw := []byte(`{"Domain":"acme.com","Competitors":[{"Name":"Semrush","Mentions":5}],"Sources":[` +
		`{"Host":"semrush.com","Count":9,"Own":false,"Type":"other","URLs":null,"Action":""},` +
		`{"Host":"blog.hubspot.com","Count":4,"Own":false,"Type":"news","URLs":null,"Action":""}]}`)
	if err := s.DB.FinishRun(ctx, id, raw, 1, ""); err != nil {
		t.Fatal(err)
	}
	_, out := c.get("/api/site/latest")
	srcs, _ := out["rating"].(map[string]any)["Sources"].([]any)
	got := map[string]any{}
	for _, x := range srcs {
		m := x.(map[string]any)
		got[m["Host"].(string)] = m["Rival"]
	}
	if got["semrush.com"] != true || got["blog.hubspot.com"] != false {
		t.Fatalf("rivals at read time: %v", got)
	}
}

// Races and quotes are derived when the rating is served, so a rating stored before
// spec 43 has them on the Competitors page without a re-run.
func TestAStoredRatingGetsItsRacesAndQuotesAtReadTime(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	ctx := context.Background()
	site, _ := s.DB.SiteByUser(ctx, mustUser(t, s, "owner@b.co").ID)
	backdate(t, s, site.ID)
	id, err := s.DB.CreateRun(ctx, site.ID, "weekly")
	if err != nil {
		t.Fatal(err)
	}
	raw := []byte(`{"Domain":"acme.com","Results":[` +
		`{"Engine":"chatgpt","Query":"best crm","Mentioned":false,"Brands":["Semrush"]},` +
		`{"Engine":"gemini","Query":"best crm","Mentioned":true,"Brands":["Semrush"]}],` +
		`"Answers":[{"engine":"chatgpt","query":"best crm","text":"Semrush is the usual pick."},` +
		`{"engine":"gemini","query":"best crm","text":"Acme or Semrush."}],` +
		`"Rivals":[{"Name":"Semrush","Mentions":2,"ByPrompt":{"best crm":2}}]}`)
	if err := s.DB.FinishRun(ctx, id, raw, 1, ""); err != nil {
		t.Fatal(err)
	}
	_, out := c.get("/api/site/latest")
	races, _ := out["rating"].(map[string]any)["Races"].([]any)
	if len(races) != 1 {
		t.Fatalf("races: %v", out["rating"])
	}
	x := races[0].(map[string]any)
	if x["Query"] != "best crm" || x["Leader"] != "Semrush" || x["Them"] != 2.0 || x["You"] != 1.0 || x["Engines"] != 2.0 {
		t.Fatalf("race: %v", x)
	}
	// Quotes are cut from the answers before the summary drops them.
	rv := out["rating"].(map[string]any)["Rivals"].([]any)[0].(map[string]any)
	qs, _ := rv["Quotes"].([]any)
	if len(qs) != 1 || qs[0].(map[string]any)["Text"] != "Semrush is the usual pick." {
		t.Fatalf("quotes: %v", rv)
	}
}

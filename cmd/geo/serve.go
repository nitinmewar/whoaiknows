package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"geo/internal/api"
	"geo/internal/billing"
	"geo/internal/crawl"
	"geo/internal/db"
	"geo/internal/engine"
	"geo/internal/mail"
	"geo/internal/rating"
	"geo/internal/report"
)

func serve() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL not set")
	}
	d, err := db.Open(ctx, dsn)
	if err != nil {
		return err
	}
	defer d.Close()

	salt := os.Getenv("GEO_HASH_SALT")
	if salt == "" {
		log.Print("warning: GEO_HASH_SALT not set, using dev salt")
		salt = "dev"
	}
	dp := deps()
	s := &api.Server{
		DB:               d,
		LLM:              dp.LLM,
		AdminEmails:      strings.Split(os.Getenv("GEO_ADMIN_EMAILS"), ","),
		Mail:             mail.New(os.Getenv("RESEND_API_KEY"), env("MAIL_FROM", "Who AI Knows <hello@whoaiknows.com>")),
		Billing:          polarClient(),
		BaseURL:          strings.TrimSuffix(env("GEO_BASE_URL", "http://localhost:8080"), "/"),
		Limits:           db.Limits{PerEmail: envInt("GEO_LIMIT_EMAIL", 3), PerIPPerDay: envInt("GEO_LIMIT_IP", 5), DailyCap: envInt("GEO_DAILY_CAP", 20)},
		HashSalt:         salt,
		TrustedProxies:   trustedProxies(),
		BehindCloudflare: os.Getenv("GEO_BEHIND_CLOUDFLARE") == "1",
		FreeRating:       os.Getenv("GEO_FREE_RATING") == "1",
		Secure:           os.Getenv("GEO_SECURE") == "1",
		Featured:         strings.Split(os.Getenv("GEO_FEATURED_RATINGS"), ","),
	}
	for range envInt("GEO_WORKERS", 3) {
		go worker(ctx, d, dp, s.Mail, s.BaseURL, salt)
	}

	srv := &http.Server{Addr: ":" + env("PORT", "8080"), Handler: s.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 30 * time.Second}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(sctx)
	}()
	log.Printf("listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// worker runs queued jobs one at a time; serve starts GEO_WORKERS of them so a
// tracked run or a burst of free ratings does not queue everyone else for
// minutes. ClaimJob's SKIP LOCKED gives each job to exactly one worker.
func worker(ctx context.Context, d *db.DB, deps rating.Deps, mailer *mail.Mailer, baseURL, salt string) {
	for ctx.Err() == nil {
		job, err := d.ClaimJob(ctx)
		if err != nil {
			log.Printf("worker: claim: %v", err)
		}
		if job == nil {
			select {
			case <-ctx.Done():
			case <-time.After(2 * time.Second):
			}
			continue
		}
		runJob(ctx, d, deps, job, mailer, baseURL, salt)
	}
}

// freeOptions sizes the free rating: six questions, not the paid run's ten,
// because the engines' per-search fees are most of its cost.
func freeOptions(progress func(rating.Progress), m engine.Market) rating.Options {
	return rating.Options{OnProgress: progress, Lite: true, Queries: 6, InferMarket: true, Market: m}
}

// heartbeat is how often a running job refreshes its lock; tests lower it.
// Several beats have to fit inside db.LockTTL with room to miss one.
var heartbeat = time.Minute

// keepLocked refreshes the job's lock until the returned stop is called. A
// tracked run takes far longer than db.LockTTL, and a rolling deploy runs the
// old and the new container at once: without this the new worker claims the
// job the old one is still running and the engines are paid for twice.
func keepLocked(ctx context.Context, d *db.DB, id int64) (stop func()) {
	ctx, cancel := context.WithCancel(ctx)
	go func() {
		t := time.NewTicker(heartbeat)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if err := d.TouchJob(ctx, id); err != nil {
					log.Printf("job %d: keep lock: %v", id, err)
				}
			}
		}
	}()
	return cancel
}

func runJob(ctx context.Context, d *db.DB, deps rating.Deps, job *db.Job, mailer *mail.Mailer, baseURL, salt string) {
	defer keepLocked(ctx, d, job.ID)()
	// The job kind is a value already stored in the jobs table; runs became
	// daily without a migration to rename it.
	if job.Kind == "weekly_run" {
		runTracked(ctx, d, deps, job, mailer, baseURL)
		return
	}
	if job.Kind == "verify" {
		d.FinishJob(ctx, job.ID, verifyFixes(ctx, d, deps, job.Payload.SiteID, []string{job.Payload.FixKey}))
		return
	}
	if job.Kind == "rewrite" || job.Kind == "outreach" {
		draftJob(ctx, d, deps, job)
		return
	}
	if job.Kind == "audit" {
		d.FinishJob(ctx, job.ID, auditJob(ctx, d, deps, job.Payload.SiteID))
		return
	}
	if job.Kind == "lead_mail" {
		d.FinishJob(ctx, job.ID, leadMail(ctx, d, mailer, baseURL, salt, job))
		return
	}
	jctx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	ratingID := job.Payload.RatingID
	progress := progressWriter(ctx, job.Attempts, fmt.Sprintf("rating %d", ratingID),
		func(c context.Context, raw []byte) error { return d.SetProgress(c, ratingID, raw) })
	// The free rating asks fewer engines and pays no hidden writer (spec/01).
	free := deps
	free.Engines = engine.Free(deps.LLM, os.Getenv("SERPER_API_KEY"))
	r, err := rating.Run(jctx, free, job.Payload.Domain, freeOptions(progress, engine.Market{Country: job.Payload.Country, Language: job.Payload.Language}))
	if err != nil {
		log.Printf("job %d %s attempt %d: %v", job.ID, job.Payload.Domain, job.Attempts, err)
		if job.Attempts >= 3 {
			d.FinishRating(ctx, job.Payload.RatingID, nil, 0, err.Error())
		} else {
			progress(rating.Progress{Stage: "retry"})
		}
		d.FinishJob(ctx, job.ID, err)
		return
	}
	raw, _ := json.Marshal(r)
	if err := d.FinishRating(ctx, job.Payload.RatingID, raw, r.CostUSD, ""); err != nil {
		d.FinishJob(ctx, job.ID, err)
		return
	}
	log.Printf("job %d %s: score %d in %s, $%.3f", job.ID, job.Payload.Domain, r.Overall.Score, r.Duration.Round(time.Second), r.CostUSD)
	// The address is a lead from here (spec/20 §4); a failure to queue is a
	// log line, never a failed rating.
	if err := d.ScheduleLeadMail(ctx, job.Payload.RatingID); err != nil {
		log.Printf("job %d: lead mail: %v", job.ID, err)
	}
	d.FinishJob(ctx, job.ID, nil)
}

// progressWriter stores each snapshot on the row the page polls, so the run
// can be watched as it happens. Best effort: a failed write is a log line,
// never a failed run. `save` is the row: a free rating writes to
// free_ratings.progress, a tracked run to runs.progress, and the two share
// this writer so a paying customer cannot end up with the silent one.
func progressWriter(ctx context.Context, attempt int, what string, save func(context.Context, []byte) error) func(rating.Progress) {
	return func(p rating.Progress) {
		p.Attempt = attempt
		raw, err := json.Marshal(p)
		if err != nil {
			return
		}
		wctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		if err := save(wctx, raw); err != nil {
			log.Printf("%s: progress: %v", what, err)
		}
	}
}

// planCap trims a run's lists to what the plan pays for, and returns the
// query ceiling with them.
//
// A customer who downgrades from Company to Indie still has fifty questions
// and five competitors saved. Deleting the surplus would be a plan change
// silently destroying a list the customer wrote, unrecoverable if they
// upgrade again a week later — so the list is kept and the RUN is capped
// instead. Without this a $29 account went on asking fifty questions on five
// engines every Monday, which is the entire margin of the plan.
//
// The editor refuses a list over the cap (putQueries), so a surplus can only
// come from a downgrade, and the Queries screen says how many are asked.
//
// It takes the first N. The list has an order the customer set and the first
// ones are the ones they put first; picking by any other rule would be this
// function deciding which of their questions matter.
func planCap(plan, status string, queries, competitors []string) (maxQueries int, q, c []string) {
	lim := billing.LimitsFor(plan, status)
	if len(queries) > lim.Queries {
		queries = queries[:lim.Queries]
	}
	if len(competitors) > lim.Competitors {
		competitors = competitors[:lim.Competitors]
	}
	return lim.Queries, queries, competitors
}

// polarClient builds the Polar client with a product per plan.
//
// POLAR_PRODUCT_ID stays what it has always been, the Company plan's
// product, so an existing deploy keeps working untouched. Every plan in
// billing.Plans can also be named explicitly as POLAR_PRODUCT_ID_<KEY>:
// POLAR_PRODUCT_ID_INDIE and POLAR_PRODUCT_ID_STARTER are the two that have
// to be created in Polar before $29 and $79 can be sold, and
// POLAR_PRODUCT_ID_COMPANY_YEAR before $1,290 a year can. The loop reads the
// table, so a tier added there is a variable that exists the same day — this
// comment named STARTER while no such plan was in the table, and the variable
// was read by nothing.
//
// A plan whose variable is unset is simply not on sale: checkout refuses it
// by name rather than charging that customer at another plan's price.
func polarClient() *billing.Client {
	c := billing.New(os.Getenv("POLAR_ACCESS_TOKEN"), os.Getenv("POLAR_WEBHOOK_SECRET"), os.Getenv("POLAR_PRODUCT_ID"), polarURL())
	for _, p := range billing.Plans {
		if id := os.Getenv("POLAR_PRODUCT_ID_" + strings.ToUpper(p.Key)); id != "" {
			c.SetProduct(p.Key, id)
		}
		// The annual product, where a plan has one. Polar's product carries
		// the recurring interval, so a year is a second product.
		if p.YearPrice != "" {
			if id := os.Getenv("POLAR_PRODUCT_ID_" + strings.ToUpper(p.Key) + "_YEAR"); id != "" {
				c.SetProduct(p.Key+"/year", id)
			}
		}
	}
	return c
}

// polarURL picks Polar's API from POLAR_SERVER: "sandbox" for the test
// environment, anything else for production. Switching is one env change.
// trustedProxies is how many proxies sit in front of this process, and so
// which X-Forwarded-For entry is the real client. Explicit, because the right
// entry depends on the deployment: a fixed "leftmost" is attacker controlled
// and a fixed "rightmost" is wrong the moment a second hop appears.
//
// Production is Railway's edge with Cloudflare on DNS-only records (README,
// Deploy), which is one hop. GEO_TRUST_PROXY=1 keeps meaning one, so the
// deploy that already sets it does not change behaviour; GEO_TRUSTED_PROXIES
// states the number outright and is what to change if a proxy is added. The
// default is 0: ignore the header, which is the answer that cannot be forged.
func trustedProxies() int {
	if n, err := strconv.Atoi(os.Getenv("GEO_TRUSTED_PROXIES")); err == nil && n >= 0 {
		return n
	}
	if os.Getenv("GEO_TRUST_PROXY") == "1" {
		return 1
	}
	return 0
}

func polarURL() string {
	if os.Getenv("POLAR_SERVER") == "sandbox" {
		return "https://sandbox-api.polar.sh"
	}
	return "https://api.polar.sh"
}

func envInt(k string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(k)); err == nil {
		return v
	}
	return def
}

// trackedDailyUSD is the cap on what all tracked runs may spend in one UTC
// day. A run past it fails without spending, so a bad day is bounded.
func trackedDailyUSD() float64 {
	if v, err := strconv.ParseFloat(os.Getenv("GEO_TRACKED_DAILY_USD"), 64); err == nil && v > 0 {
		return v
	}
	return 25
}

// notifyOwner mails GEO_OWNER_EMAIL, when set, about a run that failed or
// was refused by the cap: the one way the person running this hears about
// a bad day before a customer does. Best effort, one line in the log on
// failure, never a retry.
func notifyOwner(ctx context.Context, mailer *mail.Mailer, subject, body string) {
	to := os.Getenv("GEO_OWNER_EMAIL")
	if to == "" {
		return
	}
	if err := mailer.Send(ctx, to, mail.Message{Subject: subject, Text: body}); err != nil {
		log.Printf("owner mail: %v", err)
	}
}

// runMaxUSD is the cost cap per tracked run. Fifteen dollars covers 100
// queries on five engines at the spike's measured prices with room to spare.
func runMaxUSD() float64 {
	if v, err := strconv.ParseFloat(os.Getenv("GEO_RUN_MAX_USD"), 64); err == nil && v > 0 {
		return v
	}
	return 15
}

// verifyFixes re-crawls a site and records, per fix, whether the change is
// live. The brand name comes from the latest run, which is the one the fix
// came from. Cents and seconds, so a failure is just retried by the queue.
func verifyFixes(ctx context.Context, d *db.DB, deps rating.Deps, siteID int64, keys []string) error {
	if len(keys) == 0 {
		return nil
	}
	// Room for a bot audit: an audit key is verified by visiting the site as
	// every crawler again, paced at one request per second per host.
	vctx, cancel := context.WithTimeout(ctx, 6*time.Minute)
	defer cancel()
	site, err := d.SiteByID(vctx, siteID)
	if err != nil {
		return err
	}
	name := site.Domain
	if hist := previousRatings(vctx, d, site, 0, 1); len(hist) > 0 {
		name = hist[0].Profile.Name
	}
	got, err := rating.Verify(vctx, deps.Crawler, site.Domain, name, keys, "", rewriteProof(vctx, d, siteID))
	if err != nil {
		return fmt.Errorf("verify %s: %w", site.Domain, err)
	}
	for k, v := range got {
		if err := d.SetFixVerified(vctx, siteID, k, v.Verified, v.Note); err != nil {
			return err
		}
		log.Printf("verify %s %s: live=%v %s", site.Domain, k, v.Verified, v.Note)
	}
	return nil
}

// draftJob runs one rewrite or outreach draft. A failure is the draft's
// answer, never the queue's to retry: the customer is watching that row and a
// bodiless draft polls forever, and a retried model call bills one click
// twice on top of the LLM client's own retry. The week's slot is spent either
// way, which is what bounds the clicking.
func draftJob(ctx context.Context, d *db.DB, deps rating.Deps, job *db.Job) {
	var err error
	if job.Kind == "rewrite" {
		err = rewriteDraft(ctx, d, deps, job.Payload)
	} else {
		err = outreachDraft(ctx, d, deps, job.Payload)
	}
	if err != nil {
		// The reason stays in the log: the customer gets a sentence, never
		// the URL, the model or the error we hit.
		log.Printf("job %d %s draft %d: %v", job.ID, job.Kind, job.Payload.DraftID, err)
		if err := d.FinishDraft(ctx, job.Payload.DraftID, nil, 0, "we could not write this draft — try again"); err != nil {
			log.Printf("draft %d: finish: %v", job.Payload.DraftID, err)
		}
	}
	d.FinishJob(ctx, job.ID, nil)
}

// rewriteDraft writes one page rewrite: fetch the page, brief the writer from
// the site's last full run, store the blocks or the reason there are none
// (spec/22 §3). A page we could not read is not a failure, it is the draft's
// answer; anything else draftJob turns into one.
func rewriteDraft(ctx context.Context, d *db.DB, deps rating.Deps, p db.Payload) error {
	rctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	draft, err := d.DraftByID(rctx, p.SiteID, p.DraftID)
	if err != nil {
		return err
	}
	site, err := d.SiteByID(rctx, p.SiteID)
	if err != nil {
		return err
	}
	in := rating.RewriteInput{URL: draft.Target, FixKey: draft.FixKey}
	if hist := previousRatings(rctx, d, site, 0, 1); len(hist) > 0 {
		in.Last = hist[0]
	}
	if qs, err := d.Queries(rctx, site.ID); err == nil {
		for _, q := range qs {
			in.Queries = append(in.Queries, q.Text)
		}
	}
	out, err := rating.Rewrite(rctx, deps, in)
	if err != nil {
		return fmt.Errorf("rewrite %s: %w", draft.Target, err)
	}
	var body []byte
	if out.Error == "" || len(out.Out.Notes) > 0 {
		body, _ = json.Marshal(out.Out)
	}
	log.Printf("draft %d %s: $%.3f %s", draft.ID, draft.Target, out.Out.CostUSD, out.Error)
	return d.FinishDraft(rctx, draft.ID, body, out.Out.CostUSD, out.Error)
}

// outreachDraft writes one outreach message: the page is an opportunity of
// the site's last full run, which is where its questions and the rivals named
// beside it come from (spec/22 §4.3). Nothing is sent anywhere; the draft is
// the customer's to copy.
func outreachDraft(ctx context.Context, d *db.DB, deps rating.Deps, p db.Payload) error {
	octx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	draft, err := d.DraftByID(octx, p.SiteID, p.DraftID)
	if err != nil {
		return err
	}
	site, err := d.SiteByID(octx, p.SiteID)
	if err != nil {
		return err
	}
	hist := previousRatings(octx, d, site, 0, 1)
	if len(hist) == 0 {
		return d.FinishDraft(octx, draft.ID, nil, 0, "we have no finished run for this site yet")
	}
	out, err := rating.Outreach(octx, deps, hist[0], draft.Target)
	if err != nil {
		return fmt.Errorf("outreach %s: %w", draft.Target, err)
	}
	body, _ := json.Marshal(out)
	log.Printf("draft %d %s: $%.3f", draft.ID, draft.Target, out.CostUSD)
	return d.FinishDraft(octx, draft.ID, body, out.CostUSD, "")
}

// rewriteProof is what a published rewrite would put on the page: the
// headings and questions of each finished draft, keyed by its fix.
func rewriteProof(ctx context.Context, d *db.DB, siteID int64) map[string][]string {
	drafts, err := d.Drafts(ctx, siteID, 50)
	if err != nil {
		log.Printf("site %d: drafts: %v", siteID, err)
		return nil
	}
	out := map[string][]string{}
	for _, x := range drafts {
		if x.Kind != "rewrite" || len(x.Body) == 0 {
			continue
		}
		k := rating.RewriteKey(x.Target)
		if out[k] != nil {
			continue
		}
		out[k] = rating.RewriteProof(x.Body)
		// A fix marked done before the key carried its host is stored as a
		// bare path, and must still find the draft it was written from.
		_, path, _ := strings.Cut(strings.TrimPrefix(k, "rewrite:"), "/")
		if legacy := "rewrite:/" + path; out[legacy] == nil {
			out[legacy] = out[k]
		}
	}
	return out
}

// auditJob is the on-demand bot audit (spec/22 §5): it stores what the
// crawlers got on the site and writes no run row, because an audit measures
// the site rather than a week.
func auditJob(ctx context.Context, d *db.DB, deps rating.Deps, siteID int64) error {
	site, err := d.SiteByID(ctx, siteID)
	if err != nil {
		return err
	}
	var prev *rating.Rating
	if hist := previousRatings(ctx, d, site, 0, 1); len(hist) > 0 {
		prev = hist[0]
	}
	_, err = siteAudit(ctx, d, deps, site, prev)
	return err
}

// siteAudit visits the site as every AI crawler, stores the result on the
// site and returns it for the run to carry. Every caller starts from a sites
// row: we fetch under a crawler's name only on a site whose owner asked, so
// a free rating can never reach here.
func siteAudit(ctx context.Context, d *db.DB, deps rating.Deps, site db.Site, prev *rating.Rating) (*crawl.BotAudit, error) {
	actx, cancel := context.WithTimeout(ctx, 6*time.Minute)
	defer cancel()
	a, err := deps.Crawler.BotAudit(actx, "https://"+site.Domain, ownCited(prev))
	if err != nil {
		return nil, fmt.Errorf("bot audit %s: %w", site.Domain, err)
	}
	raw, err := json.Marshal(a)
	if err != nil {
		return nil, err
	}
	if err := d.SetBotAudit(actx, site.ID, raw); err != nil {
		return nil, err
	}
	log.Printf("site %d %s: audited %d urls in %d requests, %d findings", site.ID, site.Domain, len(a.URLs), a.Requests, len(a.Findings))
	return &a, nil
}

// ownCited are the customer's own pages the last run's engines cited: the
// pages it matters most that a crawler can still fetch.
func ownCited(prev *rating.Rating) []string {
	if prev == nil {
		return nil
	}
	var out []string
	for _, s := range prev.Sources {
		if s.Own {
			out = append(out, s.URLs...)
		}
	}
	return out
}

// runTracked is a tracked run: the free-rating pipeline on the site's own
// queries and competitors, under a cost cap, with the plan re-checked before
// a cent is spent. The run row was created when the job was queued.
func runTracked(ctx context.Context, d *db.DB, deps rating.Deps, job *db.Job, mailer *mail.Mailer, baseURL string) {
	runID, siteID := job.Payload.RunID, job.Payload.SiteID
	jctx, cancel := context.WithTimeout(ctx, 25*time.Minute)
	defer cancel()
	// The same live feed the free rating has had since spec/07. It was
	// missing here, so the anonymous stranger watching a free rating saw
	// every page and every answer land and the customer who paid for this
	// run saw nothing at all for ten minutes.
	progress := progressWriter(ctx, job.Attempts, fmt.Sprintf("run %d", runID),
		func(c context.Context, raw []byte) error { return d.SetRunProgress(c, runID, raw) })
	fail := func(err error) {
		log.Printf("run %d site %d attempt %d: %v", runID, siteID, job.Attempts, err)
		if job.Attempts >= 3 {
			d.FinishRun(ctx, runID, nil, 0, err.Error())
			notifyOwner(ctx, mailer, fmt.Sprintf("Run %d failed after 3 attempts", runID),
				fmt.Sprintf("Site %d, run %d.\n\n%v\n", siteID, runID, err))
		} else {
			// Retries left: the page says so, in the same words the free
			// rating's does, instead of showing a stalled stage.
			progress(rating.Progress{Stage: "retry"})
		}
		d.FinishJob(ctx, job.ID, err)
	}
	site, err := d.SiteByID(jctx, siteID)
	if err != nil {
		fail(err)
		return
	}
	user, err := d.UserByID(jctx, site.UserID)
	if err != nil {
		fail(err)
		return
	}
	if !user.Entitled(time.Now()) {
		// Not an error to retry: the account stopped paying between queueing and running.
		d.FinishRun(ctx, runID, nil, 0, "plan not active")
		d.FinishJob(ctx, job.ID, nil)
		return
	}
	// Fixes marked done and not yet seen live are checked again before
	// every run, so a change published mid-week is verified by Monday.
	if pending, err := d.UnverifiedFixes(jctx, siteID); err == nil {
		if err := verifyFixes(jctx, d, deps, siteID, pending); err != nil {
			log.Printf("run %d site %d: %v", runID, siteID, err)
		}
	}
	// The day's spend is checked before a cent goes out. Over the cap the
	// run is done, not retried: next Monday's enqueue tries again, and a
	// manual run can be started tomorrow.
	// ponytail: runs in flight on other workers have not spent yet, so the cap
	// can be overshot by GEO_WORKERS-1 runs (each bounded by runMaxUSD);
	// reserve spend at claim time if that ever matters.
	if spent, err := d.SpendToday(jctx); err != nil {
		fail(err)
		return
	} else if cap := trackedDailyUSD(); spent >= cap {
		msg := fmt.Sprintf("daily spend cap reached: $%.2f of $%.2f spent today", spent, cap)
		log.Printf("run %d site %d: %s", runID, siteID, msg)
		d.FinishRun(ctx, runID, nil, 0, "daily spend cap reached, the run will be retried on the next schedule")
		d.FinishJob(ctx, job.ID, nil)
		notifyOwner(ctx, mailer, "Daily spend cap reached", fmt.Sprintf("Site %s (%d), run %d refused.\n\n%s\n", site.Domain, siteID, runID, msg))
		return
	}
	qs, err := d.Queries(jctx, site.ID)
	if err != nil {
		fail(err)
		return
	}
	fixed := make([]string, 0, len(qs))
	for _, q := range qs {
		fixed = append(fixed, q.Text)
	}
	comps, err := d.Competitors(jctx, site.ID)
	if err != nil {
		fail(err)
		return
	}
	saved := len(fixed)
	maxQueries, fixed, comps := planCap(user.Plan, user.PlanStatus, fixed, comps)
	if len(fixed) < saved {
		log.Printf("run %d site %d: %s plan asks %d of %d saved questions", runID, siteID, user.Plan, len(fixed), saved)
	}
	// The top-up learns from history: the last run's best queries as the
	// shape to follow, retired ones as the shape to avoid.
	hist := previousRatings(ctx, d, site, runID, 2)
	var prev *rating.Rating
	if len(hist) > 0 {
		prev = hist[0]
	}
	var good, avoid []string
	if prev != nil {
		good = rating.GoodQueries(prev, 5)
		// Last week's scouts join the avoid list: a question is scouted once,
		// then it is either tracked or gone (spec/25 §2).
		for _, sc := range prev.Scouts {
			avoid = append(avoid, sc.Query)
		}
	}
	if rs, err := d.RetiredQueries(jctx, site.ID); err == nil {
		for _, q := range rs {
			avoid = append(avoid, q.Text)
		}
	}
	cap := runMaxUSD()
	// Pages read in the last runs are reused, so in steady state only new
	// ones are fetched and written up.
	var known []rating.PageNote
	for _, h := range hist {
		known = append(known, h.Pages...)
	}
	// What the AI crawlers get is taken before the run, so this week's fixes
	// carry what each of them actually saw (spec/22 §5). A failed audit is
	// not a failed run: the run goes on without it.
	audit, err := siteAudit(jctx, d, deps, site, prev)
	if err != nil {
		log.Printf("run %d site %d: %v", runID, siteID, err)
	}
	r, err := rating.Run(jctx, deps, site.Domain, rating.Options{
		// The top-up floor is ten, but never past the plan's ceiling: on a
		// plan that buys ten, "at least ten" and "at most ten" are the same
		// number, and on one that buys fifty the floor is unchanged.
		Fixed: fixed, Competitors: comps, Queries: min(max(len(fixed), 10), maxQueries), MaxUSD: cap, Good: good, Avoid: avoid,
		Scouts:    envInt("GEO_SCOUTS", 5),
		Market:    engine.Market{Country: site.Country, Language: site.Language},
		ReadPages: true, KnownPages: known, BotAudit: audit,
		OnProgress: progress,
	})
	if err != nil {
		fail(err)
		return
	}
	raw, _ := json.Marshal(r)
	if rating.BudgetHit(r) {
		d.FinishRun(ctx, runID, raw, r.CostUSD, fmt.Sprintf("cost cap of $%.2f reached at $%.2f", cap, r.CostUSD))
		d.FinishJob(ctx, job.ID, nil)
		return
	}
	// Anything the generator added to a short list becomes a suggestion the
	// customer can keep or delete.
	if extra := newQueries(r.Queries, fixed); len(extra) > 0 {
		if err := d.AddQueries(ctx, site.ID, extra); err != nil {
			log.Printf("run %d: add queries: %v", runID, err)
		}
	}
	// Queries no engine recommended anyone on, twice running, retire; the
	// next run's top-up replaces them.
	if retired, err := d.RecordQueryResults(ctx, site.ID, rating.DeadQueries(r)); err != nil {
		log.Printf("run %d: query results: %v", runID, err)
	} else if len(retired) > 0 {
		log.Printf("run %d: retired %d queries: %q", runID, len(retired), retired)
	}
	if err := d.FinishRun(ctx, runID, raw, r.CostUSD, ""); err != nil {
		d.FinishJob(ctx, job.ID, err)
		return
	}
	log.Printf("run %d %s: score %d in %s, $%.3f", runID, site.Domain, r.Overall.Score, r.Duration.Round(time.Second), r.CostUSD)
	sweepWon(ctx, d, site.ID, runID, r, prev)
	d.FinishJob(ctx, job.ID, nil)

	// The report is the one message a customer gets from us, and runs are
	// daily, so it goes on Mondays and on any day something changed. A mail
	// failure is logged, never retried into a second run.
	at := time.Now()
	if !report.Due(r, hist, at) {
		return
	}
	// The brief's second block is the work the customer marked done, measured
	// against the baseline frozen at that moment (spec/26 §6). A read that
	// fails costs the block, not the mail: the rest of the brief is still the
	// week's news.
	doneFixes, err := d.FixesDone(ctx, site.ID)
	if err != nil {
		log.Printf("run %d: fixes done: %v", runID, err)
	}
	subject, body := report.Weekly(r, hist, doneFixes, at, baseURL+"/app")
	if err := mailer.Send(ctx, user.Email, mail.Message{Subject: subject, Text: body}); err != nil {
		log.Printf("run %d: report mail: %v", runID, err)
	}
}

// sweepWon is the run-end sweep (spec/22 §4.2): a page the customer was
// missing from that this run's answers cited while naming us becomes won,
// with the run that proved it. Won is counted, never clicked. A failure is
// logged; the next run sweeps again.
func sweepWon(ctx context.Context, d *db.DB, siteID, runID int64, r, prev *rating.Rating) {
	sctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	rows, err := d.OpportunityRows(sctx, siteID)
	if err != nil {
		log.Printf("run %d: opportunities: %v", runID, err)
		return
	}
	if err := d.MarkOpportunitiesWon(sctx, siteID, runID, wonURLs(r, prev, rows)); err != nil {
		log.Printf("run %d: won opportunities: %v", runID, err)
	}
}

// wonURLs are the pages cited with us this run that were missing us before:
// stored with a status, or on last run's list with no answer naming us. The
// ranking lists pages already citing us (spec/41 §2); those were never lost,
// so they are not won.
func wonURLs(r, prev *rating.Rating, rows []db.OpportunityRow) []string {
	before := map[string]bool{}
	for _, row := range rows {
		before[row.URL] = row.Status != "won"
	}
	if prev != nil {
		for _, o := range prev.Opportunities {
			if _, stored := before[o.URL]; !stored && o.WithUs == 0 {
				before[o.URL] = true
			}
		}
	}
	cited := rating.CitedWithUs(r)
	var won []string
	for u, missing := range before {
		if missing && cited[u] {
			won = append(won, u)
		}
	}
	sort.Strings(won)
	return won
}

// previousRatings are the finished runs before this one, newest first, up
// to n of them, ending with the free rating the site was claimed from. Two
// are enough to confirm a change: the run before, and the one it moved from.
func previousRatings(ctx context.Context, d *db.DB, site db.Site, runID int64, n int) []*rating.Rating {
	var out []*rating.Rating
	if runs, err := d.Runs(ctx, site.ID); err == nil {
		for _, x := range runs {
			if len(out) == n {
				return out
			}
			if x.ID != runID && x.Status == "done" && len(x.Result) > 0 {
				var r rating.Rating
				if json.Unmarshal(x.Result, &r) == nil {
					out = append(out, &r)
				}
			}
		}
	}
	if len(out) < n && site.Slug != "" {
		if fr, err := d.Rating(ctx, site.Slug); err == nil && fr.Status == "done" {
			var r rating.Rating
			if json.Unmarshal(fr.Result, &r) == nil {
				out = append(out, &r)
			}
		}
	}
	return out
}

func newQueries(all, fixed []string) []string {
	have := map[string]bool{}
	for _, q := range fixed {
		have[strings.ToLower(strings.TrimSpace(q))] = true
	}
	var out []string
	for _, q := range all {
		if !have[strings.ToLower(strings.TrimSpace(q))] {
			out = append(out, q)
		}
	}
	return out
}

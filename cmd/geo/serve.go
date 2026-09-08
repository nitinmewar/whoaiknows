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
	"strconv"
	"strings"
	"syscall"
	"time"

	"geo/internal/api"
	"geo/internal/billing"
	"geo/internal/db"
	"geo/internal/mail"
	"geo/internal/rating"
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
	s := &api.Server{
		DB:         d,
		Mail:       mail.New(os.Getenv("RESEND_API_KEY"), env("MAIL_FROM", "Who AI Knows <hello@whoaiknows.com>")),
		Billing:    billing.New(os.Getenv("STRIPE_SECRET_KEY"), os.Getenv("STRIPE_WEBHOOK_SECRET"), os.Getenv("STRIPE_PRICE_ID")),
		BaseURL:    strings.TrimSuffix(env("GEO_BASE_URL", "http://localhost:8080"), "/"),
		Limits:     db.Limits{PerEmail: envInt("GEO_LIMIT_EMAIL", 3), PerIPPerDay: envInt("GEO_LIMIT_IP", 5), DailyCap: envInt("GEO_DAILY_CAP", 100)},
		HashSalt:   salt,
		TrustProxy: os.Getenv("GEO_TRUST_PROXY") == "1",
		Secure:     os.Getenv("GEO_SECURE") == "1",
	}
	go worker(ctx, d, deps())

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

// worker runs queued free ratings one at a time in this process.
// ponytail: single in-process worker; split into its own Cloud Run service if runs queue up.
func worker(ctx context.Context, d *db.DB, deps rating.Deps) {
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
		runJob(ctx, d, deps, job)
	}
}

func runJob(ctx context.Context, d *db.DB, deps rating.Deps, job *db.Job) {
	if job.Kind == "weekly_run" {
		runWeekly(ctx, d, deps, job)
		return
	}
	jctx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	r, err := rating.Run(jctx, deps, job.Payload.Domain, rating.Options{})
	if err != nil {
		log.Printf("job %d %s attempt %d: %v", job.ID, job.Payload.Domain, job.Attempts, err)
		if job.Attempts >= 3 {
			d.FinishRating(ctx, job.Payload.RatingID, nil, 0, err.Error())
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
	d.FinishJob(ctx, job.ID, nil)
}

func envInt(k string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(k)); err == nil {
		return v
	}
	return def
}

// runMaxUSD is the cost cap per tracked run. Ten dollars covers 100 queries on
// four engines at the spike's measured prices with room to spare.
func runMaxUSD() float64 {
	if v, err := strconv.ParseFloat(os.Getenv("GEO_RUN_MAX_USD"), 64); err == nil && v > 0 {
		return v
	}
	return 10
}

// runWeekly is a tracked run: the free-rating pipeline on the site's own
// queries and competitors, under a cost cap, with the plan re-checked before
// a cent is spent. The run row was created when the job was queued.
func runWeekly(ctx context.Context, d *db.DB, deps rating.Deps, job *db.Job) {
	runID, siteID := job.Payload.RunID, job.Payload.SiteID
	jctx, cancel := context.WithTimeout(ctx, 25*time.Minute)
	defer cancel()
	fail := func(err error) {
		log.Printf("run %d site %d attempt %d: %v", runID, siteID, job.Attempts, err)
		if job.Attempts >= 3 {
			d.FinishRun(ctx, runID, nil, 0, err.Error())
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
	if !user.Paid() {
		// Not an error to retry: the account stopped paying between queueing and running.
		d.FinishRun(ctx, runID, nil, 0, "plan not active")
		d.FinishJob(ctx, job.ID, nil)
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
	cap := runMaxUSD()
	r, err := rating.Run(jctx, deps, site.Domain, rating.Options{
		Fixed: fixed, Competitors: comps, Queries: max(len(fixed), 10), MaxUSD: cap,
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
	if err := d.FinishRun(ctx, runID, raw, r.CostUSD, ""); err != nil {
		d.FinishJob(ctx, job.ID, err)
		return
	}
	log.Printf("run %d %s: score %d in %s, $%.3f", runID, site.Domain, r.Overall.Score, r.Duration.Round(time.Second), r.CostUSD)
	d.FinishJob(ctx, job.ID, nil)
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

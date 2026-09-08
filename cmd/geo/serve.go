package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"geo/internal/api"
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

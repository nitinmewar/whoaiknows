package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"geo/internal/crawl"
	"geo/internal/db"
	"geo/internal/llm"
)

// adminOverview is the one JSON the admin page renders: who is paying, what
// is stuck, what each engine cost by day and in total, every user with their
// spend, the last runs, the free funnel, the billing events, and OpenRouter's
// own meter beside our sum. Nothing here loads a stored result.
func (s *Server) adminOverview(w http.ResponseWriter, r *http.Request, _ db.User) {
	days := 30
	if n, err := strconv.Atoi(r.URL.Query().Get("days")); err == nil {
		days = min(max(n, 1), 90)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	now, err := s.DB.AdminNow(ctx)
	if err != nil {
		s.adminFail(w, "now", err)
		return
	}
	engines, err := s.DB.AdminEngines(ctx, days)
	if err != nil {
		s.adminFail(w, "engines", err)
		return
	}
	spend, err := s.DB.AdminSpend(ctx, days)
	if err != nil {
		s.adminFail(w, "spend", err)
		return
	}
	users, err := s.DB.AdminUsers(ctx, days)
	if err != nil {
		s.adminFail(w, "users", err)
		return
	}
	runs, err := s.DB.AdminRuns(ctx, 50)
	if err != nil {
		s.adminFail(w, "runs", err)
		return
	}
	free, err := s.DB.AdminFree(ctx, 7)
	if err != nil {
		s.adminFail(w, "free", err)
		return
	}
	billing, err := s.DB.AdminBilling(ctx, 20)
	if err != nil {
		s.adminFail(w, "billing", err)
		return
	}

	// The meter is best effort: a blank beats a page that will not load.
	var meter *llm.KeyUsage
	if s.LLM != nil {
		mctx, mcancel := context.WithTimeout(ctx, 5*time.Second)
		if k, err := s.LLM.Key(mctx); err == nil {
			meter = &k
		} else {
			log.Printf("admin: openrouter meter: %v", err)
		}
		mcancel()
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{
		"days": days,
		"now": map[string]any{
			"paying": now.Paying, "by_plan": now.ByPlan, "sites": now.Sites,
			"pending_jobs": now.PendingJobs, "oldest_pending": now.OldestPending, "failed_out_jobs": now.FailedOutJobs,
			"failed_runs_24h": now.FailedRuns24h, "free_today": now.FreeToday, "free_cap": s.Limits.DailyCap,
			"spent_month": now.SpentMonth, "openrouter": meter,
		},
		"engines": engines, "spend": spend, "users": users, "runs": runs, "free": free, "billing": billing,
	})
}

func (s *Server) adminFail(w http.ResponseWriter, what string, err error) {
	log.Printf("admin %s: %v", what, err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
}

// adminRate is the owner's outreach rating (spec/37): the owner's email on
// the row, no limits, no lead mail. The per-domain reuse still applies, so a
// lead's link does not change under them.
func (s *Server) adminRate(w http.ResponseWriter, r *http.Request, u db.User) {
	var req struct{ Domain, Country, Language string }
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad request"})
		return
	}
	domain, err := crawl.Normalize(req.Domain)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Enter a public website domain like example.com.", "field": "domain"})
		return
	}
	if msg, field := marketError(req.Country, req.Language); msg != "" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": msg, "field": field})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	slug, existing, _, err := s.DB.CreateRating(ctx, db.RatingReq{Domain: domain, Email: u.Email, IPHash: s.hashIP(r),
		Country: req.Country, Language: req.Language, Source: "outreach"}, nil)
	if err != nil {
		s.adminFail(w, "rate", err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"slug": slug, "existing": existing})
}

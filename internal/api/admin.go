package api

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"time"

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

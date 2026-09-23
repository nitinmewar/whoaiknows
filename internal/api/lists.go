package api

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"geo/internal/billing"
	"geo/internal/db"
)

// Text caps per item. The list caps are the plan limits in db.
const (
	maxQueryLen      = 200
	maxCompetitorLen = 80
)

// A full list of 100 queries at 200 characters is bigger than the 8KB the
// other endpoints allow, so the list editors get a limit of their own.
const listBodyLimit = 32 << 10

// siteFor loads the account's site or answers 404. Ownership comes from the
// session, so a request can never name somebody else's site.
func (s *Server) siteFor(ctx context.Context, w http.ResponseWriter, u db.User) (db.Site, bool) {
	site, err := s.DB.SiteByUser(ctx, u.ID)
	if errors.Is(err, db.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no site yet"})
		return site, false
	}
	if err != nil {
		log.Printf("site: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return site, false
	}
	return site, true
}

// planName is the plan as the landing names it, for a refusal that has to
// say which plan it is refusing under. An unknown key names itself rather
// than being dressed up as a plan we sell.
func planName(plan string) string {
	if p, ok := billing.PlanByKey(plan); ok {
		return p.Name
	}
	return plan
}

// cleanList trims, drops blanks, and rejects a list over either cap. The
// caller turns false into a 422 naming the field. Case-insensitive duplicates
// are collapsed by the unique index on the table, not here.
func cleanList(items []string, max, maxLen int) ([]string, bool) {
	out := make([]string, 0, len(items))
	for _, x := range items {
		x = strings.TrimSpace(x)
		if x == "" {
			continue
		}
		if utf8.RuneCountInString(x) > maxLen {
			return nil, false
		}
		out = append(out, x)
	}
	if len(out) > max {
		return nil, false
	}
	return out, true
}

func queryViews(qs []db.Query) []map[string]any {
	out := make([]map[string]any, 0, len(qs))
	for _, q := range qs {
		v := map[string]any{"id": q.ID, "text": q.Text, "source": q.Source}
		if q.Note != "" {
			v["note"] = q.Note
		}
		out = append(out, v)
	}
	return out
}

// writeQueries answers with the active list and the retired ones, each with
// its reason, so the page can show what the runs stopped asking and why.
func (s *Server) writeQueries(ctx context.Context, w http.ResponseWriter, siteID int64) {
	qs, err := s.DB.Queries(ctx, siteID)
	if err == nil {
		var rs []db.RetiredQuery
		if rs, err = s.DB.RetiredQueries(ctx, siteID); err == nil {
			retired := make([]map[string]any, 0, len(rs))
			for _, q := range rs {
				retired = append(retired, map[string]any{"id": q.ID, "text": q.Text, "reason": q.Reason, "retired_at": q.RetiredAt})
			}
			writeJSON(w, http.StatusOK, map[string]any{"queries": queryViews(qs), "retired": retired})
			return
		}
	}
	log.Printf("queries: %v", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
}

func (s *Server) getQueries(w http.ResponseWriter, r *http.Request, u db.User) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	site, ok := s.siteFor(ctx, w, u)
	if !ok {
		return
	}
	s.writeQueries(ctx, w, site.ID)
}

// putQueries replaces the list with what the editor sent. Validation runs
// before the site lookup so a bad body costs no query.
func (s *Server) putQueries(w http.ResponseWriter, r *http.Request, u db.User) {
	var req struct {
		Queries []string `json:"queries"`
	}
	if !decodeUpTo(w, r, &req, listBodyLimit) {
		return
	}
	// The cap is the account's plan's, not a constant: Indie buys 10 buyer
	// questions, Starter 25 and Company 50 (spec/19 §4.1, amended
	// 2026-09-20). u is already in hand, so this costs no query.
	maxQueries, _ := billing.Limits(u.Plan)
	list, ok := cleanList(req.Queries, maxQueries, maxQueryLen)
	if !ok {
		// Built from the limit, not typed beside it: this said "Up to
		// 100 queries" while db.MaxQueries was 50, so the refusal named a
		// number twice the one being enforced. It now also names the plan,
		// because "up to 25" with no reason reads as a bug to someone who
		// remembers the landing saying 50.
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{
			"error": fmt.Sprintf("Up to %d queries of %d characters each on %s.", maxQueries, maxQueryLen, planName(u.Plan)), "field": "queries"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	site, ok := s.siteFor(ctx, w, u)
	if !ok {
		return
	}
	if err := s.DB.SetQueries(ctx, site.ID, list); err != nil {
		log.Printf("set queries: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	s.writeQueries(ctx, w, site.ID)
}

func (s *Server) writeCompetitors(ctx context.Context, w http.ResponseWriter, siteID int64) {
	names, err := s.DB.Competitors(ctx, siteID)
	if err != nil {
		log.Printf("competitors: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"competitors": names})
}

func (s *Server) getCompetitors(w http.ResponseWriter, r *http.Request, u db.User) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	site, ok := s.siteFor(ctx, w, u)
	if !ok {
		return
	}
	s.writeCompetitors(ctx, w, site.ID)
}

func (s *Server) putCompetitors(w http.ResponseWriter, r *http.Request, u db.User) {
	var req struct {
		Competitors []string `json:"competitors"`
	}
	if !decodeUpTo(w, r, &req, listBodyLimit) {
		return
	}
	_, maxCompetitors := billing.Limits(u.Plan)
	list, ok := cleanList(req.Competitors, maxCompetitors, maxCompetitorLen)
	if !ok {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{
			"error": fmt.Sprintf("Up to %d competitors of %d characters each on %s.", maxCompetitors, maxCompetitorLen, planName(u.Plan)), "field": "competitors"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	site, ok := s.siteFor(ctx, w, u)
	if !ok {
		return
	}
	if err := s.DB.SetCompetitors(ctx, site.ID, list); err != nil {
		log.Printf("set competitors: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	s.writeCompetitors(ctx, w, site.ID)
}

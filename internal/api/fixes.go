package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"geo/internal/db"
	"geo/internal/rating"
)

// fixByKey never matches an empty key: ratings produced before fixes had
// keys carry none, and matching those would attach one baseline to every fix
// in the run.
func fixByKey(r rating.Rating, key string) (rating.Fix, bool) {
	if key == "" {
		return rating.Fix{}, false
	}
	for _, f := range r.Fixes {
		if f.Key == key {
			return f, true
		}
	}
	return rating.Fix{}, false
}

// getFixes returns what the customer has marked done, each with the numbers
// from when they marked it and the numbers now.
func (s *Server) getFixes(w http.ResponseWriter, r *http.Request, u db.User) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	site, ok := s.siteFor(ctx, w, u)
	if !ok {
		return
	}
	done, err := s.DB.FixesDone(ctx, site.ID)
	if err != nil {
		log.Printf("fixes done: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	rt, haveRating, err := s.latestRating(ctx, site)
	if err != nil {
		log.Printf("fixes latest: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	out := make([]map[string]any, 0, len(done))
	for _, f := range done {
		var base rating.FixState
		json.Unmarshal(f.Baseline, &base)
		row := map[string]any{"key": f.Key, "marked_at": f.MarkedAt, "baseline": json.RawMessage(f.Baseline),
			"title": base.Title, "verified_at": f.VerifiedAt, "verify_note": f.VerifyNote}
		if haveRating {
			row["now"] = rating.StateOf(rt, base.Queries)
		}
		out = append(out, row)
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"fixes": out, "candidates": s.rewriteCandidates(ctx, site.ID, rt, done)})
}

// postFixDone marks a fix done and freezes the baseline it will be judged
// against. The baseline is measured on the server from the latest run, never
// sent by the browser, or the proof would be whatever the client claimed.
func (s *Server) postFixDone(w http.ResponseWriter, r *http.Request, u db.User) {
	var req struct {
		Key string `json:"key"`
	}
	if !decode(w, r, &req) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	site, ok := s.siteFor(ctx, w, u)
	if !ok {
		return
	}
	rt, haveRating, err := s.latestRating(ctx, site)
	if err != nil {
		log.Printf("mark fix: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	if !haveRating {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "There is no run to measure this against yet."})
		return
	}
	fix, ok := fixByKey(rt, req.Key)
	if !ok {
		// A rewrite is a fix a draft created, not one the run found.
		for _, c := range s.rewriteCandidates(ctx, site.ID, rt, nil) {
			if c.Key == req.Key {
				fix, ok = c, true
			}
		}
	}
	if !ok {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "That fix is not in your latest run.", "field": "key"})
		return
	}
	st := rating.StateOf(rt, fix.Queries)
	st.Title = fix.Title
	baseline, _ := json.Marshal(st)
	if err := s.DB.MarkFixDone(ctx, site.ID, fix.Key, baseline); err != nil {
		log.Printf("mark fix: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	// A checkbox is not proof: the worker re-crawls and says whether the
	// change is live (spec/21 §4.1). Best effort; the weekly run checks again.
	if err := s.DB.EnqueueVerify(ctx, site.ID, fix.Key); err != nil {
		log.Printf("mark fix: verify: %v", err)
	}
	s.getFixes(w, r, u)
}

func (s *Server) deleteFixDone(w http.ResponseWriter, r *http.Request, u db.User) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	site, ok := s.siteFor(ctx, w, u)
	if !ok {
		return
	}
	if err := s.DB.UnmarkFix(ctx, site.ID, r.PathValue("key")); err != nil {
		log.Printf("unmark fix: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	s.getFixes(w, r, u)
}

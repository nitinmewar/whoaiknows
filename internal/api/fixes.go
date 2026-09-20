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

// fixState is how a fix's target prompts stood at one moment: the baseline is
// this at the moment the customer said the work was done, and "now" is the
// same numbers from the newest run. The difference is the only proof the
// product can offer that the work paid off.
type fixState struct {
	// Title is the fix's own title, frozen with the baseline. A fix that is
	// done leaves the run's fix list — Go drops what is finished — so by the
	// time the card is drawn there is nowhere else to read it from, and the
	// dashboard printed a humanised key ("Publish llms txt") at the customer.
	// Absent on baselines frozen before this shipped; the browser still falls
	// back for those.
	Title     string    `json:"title,omitempty"`
	Queries   []string  `json:"queries,omitempty"`
	Named     int       `json:"named"`     // of those prompts, how many name us
	Score     int       `json:"score"`     // overall, out of 100
	Mentioned int       `json:"mentioned"` // answers naming us, across the run
	Attempted int       `json:"attempted"`
	At        time.Time `json:"at"`
}

// stateOf measures the prompts a fix targets. A fix with no prompts of its own
// (a crawler block, missing structured data) is measured on the whole run.
func stateOf(r rating.Rating, queries []string) fixState {
	st := fixState{Queries: queries, Score: r.Overall.Score, Mentioned: r.Overall.Mentioned, Attempted: r.Overall.Attempted, At: time.Now().UTC()}
	want := map[string]bool{}
	for _, q := range queries {
		want[q] = true
	}
	named := map[string]bool{}
	for _, res := range r.Results {
		if !res.Missing && res.Mentioned && want[res.Query] {
			named[res.Query] = true
		}
	}
	st.Named = len(named)
	return st
}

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
		var base fixState
		json.Unmarshal(f.Baseline, &base)
		row := map[string]any{"key": f.Key, "marked_at": f.MarkedAt, "baseline": json.RawMessage(f.Baseline),
			"title": base.Title, "verified_at": f.VerifiedAt, "verify_note": f.VerifyNote}
		if haveRating {
			row["now"] = stateOf(rt, base.Queries)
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
	st := stateOf(rt, fix.Queries)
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

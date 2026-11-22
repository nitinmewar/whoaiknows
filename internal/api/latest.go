package api

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"geo/internal/db"
	"geo/internal/rating"
)

// strip removes what the dashboard must not carry: the raw answers and the
// run's cost are the paid report and our own numbers, not the summary's.
func strip(raw []byte) (any, bool) {
	var rt rating.Rating
	if !unmarshalRating(raw, &rt) {
		return nil, false
	}
	rt.Answers, rt.CostUSD, rt.Profile.Aliases = nil, 0, nil
	return rt, true
}

// latestRating is the rating the dashboard is showing: the newest finished
// tracked run, or the free rating the site was claimed from. ok is false when
// the site has neither yet.
func (s *Server) latestRating(ctx context.Context, site db.Site) (rating.Rating, bool, error) {
	var rt rating.Rating
	run, err := s.DB.LatestRun(ctx, site.ID)
	if err == nil {
		return rt, unmarshalRating(run.Result, &rt), nil
	}
	if !errors.Is(err, db.ErrNotFound) {
		return rt, false, err
	}
	if site.Slug == "" {
		return rt, false, nil
	}
	row, err := s.DB.Rating(ctx, site.Slug)
	if err != nil || row.Status != "done" {
		return rt, false, nil
	}
	return rt, unmarshalRating(row.Result, &rt), nil
}

// unmarshalRating decodes a stored rating, marks its rivals and derives its
// races and quotes, which an old rating predates (spec/41 §1, spec/43 §1).
func unmarshalRating(raw []byte, rt *rating.Rating) bool {
	if json.Unmarshal(raw, rt) != nil {
		return false
	}
	rating.MarkRivals(rt)
	rt.Races = rating.Races(rt)
	rating.Quotes(rt)
	return true
}

// getLatest is what every dashboard page renders: the newest finished tracked
// run, or the free rating the site was claimed from when there is none. Before
// this, the app showed the first rating forever and a weekly run changed
// nothing on screen.
func (s *Server) getLatest(w http.ResponseWriter, r *http.Request, u db.User) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	site, ok := s.siteFor(ctx, w, u)
	if !ok {
		return
	}
	if run, err := s.DB.LatestRun(ctx, site.ID); err == nil {
		// Half of activation (spec/19 §7.1, spec/21 §5): onboarding finished
		// and the first report opened. Recorded, never inferred.
		if err := s.DB.ViewedRun(ctx, site.ID, run.ID); err != nil {
			log.Printf("viewed run %d: %v", run.ID, err)
		}
		rt, ok := strip(run.Result)
		if !ok {
			log.Printf("latest run %d: corrupt result", run.ID)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, map[string]any{
			"kind": run.Kind, "id": run.ID, "domain": site.Domain, "status": "done",
			"created_at": run.CreatedAt, "rating": rt,
		})
		return
	} else if !errors.Is(err, db.ErrNotFound) {
		log.Printf("latest run: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	if site.Slug == "" {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no run yet"})
		return
	}
	row, err := s.DB.Rating(ctx, site.Slug)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no run yet"})
		return
	}
	out := map[string]any{
		"kind": "free", "slug": row.Slug, "domain": row.Domain, "status": row.Status, "created_at": row.CreatedAt,
	}
	if row.Status == "pending" && len(row.Progress) > 0 {
		out["progress"] = json.RawMessage(row.Progress)
	}
	if row.Status == "done" {
		rt, ok := strip(row.Result)
		if !ok {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "corrupt result"})
			return
		}
		out["rating"] = rt
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

// getRunReport is the full report for one tracked run: answers, citations and
// judge output, the paid detail, for the owner of the site that ran it.
func (s *Server) getRunReport(w http.ResponseWriter, r *http.Request, u db.User) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	site, ok := s.siteFor(ctx, w, u)
	if !ok {
		return
	}
	run, err := s.DB.RunForSite(ctx, site.ID, id)
	if errors.Is(err, db.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	if err != nil {
		log.Printf("run report %d: %v", id, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	if run.Status != "done" || len(run.Result) == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "that run has no report"})
		return
	}
	if err := s.DB.ViewedRun(ctx, site.ID, run.ID); err != nil {
		log.Printf("viewed run %d: %v", run.ID, err)
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{
		"id": run.ID, "domain": site.Domain, "status": "done", "created_at": run.CreatedAt,
		"rating": json.RawMessage(run.Result),
	})
}

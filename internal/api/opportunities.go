package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"geo/internal/db"
)

// publicOpportunities is how many of the list a free rating shows before the
// plan (spec/22 §0).
const publicOpportunities = 3

// opportunitiesOf is this run's list merged with the stored statuses, so a page
// worked on stays visible in a week the engines did not cite it.
func (s *Server) opportunitiesOf(ctx context.Context, site db.Site) ([]db.Opportunity, error) {
	rt, _, err := s.latestRating(ctx, site)
	if err != nil {
		return nil, err
	}
	return s.DB.ListOpportunities(ctx, site.ID, rt.Opportunities)
}

// writeOpportunities is the answer both handlers end with: the merged list.
func (s *Server) writeOpportunities(ctx context.Context, w http.ResponseWriter, site db.Site) {
	list, err := s.opportunitiesOf(ctx, site)
	if err != nil {
		log.Printf("opportunities: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"opportunities": list})
}

func (s *Server) getOpportunities(w http.ResponseWriter, r *http.Request, u db.User) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if site, ok := s.siteFor(ctx, w, u); ok {
		s.writeOpportunities(ctx, w, site)
	}
}

// putOpportunityStatus records what the customer did about one page. The URL
// must be one we put in front of them, and "won" is refused: it is counted by
// the run-end sweep, never claimed (spec/22 §4.2).
func (s *Server) putOpportunityStatus(w http.ResponseWriter, r *http.Request, u db.User) {
	var req struct {
		URL    string `json:"url"`
		Status string `json:"status"`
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
	list, err := s.opportunitiesOf(ctx, site)
	if err == nil {
		known := false
		for _, o := range list {
			known = known || o.URL == req.URL
		}
		if !known {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "That page is not on your list."})
			return
		}
		if err = s.DB.UpsertOpportunityStatus(ctx, site.ID, req.URL, req.Status); err == nil {
			s.writeOpportunities(ctx, w, site)
			return
		}
	}
	if errors.Is(err, db.ErrBadStatus) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{
			"error": "Mark a page contacted or skipped. Won is counted from your runs.", "field": "status"})
		return
	}
	log.Printf("opportunity status: %v", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
}

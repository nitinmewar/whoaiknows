package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"geo/internal/billing"
	"geo/internal/db"
	"geo/internal/llm"
	"geo/internal/rating"
)

// postOutreach queues the draft for one external page. The page must be an
// opportunity of this site's last run, so the writer is never pointed at a
// target of someone's choosing (spec/22 §4.3).
func (s *Server) postOutreach(w http.ResponseWriter, r *http.Request, u db.User) {
	var req struct {
		URL string `json:"url"`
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
	rt, has, err := s.latestRating(ctx, site)
	if err != nil {
		log.Printf("outreach %d: %v", site.ID, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	o, found := rating.FindOpportunity(&rt, req.URL)
	if !has || !found {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{
			"error": "That page is not on your latest run's list.", "field": "url"})
		return
	}
	var body []byte
	if o.Kind == "review" {
		// Claiming a profile is a form to fill in, not a message to write: Go
		// has the checklist already, so the draft is finished here.
		body, _ = json.Marshal(llm.ReviewChecklist(rating.OutreachBrief(&rt, o)))
	}
	lim := billing.LimitsFor(u.Plan, u.PlanStatus)
	id, err := s.DB.CreateOutreach(ctx, site.ID, req.URL, body, lim.Outreach)
	var over *db.ErrLimited
	switch {
	case errors.As(err, &over):
		writeJSON(w, http.StatusTooManyRequests, map[string]string{
			"error": fmt.Sprintf("You have used all %d outreach drafts this week on %s.", lim.Outreach, lim.Name)})
	case err != nil:
		log.Printf("outreach %d: %v", site.ID, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
	default:
		writeJSON(w, http.StatusCreated, map[string]any{"id": id})
	}
}

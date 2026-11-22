package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sort"
	"time"

	"geo/internal/db"
	"geo/internal/rating"
)

// publicOpportunities is how many of the list a free rating shows before the
// plan (spec/22 §0).
const publicOpportunities = 3

// missingFromUs is the "Missing from you" view (spec/41 §4): pages no answer
// named us beside, without homepages and reference pages, which nobody adds
// a vendor to.
func missingFromUs(os []rating.Opportunity) []rating.Opportunity {
	var out []rating.Opportunity
	for _, o := range os {
		if o.WithUs == 0 && o.Kind != "homepage" && o.Kind != "reference" {
			out = append(out, o)
		}
	}
	return out
}

// Opportunity is one row of the list a customer works through: what this run
// counted, plus the status that survives runs (spec/22 §4.2). A row the run no
// longer cites keeps its place and reads zero answers.
type Opportunity struct {
	rating.Opportunity
	Status    string // new|contacted|won|skip
	WonRunID  *int64 // the run whose answers first cited it beside us
	UpdatedAt time.Time
}

// MergeOpportunities merges what a run counted with the stored statuses, so a
// page marked contacted, skipped or won stays on the list in a week the engines
// did not cite it. This run's pages come first, in its own rank order; a row it
// no longer cites is described from its URL alone.
func MergeOpportunities(run []rating.Opportunity, rows []db.OpportunityRow) []Opportunity {
	stored := make(map[string]db.OpportunityRow, len(rows))
	for _, r := range rows {
		stored[r.URL] = r
	}
	out := make([]Opportunity, 0, len(run)+len(stored))
	for _, x := range run {
		o := Opportunity{Opportunity: x, Status: "new"}
		if s, ok := stored[x.URL]; ok {
			o.Status, o.WonRunID, o.UpdatedAt = s.Status, s.WonRunID, s.UpdatedAt
			delete(stored, x.URL)
		}
		out = append(out, o)
	}
	rest := make([]Opportunity, 0, len(stored))
	for _, s := range stored {
		rest = append(rest, Opportunity{
			Opportunity: rating.Opportunity{URL: s.URL, Host: rating.Host(s.URL), Kind: rating.Kind(s.URL)},
			Status:      s.Status, WonRunID: s.WonRunID, UpdatedAt: s.UpdatedAt,
		})
	}
	sort.Slice(rest, func(i, j int) bool { return rest[i].URL < rest[j].URL })
	return append(out, rest...)
}

// opportunitiesOf is this run's list merged with the stored statuses, so a page
// worked on stays visible in a week the engines did not cite it.
func (s *Server) opportunitiesOf(ctx context.Context, site db.Site) ([]Opportunity, error) {
	rt, _, err := s.latestRating(ctx, site)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.OpportunityRows(ctx, site.ID)
	if err != nil {
		return nil, err
	}
	// A worked row on a rival's host is not merged back either (spec/41 §1).
	kept := rows[:0]
	for _, row := range rows {
		if !rating.IsRivalHost(&rt, rating.Host(row.URL)) {
			kept = append(kept, row)
		}
	}
	return MergeOpportunities(rt.Opportunities, kept), nil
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

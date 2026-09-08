package api

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"geo/internal/crawl"
	"geo/internal/db"
	"geo/internal/rating"
)

type siteReq struct {
	Slug   string `json:"slug"`   // claim a free rating
	Domain string `json:"domain"` // or start from nothing
}

// seedFrom pulls the queries and competitors a free rating already worked out,
// so a new customer starts with a filled-in account rather than a blank one.
func seedFrom(raw []byte) (queries, competitors []string) {
	var r rating.Rating
	if json.Unmarshal(raw, &r) != nil {
		return nil, nil
	}
	queries = r.Queries
	for i, c := range r.Competitors {
		if i == db.MaxCompetitors {
			break
		}
		competitors = append(competitors, c.Name)
	}
	return queries, competitors
}

func (s *Server) createSite(w http.ResponseWriter, r *http.Request, u db.User) {
	var req siteReq
	if !decode(w, r, &req) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	if _, err := s.DB.SiteByUser(ctx, u.ID); err == nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "You are already tracking a site."})
		return
	}

	var site db.Site
	var err error
	if req.Slug != "" {
		row, rerr := s.DB.Rating(ctx, req.Slug)
		if rerr != nil || row.Status != "done" {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "That rating could not be found.", "field": "slug"})
			return
		}
		queries, competitors := seedFrom(row.Result)
		site, err = s.DB.ClaimSite(ctx, u.ID, req.Slug, u.Email, queries, competitors)
		if errors.Is(err, db.ErrNotFound) {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{
				"error": "That rating was requested with a different email address. Sign in with that address to claim it.", "field": "slug"})
			return
		}
	} else {
		domain, derr := crawl.Normalize(req.Domain)
		if derr != nil {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Enter a public website domain like example.com.", "field": "domain"})
			return
		}
		site, err = s.DB.CreateSite(ctx, u.ID, domain)
	}
	if errors.Is(err, db.ErrDuplicate) {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "You are already tracking a site."})
		return
	}
	if err != nil {
		log.Printf("create site: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"site": siteView(site)})
}

func siteView(s db.Site) map[string]any {
	return map[string]any{"id": s.ID, "domain": s.Domain, "slug": s.Slug}
}

package api

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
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
	return map[string]any{"id": s.ID, "domain": s.Domain, "slug": s.Slug, "country": s.Country, "language": s.Language}
}

// A market is two ISO codes and nothing else: alpha-2 upper for the country,
// 639-1 lower for the language. Storing anything else would reach an engine
// as a nonsense instruction and quietly skew a run.
var (
	countryRe = regexp.MustCompile(`^[A-Z]{2}$`)
	langRe    = regexp.MustCompile(`^[a-z]{2}$`)
)

type marketReq struct {
	Country  string `json:"country"`
	Language string `json:"language"`
}

// setMarket stores the country and language tracked runs ask in. It needs a
// session but not a plan: a customer picks their market before paying, and
// the run that spends money is gated where the money is spent.
func (s *Server) setMarket(w http.ResponseWriter, r *http.Request, u db.User) {
	var req marketReq
	if !decode(w, r, &req) {
		return
	}
	bad := func(field, msg string) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": msg, "field": field})
	}
	if req.Country != "" && !countryRe.MatchString(req.Country) {
		bad("country", "Pick a country from the list.")
		return
	}
	if req.Language != "" && !langRe.MatchString(req.Language) {
		bad("language", "Pick a language from the list.")
		return
	}
	// A language with no country has nowhere to be asked from.
	if req.Country == "" && req.Language != "" {
		bad("country", "Pick a country to go with that language.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	site, ok := s.siteFor(ctx, w, u)
	if !ok {
		return
	}
	if err := s.DB.SetMarket(ctx, site.ID, req.Country, req.Language); err != nil {
		log.Printf("set market: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	site.Country, site.Language = req.Country, req.Language
	writeJSON(w, http.StatusOK, map[string]any{"site": siteView(site)})
}

// deleteSite lets a customer replace a wrong domain before anything has been
// spent on it. Once a tracked run exists the history is worth keeping and the
// change goes through us.
func (s *Server) deleteSite(w http.ResponseWriter, r *http.Request, u db.User) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	if _, ok := s.siteFor(ctx, w, u); !ok {
		return
	}
	deleted, err := s.DB.DeleteSite(ctx, u.ID)
	if err != nil {
		log.Printf("delete site: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	if !deleted {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "This site has tracked runs. Email us to change the domain."})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

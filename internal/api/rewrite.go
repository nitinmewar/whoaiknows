package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"geo/internal/billing"
	"geo/internal/crawl"
	"geo/internal/db"
	"geo/internal/rating"
)

// maxDrafts is how many drafts the list carries: the page shows recent work,
// not an archive.
const maxDrafts = 50

// postRewrite queues a rewrite of one of the customer's own pages. The URL is
// checked against their domain before anything is stored, so the crawler and
// the model are never pointed at a page the customer does not own.
func (s *Server) postRewrite(w http.ResponseWriter, r *http.Request, u db.User) {
	var req struct {
		URL    string `json:"url"`
		FixKey string `json:"fix_key"`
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
	if len(req.URL) > 2000 || !crawl.SameSite(site.Domain, req.URL) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{
			"error": "That page is not on " + site.Domain + ".", "field": "url"})
		return
	}
	key := req.FixKey
	if len(key) > 100 {
		key = key[:100]
	}
	lim := billing.LimitsFor(u.Plan, u.PlanStatus)
	id, err := s.DB.CreateRewrite(ctx, site.ID, req.URL, key, lim.Rewrites)
	var over *db.ErrLimited
	switch {
	case errors.As(err, &over):
		writeJSON(w, http.StatusTooManyRequests, map[string]string{
			"error": fmt.Sprintf("You have used all %d rewrites this week on %s.", lim.Rewrites, lim.Name)})
		return
	case err != nil:
		log.Printf("rewrite %d: %v", site.ID, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (s *Server) getDrafts(w http.ResponseWriter, r *http.Request, u db.User) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	site, ok := s.siteFor(ctx, w, u)
	if !ok {
		return
	}
	list, err := s.DB.Drafts(ctx, site.ID, maxDrafts)
	if err != nil {
		log.Printf("drafts: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	out := make([]map[string]any, 0, len(list))
	for _, d := range list {
		out = append(out, draftJSON(d))
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"drafts": out})
}

func (s *Server) getDraft(w http.ResponseWriter, r *http.Request, u db.User) {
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
	d, err := s.DB.DraftByID(ctx, site.ID, id)
	if errors.Is(err, db.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	if err != nil {
		log.Printf("draft %d: %v", id, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	row := draftJSON(d)
	// Built here and never in the browser: the markup a customer pastes comes
	// from the same builder the run's own artifacts use.
	if ld := rating.DraftFAQJSONLD(d.Body); ld != "" {
		row["faq_jsonld"] = ld
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"draft": row})
}

// draftJSON is the draft as the app reads it. The body is our own worker's
// JSON, so it passes through as it was stored.
func draftJSON(d db.Draft) map[string]any {
	row := map[string]any{"id": d.ID, "kind": d.Kind, "target": d.Target, "fix_key": d.FixKey,
		"created_at": d.CreatedAt, "cost_usd": d.CostUSD, "error": nil}
	if d.Error != "" {
		row["error"] = d.Error
	}
	if len(d.Body) > 0 {
		row["body"] = json.RawMessage(d.Body)
	}
	return row
}

// rewriteCandidates are the fixes the drafts created: copy that is written and
// waiting to be published. They sit beside the run's own fixes and leave the
// list when the customer marks them done.
func (s *Server) rewriteCandidates(ctx context.Context, siteID int64, rt rating.Rating, done []db.FixDone) []rating.Fix {
	list, err := s.DB.Drafts(ctx, siteID, maxDrafts)
	if err != nil {
		log.Printf("rewrite candidates %d: %v", siteID, err)
		return nil
	}
	marked := map[string]bool{}
	for _, f := range done {
		marked[f.Key] = true
	}
	out := []rating.Fix{}
	for _, d := range list {
		if d.Kind != "rewrite" || len(d.Body) == 0 || d.Error != "" {
			continue
		}
		key := rating.RewriteKey(d.Target)
		if marked[key] {
			continue
		}
		marked[key] = true // the newest draft for a page is the one to publish
		fix, _ := fixByKey(rt, d.FixKey)
		out = append(out, rating.RewriteFix(d.Target, strconv.FormatInt(d.ID, 10), fix.Queries))
	}
	return out
}

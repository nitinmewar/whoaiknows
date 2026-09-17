package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"geo/internal/db"
)

// auditEvery is how often one site may ask to be visited as every AI crawler.
// The audit costs the customer's own server up to 160 requests and nothing it
// reports changes hourly (spec/22 §5).
const auditEvery = 24 * time.Hour

// getAudit returns the last visit we made as each AI crawler, exactly as the
// worker stored it: the technical matrix is rendered from this.
func (s *Server) getAudit(w http.ResponseWriter, r *http.Request, u db.User) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	site, ok := s.siteFor(ctx, w, u)
	if !ok {
		return
	}
	out := map[string]any{"bot_audit": nil, "bot_audit_at": site.BotAuditAt}
	if len(site.BotAudit) > 0 {
		// Written by our own worker (crawl.BotAudit), so it passes through.
		out["bot_audit"] = json.RawMessage(site.BotAudit)
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

// postAudit queues one audit, at most one a day. Only a claimed site is ever
// fetched under a crawler's name, which siteFor is what guarantees: a free
// rating has no site and never reaches here.
func (s *Server) postAudit(w http.ResponseWriter, r *http.Request, u db.User) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	site, ok := s.siteFor(ctx, w, u)
	if !ok {
		return
	}
	if site.BotAuditAt != nil && time.Since(*site.BotAuditAt) < auditEvery {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{
			"error": "We visited your site as the AI crawlers in the last day. You can audit it again tomorrow."})
		return
	}
	if err := s.DB.EnqueueAudit(ctx, site.ID); err != nil {
		log.Printf("enqueue audit: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"queued": true})
}

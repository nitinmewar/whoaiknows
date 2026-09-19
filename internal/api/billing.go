package api

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"geo/internal/billing"
	"geo/internal/db"
)

func (s *Server) billingReady(w http.ResponseWriter) bool {
	if s.Billing == nil || !s.Billing.Configured() {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Billing is not set up on this server yet."})
		return false
	}
	return true
}

// checkout sends the account to Polar's checkout. Nothing changes here; the
// subscription events from the webhook are what activate the plan.
func (s *Server) checkout(w http.ResponseWriter, r *http.Request, u db.User) {
	if !s.billingReady(w) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	url, err := s.Billing.CheckoutURL(ctx, billing.CheckoutParams{
		UserID: u.ID, Email: u.Email,
		SuccessURL: s.BaseURL + "/app/billing?paid=1", ReturnURL: s.BaseURL + "/app/billing",
	})
	if err != nil {
		log.Printf("checkout: %v", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "Polar did not accept the request. Try again in a moment."})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": url})
}

// portal sends a paying account to Polar's customer portal to change the
// card or cancel. An account that never paid has no customer to send.
func (s *Server) portal(w http.ResponseWriter, r *http.Request, u db.User) {
	if !s.billingReady(w) {
		return
	}
	if u.CustomerID == "" {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "No billing account yet. Start the plan first."})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	url, err := s.Billing.PortalURL(ctx, u.ID, s.BaseURL+"/app/billing")
	if err != nil {
		log.Printf("portal: %v", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "Polar did not accept the request. Try again in a moment."})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": url})
}

// startFirstRun begins tracking the moment a plan turns active, so a
// customer who pays on a Wednesday is not told to wait for Monday. Best
// effort: an account with no site yet gets its first run on Monday as
// before, and a run already made today is not made twice.
func (s *Server) startFirstRun(ctx context.Context, userID int64) {
	site, err := s.DB.SiteByUser(ctx, userID)
	if err != nil {
		return
	}
	if _, err := s.DB.CreateRun(ctx, site.ID, "first"); err != nil && !errors.Is(err, db.ErrRanToday) && !errors.Is(err, db.ErrDuplicate) {
		log.Printf("first run for site %d: %v", site.ID, err)
	}
}

// billingWebhook is the only writer of plan state. The signature is its
// authentication, the webhook-id header its idempotency key: an id seen
// before is acknowledged and ignored, whatever it says, so a redelivery or a
// replay cannot move the plan a second time.
func (s *Server) billingWebhook(w http.ResponseWriter, r *http.Request) {
	if s.Billing == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "billing not configured"})
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "body too large"})
		return
	}
	eventID := r.Header.Get("webhook-id")
	if err := s.Billing.VerifySignature(body, eventID, r.Header.Get("webhook-timestamp"), r.Header.Get("webhook-signature"), time.Now()); err != nil {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "bad signature"})
		return
	}
	ev, err := billing.ParseEvent(body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad event"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var applied bool
	switch {
	case ev.Subscription != nil:
		sub := ev.Subscription
		userID := sub.UserID
		if userID == 0 && sub.CustomerID != "" {
			if u, err := s.DB.UserByCustomer(ctx, sub.CustomerID); err == nil {
				userID = u.ID
			}
		}
		status := billing.PlanStatus(sub.Status)
		if userID == 0 || status == "" {
			// Nobody we know, or a payment still pending: record it so the
			// retry stops; there is nothing to apply.
			_, err = s.DB.RecordBillingEvent(ctx, eventID, ev.Type)
			break
		}
		var periodEnd *time.Time
		if !sub.PeriodEnd.IsZero() {
			t := sub.PeriodEnd
			periodEnd = &t
		}
		// The status before the event decides whether this is a beginning: a
		// renewal arrives as an active event too, and must not start a run.
		wasActive := false
		if before, err := s.DB.UserByID(ctx, userID); err == nil {
			wasActive = before.PlanStatus == "active"
		}
		applied, err = s.DB.ApplySubscription(ctx, eventID, ev.Type, userID, sub.CustomerID, sub.ID, status, periodEnd, sub.CancelAtPeriodEnd)
		if err == nil && applied && status == "active" && !wasActive {
			s.startFirstRun(ctx, userID)
		}
	default:
		_, err = s.DB.RecordBillingEvent(ctx, eventID, ev.Type)
	}
	if err != nil && !errors.Is(err, db.ErrNotFound) {
		// A 500 makes Polar retry, and the id was not recorded, so the retry applies.
		log.Printf("billing event %s %s: %v", eventID, ev.Type, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "try again"})
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"received": true, "applied": applied})
}

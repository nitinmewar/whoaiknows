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

// checkout sends the account to Stripe Checkout. Nothing changes here; the
// subscription events from the webhook are what activate the plan.
func (s *Server) checkout(w http.ResponseWriter, r *http.Request, u db.User) {
	if !s.billingReady(w) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	url, err := s.Billing.CheckoutURL(ctx, billing.CheckoutParams{
		UserID: u.ID, Email: u.Email, CustomerID: u.StripeCustomerID,
		SuccessURL: s.BaseURL + "/app/billing?paid=1", CancelURL: s.BaseURL + "/app/billing",
	})
	if err != nil {
		log.Printf("checkout: %v", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "Stripe did not accept the request. Try again in a moment."})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": url})
}

// portal sends a paying account to Stripe's Customer Portal to change the
// card or cancel. An account that never paid has no customer to send.
func (s *Server) portal(w http.ResponseWriter, r *http.Request, u db.User) {
	if !s.billingReady(w) {
		return
	}
	if u.StripeCustomerID == "" {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "No billing account yet. Start the plan first."})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	url, err := s.Billing.PortalURL(ctx, u.StripeCustomerID, s.BaseURL+"/app/billing")
	if err != nil {
		log.Printf("portal: %v", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "Stripe did not accept the request. Try again in a moment."})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": url})
}

// stripeWebhook is the only writer of plan state. The signature is its
// authentication, the event id its idempotency key: an id seen before is
// acknowledged and ignored, whatever it says, so a redelivery or a replay
// cannot move the plan a second time.
func (s *Server) stripeWebhook(w http.ResponseWriter, r *http.Request) {
	if s.Billing == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "billing not configured"})
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "body too large"})
		return
	}
	if err := s.Billing.VerifySignature(body, r.Header.Get("Stripe-Signature"), time.Now()); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad signature"})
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
	case ev.Checkout != nil && ev.Checkout.UserID > 0:
		applied, err = s.DB.ApplyCheckout(ctx, ev.ID, ev.Type, ev.Checkout.UserID, ev.Checkout.Customer, ev.Checkout.Subscription)
	case ev.Subscription != nil:
		sub := ev.Subscription
		userID := sub.UserID
		if userID == 0 && sub.Customer != "" {
			if u, err := s.DB.UserByStripeCustomer(ctx, sub.Customer); err == nil {
				userID = u.ID
			}
		}
		if userID == 0 {
			// Nobody we know. Record it so the retry stops; there is nothing to apply.
			_, err = s.DB.RecordStripeEvent(ctx, ev.ID, ev.Type)
			break
		}
		var periodEnd *time.Time
		if !sub.PeriodEnd.IsZero() && sub.PeriodEnd.Unix() > 0 {
			t := sub.PeriodEnd
			periodEnd = &t
		}
		applied, err = s.DB.ApplySubscription(ctx, ev.ID, ev.Type, userID, sub.Customer, sub.ID, billing.PlanStatus(sub.Status), periodEnd, sub.CancelAtPeriodEnd)
	default:
		_, err = s.DB.RecordStripeEvent(ctx, ev.ID, ev.Type)
	}
	if err != nil && !errors.Is(err, db.ErrNotFound) {
		// A 500 makes Stripe retry, and the id was not recorded, so the retry applies.
		log.Printf("stripe event %s %s: %v", ev.ID, ev.Type, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "try again"})
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"received": true, "applied": applied})
}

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

// checkout sends the account to Polar's checkout for the tier the customer
// picked. Nothing changes here; the subscription events from the webhook are
// what activate the plan and record which tier it is.
//
// The tier is required and never guessed. Until now there was one product id
// and this handler took no body, so "Start at $79" on the landing opened a
// $129 checkout — the whole bug this route exists to not have. An absent or
// unknown tier is a 422 the browser can act on, because the alternative to
// refusing is charging somebody a price they did not agree to.
func (s *Server) checkout(w http.ResponseWriter, r *http.Request, u db.User) {
	var req struct {
		Plan string `json:"plan"`
	}
	if !decode(w, r, &req) {
		return
	}
	if !s.billingReady(w) {
		return
	}
	// Resolved, not trusted: the live landing's links say starter and full,
	// the table says indie and company, and billing.PlanKey is the one place
	// that knows both. Anything else is refused, never resolved to a default.
	plan, ok := billing.PlanKey(req.Plan)
	if !ok {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{
			"error": "Pick a plan first.", "field": "plan"})
		return
	}
	if !s.Billing.Sold(plan) {
		// The plan is in the table but has no Polar product behind it, which
		// is what an unset env var looks like. Say so rather than sending the
		// customer to another plan's checkout — and name the plan, because
		// with three tiers "that plan" does not tell support which product id
		// is missing. PlanKey already proved it is in the table.
		p, _ := billing.PlanByKey(plan)
		log.Printf("checkout: no Polar product configured for plan %q", plan)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"error": p.Name + " is not on sale yet. Email hello@whoaiknows.com and we will set it up."})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	url, err := s.Billing.CheckoutURL(ctx, billing.CheckoutParams{
		UserID: u.ID, Email: u.Email, Plan: plan,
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
		if status == "" {
			// A payment still pending: there is genuinely nothing to apply
			// yet. Record it so the retry stops.
			_, err = s.DB.RecordBillingEvent(ctx, eventID, ev.Type)
			break
		}
		if userID == 0 {
			// A subscription we cannot attach to an account. This used to be
			// folded into the branch above: the id was recorded, so Polar
			// stopped retrying, and nothing was logged. userID comes from
			// customer.external_id, which only our own checkout sets, so a
			// subscription started any other way — a Polar payment link, the
			// Polar dashboard, a migrated customer — has none, the
			// UserByCustomer fallback finds nothing, and the plan is never
			// applied. The customer has paid and sees "no plan", and there is
			// no trace of it anywhere. It is the most likely cause of a real
			// "I paid and nothing happened".
			//
			// Not matched by customer_email, deliberately. Our own sign-up
			// does not verify that the person typing an address owns it, so
			// users.email is a claim and not a proof; matching on it would
			// hand a stranger's paid plan to whoever had already registered
			// that address here. The failure mode of not matching is one
			// operator action on a rare event. The failure mode of matching
			// is a plan on the wrong account, which nobody would notice.
			//
			// So: loud in the log, and recorded under a type the admin page's
			// billing list shows for what it is. Recorded rather than left for
			// Polar to retry because the retry cannot succeed either — the
			// external_id will never appear — and an event that is retried
			// until Polar gives up leaves nothing behind at all.
			log.Printf("BILLING UNMATCHED: %s %s names no account: sub=%s customer=%s email=%q status=%s — attach this plan by hand",
				eventID, ev.Type, sub.ID, sub.CustomerID, sub.Email, sub.Status)
			_, err = s.DB.RecordBillingEvent(ctx, eventID, ev.Type+" UNMATCHED customer="+sub.CustomerID)
			break
		}
		// Which tier was bought. An id that maps to no configured product is
		// refused rather than defaulted (spec/21 §8): plan stays empty, which
		// leaves the column where it was, and the id is logged for an
		// operator. Our own checkout cannot produce one — it only ever posts
		// a configured product — so an unknown id means a subscription
		// started outside it, the same class of event as the UNMATCHED case
		// above. An event carrying no product id at all is not logged: there
		// is nothing for an operator to do with it, and the column keeping
		// its value is the right outcome either way.
		plan, known := s.Billing.PlanFor(sub.ProductID)
		if !known && sub.ProductID != "" {
			log.Printf("BILLING UNKNOWN PRODUCT: %s %s sub=%s product=%q is not a configured plan — the account keeps the plan it had; set the env var and fix the row by hand",
				eventID, ev.Type, sub.ID, sub.ProductID)
		}
		var periodEnd *time.Time
		if !sub.PeriodEnd.IsZero() {
			t := sub.PeriodEnd
			periodEnd = &t
		}
		var eventAt *time.Time
		if !sub.ModifiedAt.IsZero() {
			at := sub.ModifiedAt
			eventAt = &at
		}
		applied, err = s.DB.ApplySubscription(ctx, eventID, ev.Type, userID, sub.CustomerID, sub.ID, status, plan, periodEnd, sub.CancelAtPeriodEnd, eventAt)
		if err == nil && applied && status == "active" {
			// The plan just turned on. Spec/20 §2: the first run starts here
			// rather than on Monday — a customer who has just paid and is
			// told to come back in six days is the conversion killer spec/19
			// §3.2 names. Only for a site that has approved its questions;
			// see firstRunOnActive. `applied` is the guard against a
			// redelivery starting a second run.
			s.firstRunOnActive(ctx, userID)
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

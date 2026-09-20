package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"geo/internal/db"
)

// Onboarding is the moment between paying and the first report (spec/26 §3,
// spec/21 §5): the customer confirms the profile we read, keeps or edits the
// questions their buyers ask, confirms the rivals, and presses Run it now.
// Steps 1 to 3 are the endpoints that already existed — PUT market, queries,
// competitors — and this file is only the fourth: the moment the list becomes
// approved and a run starts on it.
//
// The order is pay, then onboard, then run. It is the order the offer button
// on the free result page promises ("the first run starts as soon as you
// approve your questions") and the order the paywall enforces, and it is why
// the rule below exists at all: a run fired by the `active` webhook on a site
// that has not been through these four steps would ask generated questions
// the customer never agreed to, which spec/19 §3.2 names as the single
// biggest risk to the first hundred customers.

// postOnboardingDone is step 4. It records that the questions are approved
// and starts the first run on them.
//
// Behind s.active rather than s.everPaid: it queues a run, and a run spends
// about a dollar of engine calls.
func (s *Server) postOnboardingDone(w http.ResponseWriter, r *http.Request, u db.User) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	site, ok := s.siteFor(ctx, w, u)
	if !ok {
		return
	}
	first, err := s.DB.FinishOnboarding(ctx, site.ID)
	if err != nil {
		log.Printf("onboarding done: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	if !first {
		// Already approved. Not an error and not a second run: the customer
		// gets the run that is already going, so a double click or a reload
		// lands on the live page rather than on a refusal.
		writeJSON(w, http.StatusOK, map[string]any{"onboarded": true, "run": s.pendingRun(ctx, site.ID)})
		return
	}
	id, err := s.DB.CreateRun(ctx, site.ID, "first")
	switch {
	case errors.Is(err, db.ErrDuplicate), errors.Is(err, db.ErrRanToday):
		// A run this site already has is the first run. Ignored here for the
		// same reason spec/20 §2 ignores it in the webhook: the customer
		// asked for a run and there is one.
		writeJSON(w, http.StatusOK, map[string]any{"onboarded": true, "run": s.pendingRun(ctx, site.ID)})
		return
	case err != nil:
		log.Printf("onboarding run: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	run, err := s.DB.Run(ctx, id)
	if err != nil {
		log.Printf("onboarding run %d: %v", id, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"onboarded": true, "run": viewRun(run)})
}

// pendingRun is the run the site is waiting on, or nil. Used where a second
// call has nothing new to start but the page still needs somewhere to go.
func (s *Server) pendingRun(ctx context.Context, siteID int64) any {
	runs, err := s.DB.Runs(ctx, siteID)
	if err != nil {
		log.Printf("pending run: %v", err)
		return nil
	}
	for _, x := range runs {
		if x.Status == "pending" {
			return viewRun(x)
		}
	}
	return nil
}

// firstRunOnActive is spec/20 §2, amended by spec/21 §5: a subscription that
// turns active starts the first run, but only on a site that has finished
// onboarding. On a site that has not, the run waits for the four steps —
// otherwise the customer's first report answers questions a generator wrote
// and they never agreed to.
//
// Called only when the webhook actually applied the transition, so a
// redelivery of the same event starts nothing. A failure here is logged and
// never fails the webhook: the plan is applied either way, and the Monday
// scheduler is the backstop.
func (s *Server) firstRunOnActive(ctx context.Context, userID int64) {
	site, err := s.DB.SiteByUser(ctx, userID)
	if errors.Is(err, db.ErrNotFound) {
		return // Paid before claiming a site; the run starts at onboarding.
	}
	if err != nil {
		log.Printf("first run: site for user %d: %v", userID, err)
		return
	}
	if site.OnboardedAt == nil {
		log.Printf("first run: site %d has not approved its questions yet; its run starts when onboarding does", site.ID)
		return
	}
	switch _, err := s.DB.CreateRun(ctx, site.ID, "first"); {
	case errors.Is(err, db.ErrDuplicate), errors.Is(err, db.ErrRanToday):
		// The run exists already. Nothing to do and nothing wrong.
	case err != nil:
		log.Printf("first run: site %d: %v", site.ID, err)
	}
}

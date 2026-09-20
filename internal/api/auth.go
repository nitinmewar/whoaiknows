package api

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"geo/internal/auth"
	"geo/internal/db"
)

const (
	sessionCookie = "sid"
	sessionTTL    = 30 * 24 * time.Hour
	minPassword   = 8
	maxPassword   = 200
)

// dummyHash is verified when the email is unknown, so a wrong address and a
// wrong password take the same time and neither reveals who has an account.
var dummyHash = auth.HashPassword("password-that-is-never-used")

// handler is a route that needs a signed-in user.
type handler func(w http.ResponseWriter, r *http.Request, u db.User)

// sessionUser resolves the session cookie, and only the cookie. No cookie is
// (User{}, false) here; whether that request is anonymous or a bearer token
// is user()'s question, not this one's.
func (s *Server) sessionUser(r *http.Request) (db.User, bool) {
	c, err := r.Cookie(sessionCookie)
	if err != nil || c.Value == "" {
		return db.User{}, false
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	u, err := s.DB.UserBySession(ctx, auth.Hash(c.Value))
	if err != nil {
		if !errors.Is(err, db.ErrNotFound) {
			log.Printf("session lookup: %v", err)
		}
		return db.User{}, false
	}
	return u, true
}

// user resolves the session cookie, falling back to an API token. The second
// result is false for anonymous requests, which is not an error.
func (s *Server) user(r *http.Request) (db.User, bool) {
	if c, err := r.Cookie(sessionCookie); err == nil && c.Value != "" {
		// A cookie present is the answer, right or wrong: a dead session does
		// not fall through to a bearer token.
		return s.sessionUser(r)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	return s.tokenUser(ctx, r)
}

// tokenUser authenticates an API token, and only for reads. A bearer POST is
// anonymous, so a leaked token cannot start runs, edit lists or touch the
// plan: it reads data the customer already owns. CSRF is untouched by this,
// because CSRF never applied to GET.
func (s *Server) tokenUser(ctx context.Context, r *http.Request) (db.User, bool) {
	raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || raw == "" || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
		return db.User{}, false
	}
	u, err := s.DB.UserByAPIToken(ctx, auth.Hash(raw))
	if err != nil {
		if !errors.Is(err, db.ErrNotFound) {
			log.Printf("api token lookup: %v", err)
		}
		return db.User{}, false
	}
	return u, true
}

// authed requires a session.
func (s *Server) authed(h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := s.user(r)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "sign in required"})
			return
		}
		h(w, r, u)
	}
}

// active requires a session and a live subscription. Gating happens here, on
// the server, never on what the browser believes about the plan. The decision
// is db.User.Entitled and only ever that: see the comment on it.
//
// 402, deliberately, and everywhere. The two walls used to answer differently
// — 403 here, 402 on the free rating's full report — which was an accident of
// who wrote them, not a distinction. 402 is the only status whose meaning is
// exactly this one, and picking it leaves 403 to mean one thing: you are
// signed in and this is not yours. /api/r/{slug}/full needs that separation
// already — it answers 403 for another account's report — and a customer who
// is told to pay for something that is not theirs to buy is worse than either
// error alone. The CSRF gate is the other 403 in the product, so the two
// remaining 403s are both "not yours", and 402 is always "not paid for".
func (s *Server) active(h handler) http.HandlerFunc {
	return s.authed(func(w http.ResponseWriter, r *http.Request, u db.User) {
		if !u.Entitled(time.Now()) {
			writeJSON(w, http.StatusPaymentRequired, map[string]string{"error": "subscription required"})
			return
		}
		h(w, r, u)
	})
}

// everPaid requires a session and an account that has been a customer at some
// point: db.User.EverPaid, and only that. It is the gate on the dashboard
// reads — the screens a customer filled with their own runs.
//
// It answers 402 like `active`, because it is the same sentence to the same
// person: this needs a plan. Which of the two walls the browser draws is a
// question of who the account is, not of which status came back, and /api/me
// already carries what the browser needs to tell them apart.
func (s *Server) everPaid(h handler) http.HandlerFunc {
	return s.authed(func(w http.ResponseWriter, r *http.Request, u db.User) {
		if !u.EverPaid() {
			writeJSON(w, http.StatusPaymentRequired, map[string]string{"error": "subscription required"})
			return
		}
		h(w, r, u)
	})
}

// isAdmin says whether this account may open the admin view.
func (s *Server) isAdmin(u db.User) bool {
	for _, e := range s.AdminEmails {
		if strings.EqualFold(strings.TrimSpace(e), u.Email) {
			return true
		}
	}
	return false
}

// admin requires a session on the admin list. Anyone else gets 404, the
// same answer as an unknown path, so the route's existence is never
// confirmed to a customer or a stranger.
//
// sessionUser, not user: this used to fall through to tokenUser on a GET, so
// a read-only API token belonging to an admin returned every customer's
// email, plan and spend. The token is offered as "your data, exportable",
// and a value pasted into a script or a spreadsheet integration was quietly
// an admin console. The admin view needs a browser somebody signed into.
func (s *Server) admin(h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := s.sessionUser(r)
		if !ok || !s.isAdmin(u) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		h(w, r, u)
	}
}

func (s *Server) setSession(w http.ResponseWriter, r *http.Request, userID int64) error {
	raw, hash := auth.NewToken()
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := s.DB.CreateSession(ctx, userID, hash, sessionTTL); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: raw, Path: "/", HttpOnly: true,
		Secure: s.Secure, SameSite: http.SameSiteLaxMode, MaxAge: int(sessionTTL.Seconds()),
	})
	return nil
}

func (s *Server) clearSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: "", Path: "/", HttpOnly: true,
		Secure: s.Secure, SameSite: http.SameSiteLaxMode, MaxAge: -1,
	})
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	return decodeUpTo(w, r, v, 8192)
}

// decodeUpTo reads at most limit bytes of JSON body into v. Every endpoint
// bounds its body; the list editors need more room than the rest.
func decodeUpTo(w http.ResponseWriter, r *http.Request, v any, limit int64) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit)).Decode(v); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad request"})
		return false
	}
	return true
}

func (s *Server) signup(w http.ResponseWriter, r *http.Request) {
	var req credentials
	if !decode(w, r, &req) {
		return
	}
	email, ok := validEmail(req.Email)
	if !ok {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Enter a valid email address.", "field": "email"})
		return
	}
	if len(req.Password) < minPassword || len(req.Password) > maxPassword {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Use a password of at least 8 characters.", "field": "password"})
		return
	}
	if !s.signupIP.allow(s.hashIP(r)) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "Too many sign-ups from your network. Try again later."})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	u, err := s.DB.CreateUser(ctx, email, auth.HashPassword(req.Password))
	switch {
	case errors.Is(err, db.ErrDuplicate):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "That email already has an account. Sign in instead.", "field": "email"})
		return
	case err != nil:
		log.Printf("signup: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	if err := s.setSession(w, r, u.ID); err != nil {
		log.Printf("signup session: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req credentials
	if !decode(w, r, &req) {
		return
	}
	email, _ := validEmail(req.Email)
	if !s.loginIP.allow(s.hashIP(r)) || (email != "" && !s.loginEmail.allow(email)) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "Too many attempts. Try again in a few minutes."})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	u, err := s.DB.UserByEmail(ctx, email)
	// Always run the hash, even for an unknown address, so the response time
	// does not reveal which emails have accounts.
	hash := dummyHash
	if err == nil && u.PasswordHash != "" {
		hash = u.PasswordHash
	}
	if !auth.CheckPassword(req.Password, hash) || err != nil || u.PasswordHash == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Wrong email or password."})
		return
	}
	if err := s.setSession(w, r, u.ID); err != nil {
		log.Printf("login session: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil && c.Value != "" {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		if err := s.DB.DeleteSession(ctx, auth.Hash(c.Value)); err != nil {
			log.Printf("logout: %v", err)
		}
	}
	s.clearSession(w)
	w.WriteHeader(http.StatusNoContent)
}

// setPassword lets a magic-link user add a password, and anyone change one.
func (s *Server) setPassword(w http.ResponseWriter, r *http.Request, u db.User) {
	var req credentials
	if !decode(w, r, &req) {
		return
	}
	if len(req.Password) < minPassword || len(req.Password) > maxPassword {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Use a password of at least 8 characters.", "field": "password"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	if err := s.DB.SetPassword(ctx, u.ID, auth.HashPassword(req.Password)); err != nil {
		log.Printf("set password: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// me is what the SPA loads on boot to decide what to render: who you are, what
// you track, and whether a finished free rating is waiting to be claimed.
func (s *Server) me(w http.ResponseWriter, r *http.Request, u db.User) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	view := userView(u)
	view["admin"] = s.isAdmin(u)
	if has, err := s.DB.HasAPIToken(ctx, u.ID); err == nil {
		view["has_api_token"] = has
	} else {
		log.Printf("me api token: %v", err)
	}
	out := map[string]any{"user": view, "site": nil, "claimable": nil}
	if site, err := s.DB.SiteByUser(ctx, u.ID); err == nil {
		out["site"] = siteView(site)
	} else if !errors.Is(err, db.ErrNotFound) {
		log.Printf("me site: %v", err)
	} else if row, err := s.DB.ClaimableRating(ctx, u.Email); err == nil {
		out["claimable"] = map[string]any{"slug": row.Slug, "domain": row.Domain, "status": row.Status}
	} else if !errors.Is(err, db.ErrNotFound) {
		log.Printf("me claimable: %v", err)
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

func userView(u db.User) map[string]any {
	return map[string]any{
		"email":       u.Email,
		"plan_status": u.PlanStatus,
		// Which tier, as opposed to what state it is in. The app reads its
		// limits and its price from this; billing.Plans is the table.
		"plan":                 u.Plan,
		"period_end":           u.PeriodEnd,
		"cancel_at_period_end": u.CancelAtPeriodEnd,
		"has_password":         u.PasswordHash != "",
		// The answer, not the ingredients. plan.ts used to re-derive this from
		// plan_status, which was safe only while the rule was "active or
		// past_due"; the moment the rule reads a date as well, a browser
		// deriving it is a browser guessing. One decision, sent.
		"entitled": u.Entitled(time.Now()),
	}
}

// apiTokenPrefix marks our tokens in a log or a paste so a leaked one is
// recognisable for what it is.
const apiTokenPrefix = "wak_"

// createAPIToken mints the account's read-only token, replacing any it had.
// The raw value is returned once and never stored.
func (s *Server) createAPIToken(w http.ResponseWriter, r *http.Request, u db.User) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	// The digest is over the prefixed value the customer holds, so the prefix
	// is part of the secret and not a hint about what to strip.
	secret, _ := auth.NewToken()
	raw := apiTokenPrefix + secret
	if err := s.DB.SetAPIToken(ctx, u.ID, auth.Hash(raw)); err != nil {
		log.Printf("create api token: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"token": raw})
}

func (s *Server) deleteAPIToken(w http.ResponseWriter, r *http.Request, u db.User) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := s.DB.DeleteAPIToken(ctx, u.ID); err != nil {
		log.Printf("delete api token: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

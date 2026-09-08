package api

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"geo/internal/auth"
	"geo/internal/db"
)

const magicTTL = 15 * time.Minute

type magicReq struct {
	Email string `json:"email"`
	Next  string `json:"next"`
	Token string `json:"token"`
}

// safeNext keeps the post-sign-in redirect on this site: a link that lands on
// somebody else's domain is an open redirect wearing a sign-in link's clothes.
func safeNext(next string) string {
	if !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || len(next) > 300 {
		return "/app"
	}
	return next
}

// magic mails a one-time sign-in link. It answers the same way whether or not
// the address has an account, so it cannot be used to discover customers.
func (s *Server) magic(w http.ResponseWriter, r *http.Request) {
	var req magicReq
	if !decode(w, r, &req) {
		return
	}
	email, ok := validEmail(req.Email)
	if !ok {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Enter a valid email address.", "field": "email"})
		return
	}
	if !s.magicIP.allow(s.hashIP(r)) || !s.magicEmail.allow(email) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "We already sent a link. Check your inbox, or try again in a few minutes."})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	raw, hash := auth.NewToken()
	if err := s.DB.CreateMagicLink(ctx, email, safeNext(req.Next), hash, magicTTL); err != nil {
		log.Printf("magic link: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	link := s.BaseURL + "/auth/magic?token=" + raw
	body := fmt.Sprintf("Sign in to Who AI Knows.\n\n%s\n\nThe link works once and expires in 15 minutes.\nIf you did not ask for it, you can ignore this email.\n", link)
	if err := s.Mail.Send(ctx, email, "Your sign-in link for Who AI Knows", body); err != nil {
		log.Printf("magic link send: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "we could not send the email, please try again"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{})
}

// magicVerify spends the link and signs the user in, creating the account when
// the address is new: signing up and signing in are the same action here.
func (s *Server) magicVerify(w http.ResponseWriter, r *http.Request) {
	var req magicReq
	if !decode(w, r, &req) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	email, next, err := s.DB.ConsumeMagicLink(ctx, auth.Hash(req.Token))
	if errors.Is(err, db.ErrNotFound) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "That link has expired or was already used. Ask for a new one."})
		return
	}
	if err != nil {
		log.Printf("magic verify: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	u, err := s.DB.EnsureUser(ctx, email)
	if err != nil {
		log.Printf("magic verify user: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	if err := s.setSession(w, r, u.ID); err != nil {
		log.Printf("magic verify session: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"next": safeNext(next)})
}

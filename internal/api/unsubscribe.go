package api

import (
	"context"
	"fmt"
	"html"
	"log"
	"net/http"
	"time"

	"geo/internal/mail"
)

// unsubscribe is the way out of the lead mails (spec/20 §4). The token is
// an HMAC of the address under the server's salt, so a link opts out only
// the address it was made for; nothing here needs a session. POST is the
// RFC 8058 one-click a mail provider sends from the List-Unsubscribe header.
func (s *Server) unsubscribe(w http.ResponseWriter, r *http.Request) {
	email, ok := validEmail(r.URL.Query().Get("e"))
	if !ok || !mail.ValidUnsubscribe(s.HashSalt, email, r.URL.Query().Get("t")) {
		http.Error(w, "This link is not valid.", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := s.DB.OptOut(ctx, email); err != nil {
		log.Printf("opt out: %v", err)
		http.Error(w, "Something went wrong, please try again.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, "<!doctype html><title>Unsubscribed</title><p>No more email from Who AI Knows to %s.</p>", html.EscapeString(email))
}

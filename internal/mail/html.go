package mail

import (
	_ "embed"
	"fmt"
	"html/template"
	"log"
	"strings"
)

//go:embed mail.html
var layout string

var pages = template.Must(template.New("mail").Parse(layout))

// Link is a button or a text link in an HTML part.
type Link struct{ URL, Label string }

// Render fills one named mail template. Every value goes through the
// template's escaping. A failure is a bug in a template, so it is logged and
// the mail goes out with its text part alone.
func Render(name string, data map[string]any) string {
	var b strings.Builder
	if err := pages.ExecuteTemplate(&b, name, data); err != nil {
		log.Printf("mail template %s: %v", name, err)
		return ""
	}
	return b.String()
}

// SignIn is the sign-in link mail (api/magic.go).
func SignIn(link string) Message {
	subject := "Your sign-in link for Who AI Knows"
	return Message{
		Subject: subject,
		Text:    fmt.Sprintf("Sign in to Who AI Knows.\n\n%s\n\nThe link works once and expires in 15 minutes.\nIf you did not ask for it, you can ignore this email.\n", link),
		HTML: Render("action", map[string]any{
			"Subject": subject, "Preheader": "Your link works once and expires in 15 minutes.",
			"Headline": "Sign in to Who AI Knows",
			"Button":   Link{link, "Sign in"},
			"Notes":    []string{"The link works once and expires in 15 minutes.", "If you did not ask for it, you can ignore this email."},
			"Why":      "You got this because this address was entered to sign in at Who AI Knows.",
		}),
	}
}

// StartRating is the confirmation that starts a free rating (spec/38).
func StartRating(domain, link string) Message {
	subject := "Start your AI rating for " + domain
	return Message{
		Subject: subject,
		Text:    fmt.Sprintf("Open this link to start your free rating of %s:\n\n%s\n\nIt works for one hour. The rating takes about a minute once it starts.\nIf you did not ask for this, ignore this email and nothing will run.\n", domain, link),
		HTML: Render("action", map[string]any{
			"Subject": subject, "Preheader": "One click and the rating starts. It takes about a minute.",
			"Headline": "Start your free rating of", "Domain": domain,
			"Button": Link{link, "Start the rating"},
			"Notes":  []string{"It works for one hour. The rating takes about a minute once it starts.", "If you did not ask for this, ignore this email and nothing will run."},
			"Why":    "You got this because this address asked for a rating of " + domain + " at Who AI Knows.",
		}),
	}
}

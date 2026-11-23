package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"

	"geo/internal/db"
	"geo/internal/mail"
	"geo/internal/rating"
	"geo/internal/report"
)

// leadMail sends one of the three mails a free rating earns (spec/20 §4).
// Suppression is checked now, not when the job was queued: an address that
// has since claimed the rating or opened an account is a customer, and a
// sales note after that is noise. Nothing to send is success, not a retry.
func leadMail(ctx context.Context, d *db.DB, mailer *mail.Mailer, baseURL, salt string, job *db.Job) error {
	row, err := d.RatingByID(ctx, job.Payload.RatingID)
	if errors.Is(err, db.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if row.Status != "done" {
		return nil
	}
	skip, err := d.LeadSuppressed(ctx, row.ID)
	if err != nil {
		return err
	}
	if skip {
		log.Printf("lead mail %d step %d: skipped, converted or opted out", row.ID, job.Payload.Step)
		return nil
	}
	var r rating.Rating
	if err := json.Unmarshal(row.Result, &r); err != nil {
		return err
	}
	if r.Domain == "" {
		r.Domain = row.Domain
	}
	l := report.LeadLinks{
		Result:      baseURL + "/r/" + row.Slug,
		Plan:        baseURL + "/#pricing",
		Rate:        baseURL + "/",
		Unsubscribe: mail.UnsubscribeURL(baseURL, salt, row.Email),
	}
	subject, body := report.Lead(job.Payload.Step, &r, l)
	return mailer.Send(ctx, row.Email, mail.Message{Subject: subject, Text: body, HTML: report.LeadHTML(job.Payload.Step, &r, l), Unsubscribe: l.Unsubscribe})
}

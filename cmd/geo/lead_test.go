package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"geo/internal/mail"
	"geo/internal/rating"
	"geo/internal/score"
)

// A lead mail goes to the address that asked for the rating, carries the
// score, the rival and the link, and is skipped once the address has an
// account with a site: that lead converted, and a sales note after that is
// noise. The follow-ups wait for their day.
func TestLeadMailSendsToALeadAndSkipsAConvertedOne(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	var sent []map[string]any
	resend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m map[string]any
		json.NewDecoder(r.Body).Decode(&m)
		sent = append(sent, m)
		fmt.Fprint(w, `{"id":"1"}`)
	}))
	defer resend.Close()
	mailer := mail.New("re_test", "Who AI Knows <hello@example.com>")
	mailer.BaseURL = resend.URL

	rate := func(domain, email string) {
		raw, _ := json.Marshal(rating.Rating{
			Domain: domain, Headline: "Named in 3 of 40 answers.",
			Overall:     score.Breakdown{Score: 41, Mentioned: 3, Attempted: 40},
			Competitors: []rating.Competitor{{Name: "Widgetron", Mentions: 20}},
		})
		var id int64
		if err := d.QueryRow(ctx, `INSERT INTO free_ratings (slug, domain, email, ip_hash, status, result, finished_at)
			VALUES ($1, $1, $2, 'ip', 'done', $3, now()) RETURNING id`, domain, email, raw).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if err := d.ScheduleLeadMail(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	rate("lead.com", "lead@x.co")
	rate("done.com", "done@x.co")
	u, _ := d.CreateUser(ctx, "done@x.co", "hash")
	d.CreateSite(ctx, u.ID, "done.com")

	// Only the two step-0 jobs are due now.
	for i := 0; i < 2; i++ {
		job, err := d.ClaimJob(ctx)
		if err != nil || job == nil || job.Kind != "lead_mail" {
			t.Fatalf("job %d: %+v %v", i, job, err)
		}
		runJob(ctx, d, rating.Deps{}, job, mailer, "https://who.example", "salt")
	}
	if job, _ := d.ClaimJob(ctx); job != nil {
		t.Fatalf("the follow-ups are not due yet: %+v", job)
	}

	if len(sent) != 1 || sent[0]["to"].([]any)[0] != "lead@x.co" {
		t.Fatalf("one mail, to the lead only: %v", sent)
	}
	if subject := sent[0]["subject"].(string); !strings.Contains(subject, "lead.com scores 41") {
		t.Fatalf("subject: %s", subject)
	}
	text := sent[0]["text"].(string)
	for _, want := range []string{"41 out of 100", "Widgetron (20 answers)", "https://who.example/r/lead.com", "https://who.example/unsubscribe?e=lead%40x.co&t="} {
		if !strings.Contains(text, want) {
			t.Fatalf("body missing %q:\n%s", want, text)
		}
	}
	var open, done int
	d.QueryRow(ctx, `SELECT count(*) FILTER (WHERE done_at IS NULL), count(*) FILTER (WHERE done_at IS NOT NULL) FROM jobs WHERE kind = 'lead_mail'`).Scan(&open, &done)
	if open != 4 || done != 2 {
		t.Fatalf("two step-0 jobs finished, four follow-ups waiting: open=%d done=%d", open, done)
	}
}

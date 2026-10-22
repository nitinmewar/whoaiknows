package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"geo/internal/auth"
	"geo/internal/db"
	"geo/internal/engine"
	"geo/internal/llm"
	"geo/internal/rating"
	"geo/internal/score"
)

// The strings that must never reach an unauthenticated caller. They are
// distinctive so the body can be searched for them as bytes: a field-by-field
// check only ever proves the fields somebody thought of.
const (
	pasteReady  = "PASTE-READY-JSONLD-BODY"
	lockedFix   = "LOCKED-FIX-DETAIL-WRITE-THIS-PAGE"
	paidAnswer  = "PAID-ANSWER-TEXT"
	winnersPage = "https://reviews.example/best-widgets"
)

// artifactRating is a finished free rating shaped like a real one: artifacts
// were built (rating.go builds them on every run, free included), the top fix
// carries its detail and the artifact that implements it, and the answers
// carry their text.
func artifactRating(t *testing.T, s *Server, domain, email string) string {
	t.Helper()
	ctx := context.Background()
	slug, _, _, err := s.DB.CreateRating(ctx, db.RatingReq{Domain: domain, Email: email, IPHash: "ip"}, &s.Limits)
	if err != nil {
		t.Fatal(err)
	}
	job, _ := s.DB.ClaimJob(ctx)
	q := "best widgets for teams"
	rt := rating.Rating{
		Domain:  domain,
		Profile: llm.Profile{Name: "Acme Widgets", Aliases: []string{"acme"}},
		Queries: []string{q},
		Overall: score.Breakdown{Score: 31, Attempted: 1, Named: 0},
		Results: []rating.Result{{Engine: "chatgpt", Query: q, Brands: []string{"Widgetron", "Gizmo"}}},
		Answers: []engine.Answer{{
			Engine: "chatgpt", Query: q,
			// Long enough that the window around the winner cannot reach the
			// opening: a passage is not the answer.
			Text: paidAnswer + ". " + strings.Repeat("Teams buying in volume weigh setup time, support and price before they choose. ", 8) +
				"Widgetron is the one most people land on, with published pricing and a comparison table. " +
				strings.Repeat("Gizmo is the cheaper option and is worth a look for a small team. ", 8),
			CitedURLs: []string{winnersPage},
		}},
		Diagnoses: []rating.Diagnosis{{Query: q, Named: 0, Attempted: 1, Winners: []string{"Widgetron"}, Hosts: []string{"reviews.example"}}},
		Fixes: []rating.Fix{{
			Key: "faq", Title: "Publish a pricing page at /pricing", Effort: "S", Bucket: "create",
			Category: "content", EstGain: 6, Queries: []string{q}, Displaces: "Widgetron",
			Detail:   lockedFix,
			Artifact: "jsonld_faq",
		}},
		Artifacts: []rating.Artifact{{Kind: "jsonld_faq", Title: "FAQ schema", Lang: "json", Content: pasteReady}},
		CostUSD:   1.25,
	}
	raw, _ := json.Marshal(rt)
	if err := s.DB.FinishRating(ctx, job.Payload.RatingID, raw, 0.4, ""); err != nil {
		t.Fatal(err)
	}
	return slug
}

// Spec/26 §8: "Free result page with a fix: the artifact is not in the
// response (server test, api.result), only the title, effort and why line."
//
// GET /api/r/{slug} is public and unauthenticated. It used to serialise the
// stored rating and clear three named fields, so the finished JSON-LD, the
// llms.txt, the entity page, the FAQ and the comparison page — and every
// fix's detail — were served to anyone who asked for the link.
func TestFreeResultLocksTheFixAndItsArtifact(t *testing.T) {
	s, srv := testServer(t)
	slug := artifactRating(t, s, "acme.com", "owner@b.co")

	// No cookie, no session, no plan: how the page is actually fetched.
	res, err := http.Get(srv.URL + "/api/r/" + slug)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 {
		t.Fatalf("public result: %d", res.StatusCode)
	}

	// The bytes, first. Every paid string, searched for in the whole response.
	for _, locked := range []string{pasteReady, lockedFix, paidAnswer} {
		if strings.Contains(string(body), locked) {
			t.Errorf("%q is in the public response:\n%s", locked, body)
		}
	}

	var out struct {
		Rating struct {
			Artifacts []rating.Artifact
			Answers   []engine.Answer
			CostUSD   float64
			Profile   struct {
				Aliases []string `json:"aliases"`
			}
			Fixes     []rating.Fix
			Diagnoses []rating.Diagnosis
		}
		Lost *rating.Lost `json:"lost"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatal(err)
	}
	r := out.Rating
	if len(r.Artifacts) != 0 || len(r.Answers) != 0 || r.CostUSD != 0 || len(r.Profile.Aliases) != 0 {
		t.Errorf("artifacts %d, answers %d, cost %v, aliases %v: all four are the plan's",
			len(r.Artifacts), len(r.Answers), r.CostUSD, r.Profile.Aliases)
	}
	if len(r.Fixes) != 1 {
		t.Fatalf("the move itself must still be there: %+v", r.Fixes)
	}
	f := r.Fixes[0]
	if f.Detail != "" || f.Artifact != "" {
		t.Errorf("the fix is not locked: detail %q, artifact %q", f.Detail, f.Artifact)
	}
	// The three things §2.5 renders: the title, the effort chip, and what the
	// why line is built from — the question this fix is about and who wins it.
	if f.Title != "Publish a pricing page at /pricing" {
		t.Errorf("no title to show: %q", f.Title)
	}
	if f.Effort != "S" {
		t.Errorf("no effort chip to show: %q", f.Effort)
	}
	if len(f.Queries) != 1 || f.Displaces != "Widgetron" {
		t.Errorf("no why line to build from: queries %v, displaces %q", f.Queries, f.Displaces)
	}
	if len(r.Diagnoses) != 1 || len(r.Diagnoses[0].Winners) != 1 {
		t.Errorf("the counts behind the why line are not the fix: %+v", r.Diagnoses)
	}

	// The one question shown in full (§2.4): a passage, not the answer.
	if out.Lost == nil {
		t.Fatal("the page quotes one lost question; it is not in the response")
	}
	if out.Lost.Winner != "Widgetron" || !strings.Contains(out.Lost.Excerpt, "Widgetron") {
		t.Errorf("the quote must name the winner it marks: %+v", out.Lost)
	}
	if strings.Contains(out.Lost.Excerpt, paidAnswer) {
		t.Errorf("the quote is a window on the answer, not the answer: %q", out.Lost.Excerpt)
	}
	if out.Lost.Page != winnersPage {
		t.Errorf("the page the answer cited: %q", out.Lost.Page)
	}
}

// The lock is on the public door, not on the data: the owner of a live plan
// still gets the artifact and the fix in full at /api/r/{slug}/full.
func TestTheFullReportStillCarriesTheArtifact(t *testing.T) {
	s, srv := testServer(t)
	ctx := context.Background()
	slug := artifactRating(t, s, "acme.com", "owner@b.co")
	s.DB.CreateUser(ctx, "owner@b.co", auth.HashPassword("rightpassword"))
	u := mustUser(t, s, "owner@b.co")
	if _, err := s.DB.Exec(ctx, `UPDATE users SET plan_status = 'active' WHERE id = $1`, u.ID); err != nil {
		t.Fatal(err)
	}

	owner := newClient(t, srv)
	owner.post("/api/auth/login", map[string]string{"email": "owner@b.co", "password": "rightpassword"}, true)
	st, out := owner.get("/api/r/" + slug + "/full")
	if st != 200 {
		t.Fatalf("paying owner: %d %v", st, out)
	}
	raw, _ := json.Marshal(out)
	for _, paid := range []string{pasteReady, lockedFix, paidAnswer} {
		if !strings.Contains(string(raw), paid) {
			t.Errorf("%q is what the plan is paid for and it is missing from the full report", paid)
		}
	}
}

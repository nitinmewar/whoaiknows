package api

import (
	"context"
	"encoding/json"
	"testing"

	"geo/internal/auth"
	"geo/internal/db"
	"geo/internal/rating"
	"geo/internal/score"
)

// finishedRating stores a done free rating owned by email and returns its slug.
func finishedRating(t *testing.T, s *Server, domain, email string) string {
	t.Helper()
	ctx := context.Background()
	slug, _, err := s.DB.CreateRating(ctx, domain, email, "ip", s.Limits)
	if err != nil {
		t.Fatal(err)
	}
	job, _ := s.DB.ClaimJob(ctx)
	rt := rating.Rating{
		Domain: domain, Overall: score.Breakdown{Score: 63},
		Queries:     []string{"best widgets", "widgets for teams"},
		Competitors: []rating.Competitor{{Name: "Widgetron", Mentions: 4}, {Name: "Gizmo", Mentions: 1}},
	}
	raw, _ := json.Marshal(rt)
	if err := s.DB.FinishRating(ctx, job.Payload.RatingID, raw, 0.4, ""); err != nil {
		t.Fatal(err)
	}
	return slug
}

func TestClaimSeedsTheAccountFromTheFreeRating(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	slug := finishedRating(t, s, "acme.com", "owner@b.co")
	s.DB.CreateUser(context.Background(), "owner@b.co", auth.HashPassword("rightpassword"))
	c.post("/api/auth/login", map[string]string{"email": "owner@b.co", "password": "rightpassword"}, true)

	// Before claiming, the account knows the rating is waiting.
	_, out := c.get("/api/me")
	claimable, _ := out["claimable"].(map[string]any)
	if claimable == nil || claimable["slug"] != slug || out["site"] != nil {
		t.Fatalf("claimable: %v", out)
	}

	st, out := c.post("/api/site", map[string]string{"slug": slug}, true)
	if st != 201 || out["site"].(map[string]any)["domain"] != "acme.com" {
		t.Fatalf("claim: %d %v", st, out)
	}
	// The dashboard renders the rating the site was claimed from, so the site
	// must say which one that is.
	if out["site"].(map[string]any)["slug"] != slug {
		t.Fatalf("claimed site does not carry its rating slug: %v", out["site"])
	}
	site, err := s.DB.SiteByUser(context.Background(), mustUser(t, s, "owner@b.co").ID)
	if err != nil {
		t.Fatal(err)
	}
	qs, _ := s.DB.Queries(context.Background(), site.ID)
	comps, _ := s.DB.Competitors(context.Background(), site.ID)
	if len(qs) != 2 || len(comps) != 2 || comps[0] != "Widgetron" {
		t.Fatalf("seeded %d queries and %v competitors", len(qs), comps)
	}
	// One site per account, and the rating is no longer on offer.
	if st, _ := c.post("/api/site", map[string]string{"domain": "other.com"}, true); st != 409 {
		t.Fatalf("second site: %d", st)
	}
	_, out = c.get("/api/me")
	if out["claimable"] != nil || out["site"] == nil {
		t.Fatalf("after claiming: %v", out)
	}
	if out["site"].(map[string]any)["slug"] != slug {
		t.Fatalf("me.site must carry the rating slug: %v", out["site"])
	}
}

func TestClaimRefusesSomebodyElsesRating(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	slug := finishedRating(t, s, "acme.com", "owner@b.co")
	s.DB.CreateUser(context.Background(), "stranger@b.co", auth.HashPassword("rightpassword"))
	c.post("/api/auth/login", map[string]string{"email": "stranger@b.co", "password": "rightpassword"}, true)

	// The slug is public, so it must not be enough on its own.
	st, out := c.post("/api/site", map[string]string{"slug": slug}, true)
	if st != 422 || out["field"] != "slug" {
		t.Fatalf("%d %v", st, out)
	}
	_, out = c.get("/api/me")
	if out["claimable"] != nil {
		t.Fatalf("a stranger is not offered the rating: %v", out)
	}
}

func TestCreateSiteFromADomain(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	s.DB.CreateUser(context.Background(), "a@b.co", auth.HashPassword("rightpassword"))
	c.post("/api/auth/login", map[string]string{"email": "a@b.co", "password": "rightpassword"}, true)

	if st, out := c.post("/api/site", map[string]string{"domain": "localhost"}, true); st != 422 || out["field"] != "domain" {
		t.Fatalf("bad domain: %d %v", st, out)
	}
	st, out := c.post("/api/site", map[string]string{"domain": "Example.com"}, true)
	if st != 201 || out["site"].(map[string]any)["domain"] != "example.com" {
		t.Fatalf("%d %v", st, out)
	}
	// A site started from nothing has no rating behind it yet.
	if out["site"].(map[string]any)["slug"] != "" {
		t.Fatalf("a bare site must have an empty slug: %v", out["site"])
	}
}

func TestFullReportGate(t *testing.T) {
	s, srv := testServer(t)
	slug := finishedRating(t, s, "acme.com", "owner@b.co")
	ctx := context.Background()
	s.DB.CreateUser(ctx, "owner@b.co", auth.HashPassword("rightpassword"))
	s.DB.CreateUser(ctx, "stranger@b.co", auth.HashPassword("rightpassword"))

	anon := newClient(t, srv)
	if st, _ := anon.get("/api/r/" + slug + "/full"); st != 401 {
		t.Fatalf("anonymous: %d", st)
	}

	other := newClient(t, srv)
	other.post("/api/auth/login", map[string]string{"email": "stranger@b.co", "password": "rightpassword"}, true)
	if st, _ := other.get("/api/r/" + slug + "/full"); st != 403 {
		t.Fatalf("another account must not read it: %d", st)
	}

	owner := newClient(t, srv)
	owner.post("/api/auth/login", map[string]string{"email": "owner@b.co", "password": "rightpassword"}, true)
	if st, _ := owner.get("/api/r/" + slug + "/full"); st != 402 {
		t.Fatalf("the owner without a plan is asked to pay: %d", st)
	}
	// The public score page stays open to everyone throughout.
	if st, _ := anon.get("/api/r/" + slug); st != 200 {
		t.Fatalf("public page: %d", st)
	}

	u := mustUser(t, s, "owner@b.co")
	s.DB.Exec(ctx, `UPDATE users SET plan_status = 'active' WHERE id = $1`, u.ID)
	st, out := owner.get("/api/r/" + slug + "/full")
	if st != 200 || out["rating"] == nil {
		t.Fatalf("paying owner: %d %v", st, out)
	}
}

func mustUser(t *testing.T, s *Server, email string) db.User {
	t.Helper()
	u, err := s.DB.UserByEmail(context.Background(), email)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// The market decides which country's answers a run measures, so it is stored
// exactly as ISO writes it and anything else is refused by field.
func TestMarketIsValidatedAndVisibleOnTheAccount(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)

	if _, out := c.get("/api/me"); out["site"].(map[string]any)["country"] != "" {
		t.Fatalf("a new site has no market: %v", out["site"])
	}
	for _, bad := range []struct {
		body  map[string]string
		field string
	}{
		{map[string]string{"country": "usa", "language": "en"}, "country"},
		{map[string]string{"country": "in", "language": "hi"}, "country"},
		{map[string]string{"country": "IN", "language": "HI"}, "language"},
		{map[string]string{"country": "IN", "language": "hindi"}, "language"},
		{map[string]string{"country": "I1", "language": ""}, "country"},
	} {
		st, out := c.put("/api/site/market", bad.body, true)
		if st != 422 || out["field"] != bad.field {
			t.Fatalf("%v must be refused naming %q: %d %v", bad.body, bad.field, st, out)
		}
	}
	// A language without a country is a market with nowhere to be.
	if st, out := c.put("/api/site/market", map[string]string{"country": "", "language": "hi"}, true); st != 422 || out["field"] != "country" {
		t.Fatalf("a language needs a country: %d %v", st, out)
	}

	if st, _ := c.put("/api/site/market", map[string]string{"country": "IN", "language": "hi"}, true); st != 200 {
		t.Fatalf("set: %d", st)
	}
	_, out := c.get("/api/me")
	site := out["site"].(map[string]any)
	if site["country"] != "IN" || site["language"] != "hi" {
		t.Fatalf("the account shows the market: %v", site)
	}
	// Clearing it goes back to the default, and a country alone is allowed:
	// ask where they are, let the engine pick the language.
	if st, _ := c.put("/api/site/market", map[string]string{"country": "DE", "language": ""}, true); st != 200 {
		t.Fatalf("country only: %d", st)
	}
	if st, _ := c.put("/api/site/market", map[string]string{}, true); st != 200 {
		t.Fatalf("clear: %d", st)
	}
	if _, out := c.get("/api/me"); out["site"].(map[string]any)["country"] != "" {
		t.Fatalf("cleared: %v", out["site"])
	}

	// Someone else's session cannot move the market, and CSRF still guards it.
	if st, _ := c.put("/api/site/market", map[string]string{"country": "IN"}, false); st != 403 {
		t.Fatalf("csrf: %d", st)
	}
	if st, _ := newClient(t, srv).put("/api/site/market", map[string]string{"country": "IN"}, true); st != 401 {
		t.Fatalf("anonymous: %d", st)
	}
}

// A wrong domain is the commonest first-day mistake, so a site can be
// replaced until its first tracked run exists. The free rating is not lost:
// it is on offer again beside a fresh start. Once a run exists the history is
// worth keeping and the change goes through us.
func TestSiteCanBeReplacedUntilItsFirstRun(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ctx := context.Background()
	slug := finishedRating(t, s, "wrong.com", "owner@b.co")
	s.DB.CreateUser(ctx, "owner@b.co", auth.HashPassword("rightpassword"))
	c.post("/api/auth/login", map[string]string{"email": "owner@b.co", "password": "rightpassword"}, true)
	c.post("/api/site", map[string]string{"slug": slug}, true)

	_, out := c.get("/api/me")
	if out["site"].(map[string]any)["changeable"] != true {
		t.Fatalf("a site with no run must be changeable: %v", out["site"])
	}
	if st, out := c.del("/api/site", true); st != 204 {
		t.Fatalf("delete: %d %v", st, out)
	}
	_, out = c.get("/api/me")
	if out["site"] != nil {
		t.Fatalf("site survived: %v", out["site"])
	}
	if cl, _ := out["claimable"].(map[string]any); cl == nil || cl["slug"] != slug {
		t.Fatalf("the rating must be on offer again: %v", out)
	}
	st, out := c.post("/api/site", map[string]string{"domain": "right.com"}, true)
	if st != 201 || out["site"].(map[string]any)["domain"] != "right.com" {
		t.Fatalf("new site: %d %v", st, out)
	}

	if _, err := s.DB.CreateRun(ctx, siteOf(t, s, "owner@b.co").ID, "weekly"); err != nil {
		t.Fatal(err)
	}
	_, out = c.get("/api/me")
	if out["site"].(map[string]any)["changeable"] != false {
		t.Fatalf("a site with a run must not be changeable: %v", out["site"])
	}
	if st, out := c.del("/api/site", true); st != 409 {
		t.Fatalf("delete after a run: %d %v", st, out)
	}
	if siteOf(t, s, "owner@b.co").Domain != "right.com" {
		t.Fatal("the site was deleted despite its run")
	}
}

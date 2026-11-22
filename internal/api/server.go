// Package api serves the JSON API for the free rating and the embedded React app.
package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	netmail "net/mail"
	"strings"
	"sync"
	"time"

	"geo/internal/auth"
	"geo/internal/billing"
	"geo/internal/crawl"
	"geo/internal/db"
	"geo/internal/llm"
	"geo/internal/mail"
	"geo/internal/rating"
)

//go:embed all:dist
var dist embed.FS

type Server struct {
	DB       *db.DB
	Mail     *mail.Mailer
	Billing  *billing.Client // nil or unconfigured: billing endpoints answer 503
	Limits   db.Limits
	HashSalt string
	BaseURL  string // absolute, for links in email
	// Featured is the rating slugs whose owners opted in to being listed in
	// the sitemap and llms.txt. Env text, so every entry is checked by shape
	// before it is served anywhere (see featured in seo.go).
	Featured []string
	// TrustedProxies is how many proxies sit between the client and this
	// process, which is what decides which X-Forwarded-For entry is the real
	// client. 0 ignores the header entirely and uses RemoteAddr.
	TrustedProxies int
	// BehindCloudflare says Cloudflare proxies this origin, which makes
	// CF-Connecting-IP the client and makes the hop count irrelevant:
	// Cloudflare sets that header itself and strips whatever the caller sent,
	// so it cannot be forged through the orange cloud. Counting X-Forwarded-For
	// entries is the fallback, and it is fragile — it changes whenever the
	// chain does, and the README described this deployment as grey-cloud while
	// the apex record was already Proxied. Only set this when Cloudflare really
	// is in front: a request that reaches the origin directly can write the
	// header freely.
	BehindCloudflare bool
	Secure           bool // set Secure cookies (prod)
	// FreeRating opens the public free rating (POST /api/rate and its
	// confirmation). Off since 2026-11-03 (spec/40 §5): there is no freemium,
	// samples are made from the admin outreach card. Tests set it on.
	FreeRating bool
	// AdminEmails may open /api/admin; everyone else gets 404 there.
	AdminEmails []string
	// LLM is the OpenRouter client, for the key's own meter on the admin view.
	LLM *llm.Client

	once                                               sync.Once
	loginIP, loginEmail, signupIP, magicEmail, magicIP *limiter
	iconIP                                             *limiter
}

// initLimits runs from Handler, so a Server built in a test needs no extra setup.
func (s *Server) initLimits() {
	s.once.Do(func() {
		s.loginIP = newLimiter(20, 15*time.Minute)
		s.loginEmail = newLimiter(5, 15*time.Minute)
		s.signupIP = newLimiter(5, time.Hour)
		s.magicEmail = newLimiter(3, 15*time.Minute)
		s.magicIP = newLimiter(10, time.Hour)
		// Counts icon-service fetches, not icon requests (see s.icon): a
		// rating page is about fifteen hosts, so this is several pages a minute.
		s.iconIP = newLimiter(90, time.Minute)
	})
}

func (s *Server) Handler() http.Handler {
	s.initLimits()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/rate", s.rate)
	mux.HandleFunc("POST /api/rate/confirm", s.rateConfirm)
	mux.HandleFunc("POST /api/auth/signup", s.signup)
	mux.HandleFunc("POST /api/auth/login", s.login)
	mux.HandleFunc("POST /api/auth/logout", s.logout)
	mux.HandleFunc("POST /api/auth/magic", s.magic)
	mux.HandleFunc("POST /api/auth/magic/verify", s.magicVerify)
	// Four gates, and which one a route wears is the whole paywall.
	//
	//   (none)     anonymous. The funnel and the public rating.
	//   s.authed   signed in. Identity, account security, and the two steps
	//              that turn a visitor into a customer: checkout and the
	//              claim. Nothing here renders the product.
	//   s.everPaid signed in, and a plan has existed on this account. Every
	//              read that draws the dashboard, and the edits that spend
	//              nothing. A lapsed customer keeps these: the run history
	//              is unbackfillable and it is the reason to come back.
	//   s.active   signed in, and the plan is live right now (db.Entitled).
	//              Anything that spends money, queues work, or hands over
	//              new paid output: runs, drafts, the audit, the full
	//              report, the exports.
	//
	// The dashboard reads used to be s.authed, all ten of them, so a signed-in
	// account with no plan read the whole product — including every rewrite
	// and outreach draft in full, and the opportunity list the public page
	// caps at three. The frontend locked the CTAs; the data was open, which
	// made the lock decoration. This is a spec amendment and not a drift fix:
	// PRD §8 and spec/05 said lists were editable before paying, and they
	// have been amended in the commit that moved these.
	mux.HandleFunc("POST /api/auth/password", s.authed(s.setPassword))
	mux.HandleFunc("GET /api/me", s.authed(s.me))
	// Claiming a finished free rating, or naming a domain to track. Left open
	// on purpose: an account with a rating waiting for it must be able to
	// attach it, and a customer who cannot become a customer is the paywall
	// eating the business it protects. It spends nothing and reveals nothing
	// — the rating it claims is already on a public page.
	mux.HandleFunc("POST /api/site", s.authed(s.createSite))
	mux.HandleFunc("GET /api/site/queries", s.everPaid(s.getQueries))
	mux.HandleFunc("PUT /api/site/queries", s.everPaid(s.putQueries))
	mux.HandleFunc("GET /api/site/competitors", s.everPaid(s.getCompetitors))
	mux.HandleFunc("PUT /api/site/competitors", s.everPaid(s.putCompetitors))
	mux.HandleFunc("GET /api/site/runs", s.everPaid(s.getRuns))
	// One run, with its live progress while it is pending. A read, so a
	// lapsed account may still watch or revisit what it paid for.
	mux.HandleFunc("GET /api/site/runs/{id}", s.everPaid(s.getRun))
	mux.HandleFunc("POST /api/site/runs", s.active(s.postRun))
	mux.HandleFunc("GET /api/site/trend", s.everPaid(s.getTrend))
	mux.HandleFunc("GET /api/site/share", s.everPaid(s.getShareTrend))
	mux.HandleFunc("GET /api/site/latest", s.everPaid(s.getLatest))
	mux.HandleFunc("GET /api/site/fixes", s.everPaid(s.getFixes))
	// Uncapped, where the public page shows publicOpportunities and says how
	// many it is holding back. While this was s.authed, signing up free and
	// claiming your own rating walked straight past that cap.
	mux.HandleFunc("GET /api/site/opportunities", s.everPaid(s.getOpportunities))
	mux.HandleFunc("PUT /api/site/opportunities", s.everPaid(s.putOpportunityStatus))
	mux.HandleFunc("POST /api/site/outreach", s.active(s.postOutreach))
	mux.HandleFunc("GET /api/site/audit", s.everPaid(s.getAudit))
	mux.HandleFunc("POST /api/site/audit", s.active(s.postAudit))
	// Marking a fix done queues a verify crawl (fixes.go), so it spends the
	// worker and belongs to the live plan. Unmarking queues nothing, and a
	// customer who is no longer paying may still tidy their own board.
	mux.HandleFunc("POST /api/site/fixes/done", s.active(s.postFixDone))
	mux.HandleFunc("DELETE /api/site/fixes/done/{key}", s.everPaid(s.deleteFixDone))
	// Drafts: copy written for one of the customer's own pages (spec/22 §3).
	// Writing one spends; reading one back does not. They were bought, they
	// are kept, and s.everPaid is what keeps them from being a signed-in
	// stranger's endpoint.
	mux.HandleFunc("POST /api/site/rewrite", s.active(s.postRewrite))
	mux.HandleFunc("GET /api/site/drafts", s.everPaid(s.getDrafts))
	mux.HandleFunc("GET /api/site/drafts/{id}", s.everPaid(s.getDraft))
	mux.HandleFunc("GET /api/site/runs/{id}/full", s.active(s.getRunReport))
	// Export: the same data the pages show, as a file. Paid, like the pages.
	mux.HandleFunc("GET /api/site/runs/{id}/results.csv", s.active(s.getResultsCSV))
	mux.HandleFunc("GET /api/site/history.csv", s.active(s.getHistoryCSV))
	mux.HandleFunc("PUT /api/site/market", s.everPaid(s.setMarket))
	// Step 4 of onboarding: the questions are approved and the first run
	// starts on them. s.active, because it queues a run that spends.
	mux.HandleFunc("POST /api/site/onboarding/done", s.active(s.postOnboardingDone))
	// One read-only API token per account, so the data can leave the app. The
	// token is a credential and not data: every route it can reach is gated
	// above, so minting one on an account with no plan opens nothing. Both
	// stay s.authed, and revoking in particular is never refused for money.
	mux.HandleFunc("GET /api/admin/overview", s.admin(s.adminOverview))
	mux.HandleFunc("POST /api/admin/rate", s.admin(s.adminRate))
	// Never gated, in any state. A paywall that traps an account away from
	// checkout or the portal has no way to stop being a paywall.
	mux.HandleFunc("POST /api/billing/checkout", s.authed(s.checkout))
	mux.HandleFunc("POST /api/billing/portal", s.authed(s.portal))
	mux.HandleFunc("POST /api/billing/webhook", s.billingWebhook)
	mux.HandleFunc("GET /api/r/{slug}", s.result)
	mux.HandleFunc("GET /api/r/{slug}/full", s.full)
	mux.HandleFunc("GET /api/icon/{host}", s.icon)
	mux.HandleFunc("GET /unsubscribe", s.unsubscribe)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	// Ahead of the catch-all, and exact patterns so Go's mux prefers them:
	// both used to fall through spa() and answer index.html as text/html.
	mux.HandleFunc("GET /robots.txt", s.robots)
	mux.HandleFunc("GET /sitemap.xml", s.sitemap)
	mux.HandleFunc("GET /llms.txt", s.llms)
	mux.Handle("GET /", s.spa())
	return s.headers(s.csrf(mux))
}

// clientRoute is every path the React router has a screen for
// (frontend/src/App.tsx). It lives here because the STATUS CODE is a fact only
// the server can state, and a crawler reads the status and not the page.
//
// Without it /nope answered 200 with a whole page behind it, so every made-up
// URL on the domain was an indexable page and a mistyped link was a real one.
// frontend/src/components/RouteEmpty.tsx carries useNoIndex, which was the
// half of this a browser can do; this is the other half, and the one a crawler
// that does not run JavaScript ever sees.
//
// Yes, it is App.tsx's route table written twice. The alternative is a soft
// 404 forever. A public route added there and not here answers 404 while
// rendering fine, which is a visible break rather than a silent one.
func clientRoute(p string) bool {
	switch p {
	case "/", "/login", "/signup", "/auth/magic", "/privacy", "/terms", "/about", "/blog":
		return true
	}
	if p == "/app" || strings.HasPrefix(p, "/app/") {
		return true
	}
	// /r/{slug} and /r/{slug}/full. The slug is not checked against anything:
	// whether a rating exists is /api/r/{slug}'s answer, not this handler's.
	if rest, ok := strings.CutPrefix(p, "/r/"); ok {
		rest = strings.TrimSuffix(rest, "/full")
		return rest != "" && !strings.Contains(rest, "/")
	}
	return false
}

func (s *Server) headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		// connect-src carries api.openpanel.dev: the analytics SDK is bundled
		// with the app (so script-src 'self' covers it) and POSTs its events
		// there. img-src is 'self' again: favicons come through /api/icon on
		// this origin (icon.go), so no visitor's browser asks an icon service
		// about the hosts on a page. Fonts and scripts stay 'self'.
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; font-src 'self'; img-src 'self' data:; connect-src 'self' https://api.openpanel.dev; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		if s.Secure {
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

// csrf is a double-submit cookie readable by the SPA, which echoes it in the
// X-CSRF-Token header on every POST.
func (s *Server) csrf(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := ""
		if c, err := r.Cookie("csrf"); err == nil && len(c.Value) == 32 {
			token = c.Value
		}
		// Publicly cached responses carry no cookie: a shared cache refuses a
		// response that sets one. They post nothing on load, and the SPA gets the
		// cookie from its first /api/ call before any form can be sent.
		_, marketing := prerendered[r.URL.Path]
		cached := (r.Method == http.MethodGet || r.Method == http.MethodHead) &&
			(marketing || strings.HasPrefix(r.URL.Path, "/assets/"))
		if token == "" && !cached {
			token = randHex(16)
			http.SetCookie(w, &http.Cookie{Name: "csrf", Value: token, Path: "/", Secure: s.Secure, SameSite: http.SameSiteStrictMode, MaxAge: 86400})
		}
		// Every state-changing method, not just POST: PUT arrives with the editors.
		// The billing webhook is exempt: its signature is its authentication,
		// and Polar cannot carry our cookie.
		unsafe := r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions &&
			r.URL.Path != "/api/billing/webhook"
		if unsafe && subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(token)) != 1 {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "invalid form token, please reload and try again"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

type rateReq struct {
	Domain   string `json:"domain"`
	Email    string `json:"email"`
	Country  string `json:"country"`
	Language string `json:"language"`
	Referrer string `json:"referrer"`
}

// marketError checks a stated market by shape: it ends up in every engine
// prompt. It returns the message and the field, empty when the market is fine.
func marketError(country, language string) (msg, field string) {
	switch {
	case country != "" && !countryRe.MatchString(country):
		return "Pick a country from the list.", "country"
	case language != "" && country == "":
		return "Pick a country first.", "language"
	case language != "" && !langRe.MatchString(language):
		return "Pick a language from the list.", "language"
	}
	return "", ""
}

const freeRatingClosed = "The free rating has closed. Plans start at $29 a month."

func (s *Server) rate(w http.ResponseWriter, r *http.Request) {
	if !s.FreeRating {
		writeJSON(w, http.StatusGone, map[string]string{"error": freeRatingClosed})
		return
	}
	var req rateReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad request"})
		return
	}
	domain, err := crawl.Normalize(req.Domain)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Enter a public website domain like example.com.", "field": "domain"})
		return
	}
	email, ok := validEmail(req.Email)
	if !ok {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Enter a valid email address.", "field": "email"})
		return
	}
	if msg, field := marketError(req.Country, req.Language); msg != "" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": msg, "field": field})
		return
	}
	if rs := []rune(req.Referrer); len(rs) > 300 {
		req.Referrer = string(rs[:300])
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	raw, hash := auth.NewToken()
	ip := s.hashIP(r)
	// The sign-in limiters bound how much mail the form can send. Checked
	// before CreateRating, which rotates an unconfirmed row's token: refusing
	// after the rotation would kill the link already in the inbox.
	if !s.magicIP.allow(ip) || !s.magicEmail.allow(email) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "We already sent a link. Check your inbox, or try again in a few minutes."})
		return
	}
	slug, existing, shared, err := s.DB.CreateRating(ctx, db.RatingReq{Domain: domain, Email: email, IPHash: ip,
		Country: req.Country, Language: req.Language, Referrer: req.Referrer, ConfirmHash: hash}, &s.Limits)
	var lim *db.ErrLimited
	switch {
	case errors.As(err, &lim):
		msg := map[string]string{
			"email": "That email has used its free ratings for this month.",
			"ip":    "Too many ratings from your network today. Try again tomorrow.",
			"daily": "We have hit today's free rating limit. Please try again tomorrow.",
		}[lim.Reason]
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": msg})
		return
	case err != nil:
		log.Printf("rate: create %s: %v", domain, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	row, err := s.DB.Rating(ctx, slug)
	if err != nil {
		log.Printf("rate: read %s: %v", slug, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	if row.Status != "unconfirmed" {
		writeJSON(w, http.StatusCreated, map[string]any{"slug": slug, "existing": existing, "shared": shared})
		return
	}
	// Still unconfirmed: CreateRating stored this hash, so the link goes out.
	link := s.BaseURL + "/r/" + slug + "?confirm=" + raw
	body := fmt.Sprintf("Open this link to start your free rating of %s:\n\n%s\n\nIt works for one hour. The rating takes about a minute once it starts.\nIf you did not ask for this, ignore this email and nothing will run.\n", row.Domain, link)
	if err := s.Mail.Send(ctx, email, "Start your AI rating for "+row.Domain, body); err != nil {
		log.Printf("rate: send %s: %v", slug, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "we could not send the email, please try again"})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"slug": slug, "confirm": true})
}

// rateConfirm starts the rating the emailed link names (spec/38).
func (s *Server) rateConfirm(w http.ResponseWriter, r *http.Request) {
	if !s.FreeRating {
		writeJSON(w, http.StatusGone, map[string]string{"error": freeRatingClosed})
		return
	}
	var req struct{ Token string }
	if !decode(w, r, &req) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	slug, err := s.DB.ConfirmRating(ctx, auth.Hash(req.Token), s.Limits.DailyCap)
	var lim *db.ErrLimited
	switch {
	case errors.Is(err, db.ErrNotFound):
		writeJSON(w, http.StatusGone, map[string]string{"error": "That link has expired. Enter your website again for a new one."})
	case errors.As(err, &lim):
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "We have hit today's free rating limit. Please try again tomorrow."})
	case err != nil:
		log.Printf("rate confirm: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
	default:
		writeJSON(w, http.StatusOK, map[string]string{"slug": slug})
	}
}

// result returns the rating row; the stored rating JSON is passed through as-is.
func (s *Server) result(w http.ResponseWriter, r *http.Request) {
	row, ok := s.load(w, r)
	if !ok {
		return
	}
	if row.Status == "unconfirmed" {
		writeJSON(w, http.StatusOK, map[string]any{"slug": row.Slug, "domain": row.Domain, "status": row.Status})
		return
	}
	out := map[string]any{"slug": row.Slug, "domain": row.Domain, "status": row.Status, "created_at": row.CreatedAt}
	if row.Status == "pending" && len(row.Progress) > 0 {
		// Written by our own worker (rating.Progress), so it passes through.
		out["progress"] = json.RawMessage(row.Progress)
	}
	if row.Status == "done" {
		// Public page: everything the plan is paid for comes off here — the
		// answer texts, the artifacts and the fixes themselves — and the one
		// lost question the page quotes comes back out (rating.Public).
		var rt rating.Rating
		if err := json.Unmarshal(row.Result, &rt); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "corrupt result"})
			return
		}
		rating.MarkRivals(&rt)
		if lost := rt.Public(); lost != nil {
			out["lost"] = lost
		}
		// The free rating shows the first few pages to earn a mention on and
		// says how many it is holding back; the list is the plan's (spec/22 §0).
		rt.Opportunities = rating.MissingFromUs(rt.Opportunities)
		out["opportunities_total"] = len(rt.Opportunities)
		if len(rt.Opportunities) > publicOpportunities {
			rt.Opportunities = rt.Opportunities[:publicOpportunities]
		}
		out["rating"] = rt
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

// full returns the unstripped rating: answer texts, citations, judge output.
// This is the paid report, so it needs a signed-in owner with a live plan.
func (s *Server) full(w http.ResponseWriter, r *http.Request) {
	row, ok := s.load(w, r)
	if !ok {
		return
	}
	u, signedIn := s.user(r)
	switch {
	case !signedIn:
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "sign in to see the full report"})
		return
	case !strings.EqualFold(u.Email, row.Email):
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "this report belongs to another account"})
		return
	case !u.Entitled(time.Now()):
		// Was `PlanStatus != "none"`, which let a cancelled customer keep this
		// one report forever while every other paid route refused them.
		writeJSON(w, http.StatusPaymentRequired, map[string]string{"error": "subscription required"})
		return
	}
	out := map[string]any{"slug": row.Slug, "domain": row.Domain, "status": row.Status, "created_at": row.CreatedAt}
	if row.Status == "done" {
		out["rating"] = json.RawMessage(row.Result)
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) load(w http.ResponseWriter, r *http.Request) (db.RatingRow, bool) {
	slug := r.PathValue("slug")
	if len(slug) > 300 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return db.RatingRow{}, false
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	row, err := s.DB.Rating(ctx, slug)
	if errors.Is(err, db.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return row, false
	}
	if err != nil {
		log.Printf("result %s: %v", slug, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong"})
		return row, false
	}
	return row, true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func validEmail(s string) (string, bool) {
	s = strings.TrimSpace(strings.ToLower(s))
	if len(s) > 254 || len(s) < 6 {
		return "", false
	}
	a, err := netmail.ParseAddress(s)
	if err != nil || a.Address != s {
		return "", false
	}
	_, dom, _ := strings.Cut(s, "@")
	if !strings.Contains(dom, ".") {
		return "", false
	}
	return s, true
}

// hashIP is the key every per-IP limit counts against: free ratings,
// sign-ups, logins and magic links. It is salted and hashed so a raw address
// is never stored.
//
// It used to take the LEFTMOST X-Forwarded-For entry, which is attacker
// controlled. Each proxy APPENDS the address it received the request from, so
// the leftmost entry is whatever the client typed and the rightmost is what
// the closest proxy actually saw. A header away from unlimited: for
// POST /api/rate the only remaining defences were three per unverified email
// and the global daily cap, so one actor could spend the whole cap on
// six-engine runs.
//
// A fixed "rightmost" would be just as wrong as a fixed "leftmost" whenever
// the hop count differs, so the count is configuration and not an assumption.
// With n trusted proxies the client is n entries from the right: the closest
// proxy appended entry -1, the one before it appended -2, and so on. Entries
// further left than that were appended by nobody we trust and are ignored.
//
// A header shorter than the trusted count is a request that did not come
// through the expected chain, so it falls back to RemoteAddr — the proxy's
// own address, which buckets those requests together rather than trusting a
// number a stranger chose.
func (s *Server) hashIP(r *http.Request) string {
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if s.BehindCloudflare {
		// Cloudflare overwrites this on every proxied request, so it is the
		// one entry the caller cannot choose. Parsed rather than trusted: a
		// header that is not an address is not an address.
		if cf := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); net.ParseIP(cf) != nil {
			sum := sha256.Sum256([]byte(s.HashSalt + cf))
			return hex.EncodeToString(sum[:])
		}
	}
	if n := s.TrustedProxies; n > 0 {
		if raw := r.Header.Get("X-Forwarded-For"); raw != "" {
			if parts := strings.Split(raw, ","); len(parts) >= n {
				if client := strings.TrimSpace(parts[len(parts)-n]); client != "" {
					ip = client
				}
			}
		}
	}
	sum := sha256.Sum256([]byte(s.HashSalt + ip))
	return hex.EncodeToString(sum[:])
}

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

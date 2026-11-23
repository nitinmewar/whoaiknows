package api

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"math"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"geo/internal/db"
)

// runsPerWeek is the plan's run allowance per site per rolling seven days.
const runsPerWeek = 3

type runView struct {
	ID         int64      `json:"id"`
	Kind       string     `json:"kind"` // free|first|weekly|manual
	Slug       string     `json:"slug,omitempty"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	FinishedAt *time.Time `json:"finished_at"`
	Score      *int       `json:"score"`
	Error      string     `json:"error,omitempty"` // why a failed run failed
	// What a pending run has learned so far (rating.Progress), so the run
	// can be watched while it happens. Absent once it finishes.
	Progress json.RawMessage `json:"progress,omitempty"`
}

// viewRun is the one place a run becomes what the app reads, so the list,
// the single run and the run onboarding starts cannot describe the same row
// differently.
func viewRun(x db.Run) runView {
	v := runView{ID: x.ID, Kind: x.Kind, Status: x.Status, CreatedAt: x.CreatedAt, FinishedAt: x.FinishedAt, Error: x.Error}
	if x.Status == "done" {
		v.Score = scoreOf(x.Result)
	}
	if x.Status == "pending" && len(x.Progress) > 0 {
		// Written by our own worker, so it passes through as it is stored.
		v.Progress = json.RawMessage(x.Progress)
	}
	return v
}

// scoreOf reads the overall score out of a stored rating without decoding
// the rest of it. A run that has not finished has no result and no score.
func scoreOf(result []byte) *int {
	if len(result) == 0 {
		return nil
	}
	var r struct {
		Overall struct{ Score int }
	}
	if json.Unmarshal(result, &r) != nil {
		return nil
	}
	return &r.Overall.Score
}

// getRuns lists every run the site has had, newest first. The free rating the
// site was claimed from is one of them, so the history starts at run 1 rather
// than at the first paid run.
func (s *Server) getRuns(w http.ResponseWriter, r *http.Request, u db.User) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	site, ok := s.siteFor(ctx, w, u)
	if !ok {
		return
	}
	runs, err := s.DB.Runs(ctx, site.ID)
	if err != nil {
		log.Printf("runs: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	out := make([]runView, 0, len(runs)+1)
	for _, x := range runs {
		out = append(out, viewRun(x))
	}
	if site.Slug != "" {
		fr, err := s.DB.Rating(ctx, site.Slug)
		if err != nil {
			log.Printf("runs free rating: %v", err)
		} else {
			v := runView{ID: fr.ID, Kind: "free", Slug: fr.Slug, Status: fr.Status, CreatedAt: fr.CreatedAt, FinishedAt: fr.FinishedAt}
			if fr.Status == "done" {
				v.Score = scoreOf(fr.Result)
			}
			out = append(out, v)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	next, err := s.DB.NextRunAt(ctx, site.ID)
	if err != nil {
		log.Printf("next run: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	body := map[string]any{"runs": out}
	if next != nil {
		body["next_run_at"] = next
	}
	writeJSON(w, http.StatusOK, body)
}

// postRun queues a run now. It sits behind active, since a run spends money,
// and the database refuses a second run while one is pending.
func (s *Server) postRun(w http.ResponseWriter, r *http.Request, u db.User) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	site, ok := s.siteFor(ctx, w, u)
	if !ok {
		return
	}
	// A run spends about a dollar. The Monday run is the plan's; on top of
	// it the customer gets three a week (spec/20, decision a), and the
	// database refuses a second one within 24 hours.
	if n, err := s.DB.ManualRunsSince(ctx, site.ID, time.Now().Add(-7*24*time.Hour)); err != nil {
		log.Printf("runs since: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	} else if n >= runsPerWeek {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "Three runs a week from the dashboard. The next scheduled one is Monday."})
		return
	}
	id, err := s.DB.CreateRun(ctx, site.ID, "manual")
	if errors.Is(err, db.ErrDuplicate) {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "A run is already in progress."})
		return
	}
	if errors.Is(err, db.ErrTooSoon) {
		// The time is the browser's to format: the server knows no time zone
		// but UTC, which is the one that made "tomorrow" a lie.
		body := map[string]any{"error": "One run every 24 hours."}
		if next, err := s.DB.NextRunAt(ctx, site.ID); err == nil && next != nil {
			body["next_run_at"] = next
		}
		writeJSON(w, http.StatusTooManyRequests, body)
		return
	}
	if err != nil {
		log.Printf("create run: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	run, err := s.DB.Run(ctx, id)
	if err != nil {
		log.Printf("run: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"run": viewRun(run)})
}

// getRun is one of the site's own runs, with the live snapshot while it is
// pending. This is what the page a finished onboarding lands on polls
// (spec/26 §3 step 4): before runs.progress existed there was nothing to
// poll, and a customer who had just paid watched a blank page for ten
// minutes while an anonymous stranger watched a free rating tick along.
func (s *Server) getRun(w http.ResponseWriter, r *http.Request, u db.User) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	site, ok := s.siteFor(ctx, w, u)
	if !ok {
		return
	}
	// Ownership is in the query, so a run id alone can never read another
	// account's run.
	run, err := s.DB.RunForSite(ctx, site.ID, id)
	if errors.Is(err, db.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	if err != nil {
		log.Printf("run %d: %v", id, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"run": viewRun(run), "domain": site.Domain})
}

type sharePoint struct {
	ID       int64              `json:"id"`
	Kind     string             `json:"kind"`
	At       time.Time          `json:"at"`
	Share    map[string]float64 `json:"share"`    // brand to percent of all answers naming anyone
	Answers  int                `json:"answers"`  // answers attempted in that run
	Mentions map[string]int     `json:"mentions"` // answers naming each brand, ours included
	asked    string             // the sorted prompts and engines, to tell whether two runs compare
}

// Change is one brand's move from the run before the newest to the newest.
type Change struct {
	Before int  `json:"before"`
	Now    int  `json:"now"`
	Real   bool `json:"real"` // larger than two standard errors (spec/43 §3)
	New    bool `json:"new"`  // not named in the run before
}

// shareOf reads share of voice out of a stored rating as percentages, so runs
// with different numbers of prompts compare. Counts would make a bigger week
// look like a better one. The counts ride along for the noise rule.
func shareOf(result []byte) (sharePoint, bool) {
	var r struct {
		Queries   []string
		Overall   struct{ Attempted int }
		PerEngine []struct {
			Engine    string
			Attempted int
		}
		ShareOfVoice []struct {
			Brand string
			Own   bool
			Total int
		}
	}
	if len(result) == 0 || json.Unmarshal(result, &r) != nil || len(r.ShareOfVoice) == 0 {
		return sharePoint{}, false
	}
	sum := 0
	for _, row := range r.ShareOfVoice {
		sum += row.Total
	}
	if sum == 0 {
		return sharePoint{}, false
	}
	p := sharePoint{Share: map[string]float64{}, Mentions: map[string]int{}, Answers: r.Overall.Attempted}
	for _, row := range r.ShareOfVoice {
		if row.Brand != "" {
			p.Share[row.Brand] = math.Round(1000*float64(row.Total)/float64(sum)) / 10
			p.Mentions[row.Brand] = row.Total
		}
	}
	engines := []string{}
	for _, e := range r.PerEngine {
		if e.Attempted > 0 {
			engines = append(engines, e.Engine)
		}
	}
	qs := slices.Clone(r.Queries)
	slices.Sort(qs)
	slices.Sort(engines)
	p.asked = strings.Join(qs, "\n") + "\n\n" + strings.Join(engines, "\n")
	return p, true
}

// realMove is the noise rule: with p1 = before/n1 and p2 = now/n2, a move is
// real when |p2 - p1| > 2 × √(p1(1-p1)/n1 + p2(1-p2)/n2). At 50 answers a run,
// about 10 answers.
func realMove(before, n1, now, n2 int) bool {
	if n1 <= 0 || n2 <= 0 {
		return false
	}
	p1, p2 := float64(before)/float64(n1), float64(now)/float64(n2)
	return math.Abs(p2-p1) > 2*math.Sqrt(p1*(1-p1)/float64(n1)+p2*(1-p2)/float64(n2))
}

// changes compares the newest point with the one before it, for every brand
// in either. Nil when the two runs did not ask the same prompts on the same
// engines: a free run beside a tracked one, or a week the list changed.
func changes(points []sharePoint) map[string]Change {
	n := len(points)
	if n < 2 || points[n-1].asked != points[n-2].asked {
		return nil
	}
	was, now := points[n-2], points[n-1]
	out := map[string]Change{}
	for _, m := range []map[string]int{was.Mentions, now.Mentions} {
		for b := range m {
			_, before := was.Mentions[b]
			c := Change{Before: was.Mentions[b], Now: now.Mentions[b], New: !before}
			c.Real = realMove(c.Before, was.Answers, c.Now, now.Answers)
			out[b] = c
		}
	}
	return out
}

// getShareTrend is the competitor chart: share of voice per brand per run,
// oldest first, plus the brands that appear in the newest run and did not in
// the one before it, and which moves since then are real. Every stored run
// already carries share of voice, so the history works from the first week
// this ships.
func (s *Server) getShareTrend(w http.ResponseWriter, r *http.Request, u db.User) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	site, ok := s.siteFor(ctx, w, u)
	if !ok {
		return
	}
	runs, err := s.DB.Runs(ctx, site.ID)
	if err != nil {
		log.Printf("share trend: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	points := make([]sharePoint, 0, len(runs)+1)
	for _, x := range runs {
		if x.Status != "done" {
			continue
		}
		if p, ok := shareOf(x.Result); ok {
			p.ID, p.Kind, p.At = x.ID, x.Kind, x.CreatedAt
			points = append(points, p)
		}
	}
	if site.Slug != "" {
		if fr, err := s.DB.Rating(ctx, site.Slug); err == nil && fr.Status == "done" {
			if p, ok := shareOf(fr.Result); ok {
				p.ID, p.Kind, p.At = fr.ID, "free", fr.CreatedAt
				points = append(points, p)
			}
		}
	}
	sort.SliceStable(points, func(i, j int) bool { return points[i].At.Before(points[j].At) })
	entered := []string{}
	if n := len(points); n >= 2 {
		for brand := range points[n-1].Share {
			if _, was := points[n-2].Share[brand]; !was {
				entered = append(entered, brand)
			}
		}
		sort.Strings(entered)
	}
	change := changes(points)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"runs": points, "entered": entered, "change": change, "comparable": change != nil})
}

type trendPoint struct {
	ID      int64             `json:"id"`
	Kind    string            `json:"kind"`
	At      time.Time         `json:"at"`
	Score   int               `json:"score"`
	Engines map[string]int    `json:"engines"`
	Models  map[string]string `json:"models,omitempty"` // engine to model; empty on ratings from before it was recorded
}

// trendOf reads the overall and per-engine scores out of a stored rating.
// Engines that produced nothing that run are left out rather than plotted
// as zero.
func trendOf(result []byte) (int, map[string]int, map[string]string, bool) {
	var r struct {
		Overall   struct{ Score int }
		PerEngine []struct {
			Engine           string
			Score, Attempted int
		}
		Models map[string]string
	}
	if len(result) == 0 || json.Unmarshal(result, &r) != nil {
		return 0, nil, nil, false
	}
	engines := map[string]int{}
	for _, e := range r.PerEngine {
		if e.Attempted > 0 || e.Score > 0 {
			engines[e.Engine] = e.Score
		}
	}
	return r.Overall.Score, engines, r.Models, true
}

// finished is one stored rating in the site's history: a tracked run, or the
// free rating it was claimed from, with the JSON still undecoded so each
// caller reads only the fields it prints.
type finished struct {
	ID     int64
	Kind   string
	At     time.Time
	Result []byte
}

// history is every finished rating for the site, oldest first, starting with
// the free rating it was claimed from. The trend chart and the CSV export
// both walk it, so they can never disagree about which runs count.
func (s *Server) history(ctx context.Context, site db.Site) ([]finished, error) {
	runs, err := s.DB.Runs(ctx, site.ID)
	if err != nil {
		return nil, err
	}
	out := make([]finished, 0, len(runs)+1)
	for _, x := range runs {
		if x.Status == "done" && len(x.Result) > 0 {
			out = append(out, finished{ID: x.ID, Kind: x.Kind, At: x.CreatedAt, Result: x.Result})
		}
	}
	if site.Slug != "" {
		if fr, err := s.DB.Rating(ctx, site.Slug); err == nil && fr.Status == "done" && len(fr.Result) > 0 {
			out = append(out, finished{ID: fr.ID, Kind: "free", At: fr.CreatedAt, Result: fr.Result})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out, nil
}

// getTrend is the chart: one point per finished run, oldest first, starting
// with the free rating the site was claimed from.
func (s *Server) getTrend(w http.ResponseWriter, r *http.Request, u db.User) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	site, ok := s.siteFor(ctx, w, u)
	if !ok {
		return
	}
	runs, err := s.history(ctx, site)
	if err != nil {
		log.Printf("trend: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	points := make([]trendPoint, 0, len(runs))
	for _, x := range runs {
		if score, engines, models, ok := trendOf(x.Result); ok {
			points = append(points, trendPoint{ID: x.ID, Kind: x.Kind, At: x.At, Score: score, Engines: engines, Models: models})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"runs": points})
}

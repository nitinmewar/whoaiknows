package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"time"

	"geo/internal/db"
)

type runView struct {
	ID         int64      `json:"id"`
	Kind       string     `json:"kind"` // free|weekly
	Slug       string     `json:"slug,omitempty"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	FinishedAt *time.Time `json:"finished_at"`
	Score      *int       `json:"score"`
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
		v := runView{ID: x.ID, Kind: "weekly", Status: x.Status, CreatedAt: x.CreatedAt, FinishedAt: x.FinishedAt}
		if x.Status == "done" {
			v.Score = scoreOf(x.Result)
		}
		out = append(out, v)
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
	writeJSON(w, http.StatusOK, map[string]any{"runs": out})
}

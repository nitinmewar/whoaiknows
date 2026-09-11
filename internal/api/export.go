package api

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"geo/internal/db"
)

// A spreadsheet runs a cell that opens with one of these, whatever the file
// extension says. Query text and brand names are written by models and by
// customers, so every cell goes through csvSafe on the way out.
const formulaLead = "=+-@\t\r"

func csvSafe(s string) string {
	if s == "" || !strings.ContainsRune(formulaLead, rune(s[0])) {
		return s
	}
	return "'" + s
}

// csvHeader turns the response into a download rather than something the
// browser renders as text.
func csvHeader(w http.ResponseWriter, filename string) *csv.Writer {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	w.Header().Set("Cache-Control", "no-store")
	return csv.NewWriter(w)
}

// exportRow is one answer as the customer's spreadsheet sees it: what was
// asked, on which engine, and what came back.
var resultCols = []string{
	"run_id", "ran_at", "engine", "query", "missing", "mentioned", "named", "cited", "searched",
	"position", "sentiment", "accuracy", "brands", "cited_urls",
}

// getResultsCSV is one run, one row per answer. The run is loaded the way the
// report is, so another account's id is not found rather than refused.
func (s *Server) getResultsCSV(w http.ResponseWriter, r *http.Request, u db.User) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	site, ok := s.siteFor(ctx, w, u)
	if !ok {
		return
	}
	run, err := s.DB.RunForSite(ctx, site.ID, id)
	if errors.Is(err, db.ErrNotFound) || (err == nil && (run.Status != "done" || len(run.Result) == 0)) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	if err != nil {
		log.Printf("results csv %d: %v", id, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	// Only the fields the CSV prints, so a rating shape change cannot break
	// the export.
	var stored struct {
		Answers []struct {
			Engine    string    `json:"engine"`
			Query     string    `json:"query"`
			CitedURLs []string  `json:"cited_urls"`
			RanAt     time.Time `json:"ran_at"`
		}
		Results []struct {
			Engine, Query                              string
			Missing, Mentioned, Named, Cited, Searched bool
			Position                                   int
			Sentiment, Accuracy                        string
			Brands                                     []string
		}
	}
	if err := json.Unmarshal(run.Result, &stored); err != nil {
		log.Printf("results csv %d: decode: %v", id, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}

	cw := csvHeader(w, fmt.Sprintf("%s-run-%d.csv", site.Domain, run.ID))
	defer cw.Flush()
	cw.Write(resultCols)
	// Results are built one per answer in the same order (rating.Run), so the
	// two are read side by side; a short Results slice just leaves those
	// columns empty rather than dropping the answer.
	for i, a := range stored.Answers {
		rec := []string{strconv.FormatInt(run.ID, 10), a.RanAt.UTC().Format(time.RFC3339), a.Engine, a.Query}
		if i < len(stored.Results) {
			res := stored.Results[i]
			pos := ""
			if res.Mentioned && res.Position > 0 {
				pos = strconv.Itoa(res.Position)
			}
			rec = append(rec,
				strconv.FormatBool(res.Missing), strconv.FormatBool(res.Mentioned),
				strconv.FormatBool(res.Named), strconv.FormatBool(res.Cited), strconv.FormatBool(res.Searched), pos,
				res.Sentiment, res.Accuracy, strings.Join(res.Brands, " | "))
		} else {
			rec = append(rec, "", "", "", "", "", "", "", "", "")
		}
		rec = append(rec, strings.Join(a.CitedURLs, " | "))
		for j, c := range rec {
			rec[j] = csvSafe(c)
		}
		cw.Write(rec)
	}
}

var historyCols = []string{"run_id", "kind", "at", "engine", "model", "score", "mentioned", "attempted"}

// getHistoryCSV is the trend as a spreadsheet: per finished run, one row for
// the overall score and one for each engine that answered.
func (s *Server) getHistoryCSV(w http.ResponseWriter, r *http.Request, u db.User) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	site, ok := s.siteFor(ctx, w, u)
	if !ok {
		return
	}
	runs, err := s.history(ctx, site)
	if err != nil {
		log.Printf("history csv: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
		return
	}
	cw := csvHeader(w, site.Domain+"-history.csv")
	defer cw.Flush()
	cw.Write(historyCols)
	for _, x := range runs {
		var stored struct {
			Overall   scoreRow
			PerEngine []struct {
				Engine string
				scoreRow
			}
			Models map[string]string
		}
		if json.Unmarshal(x.Result, &stored) != nil {
			continue
		}
		id, at := strconv.FormatInt(x.ID, 10), x.At.UTC().Format(time.RFC3339)
		row := func(engine, model string, sc scoreRow) {
			cw.Write([]string{id, x.Kind, at, engine, model, strconv.Itoa(sc.Score),
				strconv.Itoa(sc.Mentioned), strconv.Itoa(sc.Attempted)})
		}
		row("all", "", stored.Overall)
		for _, e := range stored.PerEngine {
			// An engine that produced nothing that run is left out rather
			// than written as a zero, exactly as the chart leaves it out.
			if e.Attempted > 0 || e.Score > 0 {
				row(e.Engine, stored.Models[e.Engine], e.scoreRow)
			}
		}
	}
}

// scoreRow is the part of score.Breakdown the export prints.
type scoreRow struct{ Score, Mentioned, Attempted int }

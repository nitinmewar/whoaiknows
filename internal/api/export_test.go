package api

import (
	"context"
	"encoding/csv"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// csvGet reads a CSV endpoint and returns the status, the parsed rows and the
// Content-Disposition, which is what makes a browser save the file.
func (c *client) csvGet(path string) (int, [][]string, string) {
	c.t.Helper()
	req, _ := http.NewRequest("GET", c.url+path, nil)
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return res.StatusCode, nil, ""
	}
	rows, err := csv.NewReader(res.Body).ReadAll()
	if err != nil {
		c.t.Fatalf("parse csv from %s: %v", path, err)
	}
	return res.StatusCode, rows, res.Header.Get("Content-Disposition")
}

// A run with one answer per engine, one of them a miss, and a query that a
// spreadsheet would execute if it were written out raw.
const exportRun = `{
  "Overall": {"Score": 62},
  "PerEngine": [{"Engine":"chatgpt","Score":70,"Attempted":2,"Mentioned":1},{"Engine":"gemini","Score":54,"Attempted":1,"Mentioned":0}],
  "Answers": [
    {"engine":"chatgpt","query":"=cmd|' /c calc'!A1","cited_urls":["https://g2.com/x","https://acme.com"],"ran_at":"2026-09-09T10:00:00Z"},
    {"engine":"chatgpt","query":"what should I use for invoicing?","cited_urls":[],"ran_at":"2026-09-09T10:01:00Z"},
    {"engine":"gemini","query":"what should I use for invoicing?","cited_urls":[],"ran_at":"2026-09-09T10:02:00Z","err":"timeout"}
  ],
  "Results": [
    {"Engine":"chatgpt","Query":"=cmd|' /c calc'!A1","Mentioned":true,"Named":true,"Cited":true,"Searched":true,"Position":2,"Sentiment":"positive","Accuracy":"ok","Brands":["Widgetron","Acme"]},
    {"Engine":"chatgpt","Query":"what should I use for invoicing?","Mentioned":true,"Named":false,"Cited":true,"Searched":false,"Brands":["Widgetron"]},
    {"Engine":"gemini","Query":"what should I use for invoicing?","Missing":true}
  ]
}`

func TestResultsCSVCarriesEveryAnswerAndCannotCarryAFormula(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	ctx := context.Background()
	u := mustUser(t, s, "owner@b.co")
	site, err := s.DB.SiteByUser(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	var runID int64
	if err := s.DB.QueryRow(ctx,
		`INSERT INTO runs (site_id, status, result, finished_at) VALUES ($1, 'done', $2::jsonb, now()) RETURNING id`,
		site.ID, exportRun).Scan(&runID); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/api/site/runs/%d/results.csv", runID)

	// Export is a paid feature, gated on the server like every other one,
	// and every paid gate answers 402.
	noPlan(t, s, "owner@b.co")
	if st, _, _ := c.csvGet(path); st != 402 {
		t.Fatalf("without a plan: %d", st)
	}
	s.DB.Exec(ctx, `UPDATE users SET plan_status = 'active' WHERE id = $1`, u.ID)

	st, rows, disp := c.csvGet(path)
	if st != 200 {
		t.Fatalf("results.csv: %d", st)
	}
	if !strings.Contains(disp, "attachment") || !strings.Contains(disp, ".csv") {
		t.Fatalf("browser must save it, not render it: %q", disp)
	}
	if len(rows) != 4 {
		t.Fatalf("header plus one row per answer, got %d rows: %v", len(rows), rows)
	}
	head := strings.Join(rows[0], ",")
	for _, col := range []string{"engine", "query", "mentioned", "named", "cited", "searched", "position", "sentiment", "brands", "cited_urls"} {
		if !strings.Contains(head, col) {
			t.Fatalf("header missing %q: %q", col, head)
		}
	}
	first := row(t, rows, 1)
	if first["named"] != "true" || first["cited"] != "true" || first["searched"] != "true" {
		t.Fatalf("every fact on a row: %v", first)
	}
	if second := row(t, rows, 2); second["searched"] != "false" {
		t.Fatalf("a memory answer says so: %v", second)
	}
	// Our page cited under a rival's recommendation: mentioned, not named.
	if second := row(t, rows, 2); second["mentioned"] != "true" || second["named"] != "false" || second["cited"] != "true" {
		t.Fatalf("cited without being named: %v", second)
	}
	if first["engine"] != "chatgpt" || first["mentioned"] != "true" || first["position"] != "2" ||
		first["sentiment"] != "positive" || first["brands"] != "Widgetron | Acme" ||
		first["cited_urls"] != "https://g2.com/x | https://acme.com" {
		t.Fatalf("answer row: %v", first)
	}
	// A cell a spreadsheet would run as a formula is neutralised. The text is
	// still there to read, with one apostrophe in front of it.
	if q := first["query"]; !strings.HasPrefix(q, "'=") || !strings.Contains(q, "calc") {
		t.Fatalf("formula not neutralised: %q", q)
	}
	// A miss carries no position and no sentiment rather than a zero.
	if third := row(t, rows, 3); third["missing"] != "true" || third["position"] != "" || third["sentiment"] != "" {
		t.Fatalf("missing answer row: %v", third)
	}

	// Another account's run is not found, not forbidden: the id is not a fact
	// we confirm to a stranger.
	other := newClient(t, srv)
	s.DB.CreateUser(ctx, "stranger@b.co", "")
	other.post("/api/auth/login", map[string]string{"email": "stranger@b.co", "password": "x"}, true)
	if st, _, _ := other.csvGet(path); st != 401 && st != 404 && st != 403 {
		t.Fatalf("another account must not read the run: %d", st)
	}
}

func TestHistoryCSVIsOneRowPerRunPerEngineOldestFirst(t *testing.T) {
	s, srv := testServer(t)
	c := newClient(t, srv)
	ownerWithSite(t, s, c)
	ctx := context.Background()
	u := mustUser(t, s, "owner@b.co")
	s.DB.Exec(ctx, `UPDATE users SET plan_status = 'active' WHERE id = $1`, u.ID)
	site, err := s.DB.SiteByUser(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []struct {
		result string
		at     string
	}{
		{`{"Overall":{"Score":50},"PerEngine":[{"Engine":"chatgpt","Score":55,"Attempted":10,"Mentioned":4}],"Models":{"chatgpt":"openai/gpt-5.4"}}`, "1 hour"},
		{`{"Overall":{"Score":62},"PerEngine":[{"Engine":"chatgpt","Score":70,"Attempted":10,"Mentioned":6}]}`, "2 hours"},
	} {
		if _, err := s.DB.Exec(ctx,
			`INSERT INTO runs (site_id, status, result, finished_at, created_at)
			 VALUES ($1, 'done', $2::jsonb, now(), now() + $3::interval)`, site.ID, q.result, q.at); err != nil {
			t.Fatal(err)
		}
	}
	// A pending run has no scores and must not appear as a zero.
	s.DB.Exec(ctx, `INSERT INTO runs (site_id, status, created_at) VALUES ($1, 'pending', now() + interval '3 hours')`, site.ID)

	st, rows, disp := c.csvGet("/api/site/history.csv")
	if st != 200 || !strings.Contains(disp, "attachment") {
		t.Fatalf("history.csv: %d %q", st, disp)
	}
	// The free rating the site was claimed from opens the history, exactly as
	// it opens the trend chart, then two runs of an overall row and one
	// engine row each.
	if len(rows) != 6 {
		t.Fatalf("header, the free rating, then two rows per run, got %d: %v", len(rows), rows)
	}
	if r := row(t, rows, 1); r["kind"] != "free" || r["engine"] != "all" {
		t.Fatalf("the free rating comes first: %v", r)
	}
	if r := row(t, rows, 2); r["kind"] != "weekly" || r["engine"] != "all" || r["score"] != "50" {
		t.Fatalf("oldest run next, overall row first: %v", r)
	}
	if r := row(t, rows, 3); r["engine"] != "chatgpt" || r["score"] != "55" || r["attempted"] != "10" || r["mentioned"] != "4" || r["model"] != "openai/gpt-5.4" {
		t.Fatalf("engine row carries the model: %v", r)
	}
	if r := row(t, rows, 2); r["model"] != "" {
		t.Fatalf("the overall row has no single model: %v", r)
	}
	if r := row(t, rows, 4); r["score"] != "62" {
		t.Fatalf("newest run last: %v", r)
	}
	// The pending run has no scores and is absent, not written as a zero.
	for _, r := range rows[1:] {
		if r[4] == "0" && r[3] == "all" {
			t.Fatalf("a run with no result must not appear: %v", r)
		}
	}
}

// row indexes a CSV row by the header, so a column added in the middle does
// not silently shift every assertion.
func row(t *testing.T, rows [][]string, i int) map[string]string {
	t.Helper()
	out := map[string]string{}
	for j, h := range rows[0] {
		if j < len(rows[i]) {
			out[h] = rows[i][j]
		}
	}
	return out
}

func TestCSVSafeOnlyTouchesCellsASpreadsheetWouldRun(t *testing.T) {
	for in, want := range map[string]string{
		"":                     "",
		"chatgpt":              "chatgpt",
		"best crm":             "best crm",
		"=1+1":                 "'=1+1",
		"+1":                   "'+1",
		"-1":                   "'-1",
		"@SUM(A1)":             "'@SUM(A1)",
		"\tlead":               "'\tlead",
		"\rlead":               "'\rlead",
		"e-commerce tools":     "e-commerce tools",
		"what is 2 + 2 for me": "what is 2 + 2 for me",
	} {
		if got := csvSafe(in); got != want {
			t.Fatalf("csvSafe(%q) = %q, want %q", in, got, want)
		}
	}
}

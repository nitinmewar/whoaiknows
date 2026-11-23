package main

import (
	"errors"
	"os"
	"path/filepath"

	"geo/internal/mail"
	"geo/internal/rating"
	"geo/internal/report"
	"geo/internal/score"
)

// mailPreview writes every customer mail's HTML part into dir, filled with
// the fictional bike shop from the landing sample, for a look in a browser
// before a mail change ships (spec/39).
func mailPreview(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: geo mailpreview <dir>")
	}
	dir := args[0]
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	const base = "https://whoaiknows.com"
	r := previewRating()
	noLoss := previewRating()
	noLoss.Diagnoses = nil
	l := report.LeadLinks{
		Result: base + "/r/haldenbikes-com-1", Plan: base + "/#pricing", Rate: base + "/",
		Unsubscribe: mail.UnsubscribeURL(base, "preview", "owner@haldenbikes.com"),
	}
	files := map[string]string{
		"lead-0-result.html":     report.LeadHTML(0, r, l),
		"lead-1-lost.html":       report.LeadHTML(1, r, l),
		"lead-1-no-loss.html":    report.LeadHTML(1, noLoss, l),
		"lead-2-rate-again.html": report.LeadHTML(2, r, l),
		"sign-in.html":           mail.SignIn(base + "/auth/magic?token=preview").HTML,
		"start-rating.html":      mail.StartRating(r.Domain, base+"/r/haldenbikes-com-1?confirm=preview").HTML,
	}
	for name, page := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(page), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func previewRating() *rating.Rating {
	lost := func(q string, rivals ...string) rating.Diagnosis { return rating.Diagnosis{Query: q, Winners: rivals} }
	return &rating.Rating{
		Domain:   "haldenbikes.com",
		Headline: `Halden wins comparison and custom-build queries but loses every "near me" fitting query to River City Bicycles, which engines pull from Yelp and Reddit.`,
		Overall:  score.Breakdown{Score: 38, Mentioned: 7, Attempted: 16},
		Competitors: []rating.Competitor{
			{Name: "River City Bicycles", Mentions: 11},
			{Name: "Western Bikeworks", Mentions: 7},
			{Name: "Sellwood Cycle Repair", Mentions: 4},
		},
		Diagnoses: []rating.Diagnosis{
			lost("where to get a bike fitted near me", "River City Bicycles", "Western Bikeworks", "Sellwood Cycle Repair"),
			lost("custom gravel bike builders in oregon", "River City Bicycles", "Western Bikeworks"),
			lost("best road bike shop in portland", "River City Bicycles"),
			lost("bike shop that services e-bikes in southeast portland", "Sellwood Cycle Repair"),
			lost("who does professional bike fitting for triathletes in portland", "Western Bikeworks", "River City Bicycles"),
			lost("used road bikes with a warranty in portland", "Western Bikeworks"),
			lost("bike shops open on sunday near hawthorne", "River City Bicycles"),
			{Query: "halden bikes vs river city bicycles", Named: 3},
		},
		Fixes: []rating.Fix{{ID: 1, Title: "Get listed on Yelp and the r/Portland bike threads", EstGain: 14}},
	}
}

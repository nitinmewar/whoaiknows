package report

import (
	"fmt"
	"html"
	"regexp"
	"strings"
	"testing"

	"geo/internal/rating"
)

var leadLinks = LeadLinks{Result: "https://w/r/acme-com-1", Plan: "https://w/#pricing", Rate: "https://w/", Unsubscribe: "https://w/unsubscribe?e=a%2Bb%40x.co&t=b"}

// sevenLost is a rating that lost more questions than the mail lists.
func sevenLost() *rating.Rating {
	r := sample(41, nil)
	r.Headline = "Named in 3 of 40 answers."
	for i := 0; i < 7; i++ {
		r.Diagnoses = append(r.Diagnoses, rating.Diagnosis{Query: fmt.Sprintf("question %d", i), Winners: []string{"Widgetron", "Gizmo"}})
	}
	return r
}

// The text parts are what every mail client can show, so the HTML work
// must not move a byte of them; the one addition is the result link on a
// step-1 mail that lists only five of its losses (spec/39).
func TestLeadTextIsUnchangedByTheHTMLPart(t *testing.T) {
	const out = "\nYou asked for a rating of acme.com at Who AI Knows. No more email: https://w/unsubscribe?e=a%2Bb%40x.co&t=b\n"
	const fix = "\nThe fix that reaches the most answers: Get listed on G2 (7 of 40).\n\nTrack these every week and get every fix written for you: https://w/#pricing\n"
	noLoss := sevenLost()
	noLoss.Diagnoses = nil
	for _, c := range []struct {
		step          int
		r             *rating.Rating
		subject, body string
	}{
		{0, sevenLost(), "acme.com scores 41: who AI recommends instead",
			"acme.com scores 41 out of 100.\n\nNamed in 3 of 40 answers.\n\nWho the assistants recommend instead: Widgetron (20 answers), Gizmo (5 answers).\n\nYour rating, with the questions and the fixes: https://w/r/acme-com-1\n" + out},
		{1, sevenLost(), "The 7 questions acme.com is losing",
			"On these buying questions the assistants named a rival and not acme.com:\n  question 0\n    named instead: Widgetron, Gizmo\n  question 1\n    named instead: Widgetron, Gizmo\n  question 2\n    named instead: Widgetron, Gizmo\n  question 3\n    named instead: Widgetron, Gizmo\n  question 4\n    named instead: Widgetron, Gizmo\n  and 2 more.\n  See all 7 questions: https://w/r/acme-com-1\n" + fix + out},
		{1, noLoss, "What acme.com could gain with AI assistants",
			"No buying question in your rating went to a rival while acme.com was left out.\n" + fix + out},
		{2, sevenLost(), "Rate acme.com again",
			"A month has passed since we rated acme.com, so it can be rated again. The assistants re-read the web all the time; see what moved: https://w/\n" + out},
	} {
		subject, body := Lead(c.step, c.r, leadLinks)
		if subject != c.subject || body != c.body {
			t.Errorf("step %d:\n got %q\n%q\nwant %q\n%q", c.step, subject, body, c.subject, c.body)
		}
	}
}

var (
	textURL = regexp.MustCompile(`https?://\S+`)
	hrefRe  = regexp.MustCompile(`href="([^"]*)"`)
)

// linksCarried fails when a link the text part offers is missing from the
// HTML part, so a reader of either can reach the same places.
func linksCarried(t *testing.T, name, text, htm string) {
	t.Helper()
	hrefs := map[string]bool{}
	for _, m := range hrefRe.FindAllStringSubmatch(htm, -1) {
		hrefs[html.UnescapeString(m[1])] = true
	}
	for _, u := range textURL.FindAllString(text, -1) {
		if !hrefs[u] {
			t.Errorf("%s: %s is in the text part, not the HTML part (hrefs %v)", name, u, hrefs)
		}
	}
}

func TestLeadHTMLCarriesEveryTextLink(t *testing.T) {
	fewer := sevenLost()
	fewer.Diagnoses = fewer.Diagnoses[:2]
	noLoss := sevenLost()
	noLoss.Diagnoses = nil
	for _, c := range []struct {
		step int
		r    *rating.Rating
	}{{0, sevenLost()}, {1, sevenLost()}, {1, fewer}, {1, noLoss}, {2, sevenLost()}} {
		_, text := Lead(c.step, c.r, leadLinks)
		htm := LeadHTML(c.step, c.r, leadLinks)
		if !strings.Contains(htm, "acme.com") {
			t.Fatalf("step %d: no HTML part: %q", c.step, htm)
		}
		linksCarried(t, fmt.Sprintf("step %d, %d lost", c.step, len(c.r.Diagnoses)), text, htm)
	}
	if htm := LeadHTML(1, sevenLost(), leadLinks); !strings.Contains(htm, "See all 7 questions") {
		t.Fatalf("past five lost, the HTML links them all:\n%s", htm)
	}
}

// Questions come from a model and rival names from engine answers: both
// are untrusted and must reach the HTML part as text, never as markup.
func TestLeadHTMLEscapesWhatAModelWrote(t *testing.T) {
	r := sample(41, nil)
	r.Headline = "<b>bold</b>"
	r.Competitors = []rating.Competitor{{Name: `"><img src=x>`, Mentions: 3}}
	r.Diagnoses = []rating.Diagnosis{{Query: "<script>alert(1)</script>", Winners: []string{`"><img src=x>`}}}
	r.Fixes[0].Title = "<i>fix</i>"
	for _, step := range []int{0, 1} {
		htm := LeadHTML(step, r, leadLinks)
		for _, raw := range []string{"<script>", "<img", "<b>bold", "<i>fix"} {
			if strings.Contains(htm, raw) {
				t.Fatalf("step %d: %q reached the HTML unescaped:\n%s", step, raw, htm)
			}
		}
	}
	if htm := LeadHTML(1, r, leadLinks); !strings.Contains(htm, "&lt;script&gt;alert(1)&lt;/script&gt;") || !strings.Contains(htm, "&#34;&gt;&lt;img src=x&gt;") {
		t.Fatalf("the escaped text must still be there to read:\n%s", htm)
	}
}

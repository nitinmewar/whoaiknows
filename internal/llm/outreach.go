package llm

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

// OutreachBrief is one external page the engines cite beside a rival, and what
// the run knows about it. Questions, Competitors and Facts come from our own
// counting; the profile's facts are the customer's page text, so untrusted.
type OutreachBrief struct {
	Profile     Profile
	URL, Host   string
	Kind        string   // community|video|review|listicle|other
	Questions   []string // the buyer questions this page was cited for
	Competitors []string // brands the citing answers named
	Facts       []string // one fact per question the answers did not carry; may be empty
}

// OutreachOut is the message, and what could not be written into it.
type OutreachOut struct {
	Body    string   `json:"body"`
	Notes   []string `json:"notes"`
	CostUSD float64  `json:"-"`
}

const (
	maxOutreachWords     = 150
	maxOutreachQuestions = 8
	maxOutreachBrands    = 5

	noteFacts = "removed: a number the facts do not state"
)

// outreachAsk is the message each kind of page earns a mention with. "other"
// takes the listicle form: a page that lists products is what it usually is.
var outreachAsk = map[string]string{
	"community": "Write one reply to post in this thread. Open with a sentence saying plainly that you work for the business, then answer the question the thread asks and add one fact from the business's facts that the thread does not have. No links, no pitch, no sign-off.",
	"listicle":  "Write one short email asking whoever keeps this page to include the business in it. Name the page, say which of the buyers' questions below the business answers, and give one line on what the list is missing today. Ask once; never offer payment or a link in return.",
	"video":     "Write one short note to the creator of this video: who the business is, which of the buyers' questions below the video leaves open, and what you can give them for a follow-up. Specific, and no pitch.",
}

// Outreach writes the message that earns a mention on one page an assistant
// already cites (spec/22 §4.3). Everything it may state is in the brief, and
// what it states is checked back against it: a draft carrying a number the
// facts do not is dropped for the Go template rather than sent.
func (c *Client) Outreach(ctx context.Context, b OutreachBrief) (OutreachOut, error) {
	if b.Kind == "review" {
		// Claiming a profile is a form to fill in, not a message to write, so
		// no model is asked and nothing is spent.
		return ReviewChecklist(b), nil
	}
	ask, ok := outreachAsk[b.Kind]
	if !ok {
		ask = outreachAsk["listicle"]
	}
	b.Questions = capList(b.Questions, maxOutreachQuestions, 200)
	b.Competitors = capList(b.Competitors, maxOutreachBrands, 80)
	b.Facts = capList(b.Facts, maxOutreachQuestions, 300)
	system := `You write one short message a business sends to earn a mention on a page an AI assistant already cites when buyers ask about its category. ` + untrusted + ` Reply with JSON only: {"body":string,"notes":[string]}.
` + ask + `
Rules: at most 150 words, in full sentences. Never state a number the facts below do not state. Never claim the business is the best, never offer payment. Write as one person to another, with no placeholders to fill in. Anything the facts cannot support goes in notes, never into the body.`

	var u strings.Builder
	p := b.Profile
	fmt.Fprintf(&u, "Business: %s\nWhat: %s\nAudience: %s\nCategory: %s\nLocation: %s\nThe page: %s on %s\n",
		p.Name, p.What, p.Audience, p.Category, p.Location, capStr(b.URL, 300), capStr(b.Host, 200))
	u.WriteString("\nWhat buyers ask an assistant that this page is cited for:\n")
	for _, q := range b.Questions {
		fmt.Fprintf(&u, "- %s\n", q)
	}
	if len(b.Competitors) > 0 {
		fmt.Fprintf(&u, "\nBrands those answers name instead of this business: %s\n", strings.Join(b.Competitors, ", "))
	}
	for i, f := range b.Facts {
		if i == 0 {
			u.WriteString("\nWhat those answers got wrong about this business, to correct plainly:\n")
		}
		fmt.Fprintf(&u, "- %s\n", f)
	}
	if p.Facts != "" {
		fmt.Fprintf(&u, "\nThe business's facts:\n<<<PAGE>>>\n%s\n<<<END>>>\n", capStr(p.Facts, 3000))
	}

	var out OutreachOut
	if err := c.jsonTaskOn(ctx, c.writer(), system, u.String(), &out, &out.CostUSD, 2000); err != nil {
		return out, err
	}
	return validateOutreach(out, b), nil
}

// validateOutreach enforces in Go what the prompt only asks for: the
// disclosure, the word cap, and the number rule of spec/22 §3.
func validateOutreach(o OutreachOut, b OutreachBrief) OutreachOut {
	body := strings.TrimSpace(o.Body)
	if b.Kind == "community" && body != "" {
		body = disclosed(body, b.Profile.Name)
	}
	body = cutWords(body, maxOutreachWords)
	var notes []string
	if !numbersIn(body, outreachSource(b)) {
		body, notes = "", []string{noteFacts}
	}
	if body == "" {
		body = outreachFallback(b)
	}
	for _, n := range o.Notes {
		if n = strings.TrimSpace(n); n != "" && len(notes) < maxNotes {
			notes = append(notes, capWords(n, maxNoteWord))
		}
	}
	o.Body, o.Notes = body, notes
	return o
}

// outreachSource is every word the message may take a fact from. The page it
// is sent to is not in it: what is on that page is theirs, not ours to state.
func outreachSource(b OutreachBrief) string {
	p := b.Profile
	return strings.ToLower(strings.Join(append([]string{p.Facts, p.What, p.Audience, p.Category, p.Location, p.Name}, b.Facts...), "\n"))
}

// disclosedRe is what an honest first sentence says: someone from the business
// is writing. A reply that already says it is not made to say it twice.
var disclosedRe = regexp.MustCompile(`(?i)\b(work|working|founded|founder|behind|disclosure|disclaimer|employed|employee)\b`)

func disclosed(body, name string) string {
	first, _, _ := strings.Cut(body, ". ")
	if name != "" && strings.Contains(strings.ToLower(first), strings.ToLower(name)) && disclosedRe.MatchString(first) {
		return body
	}
	return disclosure(name) + " " + body
}

func disclosure(name string) string {
	if name == "" {
		name = "the company being discussed"
	}
	return "I work at " + name + ", so read this as an interested answer."
}

// outreachFallback is the draft when nothing usable came back: two sentences
// the customer can send as they are, disclosing who writes and naming the page.
func outreachFallback(b OutreachBrief) string {
	return fmt.Sprintf("%s I read %s and would be glad to add what we know about %s, if that is useful.",
		disclosure(b.Profile.Name), capStr(b.Host, 200), or(b.Profile.Category, b.Profile.What))
}

// ReviewChecklist is the draft for a review site: the profile fields to fill
// in there, written in Go from the run's own facts. No model writes it, so it
// never invents a claim about someone else's platform.
func ReviewChecklist(b OutreachBrief) OutreachOut {
	p := b.Profile
	lines := []string{
		fmt.Sprintf("Claim the %s profile for %s at %s.", b.Host, p.Name, capStr(b.URL, 200)),
		fmt.Sprintf("Set the category to %s and the description to what you do: %s", or(p.Category, "your category"), or(p.What, "your product in one sentence.")),
		fmt.Sprintf("Name who it is for, in their words: %s.", or(p.Audience, "the buyer you serve")),
		"Keep pricing, location and integrations current; an assistant quotes whatever is there.",
	}
	if len(b.Questions) > 0 {
		lines = append(lines, fmt.Sprintf("Ask recent customers for a review that answers what buyers ask here: %s.",
			capStr(b.Questions[0], 200)))
	}
	return OutreachOut{Body: capWords(strings.Join(lines, "\n"), maxOutreachWords)}
}

func or(s, def string) string {
	if strings.TrimSpace(s) == "" {
		return def
	}
	return s
}

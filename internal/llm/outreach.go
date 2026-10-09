package llm

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"geo/internal/match"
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
	Body    string       `json:"body"`
	Notes   []string     `json:"notes"`
	Row     *OutreachRow `json:"row,omitempty"` // a listicle's table row; nil when not asked for or dropped
	CostUSD float64      `json:"-"`
}

// OutreachRow is one row in a roundup's own shape (spec/32 §2): what a list's
// author pastes far more often than they rewrite a pitch.
type OutreachRow struct {
	BestFor    string `json:"best_for"`
	Wins       string `json:"wins"`
	FallsShort string `json:"falls_short"`
}

const (
	maxOutreachWords     = 150
	maxOutreachQuestions = 8
	maxOutreachBrands    = 5
	maxRowWords          = 25

	noteFacts = "removed: a number the facts do not state"
	noteRow   = "removed: the row's short side was not a fact"
)

// outreachAsk is the message each kind of page earns a mention with. "other"
// takes the listicle form: a page that lists products is what it usually is.
var outreachAsk = map[string]string{
	"community": "Write one reply to post in this thread. Open with a sentence saying plainly that you work for the business, then answer the question the thread asks and add one fact from the business's facts that the thread does not have. No links, no pitch, no sign-off.",
	"listicle":  "Write one short email asking whoever keeps this page to include the business in it. Name the page, say which of the buyers' questions below the business answers, and give one line on what the list is missing today. Ask once; never offer payment or a link in return.",
	"video":     "Write one short note to the creator of this video: who the business is, which of the buyers' questions below the video leaves open, and what you can give them for a follow-up. Specific, and no pitch.",
}

// outreachRowAsk is the row a roundup's author can paste into their table.
const outreachRowAsk = `Also write "row": the business's entry for this page's table. best_for: who the business suits, from What and Buyer. wins: which of the buyers' questions below it answers, and how, from the facts. falls_short: a real limit of the business or its plan that its facts state. Each is one sentence of at most 25 words. A row whose falls_short is empty, flattering or not in the facts is dropped.`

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
	shape, rowAsk := `{"body":string,"notes":[string]}`, ""
	if b.Kind == "listicle" {
		shape = `{"body":string,"notes":[string],"row":{"best_for":string,"wins":string,"falls_short":string}}`
		rowAsk = "\n" + outreachRowAsk
	}
	system := `You write one short message a business sends to earn a mention on a page an AI assistant already cites when buyers ask about its category. ` + untrusted + ` Reply with JSON only: ` + shape + `.
` + ask + rowAsk + `
Rules: at most 150 words, in full sentences. Never state a number the facts below do not state. Never claim the business is the best, never offer payment. Write as one person to another, with no placeholders to fill in. Anything the facts cannot support goes in notes, never into the body.`

	var u strings.Builder
	p := b.Profile
	fmt.Fprintf(&u, "Business: %s\nWhat: %s\nAudience: %s\nCategory: %s\nLocation: %s\n",
		p.Name, p.What, p.Audience, p.Category, p.Location)
	if p.Buyer != "" {
		fmt.Fprintf(&u, "Buyer: %s\n", capStr(p.Buyer, 300))
	}
	fmt.Fprintf(&u, "The page: %s on %s\n", capStr(b.URL, 300), capStr(b.Host, 200))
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
	if err := c.jsonTaskOn(ctx, c.writer(), system+p.languageLine(), u.String(), &out, &out.CostUSD, 2000); err != nil {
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
	row, ok := validRow(o.Row, b)
	if !ok {
		notes = append(notes, noteRow)
	}
	for _, n := range o.Notes {
		if n = strings.TrimSpace(n); n != "" && len(notes) < maxNotes {
			notes = append(notes, capWords(n, maxNoteWord))
		}
	}
	o.Body, o.Notes, o.Row = body, notes, row
	return o
}

// validRow keeps a listicle's row only when every cell is capped, every number
// is in the facts, and the short side states something the facts do. The Go
// fallback row would have an empty short side, so a dropped row is omitted,
// never invented. ok is false only when a row came back and was dropped.
func validRow(r *OutreachRow, b OutreachBrief) (row *OutreachRow, ok bool) {
	if b.Kind != "listicle" || r == nil || *r == (OutreachRow{}) {
		return nil, true
	}
	c := OutreachRow{
		BestFor:    capWords(strings.TrimSpace(r.BestFor), maxRowWords),
		Wins:       capWords(strings.TrimSpace(r.Wins), maxRowWords),
		FallsShort: capWords(strings.TrimSpace(r.FallsShort), maxRowWords),
	}
	src := outreachSource(b)
	if c.FallsShort == "" || !numbersIn(c.BestFor+" "+c.Wins+" "+c.FallsShort, src) ||
		!sharesWord(c.FallsShort, src+" "+b.Profile.Buyer, b.Profile.Name) {
		return nil, false
	}
	return &c, true
}

// sharesWord reports whether s uses a word of five letters or more, other than
// the business's name, that the source also uses: a short side that shares no
// word with the facts states nothing the customer can check.
// ponytail: one shared word is a weak test of "a fact"; a judge label is the
// upgrade if flattering rows that reuse a fact word get through.
func sharesWord(s, source, name string) bool {
	have := map[string]bool{}
	for _, w := range strings.Fields(match.Normalize(source)) {
		have[w] = true
	}
	skip := match.Normalize(name)
	for _, w := range strings.Fields(match.Normalize(s)) {
		if len(w) >= 5 && w != skip && have[w] {
			return true
		}
	}
	return false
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

package rating

import (
	"fmt"
	"strings"

	"geo/internal/engine"
	"geo/internal/llm"
	"geo/internal/match"
)

// Recognition is one engine's answer to the business's own name: does it
// know what this is, and does it get it right. Measured apart from the
// score, which is about being named when nobody typed the name. See
// spec/18-known-by-name.md.
type Recognition struct {
	Engine   string
	Query    string
	Missing  bool
	Searched bool
	Cited    bool   // the engine read the business's own site
	Verdict  string // known|partial|confused|unknown; "" when the judge did not answer
	Summary  string // what the engine thinks the business is, in its own terms
	Claims   []llm.Claim
}

// EngineLabel is how an engine is named to a customer.
var EngineLabel = map[string]string{
	"chatgpt": "ChatGPT", "gemini": "Gemini", "perplexity": "Perplexity",
	"aio": "Google AI Overviews", "claude": "Claude", "grok": "Grok",
}

// Label names an engine to a customer; an unknown engine is capitalised.
func Label(engine string) string {
	if l, ok := EngineLabel[engine]; ok {
		return l
	}
	if engine == "" {
		return engine
	}
	return strings.ToUpper(engine[:1]) + engine[1:]
}

// brandedQuery is the one question asked by name. Built here, never by the
// model; the domain disambiguates a common name without steering the answer.
func brandedQuery(p llm.Profile, domain string) string {
	return fmt.Sprintf("What is %s (%s) and what does it do?", p.Name, domain)
}

// recognition turns the branded answers and the judge's verdicts into rows.
// A missing answer has no verdict; a judge that did not answer leaves the
// verdict empty, which the page reads as "the check did not complete".
func recognition(as []engine.Answer, js []llm.Recognized, m *match.Matcher) []Recognition {
	out := make([]Recognition, 0, len(as))
	for i, a := range as {
		x := Recognition{Engine: a.Engine, Query: a.Query, Missing: a.Err != ""}
		if !x.Missing {
			x.Searched, x.Cited = a.Searched, m.Cited(a.CitedURLs)
			if i < len(js) {
				x.Verdict, x.Summary, x.Claims = js[i].Verdict, js[i].Summary, js[i].Claims
			}
		}
		out = append(out, x)
	}
	return out
}

// RecognitionHeadline is the one sentence for the card and the mail: how
// many engines know the business by name, and what the others did instead.
func RecognitionHeadline(r *Rating) string {
	if len(r.Recognition) == 0 {
		return ""
	}
	var known, partial, confused, unknown []string
	judged := 0
	for _, x := range r.Recognition {
		if x.Missing {
			continue
		}
		switch x.Verdict {
		case "known":
			known = append(known, Label(x.Engine))
		case "partial":
			known = append(known, Label(x.Engine))
			partial = append(partial, Label(x.Engine))
		case "confused":
			confused = append(confused, Label(x.Engine))
		case "unknown":
			unknown = append(unknown, Label(x.Engine))
		default:
			continue
		}
		judged++
	}
	if judged == 0 {
		return "The name check did not complete this run."
	}
	var b strings.Builder
	switch {
	case len(known) == 0:
		fmt.Fprintf(&b, "No engine knows %s by name yet.", r.Profile.Name)
	case len(known) == 1:
		fmt.Fprintf(&b, "1 of %d engines knows %s by name.", judged, r.Profile.Name)
	default:
		fmt.Fprintf(&b, "%d of %d engines know %s by name.", len(known), judged, r.Profile.Name)
	}
	for _, x := range r.Recognition {
		if x.Verdict == "confused" && x.Summary != "" {
			fmt.Fprintf(&b, " %s confuses it with %s.", Label(x.Engine), strings.TrimSuffix(x.Summary, "."))
		}
	}
	if n := len(confused) - countSummaries(r, "confused"); n > 0 {
		fmt.Fprintf(&b, " %s %s it with something else.", list(namesWithoutSummary(r, "confused")), plural(n, "confuses", "confuse"))
	}
	if len(unknown) > 0 {
		fmt.Fprintf(&b, " %s %s never heard of it.", list(unknown), plural(len(unknown), "has", "have"))
	}
	if len(partial) > 0 {
		fmt.Fprintf(&b, " %s %s a detail wrong.", list(partial), plural(len(partial), "gets", "get"))
	}
	return b.String()
}

func countSummaries(r *Rating, verdict string) int {
	n := 0
	for _, x := range r.Recognition {
		if x.Verdict == verdict && x.Summary != "" {
			n++
		}
	}
	return n
}

func namesWithoutSummary(r *Rating, verdict string) []string {
	var out []string
	for _, x := range r.Recognition {
		if x.Verdict == verdict && x.Summary == "" {
			out = append(out, Label(x.Engine))
		}
	}
	return out
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// list joins names the way a sentence does: "A", "A and B", "A, B and C".
func list(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// recognitionGaps names the engines that do not know the business: the
// unknown ones by label, the confused ones as a phrase saying with what.
func recognitionGaps(r *Rating) (unknown, confused []string) {
	for _, x := range r.Recognition {
		switch x.Verdict {
		case "unknown":
			unknown = append(unknown, Label(x.Engine))
		case "confused":
			with := "something else"
			if x.Summary != "" {
				with = strings.TrimSuffix(x.Summary, ".")
			}
			confused = append(confused, Label(x.Engine)+" confuses it with "+with)
		}
	}
	return unknown, confused
}

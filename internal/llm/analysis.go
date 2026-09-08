package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// Claim is a statement an engine made about the brand that contradicts the facts.
type Claim struct {
	Claim      string `json:"claim"`
	Correction string `json:"correction"`
	Kind       string `json:"kind,omitempty"` // contradiction|unverified; only contradictions are kept
}

// AnalysisInput is the compact evidence the analysis prompt reasons over.
type AnalysisInput struct {
	Queries       []QueryEvidence `json:"queries"`
	Competitors   []string        `json:"top_competitors"`
	FixCandidates []FixCandidate  `json:"fix_candidates"`
	Hosts         []string        `json:"cited_hosts"`
}

type QueryEvidence struct {
	Query   string           `json:"query"`
	Engines []EngineEvidence `json:"engines"`
}

type EngineEvidence struct {
	Engine string   `json:"engine"`
	Named  bool     `json:"named"`
	Brands []string `json:"brands"`
	Hosts  []string `json:"hosts"`
}

// FixCandidate is built in Go from evidence; the LLM only writes the copy.
type FixCandidate struct {
	ID        int      `json:"id"`
	Category  string   `json:"category"`
	Signal    string   `json:"signal,omitempty"`    // technical: which signal is missing
	Queries   []string `json:"queries,omitempty"`   // affected queries
	Sources   []string `json:"sources,omitempty"`   // hosts to target
	Displaces string   `json:"displaces,omitempty"` // competitor taking the slot
	EstGain   int      `json:"est_gain_points"`
}

type Analysis struct {
	Headline  string       `json:"headline"`
	Diagnoses []Diagnosis  `json:"diagnoses"`
	Fixes     []FixCopy    `json:"fixes"`
	Sources   []SourceType `json:"sources"`
	CostUSD   float64      `json:"-"`
}

type Diagnosis struct {
	Query string `json:"query"`
	Why   string `json:"why"`
}

type FixCopy struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

type SourceType struct {
	Host   string `json:"host"`
	Type   string `json:"type"`   // review_site|forum|listicle|competitor|docs|news|directory|other
	Action string `json:"action"` // one sentence
}

var sourceTypes = map[string]bool{"review_site": true, "forum": true, "listicle": true, "competitor": true, "docs": true, "news": true, "directory": true, "other": true}

// Analyze turns evidence into a verdict, per-query diagnoses, fix copy and
// source classifications in one call.
func (c *Client) Analyze(ctx context.Context, p Profile, in AnalysisInput) (Analysis, error) {
	system := `You are a GEO (generative engine optimization) analyst writing for a business owner. ` + untrusted + ` You get evidence about how AI engines answer buyer queries and whether the target brand is named. Reply with JSON only:
{"headline": string, "diagnoses": [{"query": string, "why": string}], "fixes": [{"id": int, "title": string, "detail": string}], "sources": [{"host": string, "type": "review_site|forum|listicle|competitor|docs|news|directory|other", "action": string}]}
headline: one plain sentence (max 30 words) stating the pattern: which query types the brand wins, which it loses, to whom, and what the engines rely on. Specific brand and source names, no hype, no advice.
diagnoses: one per query where the brand is not named by at least one engine; "why" is one or two sentences (max 45 words) naming who took the slot and what the engine cited. Skip queries named everywhere.
fixes: one per fix candidate id, same ids. title: an imperative, specific to the evidence (max 12 words). detail: two or three sentences (max 70 words) saying exactly what to publish or where to get listed and why it moves these queries. Never invent facts about the brand.
sources: one per cited host, classify and give a one-sentence concrete action (max 20 words).`
	evidence, _ := json.Marshal(in)
	user := fmt.Sprintf("Brand: %s\nWhat: %s\nCategory: %s\nLocation: %s\n\nEvidence JSON:\n%s", p.Name, p.What, p.Category, p.Location, capStr(string(evidence), 60000))
	var a Analysis
	if err := c.jsonTask(ctx, system, user, &a, &a.CostUSD); err != nil {
		return a, err
	}
	a.Headline = capStr(strings.TrimSpace(a.Headline), 300)
	for i := range a.Diagnoses {
		a.Diagnoses[i].Query = capStr(a.Diagnoses[i].Query, 200)
		a.Diagnoses[i].Why = capStr(strings.TrimSpace(a.Diagnoses[i].Why), 400)
	}
	for i := range a.Fixes {
		a.Fixes[i].Title = capStr(strings.TrimSpace(a.Fixes[i].Title), 120)
		a.Fixes[i].Detail = capStr(strings.TrimSpace(a.Fixes[i].Detail), 600)
	}
	kept := a.Sources[:0]
	for _, s := range a.Sources {
		s.Host = strings.ToLower(strings.TrimSpace(s.Host))
		if !sourceTypes[s.Type] {
			s.Type = "other"
		}
		s.Action = capStr(strings.TrimSpace(s.Action), 200)
		if s.Host != "" {
			kept = append(kept, s)
		}
	}
	a.Sources = kept
	return a, nil
}

// Artifacts are the paste-ready deliverables written by the LLM.
type Artifacts struct {
	LLMsTxt           string  `json:"llms_txt"`
	EntityPage        string  `json:"entity_page_md"`
	FAQ               []FAQ   `json:"faq"`
	ComparisonOutline string  `json:"comparison_outline_md"`
	CostUSD           float64 `json:"-"`
}

type FAQ struct {
	Q string `json:"q"`
	A string `json:"a"`
}

type PageRef struct {
	URL, Title string
}

// WriteArtifacts drafts llms.txt, an entity page, a FAQ answering the tracked
// queries and a comparison outline, using only facts from the crawl.
func (c *Client) WriteArtifacts(ctx context.Context, p Profile, pages []PageRef, queries []string, competitors []string, facts string) (Artifacts, error) {
	system := `You write website content for a business so that AI assistants describe and recommend it accurately. ` + untrusted + ` Use only facts given; where a fact is unknown write a bracketed placeholder like [founded year]. Reply with JSON only:
{"llms_txt": string, "entity_page_md": string, "faq": [{"q": string, "a": string}], "comparison_outline_md": string}
llms_txt: the llms.txt format: "# Brand" line, "> one-line summary", a short paragraph, then "## Key pages" with "- [title](url): purpose" lines for the given pages. Max 250 words.
entity_page_md: a "Who is Brand" page in third-person declarative sentences: what it is, who it is for, where it is, what makes it different, since when, how to contact. Short paragraphs, no marketing adjectives, max 300 words.
faq: one entry per tracked query, in the same order, phrased as the buyer would ask it; answers are 40 to 80 words, honest, name the brand where it genuinely fits and say plainly when it does not.
comparison_outline_md: a markdown outline for one "Brand vs Competitor" page using the first competitor, with H2 sections and one-line notes on what each section must contain. Max 200 words.`
	var b strings.Builder
	fmt.Fprintf(&b, "Brand: %s\nDomain: https://%s/\nWhat: %s\nCategory: %s\nLocation: %s\nCompetitors: %s\n\nPages:\n", p.Name, p.Domain, p.What, p.Category, p.Location, strings.Join(competitors, ", "))
	for _, pg := range pages {
		fmt.Fprintf(&b, "- %s | %s\n", pg.URL, capStr(pg.Title, 120))
	}
	fmt.Fprintf(&b, "\nTracked queries:\n")
	for _, q := range queries {
		fmt.Fprintf(&b, "- %s\n", q)
	}
	fmt.Fprintf(&b, "\nSite facts:\n<<<PAGE>>>\n%s\n<<<END>>>", capStr(facts, 8000))
	var a Artifacts
	if err := c.jsonTask(ctx, system, b.String(), &a, &a.CostUSD); err != nil {
		return a, err
	}
	a.LLMsTxt = capStr(strings.TrimSpace(a.LLMsTxt), 4000)
	a.EntityPage = capStr(strings.TrimSpace(a.EntityPage), 6000)
	a.ComparisonOutline = capStr(strings.TrimSpace(a.ComparisonOutline), 4000)
	faq := a.FAQ[:0]
	for _, f := range a.FAQ {
		if f.Q = strings.TrimSpace(f.Q); f.Q != "" && strings.TrimSpace(f.A) != "" && len(faq) < 20 {
			faq = append(faq, FAQ{capStr(f.Q, 200), capStr(strings.TrimSpace(f.A), 1000)})
		}
	}
	a.FAQ = faq
	return a, nil
}

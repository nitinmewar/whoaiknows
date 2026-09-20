package rating

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"geo/internal/llm"
)

// Artifact is a paste-ready deliverable.
type Artifact struct {
	Kind    string // jsonld_org|llms_txt|entity_page|faq_page|jsonld_faq|comparison
	Title   string
	Lang    string // json|markdown|text
	Content string
}

func orgJSONLD(p llm.Profile, domain string) string {
	obj := map[string]any{
		"@context":    "https://schema.org",
		"@type":       "Organization",
		"name":        p.Name,
		"url":         "https://" + domain + "/",
		"description": p.What,
	}
	if loc := strings.TrimSpace(p.Location); loc != "" && !strings.EqualFold(loc, "global") {
		obj["address"] = map[string]any{"@type": "PostalAddress", "addressLocality": loc}
	}
	if len(p.Aliases) > 0 {
		obj["alternateName"] = p.Aliases
	}
	b, _ := json.MarshalIndent(obj, "", "  ")
	return string(b)
}

func faqJSONLD(faq []llm.FAQ) string {
	var entities []map[string]any
	for _, f := range faq {
		entities = append(entities, map[string]any{
			"@type":          "Question",
			"name":           f.Q,
			"acceptedAnswer": map[string]any{"@type": "Answer", "text": f.A},
		})
	}
	b, _ := json.MarshalIndent(map[string]any{"@context": "https://schema.org", "@type": "FAQPage", "mainEntity": entities}, "", "  ")
	return string(b)
}

func faqMarkdown(name string, faq []llm.FAQ, gaps []llm.Gap) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s: questions buyers ask\n\n", name)
	for _, f := range faq {
		fmt.Fprintf(&b, "## %s\n\n%s\n\n", f.Q, f.A)
	}
	if len(gaps) > 0 {
		// Not part of the page to publish: the questions the site cannot
		// answer yet, and the fact each one needs. Work, not copy.
		b.WriteString("---\n\n## Not answerable from your site yet\n\nBuyers ask these, and nothing on the site answers them. State the missing fact somewhere quotable, then add the entry.\n\n")
		for _, g := range gaps {
			fmt.Fprintf(&b, "- %s Missing: %s\n", g.Q, g.Missing)
		}
	}
	return strings.TrimSpace(b.String())
}

// ValidateJSONLD is the structural check behind acceptance criterion 4:
// valid JSON, schema.org context, expected type, required properties present.
func ValidateJSONLD(s, typ string, required ...string) error {
	var obj map[string]any
	if err := json.Unmarshal([]byte(s), &obj); err != nil {
		return err
	}
	if ctx, _ := obj["@context"].(string); !strings.Contains(ctx, "schema.org") {
		return errors.New("missing schema.org @context")
	}
	if t, _ := obj["@type"].(string); t != typ {
		return fmt.Errorf("@type %q, want %q", t, typ)
	}
	for _, k := range required {
		switch v := obj[k].(type) {
		case string:
			if strings.TrimSpace(v) == "" {
				return fmt.Errorf("empty %q", k)
			}
		case []any:
			if len(v) == 0 {
				return fmt.Errorf("empty %q", k)
			}
		case nil:
			return fmt.Errorf("missing %q", k)
		}
	}
	return nil
}

// buildArtifacts assembles the deliverables; text parts come from the LLM and
// may be empty when that call failed.
func buildArtifacts(r *Rating, a llm.Artifacts) []Artifact {
	var out []Artifact
	if s := orgJSONLD(r.Profile, r.Domain); ValidateJSONLD(s, "Organization", "name", "url", "description") == nil {
		out = append(out, Artifact{"jsonld_org", "Organization JSON-LD", "json", s})
	}
	if a.LLMsTxt != "" {
		out = append(out, Artifact{"llms_txt", "llms.txt", "markdown", a.LLMsTxt})
	}
	if a.EntityPage != "" {
		out = append(out, Artifact{"entity_page", "Who is " + r.Profile.Name, "markdown", a.EntityPage})
	}
	if len(a.FAQ) > 0 {
		out = append(out, Artifact{"faq_page", "FAQ page", "markdown", faqMarkdown(r.Profile.Name, a.FAQ, a.Gaps)})
		if s := faqJSONLD(a.FAQ); ValidateJSONLD(s, "FAQPage", "mainEntity") == nil {
			out = append(out, Artifact{"jsonld_faq", "FAQPage JSON-LD", "json", s})
		}
	}
	if a.ComparisonPage != "" {
		out = append(out, Artifact{"comparison", "Comparison page draft", "markdown", a.ComparisonPage})
	}
	return out
}

// Paste is the block that implements a fix, ready to paste, and the label for
// it. The audit's findings carry their own content on Fix.Artifact; every
// other fix carries the KIND of one of the run's artifacts, looked up here.
// A rewrite has no block of its own — it is a draft the customer opens.
//
// It lives here because fromAudit does, so the one rule about which fixes
// carry their content inline is not written down twice.
// ponytail: frontend/src/components/app/FixCard.tsx has the same selection in
// artifactBody(); it reads this instead when spec/26 §7 PR 1 moves the card's
// derived text into Go. Move it, do not copy it.
func (f Fix) Paste(artifacts []Artifact) (title, body string, ok bool) {
	switch {
	case f.Artifact == "" || strings.HasPrefix(f.Key, "rewrite:"):
		return "", "", false
	case fromAudit(f.Key):
		switch {
		case strings.HasPrefix(f.Key, "broken:"):
			title = "The pages"
		case f.Key == "sitemap":
			title = "Your robots.txt, corrected"
		default:
			title = "The setting"
		}
		return title, f.Artifact, true
	}
	for _, a := range artifacts {
		if a.Kind == f.Artifact {
			if a.Title == "" {
				return "Ready to paste", a.Content, true
			}
			return a.Title, a.Content, true
		}
	}
	return "", "", false
}

package rating

import (
	"strings"
	"testing"

	"geo/internal/crawl"
	"geo/internal/llm"
)

// The generated FAQ and entity page must pass the very checks they are the fix
// for: question headings, a 100 to 170 word citable block, and a definition.
func TestArtifactsSatisfyTheSignalsTheyFix(t *testing.T) {
	r, _ := fixture()
	block := strings.Repeat("word ", 130)
	arts := buildArtifacts(r, llm.Artifacts{
		EntityPage: "Acme Widgets is a Berlin maker of industrial widgets. " + block,
		FAQ:        []llm.FAQ{{Q: "What are the best widgets for teams?", A: block}},
	})
	byKind := map[string]Artifact{}
	for _, a := range arts {
		byKind[a.Kind] = a
	}
	faq := byKind["faq_page"].Content
	pages := []crawl.Page{markdownPage(faq)}
	sig, detail := crawl.ContentSignals(pages)
	if !sig.QuestionHeadings || detail.QuestionHeading != "What are the best widgets for teams?" {
		t.Fatalf("FAQ headings must read as questions: %+v", detail)
	}
	if !sig.CitableBlock || detail.CitableWords != 130 {
		t.Fatalf("FAQ answers must be citable blocks: %+v", detail)
	}
	entity := byKind["entity_page"].Content
	if !crawl.HasDefinition(entity, []string{"acme widgets"}) {
		t.Fatalf("entity page must open with a definition: %.80q", entity)
	}
}

// markdownPage turns generated markdown into the same shape the crawler
// produces, so an artifact can be checked with the real signal code.
func markdownPage(md string) crawl.Page {
	var p crawl.Page
	for _, block := range strings.Split(md, "\n\n") {
		block = strings.TrimSpace(block)
		switch {
		case block == "":
		case strings.HasPrefix(block, "#"):
			p.Headings = append(p.Headings, strings.TrimSpace(strings.TrimLeft(block, "# ")))
		default:
			p.Paragraphs = append(p.Paragraphs, block)
		}
	}
	p.Text = md
	return p
}

func TestFAQArtifactListsTheGaps(t *testing.T) {
	r := &Rating{Domain: "hirepal.ai", Profile: llm.Profile{Name: "HirePal"}}
	arts := buildArtifacts(r, llm.Artifacts{
		FAQ:  []llm.FAQ{{Q: "How does HirePal screen resumes?", A: "HirePal screens resumes by scoring skills against the role."}},
		Gaps: []llm.Gap{{Q: "What does HirePal cost?", Missing: "A price or a pricing page."}},
	})
	var faq string
	for _, a := range arts {
		if a.Kind == "faq_page" {
			faq = a.Content
		}
	}
	if !strings.Contains(faq, "## How does HirePal screen resumes?") || !strings.Contains(faq, "Not answerable from your site yet") || !strings.Contains(faq, "What does HirePal cost? Missing: A price or a pricing page.") {
		t.Fatalf("faq page:\n%s", faq)
	}
	// The JSON-LD carries the entries only, never the work list.
	for _, a := range arts {
		if a.Kind == "jsonld_faq" && strings.Contains(a.Content, "Not answerable") {
			t.Fatal("gaps leaked into FAQPage JSON-LD")
		}
	}
}

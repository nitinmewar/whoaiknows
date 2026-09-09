# Spec 11: Prompts, not keywords; FAQs that earn a citation (proposed 2026-09-09)

A run for a startup hiring platform tracked "best hiring platform for
startups in India" and produced a FAQ entry titled exactly that, answered
with the brand's own name, padded to length, with "[pricing]" and "the
provided facts do not" in customer-facing copy. Nobody types that query into
an assistant and no assistant would quote that answer. Both come from a
search-engine mindset the prompts still carried.

## Decisions
- **Tracked queries are what a person types into an assistant.** First
  person, their situation or constraint, a full question or request of 12
  to 30 words: "I'm hiring my first two engineers for my startup in
  Bangalore, which platforms should I use?" Never a keyword string. Spec 08's
  other rules stand: no brand names, audience-anchored, one intent each.
  Existing tracked lists are not rewritten.
- **A FAQ entry exists only where the site's facts support a specific
  answer.** A "best X" question is never answered with the brand's name; it
  is reframed as the question the business can credibly answer, in the
  buyer's words. Several buyer questions may fold into one entry. Four to
  eight entries, not one per query.
- **What the facts cannot answer is a content gap, not a fake entry.** The
  model returns those questions with the fact the site would need to state;
  the FAQ artifact lists them at the end so the customer knows what to write.
- **Answers are citable and honest.** 100 to 160 words, one paragraph, the
  first sentence answers directly and names the business, each entry covers
  a different aspect, unknowns are left out. Go drops any answer carrying a
  bracketed placeholder or meta-commentary about the facts, so the model's
  slip never reaches the page.
- **Competitors are options, not mentions.** The judge lists the brands an
  answer offers the buyer as an option for their need, not tools mentioned
  in passing and not the sites it cites. Google Forms is not a hiring
  competitor because an answer said "use a form".

## Tests, written first
- `llm`: the query prompt asks for first-person prompts of 12 to 30 words
  and no longer caps at 12; the FAQ call keeps entries with real answers,
  drops one with a placeholder and one with meta-commentary, and returns the
  gaps; the judge prompt defines brands as options.
- `rating`: the FAQ artifact ends with the gaps section when there are any.
- Live (`GEO_LIVE=1`): the hiring-platform profile yields conversational
  prompts and a FAQ with no bracket and no "facts" phrasing.

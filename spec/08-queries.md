# Spec 08: Query quality (proposed 2026-09-09)

The ten queries are the product: every score, competitor and fix hangs off
them. A run for a resume builder produced "is GoResume worth it", "GoResume
alternatives" and "resume builder for small teams". The first two name the
brand, so the answer names the brand by construction and measures nothing.
The third is a template from another market: nobody buys a resume builder
for a team.

## Decisions
- **No brand names, enforced in Go.** The prompt says it, and `Queries` also
  drops any query containing the business name, an alias or the domain
  (`match.Aliases`, the same rule the mention matcher uses). The model is
  asked for three extra so the list is still full after the filter; fewer
  than half surviving is an error, as before. The one branded form that is a
  real buying moment, "[competitor] alternatives", is allowed once.
- **The prompt anchors on the audience, not on templates.** The profile
  gains `audience` (who buys, one phrase). The query prompt asks for
  questions that audience would type, forbids borrowing forms from other
  markets (no "for teams" for a product individuals buy, no location for a
  global tool), and asks for a spread of moments: discovering the category,
  comparing approaches within it, checking fit for a specific case, price
  and free options, and a problem the product is one answer to.
- **Existing tracked lists are not rewritten.** A customer's queries are
  theirs; the Queries page is where they replace the bad ones.

## Tests, written first
- `llm`: branded and alias-carrying queries are dropped and the list is
  still `n` long; duplicates collapse; the prompt names the audience and
  carries no template phrases; too few survivors is an error.
- Live (`GEO_LIVE=1`): a resume-builder profile yields ten queries with no
  brand name and no team or enterprise framing.

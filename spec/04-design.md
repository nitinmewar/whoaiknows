# Spec 04: Design system (approved 2026-09-08)

The app follows the light, airy dashboard language of peec.ai, with the data
density of Profound where it earns its place. One system for the public rating
pages and the paid app, so the free rating and the product feel like one thing.

## Decisions
- **Light ground, white cards, hairline borders.** Cards are defined by a 1px
  border, not a shadow. Shadows appear only on things that float (menus, the
  landing page's product preview).
- **Monochrome actions, colour reserved for data.** Primary buttons are
  near-black in light mode and near-white in dark. Blue is for links and
  selection, never for a call to action. This is what makes the data colours
  read as data.
- **Red and green mean change or state, never decoration.** A delta, a pass, a
  fail. Nothing else may use them.
- **Category vocabulary.** Visibility, Position, Sentiment, matching what buyers
  see in peec and Profound. Our 0 to 100 number stays "score".

## Tokens (`frontend/src/theme.ts`)
| role | light | dark |
|---|---|---|
| page | `#fafafa` | `#0d0d0e` |
| card | `#ffffff` | `#161617` |
| border | `#e6e6e6` | `#282829` |
| text primary | `#18181b` | `#f4f4f5` |
| text secondary | `#71717a` | `#a1a1aa` |
| action (buttons) | `#18181b` | `#fafafa` |
| link / selected | `#2a78d6` | `#3987e5` |
| good | `#15803d` | `#4ade80` |
| bad | `#b91c1c` | `#f87171` |
| warn | `#b45309` | `#fbbf24` |

Radii: cards 12, controls 8, chips and pills full. Type: Geist, with Geist Mono
for every number, so figures line up in tables and stat rows.

## Data colour
The validated categorical palette from the `dataviz` skill's reference instance,
in its documented order, light and dark steps as published:

`#2a78d6 #eb6834 #1baf7a #eda100 #e87ba4 #008300 #4a3aa7 #e34948`

Rules that come with it: hues are assigned in fixed order and never cycled;
colour follows the brand, not its rank, so filtering does not repaint the
survivors; the customer's own brand always takes slot 1 and draws at 3px against
2px for competitors, because on their own dashboard they are the subject.

## Components (`frontend/src/components/ui.tsx`)
- `Card`, `SectionHeader` for the page rhythm.
- `FilterChip`: pill, icon plus label, for engine and date range.
- `Delta`: signed number in mono, green up, red down, muted when zero.
- `Stat`: label, mono figure, optional delta, for the summary row.
- `BrandMark`: a monogram in a palette colour derived from the name. peec uses
  real favicons, which would mean sending every competitor domain the customer
  tracks to a third-party icon service on page load. A monogram costs nothing,
  leaks nothing and needs no CSP exception.

## Shell
Persistent left sidebar: site name at the top, then Overview, Queries,
Competitors, Runs, Billing. Top bar carries the page title, the filter chips and
Export. Collapses to a horizontal scroller under 900px.

## Borrowed, and why
- Plain-language verdict above the chart (we already had it; peec confirms it).
- Rank within the tracked set ("3rd of 8"), which means more than a raw score.
- Metric tabs inside one chart card rather than three charts.
- Per-metric deltas in the competitor table.
- Filter chips for engine and range.
Not borrowed: real brand logos (privacy, see `BrandMark`), and dark mode as the
primary look (Profound's, but it would split our public pages from the app).

# Spec 04: Design system, v2 (proposed 2026-09-08)

Replaces the v1 approved earlier today. v1 was a token table and a component
list. It said nothing about type sizes, spacing, table anatomy, or how a page is
composed, so every page was assembled ad hoc from MUI defaults and the result
looked like a prototype. v2 is the full system: tokens, a type scale, component
anatomy, page compositions, and the order to ship them in. The reference
rendering lives in the "Who AI Knows Design System" artifact; this file is the
source of truth when they disagree.

Direction, pinned by the owner: peec.ai. Light, quiet chrome, data in colour,
one dashboard that fits on a screen. Profound contributes the rotating-engine
hero and the feature-row layout. Nothing dark-first.

## What is wrong today
1. **Type is too big for a data product.** Body 15, section titles 24, stats 26.
   peec runs tables at 13 and card titles at 14 to 15; the big number is reserved
   for one hero figure per page. Our report reads like a blog post.
2. **No card discipline.** The report is a single column of sections separated
   by 72px of air. Some things are in a Paper, most are not, so the eye has no
   grid to land on.
3. **No metric vocabulary in the UI.** The same number is a stat in one place,
   a chip in another, a mono span in a third. peec has one metric cell and uses
   it everywhere.
4. **Chrome is generic.** A 64px header with two links, a footer sentence. No
   sidebar, no filter bar, no verdict line. The dashboard is a placeholder.
5. **Theme follows the OS on marketing pages**, so the first screenshot a buyer
   sees is a black landing page. peec's marketing is light only.

## Principles
- **The number is the hero, once.** One large figure per page (the score). Every
  other number is 13 to 14px with tabular figures.
- **Chrome is monochrome, data is colour.** Buttons, chips, tabs, nav are black,
  white and grey. Colour appears only on series, deltas, states and tags. One
  exception: engine marks carry their vendor's colour (see `EngineLogo`).
- **Hairline, not shadow.** A card is a 1px border on white over a grey page.
  Shadow is for floating things only: menus, tooltips, the hero's product frame.
- **One grid.** The dashboard is a 12-column bento with a 12px gap. Every card
  spans whole columns. Summary before detail, so the top row answers the
  question and the rest is evidence.
- **Same object, same anatomy.** A table row, a metric cell, a tag look identical
  wherever they appear. New pages compose existing objects.

## Tokens (`frontend/src/theme.ts`)

### Colour
| role | light | dark | use |
|---|---|---|---|
| page | `#f5f5f6` | `#0f0f10` | app and marketing ground |
| card | `#ffffff` | `#18181a` | cards, sidebar-active, inputs |
| sunken | `#f0f0f1` | `#131315` | table header, code, hover |
| border | `#e4e4e7` | `#2a2a2d` | every hairline |
| border strong | `#d4d4d8` | `#3f3f46` | focused input, selected chip |
| text | `#111113` | `#f4f4f5` | primary |
| muted | `#6f6f78` | `#a1a1aa` | secondary, table headers |
| faint | `#a1a1aa` | `#71717a` | placeholders, disabled, axis text |
| action | `#111113` | `#fafafa` | primary button fill |
| action text | `#ffffff` | `#111113` | |
| link | `#2a78d6` | `#3987e5` | links and selection ring only |
| good | `#15803d` | `#4ade80` | delta up, pass, "you" |
| bad | `#b91c1c` | `#f87171` | delta down, fail, wrong claim |
| warn | `#b45309` | `#fbbf24` | past due, partial |
| tooltip | `#1a1a1c` | `#f4f4f5` | floating tooltip ground |

Page grey was `#fafafa` in v1. It is too close to white, so cards did not
separate. `#f5f5f6` is peec's ground and gives white cards an edge without a
shadow.

Tag palette (source type, fix category), pale fill with a darker ink, both
themes tuned by hand not flipped:
| tag | fill light | ink light | fill dark | ink dark |
|---|---|---|---|---|
| blue (UGC, forum) | `#e8f1fc` | `#1d5fb3` | `#14263d` | `#7fb2f0` |
| orange (editorial, listicle) | `#fdeee6` | `#b5471c` | `#3a2116` | `#f0a07f` |
| green (docs, yours) | `#e6f6ee` | `#137a4a` | `#12291d` | `#6fd3a0` |
| violet (competitor) | `#efecfa` | `#5a45b8` | `#221c3b` | `#b1a2ef` |
| grey (other, directory) | `#efeff1` | `#52525b` | `#26262a` | `#a1a1aa` |

### Type
Geist for everything, Geist Mono only for code and the hero score. v1 said mono
for every number; that makes tables look like a terminal. Tables use Geist with
`font-variant-numeric: tabular-nums`, which lines figures up just as well.

| token | size / line | weight | tracking | use |
|---|---|---|---|---|
| display | 56/1.02 (clamp 40 to 64) | 600 | -0.035em | marketing h1 |
| title | 28/1.15 | 600 | -0.025em | marketing h2, report domain |
| page | 20/1.25 | 600 | -0.02em | app page title |
| card | 15/1.3 | 600 | -0.01em | card title, fix title |
| body | 14/1.55 | 400 | 0 | app body, table cells |
| body-lg | 16/1.6 | 400 | 0 | marketing body, report lead |
| small | 13/1.45 | 400 | 0 | table headers, meta, chip labels |
| micro | 11/1.3 | 500 | +0.06em uppercase | eyebrows, footer column labels |
| hero-num | 40 to 64 | 600 mono | -0.04em | score ring, price |
| stat | 24/1.1 | 600 | -0.02em tabular | stat tiles |

### Space, radius, line
- Spacing scale: 4, 8, 12, 16, 20, 24, 32, 48, 64, 96. Card padding 16 (20 on
  the chart card). Grid gap 12. Section gap on marketing 96.
- Radius: card 12, control 8, chip and tag 999, tooltip 10, brand mark 6.
- Borders are always 1px `border`. Focus ring is 2px `link` at 2px offset.
- Shadow, floating only: `0 8px 24px rgba(0,0,0,.12), 0 1px 2px rgba(0,0,0,.08)`.
- App container: sidebar 220, content max 1280. Marketing container 1120.

### Motion
One ease, `cubic-bezier(.16,1,.3,1)`. Durations: 120ms hover and press, 200ms
tab switch, 400ms hero engine fade, 700ms score ring and chart draw, 2400ms hero
engine cycle. Motion appears in exactly four places: score ring fill, chart line
draw on first paint, hero engine rotation, tooltip fade. No scroll-triggered
reveals, and nothing that gates content on an animation: no page or section
fades in from `opacity: 0`, because a frame that never lands leaves the content
invisible. `prefers-reduced-motion` turns all of it off and the hero holds one
engine. The chart draws with an animated clip rect, not a stroke dash, which
`pathLength` does not drive reliably.

## Data colour
Unchanged from v1: the validated categorical palette from the `dataviz`
reference, assigned in fixed order, never cycled, colour follows the brand not
its rank. The customer's own brand takes slot 1 and draws at 3px against 2px.

`#2a78d6 #eb6834 #1baf7a #eda100 #e87ba4 #008300 #4a3aa7 #e34948`

Chart anatomy: no y-axis line, four faint horizontal gridlines at 25/50/75/100,
x labels in `faint` at 12px, no area fill, endpoint dot on the own-brand line
only, crosshair on hover, dark tooltip listing every series with its colour
square, brand mark, name and value, sorted by value.

## Components (`frontend/src/components/ui.tsx`)
Anatomy is exact. Sizes are the light-theme defaults.

- **Button.** Height 36 (small 30, large 44). Primary: `action` fill, `action
  text`, no border. Secondary: white fill, 1px border, `text`. Ghost: no fill, no
  border, `muted` ink, `text` on hover. Radius 8. Icon 16 with 6px gap. Press
  scales to 0.98.
- **FilterChip.** Height 32, radius 999, white fill, 1px border, 13px 500 label,
  16px monochrome icon, 10px horizontal padding. Selected: `border strong` and
  `sunken` fill. Sits in the top bar. Values: site, date range, engines.
- **MetricTabs.** Segmented control inside the chart card. Each tab: icon plus
  label, 13px 500, height 32. Selected tab is a white pill with 1px border on a
  `sunken` track; others are `muted` text with no fill.
- **Tag.** Height 22, radius 999, 12px 500, 8px padding, colours from the tag
  palette. Never a border. Used for source type, fix category, sentiment.
- **MetricCell.** The one way to show a number in a table. Left: 6px colour dot
  when the row has a series colour, otherwise nothing. Value 14px tabular. Right,
  optional: Delta. Position values render as `# 2.7` with the hash in `faint`.
  Sentiment renders as a 2px vertical bar in the series colour before the value.
- **Delta.** Arrow glyph plus signed number, 12px 500, `good` or `bad`, an en
  dash in `faint` when zero. Inline, never a chip.
- **RankBadge.** `3/8` in 13px tabular with a small up or down chevron in
  `good` or `bad`. Used in the verdict line for score, visibility, position.
- **Stat.** Label 13px `muted` above, value 24px 600 tabular, Delta inline after
  the value. Used in a row of four at the top of the report, separated by
  hairlines, not boxed.
- **BrandMark.** 20px square, radius 6, series colour fill, white monogram 10px
  600. Unchanged rationale: monograms, never third-party favicons.
- **EngineLogo / EngineName.** Five engines: ChatGPT, Gemini, Perplexity,
  Google AI Overviews and Claude. These are the ones that answer through
  their own native web search on OpenRouter, so what we score is what the
  product tells real users. Meta AI, DeepSeek and Microsoft Copilot were tried
  and dropped: their models have no native search there (Copilot has no model
  at all), and an answer with a third-party search bolted on would not be
  theirs. Grok was a sixth from 2026-09-19 and is withdrawn (2026-09-21); its
  mark is deleted rather than left unused. A plan runs all five; the cost is
  why there are not more (spec/01: about three cents a search-enabled call).
  The list is `engine.Names` in Go, mirrored by `engineLabel` in api.ts and
  held there by TestTheEngineListMatchesTheApp — the page said six while five
  were asked for a month, because nothing connected the two.
  The vendors' own marks, from lobe-icons 1.95.0 (MIT), kept as SVG files in
  `frontend/src/assets/engines/` so any one can be swapped by replacing the
  file. The monochrome mark (OpenAI) is filled with `currentColor` and takes
  the engine ink; colour marks keep their vendor's gradients. Mark and name share one
  colour so the pair reads as a single lockup.

  Ink is the brand hue darkened until it clears 4.5:1 on the page grey; dark
  mode uses the brand hue itself, which already clears 4.5:1 on the dark ground.
  Computed with the same method as the data palette, not eyeballed.

  | engine | brand | light ink | dark ink |
  |---|---|---|---|
  | ChatGPT | `#10a37f` | `#0c7f63` | `#10a37f` |
  | Gemini | `#3186ff` | `#286ed1` | `#3186ff` |
  | Perplexity | `#22b8cd` | `#167987` | `#22b8cd` |
  | AI Overviews | `#4285f4` | `#366dc8` | `#4285f4` |
  | Claude | `#d97757` | `#a55a42` | `#d97757` |

  This is the one exception to "colour is reserved for data", and it costs
  something: ChatGPT's green sits near `good` and Claude's clay near `warn`. It
  is accepted because the mark beside the name carries the identity, so the
  colour is never the only signal.
- **DataTable.** Header row 36px, 12px 500 `muted`, `sunken` fill, uppercase
  off. Body rows 44px, 14px, hairline between rows, no zebra, hover `sunken`.
  First column is `#` rank in `faint` tabular, second is BrandMark plus name. Own
  brand row is bold with a `good` "you" tag. Numeric columns right-aligned.
- **Card.** White, 1px border, radius 12, padding 16. Header: title 15px 600
  left, optional 13px `muted` subtitle under it, optional icon button (28px,
  ghost, arrow-up-right) top right. No card inside a card.
- **Tooltip.** `tooltip` fill, 10 radius, 12px padding, shadow, 13px. Date in
  `faint` on top, then one row per series.
- **VerdictLine.** One sentence, 14px, `muted` prefix ("Overview ·") and `text`
  body ("Visibility up 5.2 points this week"). Right side: three RankBadges.
- **Alert.** 1px border, 12 radius, `sunken` fill, 14px, icon 16. Used for plan
  state. Never coloured fills.
- **Sidebar.** 220px, page ground, no border on the right (the content cards
  give the edge). Site row: BrandMark plus domain, 14px 600. Group labels 11px
  micro. Items 32px, 14px, radius 8, active is `card` fill with 1px border.
- **TopBar.** 56px, page ground. Left: FilterChips. Right: help icon, Export
  secondary button.

## Compositions

### App shell
Sidebar left, content right with TopBar, VerdictLine, then the grid. Under
900px the sidebar becomes a top scroller of chips and the grid is one column.

### Overview (the dashboard)
Rendered from the site's own rating (`GET /api/r/{slug}`, the slug carried on
`me.site`), never from example data. Before a plan exists the page is one card and so is every
other app screen: the billing prompt (PRD §7.2), which names the domain when
the account has one. With a plan and before a site exists the page is one
card: the claim card when a rating is waiting for this email, otherwise a
prompt to run one. With a single run there is no trend, so the chart card
shows per-engine bars and says a trend line appears after the second run.
Twelve columns, 12px gap.
- Row 1: chart card, columns 1 to 7 (MetricTabs: Score, Visibility, Position,
  Sentiment; line/bar toggle top right). Competitor table card, columns 8 to 12
  (rank, brand, score, visibility, position, each a MetricCell with Delta).
- Row 2: sources card, columns 1 to 7 (tabs Domains / URLs; columns host, type
  tag, cited, used in % of answers). Domains-by-type donut, columns 8 to 12.
- Row 3: fixes card, full width, Profound's project-card layout: category tag
  plus gain top row, title, one-line detail, "Mark done" and "Dismiss" ghost
  buttons.
The whole first two rows fit in 1280 by 800 without scrolling.

### Public result and full report
Same components, single column, max 880. Top: ScoreRing 128 left, domain in
`title`, band in a Tag, headline 16px. Then the four-Stat row, then EngineStrip
as a DataTable (engine logo, score, visible in). Full report continues in cards
per section with the sticky section nav as ghost tabs, and the answers section
stays an accordion.

### Landing
Always light. Container 1120.
- Hero: centred. Eyebrow pill ("Free rating, ready in about two minutes").
  Display headline in two lines: "Does [logo] ChatGPT" / "recommend your
  business?", cycling all six engines every 2.6s.

  Line one is a two-column grid, each column half the headline, and the
  headline stretches to the container so those halves are halves of the page,
  not of whatever name happens to be showing: "Does" is right-aligned in the
  left half and the engine left-aligned in the right half.
  Both halves are fixed fractions, so nothing on the page moves when the name
  changes and no width has to be measured. Under `md` it falls back to a
  centred flex row, where "Does" does shift, because half a 375px screen cannot
  hold "Google AI Overviews" without pushing the page sideways. The name itself
  lifts out and the next drops in with `mode="wait"`, so two names never
  overlap and smear. Sub 16px, then the three metric names as Tags on their own
  row.
  Domain plus email form in one row, primary button "Rate my site". Then the
  five engine names with their marks, then a finished sample rating in a frame
  with the floating shadow, labelled "example".
- Feature rows, Profound's layout: copy column 4/12, product visual 8/12, rows
  separated by hairlines. Rows: Visibility trend, Competitor board, Sources,
  Fixes.
- Pricing card as now, with `hero-num` price.
- Footer: four columns with micro labels (Product, Company, Legal, Status), a
  "All engines reachable" status line with a green dot, then the wordmark set
  huge in `faint` at 10% opacity, clipped by the bottom edge.

## Theme
Marketing routes render light regardless of OS. The app remembers a toggle in
localStorage, default light. Dark tokens are tuned by hand per the table, never
derived.

## Shipping order
1. Tokens and type scale in `theme.ts`, tag palette, MUI overrides (button,
   chip, table, tabs). No page changes yet.
2. `ui.tsx` v2: MetricCell, Delta, Tag, RankBadge, MetricTabs, FilterChip,
   DataTable, Card, EngineLogo. Remove the old Stat and BrandRow.
3. App shell: Sidebar, TopBar, VerdictLine, light-only marketing routes.
4. Overview page against `sample` data, then wired to the API.
5. Result and full report re-composed from the new components.
6. Landing: hero with rotating engines, feature rows, footer.
Each is one PR under 400 lines.

## Not borrowed, and why
- Real brand favicons (privacy, see BrandMark).
- Dark-first marketing (Profound). Splits the public pages from the app.
- Profound's persona lines and agent analytics. We have no such data.
- peec's tag-organised prompts. One site, a hundred queries, no tags needed yet.

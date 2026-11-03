# 40. Redesign: paid-only product, new visual system

Decided 2026-11-02. Design first, in OpenPencil, from `design/gen.mjs`; code
follows once Nitin approves the screens.

## 1. Why

- The public free rating is removed. There is no freemium. Samples exist only
  inside sales conversations (admin outreach ratings, spec/37).
- The landing must sell the plan on its own: a stranger has to picture the
  report they will open on Monday and pay $29 to $129 for it.
- The current page was called slop on X. The specific causes: invented
  example data (Heronboard), one section pattern repeated five times, copy
  that explains the pipeline and never promises an outcome, and a hero whose
  only job was the free form.

## 2. Visual system

Palette (Nitin's, 2026-11-02): Sky Blue `#0593C6`, White `#FCFFFF`, Hot Pink
`#D63995`. Reference: a dark page, white type, a blurred ribbed gradient
behind the hero, pill navigation, glass cards.

Nitin's rule (2026-11-02, replacing a first navy draft): sky blue is the page
background, white is the text, pink is the contrast, shades of the three
allowed. Contrast decides the shades. White on `#0593C6` is 3.5:1: it passes
for headings and large text, fails for body copy, so body copy sits on a
darker sky shade. Pink on sky is 1.2:1, so pink is a fill with white text and
never text on blue.

| token | value | job |
|---|---|---|
| `base` | `#0593C6` | page background, headings in white on it |
| `raised` | `#04769F` | cards; white on it 5.1:1, body copy lives here |
| `raised2` | `#04678B` | inset panels, 6.3:1 |
| `glass` | `#FCFFFF1F` / stroke `#FCFFFF4D` | overlays on the hero gradient |
| `text` / `text2` / `text3` | `#FCFFFF` at 100 / 82 / 65% | words, secondary, labels |
| `pink` | `#D83995` | **the rival** (bars, chips with white text) and the primary button |
| white | `#FCFFFF` | **you**: your bar, your dot, your count |

The two meanings carry across every screen: white is the customer, pink is
who the assistants named instead. The hero texture is the sky base with a
pink bloom and vertical ribs; everywhere else the page is flat sky.

Type: Geist (installed). Display 64 to 72 medium, tracking -2%. Body 18/16.
Geist Mono 500 for data labels, engine names, counts, URLs. No serif, no
all-caps headlines; eyebrows are 11px mono upper.

Shapes: 999 pills for buttons and nav, 20 to 24 radius for cards, 1px glass
strokes. Gradient appears once per page, in the hero, as a baked image with
vertical ribs; everywhere else the page is flat ink.

## 3. Landing, six blocks, each a different form

1. **Verdict.** Eyebrow "AI visibility audit". Headline: "Who AI names when
   your buyers ask." Sub: the real Usersnap sentence (40 questions, five
   assistants, Productboard 30, Usersnap 2). Two pills: "Get your audit" and
   "See a real report". Right: a glass card with the real engine rows and
   score 34.
2. **The report.** The real Usersnap result as a designed report card: score,
   named 2 of 40, rival bars, the lost question with the engine's words.
   Caption: "This is the report. Yours is on your domain."
3. **Every Monday.** Three columns: the score and who moved; the questions you
   lost and who won; the page written for each loss.
4. **Price and guarantee.** Indie $29, Starter $79, Company $129 (from
   `billing.Plans`). "First report within 24 hours. Not useful, refunded."
5. **For and not for.** Two short lists.
6. **Two founders.** A signed note. Footer.

## 4. Screens in the design file

Marketing: Landing, Pricing, About, Blog index, Blog post, Legal, Log in,
Sign up, Magic link sent, Not found. Report: public `/r/{slug}`, full report.
App: Overview, Questions, Rivals, Sources, Perception, Fixes, Drafts, Draft,
Runs, Run live, Run report, Onboarding, Profile, Settings, Billing, Admin.
Desktop 1440 for all; mobile 390 for Landing, public report and Overview.

## 5. What changes in code (later specs)

- Remove the public free form, the claim flow and the email-confirmation
  step for visitors (spec/26, spec/38). Admin outreach ratings stay.
- `/r/{slug}` remains for outreach ratings and customer-shared reports.
- About and Legal name Nolabs Tech Private Limited once the deed is signed.

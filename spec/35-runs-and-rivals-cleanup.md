# Spec 35: When you can run, and a Competitors page with less on it (proposed 2026-09-30)

## 1. When the next run is allowed

The one-run-a-day rule is a UTC calendar day: a run at 11:24 PM IST and
a click at 1:29 AM IST are the same UTC day, and the page said "start the
next one tomorrow" in a kitchen where it was already tomorrow.

The rule becomes a rolling 24 hours: `CreateRun` refuses when a run for
the site was created in the last 24 hours (`created_at > now() - interval
'24 hours'`), pending runs still refused as duplicates. The weekly cap of
three manual runs is unchanged.

`GET /api/site/runs` gains `next_run_at` (RFC3339, absent when a run may
start now): the newest run's `created_at` plus 24 hours when that is in
the future. The 429 from starting too early carries the same field. The
Runs page shows the time instead of "tomorrow": the button reads "Run
now" when allowed, otherwise it is disabled and the line beside it reads
"Next run at 11:24 PM" in the browser's local time (with the date when it
is not today). No countdown.

Tests, written first: a run created 23 hours ago refuses with
`next_run_at` one hour ahead; 25 hours ago allows; the runs list carries
the field only while the next run is blocked.

## 2. The Competitors page: board and prompts, no cards

The per-rival cards under "Prompt by prompt" (the strip, "What engines
credit them with", "You against them", "Your move", "The pages engines
read about them") are removed from the Competitors page. The board and
the prompt-by-prompt table stay; the tracked-competitors editor stays.
The pages a rival is cited on remain on the Sources page. The Go fields
from spec 32 §1 stay counted; nothing renders them for now.

## 3. The share-of-voice chart has colours

Every series on "Share of voice over time" gets its own colour from one
categorical palette that reads in light and dark: our line in the accent,
each rival in a distinct hue, the legend and the tooltip in the same
colours. Picking a rival keeps its meaning (that rival full strength, the
others dimmed), but the rest state is coloured, never all grey. Follow
the `dataviz` skill for the palette and contrast; no new dependency.

## 4. Tests

`db` and `api` for §1. Frontend: `npm run build`; screenshots of the
Competitors page and the Runs page at 1280 dark and 390.

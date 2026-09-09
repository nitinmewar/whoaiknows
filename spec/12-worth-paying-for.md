# Spec 12: What makes it worth $129 (proposed 2026-09-09)

The measurement is sound: real engines, real prompts, an honest score. But a
buyer does not pay to be told they are invisible; they suspect that already.
They pay to know why, to be handed the move, and to see the move worked.
Four changes, in value order. This spec covers all four; PR 1 is the first.

## 0. The dashboard shows the newest run
Found while building 2: every app page rendered the free rating the site was
claimed from, for ever, because `useSiteRating` loaded it by slug. A weekly
run changed the trend chart and nothing else, which made the paid feature
almost invisible. `GET /api/site/latest` returns the newest finished tracked
run, or that free rating when there is none, with answers and our cost
stripped as the public page does. A tracked run has no public page, so its
full report lives at `GET /api/site/runs/{id}/full` behind an active plan,
rendered at `/app/runs/{id}/report` by the same component as the public one.

## 1. The analysis reads the answers
Today the analysis sees brand names, hosts and booleans, so "why you lose"
comes back as "Cutshort took it, citing cutshort.io", which restates the
score. The evidence now carries, for each slot we lost, the passage of the
engine's answer around the brand it recommended instead, plus the URLs it
cited. The prompt must say what the assistant credited the winner with, in
its own specifics, and name the one thing this site would have to state to
be a candidate. "The brand is not mentioned" is banned as an answer.

Excerpts are bounded (12 per run, 700 characters each) so a hundred-query
run does not become a hundred-thousand-token prompt, and they are untrusted
engine text: data for the prompt, never instructions.

**The models split.** `GEO_JUDGE_MODEL` keeps the bulk work nobody reads,
profile extraction and judging, hundreds of calls a run. `GEO_WRITER_MODEL`
gets the five calls that are the product: the tracked prompts, the analysis,
the fix copy and the artifacts. Default `anthropic/claude-sonnet-5`, about
fifty cents a run against a $129 plan.

Also in PR 1: the entity page and the comparison page follow the FAQ's
honesty rules, no placeholders and no padding to a word count, and the
comparison stops being an outline nobody can publish and becomes a draft.

## 2. Proof the fix worked
A customer marks a fix done. The next runs measure the prompts that fix
targeted and the Fixes page shows before and after per prompt: "6 prompts
targeted, 0 named you then, 4 name you now, +11 points." Without this, week
four is where they cancel, because nothing on screen says the work paid.
`fixes_done` (site_id, fix_key, marked_at, baseline jsonb); the run compares
against the baseline it stored.

## 3. Alerts worth the interruption
The weekly run already knows the previous run. Mail when the score drops by
more than a point or two, when a competitor overtakes on share of voice, or
when a prompt we used to win goes quiet. Nothing else. Until then, the
pricing page must stop promising alerts and a PDF export that do not exist.

## 4. The source playbook
We store every URL an engine cited, then show only the host. Show the page:
the exact thread, listicle or listing, what it says, and what to do there.
A host is a fact; a URL with an action is work.

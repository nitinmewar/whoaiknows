# Spec 36: Every allowance is the plan's (decided 2026-09-30)

Closes the open row in spec 22 §7 and two gaps found by a plan audit.

## 1. Drafts per plan

`billing.Plan` gains `Rewrites` and `Outreach`, the number of each draft
kind one site may ask for in seven days:

| plan | rewrites | outreach |
|---|---|---|
| Indie | 3 | 5 |
| Starter | 5 | 10 |
| Company | 10 | 25 |

`db.MaxRewritesPerWeek` and `db.MaxOutreachPerWeek` go away; the API
passes the plan's number into `CreateRewrite` / `CreateOutreach` (or the
db reads it from a `Limits` value the handler builds), and the 429 names
the plan and the number, the way the list editors already do ("You have
used all 3 rewrites this week on Indie."). The frontend's plan table
mirrors the two columns and the draft pages show "N of max this week" if
they show a count today; no new UI otherwise.

Tests, written first: the fourth rewrite in a week on Indie is 429 naming
Indie and 3; the same request on Company is 201; the sixth outreach on
Indie is 429; the shared-caller test that pins every plan field to both
sides (`plan.ts` and `plans.go`) covers the two new columns.

## 2. An unpaid account gets the entry caps

`users.plan` defaults to `company` before any purchase, so an account with
`plan_status = 'none'` saves 50 questions and 5 competitors, then buys
Indie and must delete 40 before the editor accepts a save.

Rule: every allowance (questions, competitors, rewrites, outreach) for an
account that is not entitled and has never paid (`plan_status == "none"`)
is Indie's. One function decides it, `billing.LimitsFor(u db.User)` or an
equivalent that takes the plan and the status, and every caller of
`billing.Limits` in the API and the worker goes through it. A paying
account and a lapsed one keep their bought plan's caps (a lapsed Company
account still edits its 50; it just cannot run).

Tests, written first: an account with status none and plan company is
refused an 11th question with a message naming Indie; the same account
after the webhook sets status active on company saves 50; the worker's
`planCap` with status none trims to 10.

## 3. Not in this spec

Prices and question counts are unchanged (decided 2026-09-30: Indie stays
$29 for ten). No migration: the plan column keeps its default; the rule
reads status beside it.

import type { Me } from './api'
import type { Tone } from './theme'

type User = Me['user']

// The plan table. Three tiers, and every price, name and cap the app says out
// loud is in this one literal, so a price change is one edit and cannot
// half-land.
//
// It mirrors `billing.Plans` in Go, which is the authority — the server
// charges and enforces from its own copy. TestThePlanTableMatchesTheApp in
// internal/billing reads this file and fails if the two disagree, so the
// mirror cannot drift silently. Keep the shape of these lines: that test
// matches them literally.
export const PLANS = [
  { key: 'indie', name: 'Indie', price: '$29 a month', queries: 10, rivals: 3, perDomain: true, yearPrice: '' },
  { key: 'starter', name: 'Starter', price: '$79 a month', queries: 25, rivals: 3, perDomain: false, yearPrice: '' },
  { key: 'company', name: 'Company', price: '$129 a month', queries: 50, rivals: 5, perDomain: false, yearPrice: '$1,290 a year' },
] as const

// perDomain: the price is per tracked domain, not per account (spec/19
// §4.1). One site per account is still all that is built — the unique
// constraint and the 409 stand — so this is what the second one would cost.
//
// yearPrice: empty when the plan is sold monthly only. Polar's product
// carries its own recurring interval, so the annual Company is a second
// Polar product; it is named on the card but has no button, because nothing
// sells it yet and a button that 503s is worse than a sentence.

export type PlanKey = (typeof PLANS)[number]['key']

// What an account is on before a webhook says otherwise: billing.Default.
export const DEFAULT_PLAN: PlanKey = 'company'

// A plan by key, falling back to the smallest — the same direction Go's
// billing.Limits falls: an unrecognised key must not buy the biggest
// allowance we sell.
export const planFor = (key: string) => PLANS.find(p => p.key === key) ?? PLANS[0]

// What the account may fill its lists with. The caps used to be two frozen
// numbers in api.ts (50 and 5) that "mirrored" Go constants nothing checked.
export const limitsFor = (key: string) => {
  const p = planFor(key)
  return { queries: p.queries, rivals: p.rivals }
}

// The ?plan= words the landing's CTAs have sent that are not keys in the
// table. 'full' is the live page's word for the $129 plan and it is in links
// already out in the world, so it resolves rather than being dropped.
//
// 'starter' is no longer aliased: it is a key now, at the $79 the link that
// carries it promised. Go's billing.legacySlugs says the same, and
// TestThePlanTableMatchesTheApp fails if this file names a plan Go does not.
const LEGACY: Record<string, PlanKey> = { full: 'company' }

const planKey = (raw: string | null | undefined): PlanKey | null =>
  !raw ? null : (PLANS.find(p => p.key === raw)?.key ?? LEGACY[raw] ?? null)

// Carrying the pick from the pricing table to the till.
//
// A visitor clicks "Start at $129" on the landing, which is
// /signup?plan=full, and then signs up, lands on the app, claims a rating and
// approves its questions before they ever reach the Billing page. The choice
// has to survive all of that, and none of those screens is a place to put it
// in the URL. sessionStorage is a preference and not a credential: if it is
// missing, stale or tampered with, the Billing page simply marks nothing and
// the server refuses any tier it does not recognise anyway.
const PICKED = 'wk.plan'

export const rememberPlan = (raw: string | null | undefined) => {
  const key = planKey(raw)
  if (!key) return
  try { sessionStorage.setItem(PICKED, key) } catch { /* private mode: the pick is a nicety */ }
}

export const pickedPlan = (): PlanKey | null => {
  try { return planKey(sessionStorage.getItem(PICKED)) } catch { return null }
}

// The full report's price, for the surfaces that offer one: the public
// result page and the locked report. Those sell the Company plan, which is
// the one that carries the full weekly report.
export const PRICE = planFor(DEFAULT_PLAN).price

// How a plan state is presented, everywhere it is presented. The openpanel
// pattern (packages/payments/src/subscription-state-meta.ts): one exhaustive
// table over the state union, read by every surface, so the copy for a state
// cannot exist in two places and disagree with itself.
//
// Before this, `canceled` had its wording written out three times — the app
// banner, the billing page's status line, and the billing page's Tag — and
// the banner promised "your reports stay available" while the server was
// already answering 403 for exactly that request.
export type PlanMeta = {
  // Entitled is `db.User.Entitled` on the Go side, sent on `/api/me` as
  // `user.entitled` and copied through here unchanged. It is a function of
  // plan_status AND period_end, so a browser cannot derive it from the
  // status alone — an `active` account past its period end plus grace is
  // not entitled, and a frontend that guessed would put a button in front
  // of a 402. Do not redefine it here.
  entitled: boolean
  // The Billing page's status mark. Always present: that page always shows
  // where the account stands, including "No plan".
  badge: { label: string; tone: Tone }
  // The app-wide banner above the page. null on a state with nothing to say.
  banner: { text: string; cta: { label: string; to: string } | null } | null
  // The sentence under "Your plan" on the Billing page.
  statusLine: string
  // True for exactly one state: an account that has never paid.
  //
  // This was `blocked`, and it did what the name said — AppLayout replaced
  // every route but three with one billing card, so a new customer's whole
  // product was a single offer repeated fourteen times. The author saw it
  // and asked for the opposite: the real screens, each in its own empty
  // state, the way a product that expects you to stay behaves.
  //
  // So the flag no longer means "replace the app". It means "this account
  // has nothing of its own yet": AppLayout draws `lockedScreens[path]`
  // instead of the page, which is that screen's own empty state and not a
  // wall. Nothing about the API changes — every dashboard read is still
  // 402 behind `everPaid` on the server, and these screens are empty
  // because there is genuinely nothing there, not because the browser is
  // hiding it.
  //
  // An account whose plan ENDED is still not this: it keeps every screen it
  // filled and sees `lockedAction` on the paid CTAs, because a run history
  // cannot be backfilled and is the strongest argument this product has for
  // coming back.
  neverPaid: boolean
  // The wording for an action this state cannot perform, and where the
  // action goes instead. null means the action runs normally.
  lockedAction: { label: string; to: string } | null
}

// Lifted out of the switch because a fourth surface needs it without a whole
// user: the admin table lists other people's plan states from an operations
// payload that carries the status and nothing else. Still exhaustive — a new
// state fails here as well as at the `never` below.
const BADGES: Record<User['plan_status'], { label: string; tone: Tone }> = {
  active: { label: 'Active', tone: 'good' },
  past_due: { label: 'Payment failed', tone: 'warn' },
  canceled: { label: 'Ended', tone: 'neutral' },
  none: { label: 'No plan', tone: 'neutral' },
}

// Takes a bare string, because the admin payload is typed `string` and Polar
// can start sending a status this app has no member for. An unknown state
// shows itself rather than being silently recoloured as something it is not.
export const planBadge = (status: string): { label: string; tone: Tone } =>
  BADGES[status as User['plan_status']] ?? { label: status, tone: 'neutral' }

const on = (iso: string | null) =>
  iso ? new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'long', year: 'numeric' }) : ''

export function planMeta(u: User): PlanMeta {
  const date = on(u.period_end)
  // `active` and `past_due` are normally entitled, but the server also reads
  // period_end, so an account whose renewal webhook never arrived is one of
  // those states and not entitled. It must be offered the paywall, not a
  // button that will answer 402.
  const lapsed = u.entitled ? null : { label: 'Unlock full report', to: '/app/billing' }
  switch (u.plan_status) {
    case 'active':
      return {
        entitled: u.entitled,
        badge: BADGES.active,
        banner: u.cancel_at_period_end && date
          ? { text: `Your plan ends on ${date}. Tracking continues until then.`, cta: null }
          : null,
        statusLine: date
          ? (u.cancel_at_period_end
            ? `Ends on ${date}. Tracking continues until then.`
            : `Renews on ${date}.`)
          : '',
        neverPaid: false,
        lockedAction: lapsed,
      }
    case 'past_due':
      // Normally still entitled: past_due counts, because the card is the
      // problem and not the access. The server stops counting it once
      // period_end plus the dunning window has passed, which is why this
      // reads the answer rather than asserting it.
      return {
        entitled: u.entitled,
        badge: BADGES.past_due,
        banner: {
          text: 'Your last payment did not go through. Update your card to keep weekly tracking running.',
          cta: { label: 'Update card', to: '/app/billing' },
        },
        statusLine: 'Your last payment did not go through. Update your card to keep the weekly runs going.',
        neverPaid: false,
        lockedAction: lapsed,
      }
    case 'canceled':
      // Leads with what is kept, not with what is gone: the history is the
      // part that cannot be bought back, because a week of AI answers that
      // went unmeasured is gone for good.
      return {
        entitled: false,
        badge: BADGES.canceled,
        banner: {
          text: `Your plan ended${date ? ` on ${date}` : ''}. Your history is kept; weekly tracking and the full report are paused until you start again.`,
          cta: { label: 'Start the plan', to: '/app/billing' },
        },
        statusLine: 'Your plan has ended. Your history is kept; the weekly runs and the full report are paused until you start again.',
        neverPaid: false,
        lockedAction: { label: 'Unlock full report', to: '/app/billing' },
      }
    case 'none':
      return {
        entitled: false,
        badge: BADGES.none,
        // An account with no plan now sees the app, so it gets the one
        // banner that says why every screen is empty. It carries no price:
        // the price belongs in the button that asks for the money, on the
        // Billing page, and not on every surface pointing at it.
        banner: {
          text: 'Your screens fill in as soon as the first run finishes. Pick a plan and it starts when you approve your questions.',
          cta: { label: 'Choose a plan', to: '/app/billing' },
        },
        statusLine: 'Pick a plan, approve your questions, and the first run starts there and then. After that one goes out every Monday.',
        neverPaid: true,
        lockedAction: { label: 'Unlock full report', to: '/app/billing' },
      }
  }
  // Adding a state to Me['user']['plan_status'] fails the typecheck here
  // instead of falling through to a surface with no copy for it. This is the
  // enforcement the Go side does not have: `billing.PlanStatus()` can start
  // returning a new string and nothing in Go notices.
  const unhandled: never = u.plan_status
  throw new Error(`unhandled plan status: ${String(unhandled)}`)
}

// Where a full report is offered. An account that cannot read one is sent to
// the paywall with the object named, rather than to the report to be bounced
// off it. The four places that offer a report differ in which stack draws the
// button and which anchor they deep-link to, so they share the decision
// rather than the markup.
export const fullReportLink = (u: User, href: string) =>
  planMeta(u).lockedAction ?? { label: 'Full report', to: href }

// What each screen says to an account that has never paid.
//
// One entry per /app route, because the author's note was that a new signup
// met the same card fourteen times. A screen that has nothing in it yet says
// what belongs there, in its own words, the way openpanel's route-level
// empty states do: a title, one line, one action that performs the
// unblocking thing. The action is the same on every screen because the block
// is the same; the sentence is not, because the screens are not.
//
// `shape` is the schematic drawn above the words. It is deliberately
// obviously fake — bars and blocks, never a number and never a name — so no
// one can mistake it for their data at reduced fidelity, and so nobody is
// invited to open the inspector to read what is "behind" it. There is
// nothing behind it: the server answers 402 for every one of these reads.
export type LockedScreen = { title: string; line: string; shape: 'rows' | 'bars' | 'board' | 'page' }

export const lockedScreens: Record<string, LockedScreen> = {
  '/app': {
    title: 'Overview',
    line: 'Where you stand on every buyer question, who is recommended instead, and the one change worth making this week. It fills in the moment your first run finishes.',
    shape: 'page',
  },
  '/app/queries': {
    title: 'Queries',
    line: 'The buyer questions we put to the assistants every Monday. Yours are already drafted from your free rating — you approve them, edit them, or write your own.',
    shape: 'rows',
  },
  '/app/competitors': {
    title: 'Competitors',
    line: 'Who gets named when you do not. Track your rivals and watch the share of answers move between you week by week.',
    shape: 'board',
  },
  '/app/sources': {
    title: 'Sources',
    line: 'The pages the assistants cite when they answer your buyers. We read them, so you know which ones you have to beat.',
    shape: 'bars',
  },
  '/app/perception': {
    title: 'Perception',
    line: 'How the assistants describe you in their own words, engine by engine — and anything they say about you that is wrong.',
    shape: 'rows',
  },
  '/app/fixes': {
    title: 'Fixes',
    line: 'The changes worth making, ranked by what each one is worth, with the text to paste and a re-crawl afterwards to prove it landed.',
    shape: 'rows',
  },
  '/app/drafts': {
    title: 'Drafts',
    line: 'Copy written for your own pages, against the questions you are losing. Kept here once a fix asks for one.',
    shape: 'page',
  },
  '/app/runs': {
    title: 'Runs',
    line: 'Every Monday is kept: the same questions, the same engines, so a week that moved is visible next to the one before it.',
    shape: 'rows',
  },
  '/app/onboarding': {
    title: 'Set up your tracking',
    line: 'Four steps between a plan and your first report: your market, your questions, your rivals, then approve. The run starts as you finish.',
    shape: 'page',
  },
  '/app/settings': {
    title: 'Settings',
    line: 'Your site, the market its buyers are in, and the link to your public rating. The market steers every weekly run, so it applies once one is running.',
    shape: 'rows',
  },
}

// The screen for a path, including the ones with an id in them
// (/app/runs/42, /app/drafts/7). Longest matching prefix wins, so a route
// added under an existing section inherits that section's words rather than
// falling through to nothing.
//
// null for a path that is no screen at all. That matters: /app/nope must be
// a not-found screen and not the Overview's locked copy under a heading it
// does not have. An unpaid account and a mistyped URL are different facts and
// the reader is told which one they hit.
export const lockedScreen = (path: string): LockedScreen | null =>
  lockedScreens[path] ??
  Object.entries(lockedScreens)
    .filter(([at]) => at !== '/app' && path.startsWith(at + '/'))
    .sort((a, b) => b[0].length - a[0].length)[0]?.[1] ??
  null

// The one CTA that leads to the till, and the only place the price and the
// plan name belong is the buttons on the other end of it (the Billing page).
export const CHOOSE_PLAN = { label: 'Choose a plan', to: '/app/billing' }

// The label on the button that actually asks for the money. Verb, object,
// plan and price, in the button: "Start Company — $129 a month".
export const startPlanLabel = (key: string) => {
  const p = planFor(key)
  return `Start ${p.name} — ${p.price}`
}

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
  { key: 'indie', name: 'Indie', price: '$29 a month', queries: 10, rivals: 3, rewrites: 3, outreach: 5, perDomain: true, yearPrice: '' },
  { key: 'starter', name: 'Starter', price: '$79 a month', queries: 25, rivals: 3, rewrites: 5, outreach: 10, perDomain: false, yearPrice: '' },
  { key: 'company', name: 'Company', price: '$129 a month', queries: 50, rivals: 5, rewrites: 10, outreach: 25, perDomain: false, yearPrice: '$1,290 a year' },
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

// The tier the pricing table leans on, in one place because two surfaces lean
// on it. The landing's middle card carries the field, the ink hairline and the
// ink button (PRODUCT.md, 2026-09-20); the Billing page's plan row now does
// the same, so a customer who clicked the emphasised plan on the way in meets
// the same emphasis at the till.
export const PICK: PlanKey = 'starter'

// "$29 a month" splits into the figure a button or a card shows and the period
// beside it. perDomain is the rest of the price, not a footnote. These were
// Landing.tsx's private helpers while the Billing page spelled the same price
// out its own way ("$29 a month, per website" in one place, "Start Indie —
// $29 a month" in the other); they live here now so both pages cut the string
// the same way.
export const amount = (price: string) => price.slice(0, price.indexOf(' '))
export const period = (p: { price: string; perDomain: boolean }) =>
  p.price.slice(p.price.indexOf(' ') + 1) + (p.perDomain ? ', per website' : '')

// What an account is on before a webhook says otherwise: billing.Default.
export const DEFAULT_PLAN: PlanKey = 'company'

// A plan by key, falling back to the smallest — the same direction Go's
// billing.LimitsFor falls: an unrecognised key must not buy the biggest
// allowance we sell.
export const planFor = (key: string) => PLANS.find(p => p.key === key) ?? PLANS[0]

// What the account may fill its lists with: billing.LimitsFor. An account
// that has never paid gets the cheapest plan's caps whatever users.plan says,
// because the server refuses anything over them (spec/36 §2).
export const limitsFor = (u: Pick<User, 'plan' | 'plan_status'>) => {
  const p = u.plan_status === 'none' ? PLANS[0] : planFor(u.plan)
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
        // No banner. This state used to carry one that said "Pick a plan"
        // above every screen, and on the Overview of an account with no site
        // that put two contradictory asks on one page: the banner said pay,
        // and the claim card directly under it said "Rate my site" — which is
        // free, is what a new account should do first, and is the thing that
        // makes a plan worth buying. spec/26 §0 allows one question and one
        // action per screen; that screen had two of each and they disagreed.
        //
        // So the ask moved into the screens. Each one now states its own
        // situation and carries the single action that unblocks it, and the
        // paywall rides on the actions that actually spend rather than on a
        // strip above every route. `past_due` and `canceled` keep their
        // banners: those are account problems that outlive any one screen.
        banner: null,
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

// What each screen says to an account that has never paid, and which of two
// situations it is in. The author's note was that an empty screen must answer
// "why is there nothing here?" and that the honest answer for a new account
// is *no site yet* or *nothing tracked yet* — never "you have not paid". The
// paywall belongs on the actions that spend, not on the description of a
// state.
//
// Two states, because they are two different facts and only one of them is
// about money:
//
//   noSite — the account has no site at all. Nothing exists anywhere, on any
//     screen, and the thing that unblocks it is FREE: rate a site. No lock,
//     no price, no mention of a plan. This is the state a new signup is in,
//     and the rating is the hook that makes a plan worth buying later.
//
//   noRun — the site is claimed and nothing is tracked yet. Here the copy has
//     to be careful, because claiming is not a no-op: db.ClaimSite seeds the
//     queries and the competitors from the free rating, and /api/site/latest
//     falls back to that rating, so its sources, perception and fixes exist
//     too. "Nothing here yet" would be a lie on six of these screens. What is
//     actually missing is a TRACKED run, so that is what each headline names,
//     in its own screen's words. Only Drafts is genuinely empty.
//
// The action is the same on every screen in a given state because the block
// is the same; the sentences are not, because the screens are not.
export type LockedScreen = {
  // The screen's own name. Page chrome stays intact at zero data, so this is
  // still the h1 and the empty state sits under it as a section.
  title: string
  // The nav glyph for this screen, so the icon is the object of the page.
  // ScreenEmpty maps these to components; the rail's own `groups` table holds
  // the same glyph for the seven screens that are nav items.
  icon: 'overview' | 'queries' | 'competitors' | 'sources' | 'perception' | 'fixes' | 'drafts' | 'runs' | 'onboarding'
  // One line for an account with no site: what this screen holds once there
  // is one. The headline above it is NO_SITE.head on every screen, because
  // the missing thing genuinely is the same one thing.
  noSite: string
  // For a claimed site with nothing tracked: what is missing HERE, and why
  // the screen looks like this.
  noRun: { head: string; line: string }
}

// The free half of the funnel. Rating a site costs nothing, POST /api/site is
// deliberately open, and the Overview is where that flow lives.
export const NO_SITE = {
  head: 'No site yet',
  action: { label: 'Rate my site', to: '/app' },
}

// The paid half — and the only place a plan is named on these screens. It is
// a CTA that spends, so it is the CTA that carries the lock, which is exactly
// where the author asked the paywall to sit. The label says what it starts;
// the price is on the Billing page, where the money is actually asked for.
export const NO_RUN = {
  action: { label: 'Start weekly tracking', to: '/app/billing' },
}

export const lockedScreens: Record<string, LockedScreen> = {
  '/app': {
    title: 'Overview',
    icon: 'overview',
    noSite: 'Where you stand on every buyer question, who is recommended instead, and the one change worth making this week.',
    noRun: {
      head: 'Nothing tracked yet',
      line: 'Your free rating is published on your public page. This screen is the tracked version of it: the same questions asked every Monday, so a week that moved is visible next to the one before it.',
    },
  },
  '/app/queries': {
    title: 'Questions',
    icon: 'queries',
    noSite: 'The buyer questions we put to the assistants every Monday, in the words your buyers actually use.',
    noRun: {
      head: 'Your questions are drafted',
      line: 'They came across from your free rating when you claimed it. Approving them is what starts the first run, and you can edit them or write your own before you do.',
    },
  },
  '/app/competitors': {
    title: 'Competitors',
    icon: 'competitors',
    noSite: 'Who gets named when you do not, and how much of the answer they take.',
    noRun: {
      head: 'Your rivals are listed',
      line: 'They came across from your free rating. Tracking is what turns a list into a share of answers you can watch move between you week by week.',
    },
  },
  '/app/sources': {
    title: 'Sources',
    icon: 'sources',
    noSite: 'The pages the assistants cite when they answer your buyers. We read them, so you know which ones you have to beat.',
    noRun: {
      head: 'Read once, not yet weekly',
      line: 'Your free rating read the pages behind one set of answers. Tracking reads them again every Monday, so you can see which ones are gaining on you.',
    },
  },
  '/app/perception': {
    title: 'Perception',
    icon: 'perception',
    noSite: 'How the assistants describe you in their own words, engine by engine — and anything they say about you that is wrong.',
    noRun: {
      head: 'Read once, not yet weekly',
      line: 'Your free rating captured what the engines say about you today. Tracking watches that description change, and flags a wrong claim the week it appears.',
    },
  },
  '/app/fixes': {
    title: 'Fixes',
    icon: 'fixes',
    noSite: 'The changes worth making, ranked by what each one is worth, with the text to paste.',
    noRun: {
      head: 'Your first fixes are ready',
      line: 'Your free rating worked out what to change and what it is worth. Tracking is what re-crawls the page afterwards and re-asks its questions, so you find out whether it landed.',
    },
  },
  '/app/drafts': {
    title: 'Drafts',
    icon: 'drafts',
    noSite: 'Copy written for your own pages, against the questions you are losing.',
    noRun: {
      head: 'No drafts yet',
      line: 'A draft is written when you ask a fix for one, and nothing has been written for this site. They are kept here once they are.',
    },
  },
  '/app/runs': {
    title: 'Runs',
    icon: 'runs',
    noSite: 'Every Monday is kept: the same questions, the same engines, so two weeks can be read side by side.',
    noRun: {
      head: 'One rating, no weekly runs',
      line: 'Your free rating is the only one on file. Tracking adds a run every Monday, which is what makes a change in your score mean something.',
    },
  },
  '/app/onboarding': {
    title: 'Set up your tracking',
    icon: 'onboarding',
    noSite: 'Four steps between a rating and your first report: your market, your questions, your rivals, then approve.',
    // The one screen where the paywall IS the state. It is not a report with
    // nothing in it — it is a flow whose last step queues a run that costs
    // real money (POST /api/site/onboarding/done is `active`), so "nothing
    // tracked yet" would be describing the wrong thing. It says what the four
    // steps are and that they open with the plan, which is true.
    noRun: {
      head: 'Setup opens with your plan',
      line: 'Four steps — your market, your questions, your rivals, then approve. The first run starts the moment you finish, and that run is the thing a plan pays for.',
    },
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

// The label on the button that actually asks for the money. The plan's own
// name heads the card it sits in and the amount is set above it, so the button
// carries the verb and the figure and nothing else: "Start at $79", which is
// word for word what the landing's pricing table says.
//
// It used to read "Start Company — $129 a month" — the card's title and its
// price again, a third time, in 28 characters that wrapped to two lines inside
// a 263px card and printed the second line outside the button.
export const startPlanLabel = (key: string) => `Start at ${amount(planFor(key).price)}`

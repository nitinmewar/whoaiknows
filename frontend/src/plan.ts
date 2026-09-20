import type { Me } from './api'
import type { Tone } from './theme'

type User = Me['user']

// One plan, one price. Every surface that names the number reads it here, so
// a price change is one edit and cannot half-land.
export const PRICE = '$129 a month'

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
  // Whether the app replaces the dashboard with the billing wall outright,
  // rather than showing it with the paid depth locked. This was `blockType:
  // 'none' | 'ended' | null`, parked while the author decided which states
  // block; the decision was "only an account that never paid", which leaves
  // a union with one live member, and a value spelled `'none'` on a field
  // called blockType reads at a glance as the opposite of what it meant.
  //
  // True for exactly one state. An account whose plan ENDED keeps every
  // screen it filled and sees `lockedAction` on the paid CTAs, because its
  // run history cannot be backfilled and is the strongest argument this
  // product has for coming back. An account that never paid has no history
  // to keep, so there is nothing to show it but the offer. Read by
  // AppLayout, which is a route guard and not a copy change.
  blocked: boolean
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
        blocked: false,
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
        blocked: false,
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
        blocked: false,
        lockedAction: { label: 'Unlock full report', to: '/app/billing' },
      }
    case 'none':
      return {
        entitled: false,
        badge: BADGES.none,
        banner: null,
        statusLine: 'Start the plan, approve your questions, and the first run starts there and then. After that one goes out every Monday.',
        blocked: true,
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

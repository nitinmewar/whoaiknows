import { useEffect, useState, type ReactNode } from 'react'
import { useSearchParams } from 'react-router-dom'
import { Alert, Box, Button, Stack, Typography } from '@mui/material'
import type { SxProps, Theme } from '@mui/material/styles'
import { useApp } from '../AppLayout'
import { Card, PageHead, Tag } from '../components/ui'
import { ApiError, allEngines, billingCheckout, billingPortal, getCompetitors, getQueries } from '../api'
import { InsetGroup } from '../components/app/blocks'
import { Stat } from './RatingPages'
import { PLANS, PICK, amount, period, planFor, planMeta, pickedPlan, startPlanLabel } from '../plan'
import { busyAction, BusyRing } from '../components/busy'
import { mono, useTokens } from '../theme'

// Every payment page is Polar's. This page only says where the account
// stands and sends the customer there; the webhook brings the answer back.
export default function BillingPage() {
  const { me, reload } = useApp()
  const u = me.user
  // This page used to hold its own `planTone` / `planLabel` records and four
  // inline sentences — a second source of truth for the same four states.
  const plan = planMeta(u)
  const paid = plan.entitled
  const [busy, setBusy] = useState(false)
  // Which plan's checkout is opening, so the spinner is on the button that
  // was pressed. `busy` alone put "Opening" on both cards at once, which
  // reads as the page having started two checkouts.
  const [opening, setOpening] = useState<string | null>(null)
  const [err, setErr] = useState<string | null>(null)
  // How much of the plan is in use: the two caps the server enforces.
  const [used, setUsed] = useState<{ queries: number; rivals: number } | null>(null)
  useEffect(() => {
    if (!me.site || !paid) return
    let cancelled = false
    Promise.all([getQueries(), getCompetitors()])
      .then(([q, c]) => { if (!cancelled) setUsed({ queries: q.queries.length, rivals: c.competitors.length }) })
      .catch(() => { /* the caps alone still read correctly */ })
    return () => { cancelled = true }
  }, [me.site, paid])

  // Polar's SuccessURL is /app/billing?paid=1, and the webhook that actually
  // flips `entitled` lands a few seconds after the redirect. Read here means
  // one more checkout is never on offer while the account is still catching
  // up with itself.
  const [params, setParams] = useSearchParams()
  const awaitingWebhook = params.get('paid') === '1' && !paid
  const [confirmTimedOut, setConfirmTimedOut] = useState(false)
  const [confirmBusy, setConfirmBusy] = useState(false)

  useEffect(() => {
    if (!awaitingWebhook) return
    const poll = setInterval(reload, 2000)
    const stop = setTimeout(() => { clearInterval(poll); setConfirmTimedOut(true) }, 60_000)
    return () => { clearInterval(poll); clearTimeout(stop) }
  }, [awaitingWebhook, reload])

  // Entitlement arrived: drop `paid` so a later visit (or a refresh) renders
  // the ordinary card instead of re-running this whole dance.
  useEffect(() => {
    if (params.get('paid') !== '1' || !paid) return
    const next = new URLSearchParams(params)
    next.delete('paid')
    setParams(next, { replace: true })
  }, [paid, params, setParams])

  async function go(fn: () => Promise<{ url: string }>) {
    setBusy(true)
    setErr(null)
    try {
      const { url } = await fn()
      location.assign(url)
    } catch (x) {
      setErr(x instanceof ApiError ? x.message : 'Could not reach billing. Try again.')
      setBusy(false)
    }
  }

  return (
    // No measure of its own. This page used to cap its content at 820 inside
    // the app's 1128 column while its header band — which is sticky, so it
    // cannot be narrow — ran the full width: a rule that overshot everything
    // under it by 308px, and three pricing cards crushed to 263px each. Every
    // other screen in the app uses the column; so does this one now.
    <Stack sx={{ gap: 2.5 }}>
      {/* The lead no longer types the numbers out. It said "fifty tracked
          queries, five competitors … $129 a month" beside a PRICE constant
          that existed so the number would live in one place. */}
      <PageHead
        title="Billing"
        lead={paid ? undefined : "Your buyer questions, asked of the assistants every Monday, with the pages they cite read for you and the fix written out. Cancel any time."}
      />

      <CurrentPlan
        u={u}
        plan={plan}
        used={used}
        busy={busy}
        err={err}
        onPortal={() => go(billingPortal)}
        awaitingWebhook={awaitingWebhook}
        confirmTimedOut={confirmTimedOut}
        confirmBusy={confirmBusy}
        onConfirmRefresh={async () => { setConfirmBusy(true); await reload(); setConfirmBusy(false) }}
      />

      {/* The one place in the product that asks for money, and so the one
          place the price and the plan name belong — inside the card, with the
          figure in the button. Every locked screen points here with a verb and
          an object ("Choose a plan") and no number, because a price repeated
          on fourteen teasers stops being an offer and becomes a nag. */}
      {/* A second checkout is the failure to prevent: while the webhook is
          still in flight, this page offers nothing to click. */}
      {!paid && !awaitingWebhook && (
        <PlanChoice
          busy={busy}
          opening={opening}
          onPick={(plan) => { setOpening(plan); go(() => billingCheckout(plan)).finally(() => setOpening(null)) }}
        />
      )}
    </Stack>
  )
}

// Where the account stands, as a summary row: the tier and what it costs on
// the left, the one control this state has on the right.
//
// It used to say neither. "Your plan · Active · Renews on 12 October 2026" is
// four states' worth of wording with the two facts a billing page exists to
// carry — which plan, how much — left out, on the only screen that could
// answer them. `u.plan` and the PLANS table were already loaded.
function CurrentPlan({ u, plan, used, busy, err, onPortal, awaitingWebhook, confirmTimedOut, confirmBusy, onConfirmRefresh }: {
  u: ReturnType<typeof useApp>['me']['user']
  plan: ReturnType<typeof planMeta>
  used: { queries: number; rivals: number } | null
  busy: boolean
  err: string | null
  onPortal: () => void
  awaitingWebhook: boolean
  confirmTimedOut: boolean
  confirmBusy: boolean
  onConfirmRefresh: () => void
}) {
  // An account that has never paid is on `billing.Default` in the database,
  // not on a plan it chose, so naming that tier here would be telling a new
  // customer they are on Company. Only a plan that has billed is named.
  const tier = u.plan_status === 'none' ? null : planFor(u.plan)
  // What this state's one control is. `past_due` used to get "Manage billing"
  // while the banner that sent the customer here said "Update card": the same
  // action under two names, and the vaguer one at the end of the journey.
  const control =
    u.plan_status === 'past_due' ? 'Update card'
      : plan.entitled ? 'Manage billing'
        // Only a plan that once billed has invoices.
        : u.plan_status === 'canceled' ? 'Past invoices'
          : null

  return (
    <Card sx={{ p: 0, overflow: 'hidden' }}>
      <Box sx={{ p: 3 }}>
      <Stack
        direction="row"
        sx={{ alignItems: 'baseline', justifyContent: 'space-between', gap: 2, flexWrap: 'wrap' }}
      >
        <Stack direction="row" sx={{ alignItems: 'center', gap: 1.5, flexWrap: 'wrap', minWidth: 0 }}>
          <Typography variant="h4" component="h2">{tier ? tier.name : 'Your plan'}</Typography>
          <Tag tone={plan.badge.tone}>{plan.badge.label}</Tag>
        </Stack>
        {control && (
          <Button variant={u.plan_status === 'past_due' ? 'contained' : 'outlined'} {...busyAction(busy, 'Opening', control)} onClick={onPortal} />
        )}
      </Stack>
      {/* What the money buys, beside what state it is in. A paid account sees
          no plan row — it is already on one — so without this the whole page
          was a status line and a portal link on a 1128px card, and the two
          facts a customer actually checks a billing page for ("how many
          questions do I get, how many rivals") lived only on the cards a
          paying customer can no longer see. Same ladder, same caps table. */}
      <Stack
        direction={{ xs: 'column', md: 'row' }}
        sx={{ mt: 1, gap: { xs: 2, md: 6 }, alignItems: 'flex-start', justifyContent: 'space-between' }}
      >
        <Box sx={{ minWidth: 0, maxWidth: '62ch' }}>
          {tier && (
            <Typography>
              {amount(tier.price)} <Box component="span" sx={{ color: 'text.secondary' }}>{period(tier)}</Box>
            </Typography>
          )}
          <Typography color="text.secondary" sx={{ mt: tier ? 0.5 : 0 }}>{plan.statusLine}</Typography>
          {/* Polar's redirect lands here before its webhook has updated
              `entitled`; a second checkout is the failure to prevent, so this
              is the only thing on the page until the account catches up. */}
          {awaitingWebhook && (
            <Stack sx={{ mt: 2, gap: 1, alignItems: 'flex-start' }}>
              <Typography sx={{ display: 'flex', alignItems: 'center' }}>
                {!confirmTimedOut ? (
                  <><BusyRing />Confirming your payment with Polar…</>
                ) : (
                  'Still confirming. Your plan turns on the moment Polar confirms the payment; ' +
                  'refresh in a minute or email hello@whoaiknows.com.'
                )}
              </Typography>
              {confirmTimedOut && (
                <Button
                  variant="outlined"
                  {...busyAction(confirmBusy, 'Refreshing', 'Refresh')}
                  onClick={onConfirmRefresh}
                />
              )}
            </Stack>
          )}
          {err && <Alert severity="error" sx={{ mt: 2 }}>{err}</Alert>}
          <Typography variant="body2" color="text.disabled" sx={{ mt: 2.5 }}>
            Payment is handled by Polar. We never see your card.
          </Typography>
        </Box>
      </Stack>
      </Box>
      {/* What the plan holds and how much of it is in use. */}
      {tier && (
        <div className="border-t border-rule">
          <InsetGroup min={170}>
            <Stat label="Buyer questions" value={used ? used.queries : tier.queries} unit={used ? `of ${tier.queries}` : undefined}
              note={used ? (used.queries < tier.queries ? `Room for ${tier.queries - used.queries} more` : 'All in use') : 'Asked every run'} />
            <Stat label="Rivals tracked" value={used ? used.rivals : tier.rivals} unit={used ? `of ${tier.rivals}` : undefined}
              note={used ? (used.rivals < tier.rivals ? `Room for ${tier.rivals - used.rivals} more` : 'All in use') : 'You choose them'} />
            <Stat label="AI assistants" value={allEngines} note="Every question, every assistant" />
            <Stat label="Runs" value="Weekly" note="Mondays, plus one a day you start" />
          </InsetGroup>
        </div>
      )}
    </Card>
  )
}

// The three plans, from the one table. Adding a fourth is an edit to PLANS.
//
// This is the landing's pricing table, in the app's materials: the same
// key/value ladder, the same emphasis on `PICK`, the same "Start at $79" in
// the button. It was three cards with two indented lines that had no bullets
// (CssBaseline resets `list-style`, so they read as orphan text) and a button
// label that repeated the card's own title and price a third time.
//
// Each card names only what that plan actually buys and what the server
// actually enforces — the question and rival caps. spec/19 §4.1 fences more
// than that (winning pages, the competitor board, CSV are Company-only), and
// none of it is gated in the API yet, so none of it is promised here. A card
// that lists a fence the server does not keep is worse than a card that lists
// less.
function PlanChoice({ busy, opening, onPick }: { busy: boolean; opening: string | null; onPick: (plan: string) => void }) {
  const t = useTokens()
  const picked = pickedPlan()
  return (
    // Subgrid, the landing's own answer to the same problem: Company carries a
    // fourth line (the annual price) that the other two do not, and without it
    // that card's ladder and button sit lower than its neighbours'. Four rows,
    // shared across the three cards, so name/price/ladder/button line up.
    <Box
      sx={{
        display: 'grid', gap: 2,
        gridTemplateColumns: { xs: '1fr', md: 'repeat(3, minmax(0, 1fr))' },
        gridTemplateRows: { md: 'auto auto 1fr auto' },
      }}
    >
      {PLANS.map((p) => (
        <Card
          key={p.key}
          sx={{
            p: 3, minWidth: 0,
            display: 'grid', gridRow: { md: 'span 4' }, gridTemplateRows: { md: 'subgrid' },
            rowGap: 2,
            // The emphasised tier: the field one step off the paper and an ink
            // hairline, which is exactly `.price.is-pick` on the landing.
            ...(p.key === PICK && { bgcolor: t.sunken, borderColor: t.borderStrong }),
          }}
        >
          <Stack direction="row" sx={{ alignItems: 'center', gap: 1, flexWrap: 'wrap', minWidth: 0 }}>
            <Typography variant="h4" component="h2">{p.name}</Typography>
            {/* Which one they clicked on the pricing page, carried through
                sign-up. It marks their choice; it does not pick for them. */}
            {picked === p.key && <Tag tone="you">You picked this</Tag>}
          </Stack>

          <Box sx={{ minWidth: 0 }}>
            <Typography component="p" sx={{ fontSize: 28, lineHeight: 1.1, letterSpacing: '-0.02em' }}>
              {amount(p.price)}{' '}
              <Box component="span" sx={{ fontSize: 15, letterSpacing: 0, color: 'text.secondary' }}>{period(p)}</Box>
            </Typography>
            {/* Named, not buttoned. Polar sells a year as a product of its own
                and that product does not exist yet, so a second button here
                would be a 503 with a price on it. */}
            {p.yearPrice && (
              <Typography variant="body2" color="text.disabled" sx={{ mt: 0.75 }}>
                or {p.yearPrice} — email us to switch
              </Typography>
            )}
          </Box>

          <Ladders sx={{ alignSelf: 'start' }}>
            <Ladder k="Buyer questions" v={p.queries} />
            <Ladder k="Rivals" v={`Up to ${p.rivals}, you choose`} />
            <Ladder k="AI assistants" v={allEngines} />
          </Ladders>

          <Button
            variant={p.key === PICK ? 'contained' : 'outlined'}
            {...busyAction(opening === p.key, 'Opening', startPlanLabel(p.key))}
            disabled={busy}
            sx={{ alignSelf: 'end', justifySelf: 'start' }}
            onClick={() => onPick(p.key)}
          />
        </Card>
      ))}
    </Box>
  )
}

// Key and value on one rule, the landing's `.includes`. A list with its
// markers reset is not a list — CssBaseline resets `list-style`, which is what
// turned the old two-line feature list into indented orphan text; a
// two-column ladder is one, and it also fits the caps in the width a card has.
function Ladders({ children, sx }: { children: ReactNode; sx?: SxProps<Theme> }) {
  return (
    <Box
      component="ul"
      sx={[
        {
          listStyle: 'none', m: 0, p: 0,
          borderTop: 1, borderColor: 'divider',
          '& li': {
            display: 'flex', justifyContent: 'space-between', alignItems: 'baseline', gap: 2,
            py: 1.25, borderBottom: 1, borderColor: 'divider',
          },
        },
        ...(Array.isArray(sx) ? sx : [sx]),
      ]}
    >
      {children}
    </Box>
  )
}

function Ladder({ k, v }: { k: string; v: string | number }) {
  return (
    <li>
      <Box
        component="span"
        sx={{ fontFamily: mono, fontSize: 11, letterSpacing: '0.06em', textTransform: 'uppercase', color: 'text.secondary' }}
      >
        {k}
      </Box>
      <Box component="span" sx={{ fontSize: 14, textAlign: 'right' }}>{v}</Box>
    </li>
  )
}

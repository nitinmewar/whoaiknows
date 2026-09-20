import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { Alert, Box, Button, Stack, Typography } from '@mui/material'
import { useApp } from '../AppLayout'
import { Card, PageHead, Tag } from '../components/ui'
import { ApiError, billingCheckout, billingPortal, createAPIToken, historyCSVHref, revokeAPIToken } from '../api'
import { PLANS, planMeta, pickedPlan, startPlanLabel } from '../plan'
import { busyAction, BusyRing } from '../components/busy'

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
    // The header band heads the page, so it runs the full width of the
    // column; everything under it keeps the settings measure. A rule that
    // stops two thirds of the way across reads as unfinished.
    <Stack sx={{ gap: 2.5, '& > *': { maxWidth: 820 }, '& > header': { maxWidth: 'none' } }}>
      {/* The lead no longer types the numbers out. It said "fifty tracked
          queries, five competitors … $129 a month" beside a PRICE constant
          that existed so the number would live in one place. */}
      <PageHead
        title="Billing"
        lead="Your buyer questions, asked of the assistants every Monday, with the pages they cite read for you and the fix written out. The first run starts as soon as you approve your questions, then one every Monday, plus up to three you start yourself each week, one a day. Cancel any time."
      />

      <Card sx={{ p: 3 }}>
        <Stack direction="row" sx={{ alignItems: 'center', gap: 1.5, flexWrap: 'wrap' }}>
          <Typography variant="h4" component="h2">Your plan</Typography>
          <Tag tone={plan.badge.tone}>{plan.badge.label}</Tag>
        </Stack>
        <Typography color="text.secondary" sx={{ mt: 1 }}>{plan.statusLine}</Typography>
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
                onClick={async () => { setConfirmBusy(true); await reload(); setConfirmBusy(false) }}
              />
            )}
          </Stack>
        )}
        {err && <Alert severity="error" sx={{ mt: 2 }}>{err}</Alert>}
        {/* Rendered only when there is a control to put in it: an account
            that has never paid has neither, and an empty row still took its
            margin and left a hole under the status line. */}
        {(paid || u.plan_status === 'canceled') && (
          <Stack direction="row" sx={{ gap: 1, mt: 2.5, flexWrap: 'wrap' }}>
            {paid && <Button variant="contained" {...busyAction(busy, 'Opening', 'Manage billing')} onClick={() => go(billingPortal)} />}
            {/* Not copy, so not in the table: which controls exist is this
                page's business. Only a plan that once billed has invoices. */}
            {u.plan_status === 'canceled' && (
              <Button variant="outlined" {...busyAction(busy, 'Opening', 'Past invoices')} onClick={() => go(billingPortal)} />
            )}
          </Stack>
        )}
        <Typography variant="body2" color="text.disabled" sx={{ mt: 2 }}>
          Payment is handled by Polar. We never see your card.
        </Typography>
      </Card>

      {/* The one place in the product that asks for money, and so the one
          place the price and the plan name belong — inside the button, not in
          fine print beside it. Every locked screen points here with a verb and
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

      <ApiAccess hasToken={u.has_api_token} paid={paid} />
    </Stack>
  )
}

// The three plans, from the one table. Adding a fourth is an edit to PLANS.
//
// Each card names only what that plan actually buys and what the server
// actually enforces — the question and rival caps. spec/19 §4.1 fences more
// than that (winning pages, the competitor board, the API token, CSV are
// Company-only), and none of it is gated in the API yet, so none of it is
// promised here. A card that lists a fence the server does not keep is worse
// than a card that lists less.
function PlanChoice({ busy, opening, onPick }: { busy: boolean; opening: string | null; onPick: (plan: string) => void }) {
  const picked = pickedPlan()
  return (
    <Stack direction={{ xs: 'column', md: 'row' }} sx={{ gap: 2, alignItems: 'stretch' }}>
      {PLANS.map((p) => (
        <Card key={p.key} sx={{ p: 3, flex: 1, display: 'flex', flexDirection: 'column' }}>
          <Stack direction="row" sx={{ alignItems: 'center', gap: 1, flexWrap: 'wrap' }}>
            <Typography variant="h4" component="h2">{p.name}</Typography>
            {/* Which one they clicked on the pricing page, carried through
                sign-up. It marks their choice; it does not pick for them. */}
            {picked === p.key && <Tag tone="good">You picked this</Tag>}
          </Stack>
          <Typography color="text.secondary" sx={{ mt: 0.5 }}>
            {p.price}{p.perDomain ? ', per website' : ''}
          </Typography>
          {/* Named, not buttoned. Polar sells a year as a product of its own
              and that product does not exist yet, so a second button here
              would be a 503 with a price on it. */}
          {p.yearPrice && (
            <Typography variant="body2" color="text.disabled" sx={{ mt: 0.25 }}>
              or {p.yearPrice} — email us to switch
            </Typography>
          )}
          <Box component="ul" sx={{ m: 0, mt: 2, pl: 2.5, color: 'text.secondary', '& li': { mb: 0.5 } }}>
            <li>{p.queries} buyer questions, asked every Monday</li>
            <li>{p.rivals} rivals tracked beside you</li>
          </Box>
          <Button
            variant={picked === p.key ? 'contained' : 'outlined'}
            {...busyAction(opening === p.key, 'Opening', startPlanLabel(p.key))}
            disabled={busy}
            onClick={() => onPick(p.key)}
            sx={{ mt: 'auto', pt: 1, alignSelf: 'flex-start' }}
          />
        </Card>
      ))}
    </Stack>
  )
}

// The API is a second way to read what the pages show: one token per account,
// shown once, and it authenticates reads only.
function ApiAccess({ hasToken, paid }: { hasToken: boolean; paid: boolean }) {
  const { reload } = useApp()
  const [token, setToken] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<string | null>(null)
  const [copied, setCopied] = useState(false)

  async function run(fn: () => Promise<unknown>) {
    setBusy(true)
    setErr(null)
    try {
      const out = await fn()
      setToken((out as { token?: string })?.token ?? null)
      await reload()
    } catch (x) {
      setErr(x instanceof ApiError ? x.message : 'Could not reach the server. Try again.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Card sx={{ p: 3 }}>
      <Typography variant="h4" component="h2">API access</Typography>
      <Typography color="text.secondary" sx={{ mt: 1, maxWidth: '60ch' }}>
        One token per account for reading your own data. It works on GET requests only, so a leaked
        token cannot start runs, edit your lists or touch your plan.
      </Typography>
      {err && <Alert severity="error" sx={{ mt: 2 }}>{err}</Alert>}

      {token && (
        <Box sx={{ mt: 2 }}>
          <Box
            component="code"
            sx={{
              display: 'block', p: 1.5, borderRadius: '6px', bgcolor: 'action.hover',
              fontSize: 13, wordBreak: 'break-all',
            }}
          >
            {token}
          </Box>
          <Stack direction="row" sx={{ alignItems: 'center', gap: 1, mt: 1 }}>
            <Button
              size="small"
              variant="outlined"
              onClick={() => { navigator.clipboard?.writeText(token); setCopied(true) }}
            >
              {copied ? 'Copied' : 'Copy'}
            </Button>
            <Typography variant="body2" color="text.secondary">
              Shown once. Creating another replaces this one.
            </Typography>
          </Stack>
        </Box>
      )}

      <Stack direction="row" sx={{ gap: 1, mt: 2.5, flexWrap: 'wrap' }}>
        <Button
          variant={hasToken ? 'outlined' : 'contained'}
          {...busyAction(busy, hasToken ? 'Replacing' : 'Creating', hasToken ? 'Replace token' : 'Create token')}
          onClick={() => run(createAPIToken)}
        />
        {hasToken && (
          <Button
            variant="text"
            {...busyAction(busy, 'Revoking', 'Revoke')}
            onClick={() => run(async () => { await revokeAPIToken(); return null })}
          />
        )}
      </Stack>

      <Typography variant="overline" component="p" color="text.secondary" sx={{ mt: 3 }}>
        Reading your data
      </Typography>
      {/* The block scrolls sideways, so it is reachable by keyboard and named:
          a scroll container a mouse can reach and a keyboard cannot is a
          serious axe failure (scrollable-region-focusable). */}
      <Box
        component="pre"
        tabIndex={0}
        role="region"
        aria-label="Example requests for reading your data"
        sx={{
          mt: 1, p: 1.5, borderRadius: '6px', bgcolor: 'action.hover', fontSize: 12,
          overflowX: 'auto', mb: 0,
        }}
      >{`curl -H "Authorization: Bearer $TOKEN" \\
  ${location.origin}/api/site/latest

curl -H "Authorization: Bearer $TOKEN" \\
  ${location.origin}/api/site/trend

curl -H "Authorization: Bearer $TOKEN" \\
  ${location.origin}${historyCSVHref} -o history.csv`}</Box>
      {!paid && (
        <Typography variant="body2" color="text.secondary" sx={{ mt: 2 }}>
          The endpoints need a live plan; the token itself does not expire.
        </Typography>
      )}
    </Card>
  )
}

import { useState } from 'react'
import { Alert, Box, Button, Stack, Typography } from '@mui/material'
import { useApp } from '../AppLayout'
import { Card, Tag } from '../components/ui'
import { ApiError, billingCheckout, billingPortal } from '../api'
import type { Tone } from '../theme'

const planTone: Record<string, Tone> = { active: 'green', past_due: 'orange', canceled: 'grey', none: 'grey' }
const planLabel: Record<string, string> = { active: 'Active', past_due: 'Payment failed', canceled: 'Ended', none: 'No plan' }

const when = (iso: string | null) =>
  iso ? new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'long', year: 'numeric' }) : ''

// Every payment page is Polar's. This page only says where the account
// stands and sends the customer there; the webhook brings the answer back.
export default function BillingPage() {
  const { me } = useApp()
  const u = me.user
  const paid = u.plan_status === 'active' || u.plan_status === 'past_due'
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<string | null>(null)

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
    <Stack sx={{ gap: 2, maxWidth: 640 }}>
      <Box>
        <Typography variant="h3" component="h1">Billing</Typography>
        <Typography color="text.secondary" sx={{ mt: 0.5, maxWidth: '60ch' }}>
          One plan: a hundred tracked queries, five competitors, five engines, a run every day, the full fix list. $129 a month, cancel any time.
        </Typography>
      </Box>

      <Card sx={{ p: 3 }}>
        <Stack direction="row" sx={{ alignItems: 'center', gap: 1.5, flexWrap: 'wrap' }}>
          <Typography variant="h4" component="h2">Your plan</Typography>
          <Tag tone={planTone[u.plan_status] ?? 'grey'}>{planLabel[u.plan_status] ?? u.plan_status}</Tag>
        </Stack>
        <Typography color="text.secondary" sx={{ mt: 1 }}>
          {u.plan_status === 'active' && u.period_end && (u.cancel_at_period_end
            ? `Ends on ${when(u.period_end)}. Tracking continues until then.`
            : `Renews on ${when(u.period_end)}.`)}
          {u.plan_status === 'past_due' && 'Your last payment did not go through. Update your card to keep the daily runs going.'}
          {u.plan_status === 'canceled' && 'Your plan has ended. Your reports stay; the daily runs are paused until you start again.'}
          {u.plan_status === 'none' && 'Start the plan and the first run goes out on the next schedule, then one every day.'}
        </Typography>
        {err && <Alert severity="error" sx={{ mt: 2 }}>{err}</Alert>}
        <Stack direction="row" sx={{ gap: 1, mt: 2.5, flexWrap: 'wrap' }}>
          {paid ? (
            <Button variant="contained" disabled={busy} onClick={() => go(billingPortal)}>{busy ? 'Opening' : 'Manage billing'}</Button>
          ) : (
            <Button variant="contained" disabled={busy} onClick={() => go(billingCheckout)}>{busy ? 'Opening' : 'Start the plan'}</Button>
          )}
          {u.plan_status === 'canceled' && (
            <Button variant="outlined" disabled={busy} onClick={() => go(billingPortal)}>Past invoices</Button>
          )}
        </Stack>
        <Typography variant="body2" color="text.disabled" sx={{ mt: 2 }}>
          Payment is handled by Polar. We never see your card.
        </Typography>
      </Card>
    </Stack>
  )
}

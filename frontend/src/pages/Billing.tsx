import { useState } from 'react'
import { Alert, Box, Button, Stack, Typography } from '@mui/material'
import { useApp } from '../AppLayout'
import { Card, PageHead, Tag } from '../components/ui'
import { ApiError, billingCheckout, billingPortal, createAPIToken, historyCSVHref, revokeAPIToken } from '../api'
import { planMeta } from '../plan'

// Every payment page is Polar's. This page only says where the account
// stands and sends the customer there; the webhook brings the answer back.
export default function BillingPage() {
  const { me } = useApp()
  const u = me.user
  // This page used to hold its own `planTone` / `planLabel` records and four
  // inline sentences — a second source of truth for the same four states.
  const plan = planMeta(u)
  const paid = plan.entitled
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
    // The header band heads the page, so it runs the full width of the
    // column; everything under it keeps the settings measure. A rule that
    // stops two thirds of the way across reads as unfinished.
    <Stack sx={{ gap: 2.5, '& > *': { maxWidth: 820 }, '& > header': { maxWidth: 'none' } }}>
      <PageHead
        title="Billing"
        lead="One plan: fifty tracked queries, five competitors, five engines, the full fix list. The first run starts as soon as you approve your questions, then every Monday, plus up to three you start yourself each week, one a day. $129 a month, cancel any time."
      />

      <Card sx={{ p: 3 }}>
        <Stack direction="row" sx={{ alignItems: 'center', gap: 1.5, flexWrap: 'wrap' }}>
          <Typography variant="h4" component="h2">Your plan</Typography>
          <Tag tone={plan.badge.tone}>{plan.badge.label}</Tag>
        </Stack>
        <Typography color="text.secondary" sx={{ mt: 1 }}>{plan.statusLine}</Typography>
        {err && <Alert severity="error" sx={{ mt: 2 }}>{err}</Alert>}
        <Stack direction="row" sx={{ gap: 1, mt: 2.5, flexWrap: 'wrap' }}>
          {paid ? (
            <Button variant="contained" disabled={busy} onClick={() => go(billingPortal)}>{busy ? 'Opening' : 'Manage billing'}</Button>
          ) : (
            <Button variant="contained" disabled={busy} onClick={() => go(billingCheckout)}>{busy ? 'Opening' : 'Start the plan'}</Button>
          )}
          {/* Not copy, so not in the table: which controls exist is this
              page's business. Only a plan that once billed has invoices. */}
          {u.plan_status === 'canceled' && (
            <Button variant="outlined" disabled={busy} onClick={() => go(billingPortal)}>Past invoices</Button>
          )}
        </Stack>
        <Typography variant="body2" color="text.disabled" sx={{ mt: 2 }}>
          Payment is handled by Polar. We never see your card.
        </Typography>
      </Card>

      <ApiAccess hasToken={u.has_api_token} paid={paid} />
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
        <Button variant={hasToken ? 'outlined' : 'contained'} disabled={busy} onClick={() => run(createAPIToken)}>
          {hasToken ? 'Replace token' : 'Create token'}
        </Button>
        {hasToken && (
          <Button variant="text" disabled={busy} onClick={() => run(async () => { await revokeAPIToken(); return null })}>
            Revoke
          </Button>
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

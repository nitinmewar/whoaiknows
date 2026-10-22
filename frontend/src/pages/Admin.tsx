import { useEffect, useState } from 'react'
import { Link as RouterLink } from 'react-router-dom'
import { Alert, Box, Button, Link, MenuItem, Skeleton, Stack, Table, TableBody, TableCell, TableHead, TableRow, TextField, Typography } from '@mui/material'
import { useApp } from '../AppLayout'
import Chart, { Legend, type Line } from '../components/Chart'
import { Card, CardHead, MetricTabs, Stat, StatRow, Tag, ago, tabular } from '../components/ui'
import { ApiError, adminRate, engineShort, getAdminOverview, type AdminOverview } from '../api'
import { COUNTRIES, LANGUAGES } from '../markets'
import { useTokens, type Tone } from '../theme'
import { planBadge } from '../plan'

// The morning glance for the people running the service. Every number comes
// from counts and the small per-engine column; the page never loads a run.
// The API answers 404 to anyone not on the admin list, so this page is a
// view, not a gate.

const usd = (n: number) => `$${n.toFixed(n >= 100 ? 0 : 2)}`
const when = (s: string | null) => (s ? new Date(s).toLocaleString(undefined, { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' }) : '')
const statusTone: Record<string, Tone> = { done: 'good', pending: 'neutral', failed: 'bad' }
const engineName = (e: string) => (e === 'llm' ? 'Judge & writer' : engineShort[e] ?? e)

// One line per engine plus the judge and writer, tracked and free together,
// on the days the period holds. A day with no spend is a zero, not a gap,
// so the line does not lie about a quiet day.
function spendLines(o: AdminOverview): { lines: Line[]; labels: string[] } {
  const names = new Set<string>()
  for (const d of o.spend) for (const k of [...Object.keys(d.tracked), ...Object.keys(d.free)]) names.add(k)
  const order = [...names].sort((a, b) => (a === 'llm' ? 1 : b === 'llm' ? -1 : a.localeCompare(b)))
  const lines = order.map((name, i) => ({
    name: engineName(name), index: i,
    values: o.spend.map((d) => (d.tracked[name] ?? 0) + (d.free[name] ?? 0)),
  }))
  return { lines, labels: o.spend.map((d) => d.day.slice(5)) }
}

// The owner's outreach test: one domain, an optional market, and the link to
// send the lead by hand.
function RateDomain() {
  const [domain, setDomain] = useState('')
  const [country, setCountry] = useState('')
  const [language, setLanguage] = useState('')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<string | null>(null)
  const [done, setDone] = useState<{ slug: string; existing: boolean } | null>(null)
  const submit = async (e: React.FormEvent) => {
    e.preventDefault()
    setBusy(true)
    setErr(null)
    setDone(null)
    try {
      setDone(await adminRate(domain, country, country ? language : ''))
    } catch (x) {
      setErr(x instanceof ApiError ? x.message : 'Could not start the rating. Try again.')
    } finally {
      setBusy(false)
    }
  }
  return (
    <Card sx={{ p: 2.5 }}>
      <CardHead title="Rate a domain" sub="An outreach rating: no limits, no lead mail, your email on the row" />
      <Stack component="form" onSubmit={submit} direction="row" sx={{ gap: 1.5, flexWrap: 'wrap', alignItems: 'flex-start' }}>
        <TextField size="small" label="Domain" value={domain} onChange={(e) => setDomain(e.target.value)} sx={{ width: 240, flex: 'none' }} />
        <TextField
          select size="small" label="Country" value={country}
          onChange={(e) => { setCountry(e.target.value); if (!e.target.value) setLanguage('') }}
          sx={{ width: 200, flex: 'none' }}
        >
          <MenuItem value="">Inferred from the site</MenuItem>
          {COUNTRIES.map(([code, name]) => <MenuItem key={code} value={code}>{name}</MenuItem>)}
        </TextField>
        <TextField
          select size="small" label="Language" value={language} disabled={!country}
          onChange={(e) => setLanguage(e.target.value)}
          sx={{ width: 200, flex: 'none' }}
        >
          <MenuItem value="">Inferred from the site</MenuItem>
          {LANGUAGES.map(([code, name]) => <MenuItem key={code} value={code}>{name}</MenuItem>)}
        </TextField>
        <Button type="submit" variant="contained" disabled={busy || !domain.trim()} sx={{ height: 40, flex: 'none' }}>Rate</Button>
      </Stack>
      {err && <Typography color="error" variant="body2" sx={{ mt: 1.5 }}>{err}</Typography>}
      {done && (
        <Typography variant="body2" sx={{ mt: 1.5 }}>
          <Link component={RouterLink} to={`/r/${done.slug}`}>/r/{done.slug}</Link>
          {done.existing ? ', already rated this month' : ''}
        </Typography>
      )}
    </Card>
  )
}

export default function AdminPage() {
  const { me } = useApp()
  const t = useTokens()
  const [days, setDays] = useState<'7' | '30' | '90'>('30')
  const [o, setO] = useState<AdminOverview | null>(null)
  const [err, setErr] = useState<string | null>(null)
  useEffect(() => {
    let cancelled = false
    setErr(null)
    getAdminOverview(Number(days))
      .then((x) => { if (!cancelled) setO(x) })
      .catch(() => { if (!cancelled) setErr('Could not load the overview.') })
    return () => { cancelled = true }
  }, [days])

  if (!me.user.admin) return <Alert severity="info">Not found.</Alert>
  if (err) return <Alert severity="error">{err}</Alert>
  if (!o) return <Skeleton variant="rounded" height={420} />

  const n = o.now
  const stuck = n.oldest_pending && Date.now() - new Date(n.oldest_pending).getTime() > 30 * 60000
  const { lines, labels } = spendLines(o)
  const maxSpend = Math.max(1, ...lines.flatMap((l) => l.values.map((v) => v ?? 0)))
  const answers = (e: AdminOverview['engines'][number]) => e.ok + e.missing

  return (
    <Stack sx={{ gap: 3 }}>
      <Stack direction="row" sx={{ alignItems: 'flex-start', justifyContent: 'space-between', gap: 2, flexWrap: 'wrap' }}>
        <Box>
          <Typography variant="h3" component="h1">Admin</Typography>
          <Typography color="text.secondary" sx={{ mt: 0.5, maxWidth: '64ch' }}>
            Everything happening on the service: who is paying, what is stuck, what each engine costs, and OpenRouter's own meter beside our sum.
          </Typography>
        </Box>
        <MetricTabs value={days} onChange={setDays} options={[{ value: '7', label: '7 days' }, { value: '30', label: '30 days' }, { value: '90', label: '90 days' }]} />
      </Stack>

      <Card sx={{ p: 2.5 }}>
        <CardHead title="Now" sub="The morning glance" />
        <StatRow>
          <Stat label="Paying" value={n.paying} />
          <Stat label="Jobs waiting" value={n.pending_jobs} tone={stuck ? 'error.main' : undefined} />
          <Stat label="Failed runs, 24 h" value={n.failed_runs_24h} tone={n.failed_runs_24h ? 'error.main' : undefined} />
          <Stat label="Free ratings today" value={`${n.free_today} / ${n.free_cap}`} />
        </StatRow>
        <Typography variant="body2" color="text.secondary" sx={{ mt: 2 }}>
          {n.sites} sites.
          {n.pending_jobs > 0 && n.oldest_pending && ` Oldest job waiting ${ago(n.oldest_pending)}${stuck ? ', which is too long: check the worker' : ''}.`}
          {n.failed_out_jobs > 0 && ` ${n.failed_out_jobs} jobs gave up after three attempts.`}
          {' '}Plans: {Object.entries(n.by_plan).map(([k, v]) => `${v} ${k}`).join(', ') || 'none'}.
        </Typography>
        <StatRow>
          <Stat label="Spent this month, our sum" value={usd(n.spent_month)} />
          <Stat label="OpenRouter, this month" value={n.openrouter ? usd(n.openrouter.usage_monthly) : '—'} />
          <Stat label="OpenRouter, today" value={n.openrouter ? usd(n.openrouter.usage_daily) : '—'} />
          <Stat label="Credit remaining" value={n.openrouter ? (n.openrouter.limit_remaining == null ? 'unlimited' : usd(n.openrouter.limit_remaining)) : '—'} />
        </StatRow>
        {n.openrouter && Math.abs(n.openrouter.usage_monthly - n.spent_month) > 5 && (
          <Alert severity="warning" sx={{ mt: 2 }}>
            OpenRouter has billed {usd(n.openrouter.usage_monthly)} this month and our tables account for {usd(n.spent_month)}. Something is spending outside the runs recorded here.
          </Alert>
        )}
        {!n.openrouter && <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mt: 1.5 }}>OpenRouter's meter did not answer.</Typography>}
      </Card>

      <Card sx={{ p: 2.5 }}>
        <CardHead title="Spend by engine" sub={`Per day for ${o.days} days, tracked runs and free ratings together`} />
        {lines.length ? (
          <>
            <Chart lines={lines} labels={labels} max={Math.ceil(maxSpend * 1.1 * 100) / 100} suffix="$" />
            <Legend lines={lines} />
          </>
        ) : (
          <Typography color="text.secondary">Nothing finished in this period.</Typography>
        )}
      </Card>

      <Card sx={{ p: 0, overflow: 'hidden' }}>
        <Box sx={{ p: 2.5, pb: 0 }}><CardHead title="Engines" sub="What each one cost and how it did in the period. A broken or expensive engine shows here first." /></Box>
        <Box sx={{ overflowX: 'auto' }}>
          <Table size="small">
            <TableHead><TableRow>
              <TableCell>Engine</TableCell><TableCell align="right">Answers</TableCell><TableCell align="right">Missing</TableCell>
              <TableCell align="right">Searched</TableCell><TableCell align="right">Cost</TableCell><TableCell align="right">Per answer</TableCell>
            </TableRow></TableHead>
            <TableBody>
              {o.engines.map((e) => (
                <TableRow key={e.engine}>
                  <TableCell sx={{ fontWeight: 500 }}>{engineName(e.engine)}</TableCell>
                  <TableCell align="right" sx={tabular}>{e.engine === 'llm' ? '' : answers(e)}</TableCell>
                  <TableCell align="right" sx={{ ...tabular, color: e.missing ? 'error.main' : undefined }}>{e.engine === 'llm' ? '' : e.missing}</TableCell>
                  <TableCell align="right" sx={tabular}>{e.engine === 'llm' ? '' : e.searched}</TableCell>
                  <TableCell align="right" sx={tabular}>{usd(e.usd)}</TableCell>
                  <TableCell align="right" sx={tabular}>{e.engine === 'llm' || !e.ok ? '' : `$${(e.usd / e.ok).toFixed(3)}`}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Box>
      </Card>

      <Card sx={{ p: 0, overflow: 'hidden' }}>
        <Box sx={{ p: 2.5, pb: 0 }}><CardHead title="Users" sub="Every account, sorted by what it cost in the period" /></Box>
        <Box sx={{ overflowX: 'auto' }}>
          <Table size="small">
            <TableHead><TableRow>
              <TableCell>Account</TableCell><TableCell>Plan</TableCell><TableCell>Site</TableCell><TableCell align="right">Queries</TableCell>
              <TableCell align="right">Runs</TableCell><TableCell>Last run</TableCell><TableCell align="right">Score</TableCell>
              <TableCell align="right">Spend</TableCell><TableCell align="right">All time</TableCell>
            </TableRow></TableHead>
            <TableBody>
              {o.users.map((u) => (
                <TableRow key={u.id}>
                  <TableCell sx={{ whiteSpace: 'normal', wordBreak: 'break-all' }}>{u.email}</TableCell>
                  <TableCell><Tag tone={planBadge(u.plan).tone}>{u.plan}</Tag></TableCell>
                  <TableCell sx={tabular}>{u.domain || '—'}{u.country && <Typography component="span" variant="caption" color="text.secondary"> {u.country}{u.language && `/${u.language}`}</Typography>}</TableCell>
                  <TableCell align="right" sx={tabular}>{u.domain ? `${u.queries} + ${u.competitors}` : ''}</TableCell>
                  <TableCell align="right" sx={tabular}>{u.runs}</TableCell>
                  <TableCell sx={tabular}>{u.last_run_at ? <>{ago(u.last_run_at)} ago <Tag tone={statusTone[u.last_run_status] ?? 'neutral'}>{u.last_run_status}</Tag></> : ''}</TableCell>
                  <TableCell align="right" sx={tabular}>{u.last_score ?? ''}</TableCell>
                  <TableCell align="right" sx={tabular}>{usd(u.spend)}</TableCell>
                  <TableCell align="right" sx={{ ...tabular, color: 'text.secondary' }}>{usd(u.spend_all)}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Box>
      </Card>

      <Card sx={{ p: 0, overflow: 'hidden' }}>
        <Box sx={{ p: 2.5, pb: 0 }}><CardHead title="Recent runs" sub="The last fifty across every site, with the error as stored" /></Box>
        <Box sx={{ overflowX: 'auto' }}>
          <Table size="small">
            <TableHead><TableRow>
              <TableCell>#</TableCell><TableCell>Site</TableCell><TableCell>Started</TableCell><TableCell>Status</TableCell>
              <TableCell align="right">Score</TableCell><TableCell align="right">Cost</TableCell><TableCell>Error</TableCell>
            </TableRow></TableHead>
            <TableBody>
              {o.runs.map((r) => (
                <TableRow key={r.id}>
                  <TableCell sx={{ ...tabular, color: 'text.disabled' }}>{r.id}</TableCell>
                  <TableCell>{r.domain}</TableCell>
                  <TableCell sx={tabular}>{when(r.created_at)}</TableCell>
                  <TableCell><Tag tone={statusTone[r.status] ?? 'neutral'}>{r.status}</Tag></TableCell>
                  <TableCell align="right" sx={tabular}>{r.score ?? ''}</TableCell>
                  <TableCell align="right" sx={tabular}>{usd(r.cost_usd)}</TableCell>
                  <TableCell sx={{ whiteSpace: 'normal', color: 'text.secondary', maxWidth: 360, fontFamily: r.error ? 'ui-monospace, monospace' : undefined, fontSize: 12 }}>{r.error}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Box>
      </Card>

      <RateDomain />

      <Box sx={{ display: 'grid', gridTemplateColumns: { xs: 'minmax(0, 1fr)', md: '1fr 1fr' }, gap: 1.5 }}>
        <Card sx={{ p: 2.5 }}>
          <CardHead title="Free ratings, 7 days" sub="The top of the funnel" />
          <StatRow>
            <Stat label="Requested" value={o.free.count} />
            <Stat label="Finished" value={o.free.done} />
            <Stat label="Failed" value={o.free.failed} tone={o.free.failed ? 'error.main' : undefined} />
            <Stat label="Became a site" value={o.free.claimed} />
            <Stat label="Outreach" value={o.free.outreach} />
          </StatRow>
          <Typography variant="body2" color="text.secondary" sx={{ mt: 2 }}>Cost {usd(o.free.cost_usd)}{o.free.count ? `, ${usd(o.free.cost_usd / o.free.count)} each` : ''}.</Typography>
          <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>
            {o.free.referrers?.length ? `Referrers: ${o.free.referrers.map((r) => `${r.host} (${r.count})`).join(', ')}` : 'No referrers yet'}
          </Typography>
        </Card>
        <Card sx={{ p: 2.5 }}>
          <CardHead title="Billing events" sub="The last twenty from Polar" />
          {o.billing.length ? (
            <Stack sx={{ gap: 0.5 }}>
              {o.billing.map((b) => (
                <Stack key={b.id} direction="row" sx={{ justifyContent: 'space-between', gap: 2, fontSize: 13 }}>
                  <Box sx={{ fontFamily: 'ui-monospace, monospace', color: t.text }}>{b.type}</Box>
                  <Box sx={{ color: 'text.secondary', ...tabular, flex: 'none' }}>{when(b.received_at)}</Box>
                </Stack>
              ))}
            </Stack>
          ) : <Typography color="text.secondary">None yet.</Typography>}
        </Card>
      </Box>
    </Stack>
  )
}

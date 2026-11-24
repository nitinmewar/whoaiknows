import { useEffect, useState } from 'react'
import { Link as RouterLink, useParams } from 'react-router-dom'
import { Alert, Box, Button, Skeleton, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import { useApp } from '../AppLayout'
import { Card, MetricCell, PageHead, Scroller, Tag, tabular } from '../components/ui'
import LiveRun from '../components/LiveRun'
import Chart from '../components/Chart'
import { NoSite } from './Lists'
import { Stat } from './RatingPages'
import { InsetGroup, Panel } from '../components/app/blocks'
import { PageSkeleton } from '../components/app/PageSkeleton'
import { ApiError, getRun, getRuns, historyCSVHref, resultsCSVHref, startRun, type Run } from '../api'
import type { Tone } from '../theme'
import { planMeta } from '../plan'
import { busyAction } from '../components/busy'

// A run that worked is not news: `done` is the expected state and takes the
// neutral tag, so the one red row on the page is the one worth opening.
const statusTone: Record<Run['status'], Tone> = { pending: 'neutral', done: 'neutral', failed: 'bad' }
const statusLabel: Record<Run['status'], string> = { pending: 'Running', done: 'Done', failed: 'Failed' }
const kindTone: Record<Run['kind'], Tone> = { free: 'neutral', first: 'neutral', weekly: 'neutral', manual: 'neutral' }
const kindLabel: Record<Run['kind'], string> = { free: 'Free rating', first: 'First run', weekly: 'Scheduled', manual: 'Started by you' }

// "11:24 PM" today, "1 Oct, 11:24 PM" on any other day, in the browser's zone.
function nextRunLabel(iso: string) {
  const at = new Date(iso)
  const time = at.toLocaleTimeString(undefined, { hour: 'numeric', minute: '2-digit' })
  if (at.toDateString() === new Date().toDateString()) return time
  return `${at.toLocaleDateString(undefined, { day: 'numeric', month: 'short' })}, ${time}`
}

const when = (iso: string) => new Date(iso).toLocaleString(undefined, { day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit' })

// The weekly run is a Monday 06:00 UTC schedule (railway.cron.json).
function nextMonday(): string {
  const d = new Date()
  d.setUTCDate(d.getUTCDate() + (((8 - d.getUTCDay()) % 7) || 7))
  d.setUTCHours(6, 0, 0, 0)
  return d.toLocaleDateString('en-US', { weekday: 'short', month: 'short', day: 'numeric' })
}

const smUp = { display: { xs: 'none', sm: 'table-cell' } } as const

export default function RunsPage() {
  const { me } = useApp()
  const [runs, setRuns] = useState<Run[] | null>(null)
  const [nextRunAt, setNextRunAt] = useState<string | undefined>()
  const [err, setErr] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const paid = planMeta(me.user).entitled

  async function runNow() {
    setBusy(true)
    setErr(null)
    try {
      await startRun()
    } catch (x) {
      setErr(x instanceof ApiError ? x.message : 'Could not start a run. Try again.')
    }
    // Refreshed either way: a refusal still moves the next run's time.
    try {
      const r = await getRuns()
      setRuns(r.runs)
      setNextRunAt(r.next_run_at)
    } catch { /* the list on screen stays; the error above says enough */ }
    setBusy(false)
  }

  useEffect(() => {
    if (!me.site) return
    let cancelled = false
    getRuns()
      .then((r) => { if (!cancelled) { setRuns(r.runs); setNextRunAt(r.next_run_at) } })
      .catch(() => { if (!cancelled) setErr('Could not load your runs.') })
    return () => { cancelled = true }
  }, [me.site])

  if (!me.site) return <NoSite />
  if (err && !runs) return <Alert severity="error">{err}</Alert>
  if (!runs) return <PageSkeleton title="Runs" shape="strip-table" />

  const tracked = runs.filter((r) => r.kind !== 'free').length
  const pending = runs.some((r) => r.status === 'pending')
  // Newest first, whatever order they arrive in; each run's score is compared
  // with the finished run before it.
  const sorted = [...runs].sort((a, c) => +new Date(c.created_at) - +new Date(a.created_at))
  const scored = sorted.filter((r) => r.status === 'done' && r.score != null)
  const prevScore = (r: Run) => { const k = scored.indexOf(r); return k >= 0 && scored[k + 1] ? scored[k + 1].score! : null }
  const latest = scored[0]
  const first = scored.at(-1)
  const move = latest && prevScore(latest) !== null ? latest.score! - prevScore(latest)! : null
  return (
    <Stack sx={{ gap: 2 }}>
      <PageHead
        title="Runs"
        action={paid && (
          <>
            {nextRunAt && !pending && (
              <Typography variant="body2" sx={{ color: 'text.secondary' }}>You can run again at {nextRunLabel(nextRunAt)}</Typography>
            )}
            <Button component="a" href={historyCSVHref} download variant="outlined" size="small" sx={{ flex: 'none' }}>
              History CSV
            </Button>
            <Button
              variant="contained"
              size="small"
              onClick={runNow}
              sx={{ flex: 'none' }}
              {...busyAction(busy, 'Starting', pending ? 'Run in progress' : 'Run now')}
              disabled={busy || pending || !!nextRunAt}
            />
          </>
        )}
      />
      <Panel bodyClassName="p-0">
        <InsetGroup min={scored.length >= 3 ? 170 : 110}>
          <Stat label="Next weekly run" value={paid ? nextMonday() : '–'} note={paid ? 'Every Monday, the same questions' : 'Weekly runs start with a plan'} />
          <Stat label="Latest score" value={latest?.score ?? '–'} unit={latest ? '/ 100' : undefined}
            note={move === null ? (latest ? when(latest.created_at) : 'No finished run yet') : `${move > 0 ? '+' : move < 0 ? '−' : ''}${Math.abs(move)} since the run before`} />
          <Stat label="Runs finished" value={scored.length} note={first ? `Since ${when(first.created_at)}` : undefined} />
          {scored.length >= 3 && <Stat label="Since your first run" value={latest && first && latest !== first ? `${latest.score! - first.score! >= 0 ? '+' : '−'}${Math.abs(latest.score! - first.score!)}` : '–'} unit={latest && first && latest !== first ? 'points' : undefined} note={first && latest ? `From ${first.score} to ${latest.score}` : undefined} />}
        </InsetGroup>
      </Panel>
      {err && <Alert severity="error">{err}</Alert>}

      {/* A line needs three points to say anything; two is the Change column. */}
      {scored.length >= 3 && (
        <Panel title="Score, run by run" sub={`${scored.length} finished runs, oldest on the left`}>
          <Chart height={200} max={Math.min(100, Math.ceil((Math.max(...scored.map((x) => x.score!)) + 1) / 25) * 25)} lines={[{ name: 'Score', index: 0, own: true, values: [...scored].reverse().map((x) => x.score!) }]}
            labels={[...scored].reverse().map((x) => new Date(x.created_at).toLocaleDateString(undefined, { day: 'numeric', month: 'short' }))} />
        </Panel>
      )}

      {!paid && tracked === 0 && (
        <Alert severity="info" action={<Button component={RouterLink} to="/app/billing" size="small" variant="contained" sx={{ flex: 'none' }}>Start the plan</Button>}>
          Weekly runs start with a plan. Each one asks every assistant every tracked question again and adds a point to your trend.
        </Alert>
      )}

      <Card sx={{ p: 0, overflow: 'hidden' }}>
        {/* The Card clips, so on a phone the last three columns were simply
            gone — 281px of the table unreachable by any gesture. Scroller is
            the one that scrolls, fades the cut edge and takes focus. */}
        <Scroller note="Scroll sideways for the score and the report">
        <Table size="small">
          <TableHead>
            <TableRow>
              <TableCell sx={{ width: 28, ...smUp }}>#</TableCell>
              <TableCell>Started</TableCell>
              <TableCell sx={smUp}>Kind</TableCell>
              <TableCell sx={smUp}>Status</TableCell>
              <TableCell align="right">Score</TableCell>
              <TableCell align="right">Change</TableCell>
              {/* The actions column. A header cell with nothing in it at all
                  is an axe `empty-table-header` violation, so it is named for
                  a screen reader and hidden from everyone else. */}
              <TableCell align="right"><span className="sr-only">Actions</span></TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {sorted.map((r, i) => (
              <TableRow key={`${r.kind}-${r.id}`}>
                <TableCell sx={{ color: 'text.disabled', ...tabular, ...smUp }}>{runs.length - i}</TableCell>
                <TableCell sx={{ ...tabular, whiteSpace: 'nowrap' }}>
                  <Box component="span" sx={{ display: { xs: 'none', sm: 'inline' } }}>{when(r.created_at)}</Box>
                  <Box component="span" sx={{ display: { sm: 'none' } }}>{new Date(r.created_at).toLocaleDateString(undefined, { day: 'numeric', month: 'short' })}</Box>
                </TableCell>
                <TableCell sx={smUp}><Tag tone={kindTone[r.kind]}>{kindLabel[r.kind]}</Tag></TableCell>
                <TableCell sx={smUp}>
                  <Stack sx={{ alignItems: 'flex-start', gap: 0.25 }}>
                    <Tag tone={statusTone[r.status]}>{statusLabel[r.status]}</Tag>
                    {r.error && <Typography variant="caption" color="text.secondary" sx={{ whiteSpace: 'normal', maxWidth: 260 }}>{r.error}</Typography>}
                  </Stack>
                </TableCell>
                <TableCell align="right">
                  {r.score == null
                    ? <Box component="span" sx={{ color: 'text.disabled' }}>–</Box>
                    : <MetricCell value={r.score} />}
                </TableCell>
                <TableCell align="right" sx={tabular}>
                  {(() => {
                    const was = prevScore(r)
                    if (was === null || r.score == null) return <Box component="span" sx={{ color: 'text.disabled' }}>–</Box>
                    const d = r.score - was
                    return <Box component="span" sx={{ color: d > 0 ? 'success.main' : d < 0 ? 'error.main' : 'text.secondary', fontWeight: d ? 500 : 400 }}>{d > 0 ? `+${d}` : d < 0 ? `−${-d}` : '0'}</Box>
                  })()}
                </TableCell>
                <TableCell align="right">
                  {r.status === 'pending' && r.kind !== 'free' && (
                    <Button component={RouterLink} to={`/app/runs/${r.id}`} size="small" variant="text">Watch</Button>
                  )}
                  {r.status === 'done' && (
                    <Stack direction="row" sx={{ gap: 0.5, justifyContent: 'flex-end' }}>
                      {paid && r.kind !== 'free' && (
                        <Button component="a" href={resultsCSVHref(r.id)} download size="small" variant="text" aria-label={`Download run ${r.id} as CSV`} sx={{ display: { xs: 'none', sm: 'inline-flex' } }}>
                          CSV
                        </Button>
                      )}
                      <Button component={RouterLink} to={r.slug ? `/r/${r.slug}` : `/app/runs/${r.id}/report`} size="small" variant="text">
                        {r.slug ? 'Open' : 'Report'}
                      </Button>
                    </Stack>
                  )}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
        </Scroller>
      </Card>
    </Stack>
  )
}


// The page "Run it now" lands on, and the one the Runs table's Watch opens: a
// tracked run as it happens (spec/07, spec/26 §3 step 4). It polls the run
// until it is over, which is what runs.progress made possible — before that
// column a paying customer had nothing to watch at all.
export function RunLivePage() {
  const { me } = useApp()
  const id = Number(useParams().id)
  const [run, setRun] = useState<Run | null>(null)
  const [err, setErr] = useState<string | null>(null)

  useEffect(() => {
    if (!id) return
    let timer: ReturnType<typeof setTimeout> | undefined
    let cancelled = false
    async function tick() {
      try {
        const r = await getRun(id)
        if (cancelled) return
        setRun(r.run)
        setErr(null)
        if (r.run.status === 'pending') timer = setTimeout(tick, 2000)
      } catch (x) {
        if (cancelled) return
        const gone = x instanceof ApiError && x.status === 404
        setErr(gone ? 'There is no run at this address.' : 'Could not load the run. Retrying.')
        if (!gone) timer = setTimeout(tick, 5000)
      }
    }
    tick()
    return () => {
      cancelled = true
      clearTimeout(timer)
    }
  }, [id])

  if (!me.site) return <NoSite />
  if (err && !run) return <Alert severity="error">{err}</Alert>
  if (!run) return <Skeleton variant="rounded" height={420} />

  if (run.status === 'failed') {
    return (
      <Card sx={{ p: 3, maxWidth: 560 }}>
        <Typography variant="h3" component="h1">This run did not finish</Typography>
        <Typography color="text.secondary" sx={{ mt: 1 }}>{run.error || 'It stopped part-way through.'}</Typography>
        <Stack direction="row" sx={{ gap: 1, mt: 2.5 }}>
          <Button component={RouterLink} to="/app/runs" variant="contained">All runs</Button>
        </Stack>
      </Card>
    )
  }
  if (run.status === 'done') {
    // The score before the dashboard: a dense screen as a jump-cut wastes the
    // moment the customer has been waiting ten minutes for (spec/07).
    return (
      <Card sx={{ p: 3, maxWidth: 560 }}>
        <Typography variant="h3" component="h1">
          {me.site.domain} scores {run.score ?? 0} of 100
        </Typography>
        <Typography color="text.secondary" sx={{ mt: 1 }}>
          Your baseline. The next run goes out on Monday, and the dashboard says where you stand, why you lose
          and what to change this week.
        </Typography>
        <Stack direction="row" sx={{ gap: 1, mt: 2.5 }}>
          <Button component={RouterLink} to="/app" variant="contained">Open the dashboard</Button>
          <Button component={RouterLink} to={`/app/runs/${run.id}/report`} variant="outlined">Full report</Button>
        </Stack>
      </Card>
    )
  }
  return (
    <Box sx={{ maxWidth: 960 }}>
      {err && <Alert severity="warning" sx={{ mb: 2 }}>{err}</Alert>}
      <LiveRun row={{ slug: '', domain: me.site.domain, status: 'pending', created_at: run.created_at, progress: run.progress }} />
    </Box>
  )
}

import { useEffect, useState } from 'react'
import { Link as RouterLink, useParams } from 'react-router-dom'
import { Alert, Box, Button, Skeleton, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import { useApp } from '../AppLayout'
import { Card, MetricCell, PageHead, Scroller, Tag, tabular } from '../components/ui'
import LiveRun from '../components/LiveRun'
import { NoSite } from './Lists'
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
  if (!runs) return <Skeleton variant="rounded" height={320} />

  const tracked = runs.filter((r) => r.kind !== 'free').length
  const pending = runs.some((r) => r.status === 'pending')
  return (
    <Stack sx={{ gap: 3 }}>
      <PageHead
        title="Runs"
        lead={`Every time we asked the engines about ${me.site.domain}, newest first. Your free rating is run 1. Your first tracked run starts as soon as you approve your questions, then one goes out every Monday on its own. You can start up to three more a week from here, each at least 24 hours after the last.`}
        action={paid && (
          <>
            {nextRunAt && !pending && (
              <Typography variant="body2" sx={{ color: 'text.secondary' }}>Next run at {nextRunLabel(nextRunAt)}</Typography>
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
      {err && <Alert severity="error">{err}</Alert>}

      {!paid && tracked === 0 && (
        <Alert severity="info" action={<Button component={RouterLink} to="/app/billing" size="small" variant="contained" sx={{ flex: 'none' }}>Start the plan</Button>}>
          Weekly runs start with a plan. Each one re-asks every engine every tracked query and adds a point to your trend.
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
              <TableCell sx={{ width: 28 }}>#</TableCell>
              <TableCell>Started</TableCell>
              <TableCell>Kind</TableCell>
              <TableCell>Status</TableCell>
              <TableCell align="right">Score</TableCell>
              {/* The actions column. A header cell with nothing in it at all
                  is an axe `empty-table-header` violation, so it is named for
                  a screen reader and hidden from everyone else. */}
              <TableCell align="right"><span className="sr-only">Actions</span></TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {runs.map((r, i) => (
              <TableRow key={`${r.kind}-${r.id}`}>
                <TableCell sx={{ color: 'text.disabled', ...tabular }}>{runs.length - i}</TableCell>
                <TableCell sx={tabular}>{when(r.created_at)}</TableCell>
                <TableCell><Tag tone={kindTone[r.kind]}>{kindLabel[r.kind]}</Tag></TableCell>
                <TableCell>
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
                <TableCell align="right">
                  {r.status === 'pending' && r.kind !== 'free' && (
                    <Button component={RouterLink} to={`/app/runs/${r.id}`} size="small" variant="text">Watch</Button>
                  )}
                  {r.status === 'done' && (
                    <Stack direction="row" sx={{ gap: 0.5, justifyContent: 'flex-end' }}>
                      {paid && r.kind !== 'free' && (
                        <Button component="a" href={resultsCSVHref(r.id)} download size="small" variant="text" aria-label={`Download run ${r.id} as CSV`}>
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

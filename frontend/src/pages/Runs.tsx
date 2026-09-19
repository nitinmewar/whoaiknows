import { useEffect, useState } from 'react'
import { Link as RouterLink } from 'react-router-dom'
import { Alert, Box, Button, Skeleton, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import { useApp } from '../AppLayout'
import { Card, MetricCell, PageHead, Scroller, Tag, tabular } from '../components/ui'
import { NoSite } from './Lists'
import { ApiError, getRuns, historyCSVHref, resultsCSVHref, startRun, type Run } from '../api'
import type { Tone } from '../theme'

// A run that worked is not news: `done` is the expected state and takes the
// neutral tag, so the one red row on the page is the one worth opening.
const statusTone: Record<Run['status'], Tone> = { pending: 'neutral', done: 'neutral', failed: 'bad' }
const statusLabel: Record<Run['status'], string> = { pending: 'Running', done: 'Done', failed: 'Failed' }
const kindTone: Record<Run['kind'], Tone> = { free: 'neutral', weekly: 'neutral', manual: 'neutral' }
const kindLabel: Record<Run['kind'], string> = { free: 'Free rating', weekly: 'Scheduled', manual: 'Started by you' }

const when = (iso: string) => new Date(iso).toLocaleString(undefined, { day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit' })

export default function RunsPage() {
  const { me } = useApp()
  const [runs, setRuns] = useState<Run[] | null>(null)
  const [err, setErr] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const paid = me.user.plan_status === 'active' || me.user.plan_status === 'past_due'

  async function runNow() {
    setBusy(true)
    setErr(null)
    try {
      await startRun()
      setRuns((await getRuns()).runs)
    } catch (x) {
      setErr(x instanceof ApiError ? x.message : 'Could not start a run. Try again.')
    } finally {
      setBusy(false)
    }
  }

  useEffect(() => {
    if (!me.site) return
    let cancelled = false
    getRuns()
      .then((r) => { if (!cancelled) setRuns(r.runs) })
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
        lead={`Every time we asked the engines about ${me.site.domain}, newest first. Your free rating is run 1. A tracked run happens every Monday on its own. You can start up to three more a week from here, one a day.`}
        action={paid && (
          <>
            <Button component="a" href={historyCSVHref} download variant="outlined" size="small" sx={{ flex: 'none' }}>
              History CSV
            </Button>
            <Button variant="contained" size="small" onClick={runNow} disabled={busy || pending} sx={{ flex: 'none' }}>
              {pending ? 'Run in progress' : busy ? 'Starting' : 'Run now'}
            </Button>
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
              <TableCell align="right" />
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

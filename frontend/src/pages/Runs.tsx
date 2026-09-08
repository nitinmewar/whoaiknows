import { useEffect, useState } from 'react'
import { Link as RouterLink } from 'react-router-dom'
import { Alert, Box, Button, Skeleton, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import { useApp } from '../AppLayout'
import { Card, MetricCell, Tag, tabular } from '../components/ui'
import { NoSite } from './Lists'
import { band, getRuns, type Run } from '../api'
import type { Tone } from '../theme'

const statusTone: Record<Run['status'], Tone> = { pending: 'blue', done: 'green', failed: 'red' }
const statusLabel: Record<Run['status'], string> = { pending: 'Running', done: 'Done', failed: 'Failed' }

const when = (iso: string) => new Date(iso).toLocaleString(undefined, { day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit' })

export default function RunsPage() {
  const { me } = useApp()
  const [runs, setRuns] = useState<Run[] | null>(null)
  const [err, setErr] = useState<string | null>(null)

  useEffect(() => {
    if (!me.site) return
    let cancelled = false
    getRuns()
      .then((r) => { if (!cancelled) setRuns(r.runs) })
      .catch(() => { if (!cancelled) setErr('Could not load your runs.') })
    return () => { cancelled = true }
  }, [me.site])

  if (!me.site) return <NoSite />
  if (err) return <Alert severity="error">{err}</Alert>
  if (!runs) return <Skeleton variant="rounded" height={320} />

  const weekly = runs.filter((r) => r.kind === 'weekly').length
  return (
    <Stack sx={{ gap: 2, maxWidth: 880 }}>
      <Box>
        <Typography variant="h3" component="h1">Runs</Typography>
        <Typography color="text.secondary" sx={{ mt: 0.5, maxWidth: '64ch' }}>
          Every time we asked the engines about {me.site.domain}, newest first. Your free rating is run 1.
        </Typography>
      </Box>

      {weekly === 0 && (
        <Alert severity="info" action={<Button component={RouterLink} to="/#pricing" size="small" variant="contained" sx={{ flex: 'none' }}>See the plan</Button>}>
          Weekly runs start with a plan. Each one re-asks every engine every tracked query and adds a point to your trend.
        </Alert>
      )}

      <Card sx={{ p: 0, overflow: 'hidden' }}>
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
                <TableCell><Tag tone={r.kind === 'free' ? 'grey' : 'violet'}>{r.kind === 'free' ? 'Free rating' : 'Weekly'}</Tag></TableCell>
                <TableCell><Tag tone={statusTone[r.status]}>{statusLabel[r.status]}</Tag></TableCell>
                <TableCell align="right">
                  {r.score == null
                    ? <Box component="span" sx={{ color: 'text.disabled' }}>–</Box>
                    : <MetricCell value={r.score} tone={`${band(r.score).color}.main`} />}
                </TableCell>
                <TableCell align="right">
                  {r.slug && r.status === 'done' && (
                    <Button component={RouterLink} to={`/r/${r.slug}`} size="small" variant="text">Open</Button>
                  )}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </Card>
    </Stack>
  )
}

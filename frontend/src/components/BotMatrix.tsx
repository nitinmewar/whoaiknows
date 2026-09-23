import { useEffect, useState } from 'react'
import { Box, Button, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import { ApiError, getAudit, pagePath, runAudit, type BotAudit } from '../api'
import { Card, Tag, ago } from './ui'
import { cellLabel, matrix, type CellState } from '../audit'
import type { Tone } from '../theme'

const tone: Record<CellState, Tone> = { allowed: 'good', robots: 'bad', refused: 'warn', broken: 'bad', unknown: 'neutral' }

const pollEvery = 5000
const pollFor = 3 * 60 * 1000 // an audit is up to 160 paced requests; longer than this is a worker problem

// What each AI crawler got when we visited the site as it: bots down, audited
// URLs across (spec/22 §5). The site's own audit is the source; the one stored
// on the run is the fallback until the endpoint has anything.
export default function BotMatrix({ fallback }: { fallback?: BotAudit | null }) {
  const [audit, setAudit] = useState<BotAudit | null>(null)
  const [at, setAt] = useState<string | null>(null)
  const [note, setNote] = useState('')
  const [busy, setBusy] = useState(false)
  const [since, setSince] = useState(0) // when polling started, 0 when not polling

  useEffect(() => {
    let cancelled = false
    getAudit().then((r) => {
      if (cancelled) return
      setAudit(r.bot_audit)
      setAt(r.bot_audit_at)
    }).catch(() => {})
    return () => { cancelled = true }
  }, [])

  // The endpoint answers 202 and the worker audits out of band, so the only
  // sign it finished is the stored time changing.
  useEffect(() => {
    if (!since) return
    const was = at
    const id = setInterval(async () => {
      if (Date.now() - since > pollFor) {
        setSince(0)
        setNote('Still running; refresh this page later to see it.')
        return
      }
      try {
        const r = await getAudit()
        if (r.bot_audit_at && r.bot_audit_at !== was) {
          setAudit(r.bot_audit)
          setAt(r.bot_audit_at)
          setSince(0)
          setNote('')
        }
      } catch { /* a failed poll is not a failed audit; the next tick may land */ }
    }, pollEvery)
    return () => clearInterval(id)
  }, [since, at])

  async function again() {
    setBusy(true)
    setNote('')
    try {
      await runAudit()
      setSince(Date.now())
      setNote('Visiting your site as each crawler. It takes a couple of minutes.')
    } catch (e) {
      setNote(e instanceof ApiError && e.status === 429
        ? `Once a day${at ? `; last audited ${ago(at)} ago` : ''}.`
        : 'Could not start the audit. Try again.')
    } finally {
      setBusy(false)
    }
  }

  const shown = audit ?? fallback ?? null
  const when = at ?? shown?.at ?? null
  const m = shown ? matrix(shown) : null
  return (
    <Card sx={{ p: 0, overflow: 'hidden' }}>
      <Stack direction="row" sx={{ alignItems: 'flex-start', justifyContent: 'space-between', gap: 1.5, flexWrap: 'wrap', p: 2 }}>
        <Box sx={{ minWidth: 0 }}>
          <Typography variant="h4" component="h3" sx={{ fontSize: 16 }}>What each AI crawler got</Typography>
          <Typography variant="body2" color="text.secondary" sx={{ mt: 0.25, maxWidth: '70ch' }}>
            {when ? `Audited ${ago(when)} ago.` : 'Not audited yet.'} We cannot read your server logs, so we visit your site as each crawler and record what it got.
          </Typography>
        </Box>
        <Button size="small" variant="outlined" onClick={again} disabled={busy || since > 0}>Audit again</Button>
      </Stack>
      {note && <Typography variant="body2" color="text.secondary" sx={{ px: 2, pb: 2, mt: -1 }}>{note}</Typography>}
      {m && m.bots.length > 0 && (
        <>
          <Box sx={{ overflowX: 'auto', borderTop: 1, borderColor: 'divider' }}>
            <Table size="small">
              <TableHead>
                <TableRow>
                  <TableCell>Crawler</TableCell>
                  {m.urls.map((u) => (
                    <TableCell key={u} title={u} sx={{ whiteSpace: 'nowrap' }}>{pagePath(u)}</TableCell>
                  ))}
                </TableRow>
              </TableHead>
              <TableBody>
                {m.bots.map((b, i) => (
                  <TableRow key={b}>
                    <TableCell sx={{ fontWeight: 500, whiteSpace: 'nowrap' }}>{b}</TableCell>
                    {m.cells[i].map((c, j) => (
                      <TableCell key={m.urls[j]}><Tag tone={tone[c.state]}>{cellLabel(c)}</Tag></TableCell>
                    ))}
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </Box>
          <Typography variant="caption" color="text.secondary" sx={{ display: 'block', p: 2 }}>
            blocked: your robots.txt disallows that crawler · refused: your edge answered it with that status while answering ours with 200 ·
            broken: that status to every crawler, ours included.
          </Typography>
        </>
      )}
    </Card>
  )
}

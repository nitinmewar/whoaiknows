import type { ReactNode } from 'react'
import { Link as RouterLink } from 'react-router-dom'
import { Alert, Box, Button, Link, Skeleton, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import { useEffect, useState } from 'react'
import { useApp, useSiteRating } from '../AppLayout'
import { BrandRow, Card, Tag, tabular } from '../components/ui'
import { Gain } from '../components/ResultView'
import { NoSite } from './Lists'
import {
  categoryLabel, getFixesDone, markFixDone, pagePath, safeURL, sourceTypeLabel, unmarkFix,
  type Fix, type FixDone, type Rating,
} from '../api'
import { useTokens, type Tone } from '../theme'

const sourceTone: Record<string, Tone> = {
  review_site: 'orange', listicle: 'orange', news: 'orange', forum: 'blue', competitor: 'violet', docs: 'green', directory: 'grey', other: 'grey',
}
const categoryTone: Record<string, Tone> = { technical: 'grey', entity: 'grey', content: 'orange', presence: 'blue', accuracy: 'red' }

// Every detail page renders the site's rating, so the states before there is
// one to render live here once: no site, a bare site, loading, failed.
export function RatingGate({ children }: { children: (r: Rating, full: string) => ReactNode }) {
  const { me } = useApp()
  const { row, full, missing, err } = useSiteRating()
  if (!me.site) return <NoSite />
  if (missing) {
    return (
      <Card sx={{ p: 3, maxWidth: 560 }}>
        <Typography variant="h3" component="h1">No run yet for {me.site.domain}</Typography>
        <Typography color="text.secondary" sx={{ mt: 1 }}>Rate the site from the Overview and its detail appears here.</Typography>
        <Button component={RouterLink} to="/app" variant="contained" sx={{ mt: 2.5 }}>Go to Overview</Button>
      </Card>
    )
  }
  if (err) return <Alert severity="error">{err}</Alert>
  if (!row) return <Skeleton variant="rounded" height={420} />
  if (row.status !== 'done' || !row.rating) {
    return <Alert severity="info">The rating for {row.domain} is still running. It usually takes about two minutes.</Alert>
  }
  return <>{children(row.rating, full)}</>
}

export function PageHead({ title, lead, action }: { title: string; lead: string; action?: ReactNode }) {
  return (
    <Stack direction="row" sx={{ alignItems: 'flex-start', justifyContent: 'space-between', gap: 2, mb: 2 }}>
      <Box sx={{ minWidth: 0 }}>
        <Typography variant="h3" component="h1">{title}</Typography>
        <Typography color="text.secondary" sx={{ mt: 0.5, maxWidth: '64ch' }}>{lead}</Typography>
      </Box>
      {action}
    </Stack>
  )
}

export function SourcesPage() {
  const t = useTokens()
  return (
    <RatingGate>
      {(r, full) => {
        const sources = r.Sources ?? []
        const own = sources.filter((s) => s.Own).reduce((a, s) => a + s.Count, 0)
        const total = sources.reduce((a, s) => a + s.Count, 0)
        return (
          <Stack sx={{ gap: 2, maxWidth: 960 }}>
            <PageHead
              title="Sources"
              lead={`Every page the engines cited when answering your prompts, most cited first. ${total ? `${own} of ${total} citations point at you.` : ''} The move column is how to get onto each one.`}
              action={<Button component={RouterLink} to={`${full}#sources`} variant="outlined" size="small">Full report</Button>}
            />
            {sources.length ? (
              <Card sx={{ p: 0, overflow: 'hidden' }}>
                <Box sx={{ overflowX: 'auto' }}>
                  <Table size="small">
                    <TableHead>
                      <TableRow>
                        <TableCell sx={{ width: 28 }}>#</TableCell>
                        <TableCell>Site</TableCell>
                        <TableCell>Type</TableCell>
                        <TableCell align="right">Cited</TableCell>
                        <TableCell sx={{ width: '45%' }}>Your move</TableCell>
                      </TableRow>
                    </TableHead>
                    <TableBody>
                      {sources.map((s, i) => (
                        <TableRow key={s.Host} sx={s.Own ? { bgcolor: t.sunken } : undefined}>
                          <TableCell sx={{ color: 'text.disabled', ...tabular }}>{i + 1}</TableCell>
                          <TableCell sx={{ fontWeight: s.Own ? 600 : 400, whiteSpace: 'normal' }}>
                            <BrandRow name={s.Host} index={s.Own ? 0 : i + 3} />
                            {/* The page, not just the host: this is where the work happens. */}
                            <Stack sx={{ gap: 0.25, mt: 0.5, ml: 3.5 }}>
                              {(s.URLs ?? []).map(safeURL).filter((u): u is string => !!u).map((u) => (
                                <Link key={u} href={u} target="_blank" rel="noopener noreferrer nofollow" variant="caption" sx={{ wordBreak: 'break-all' }}>
                                  {pagePath(u)}
                                </Link>
                              ))}
                            </Stack>
                          </TableCell>
                          <TableCell><Tag tone={s.Own ? 'green' : sourceTone[s.Type] ?? 'grey'}>{s.Own ? 'Yours' : (sourceTypeLabel[s.Type] ?? s.Type) || 'Other'}</Tag></TableCell>
                          <TableCell align="right" sx={tabular}>{s.Count}</TableCell>
                          <TableCell sx={{ whiteSpace: 'normal', color: 'text.secondary' }}>{s.Own ? 'Already citing you. Keep those pages current.' : s.Action}</TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </Box>
              </Card>
            ) : (
              <Typography color="text.secondary">No sources were cited in this run.</Typography>
            )}
          </Stack>
        )
      }}
    </RatingGate>
  )
}

// Done is the only proof the product can offer that the work paid off: the
// prompts a fix targets, how they stood when the customer marked it, and how
// they stand in the newest run.
function Done({ fix, done, onChange }: { fix: Fix; done?: FixDone; onChange: (fixes: FixDone[]) => void }) {
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<string | null>(null)
  async function toggle() {
    setBusy(true)
    setErr(null)
    try {
      onChange((done ? await unmarkFix(fix.Key) : await markFixDone(fix.Key)).fixes)
    } catch {
      setErr('Could not save that. Try again.')
    } finally {
      setBusy(false)
    }
  }
  const base = done?.baseline
  const now = done?.now
  const moved = base && now && (now.named !== base.named || now.score !== base.score)
  return (
    <Stack sx={{ gap: 0.75, mt: 1.5 }}>
      <Stack direction="row" sx={{ alignItems: 'center', gap: 1.5, flexWrap: 'wrap' }}>
        <Button size="small" variant={done ? 'text' : 'outlined'} onClick={toggle} disabled={busy}>
          {done ? 'Not done after all' : 'I have done this'}
        </Button>
        {done && <Tag tone={moved ? 'green' : 'grey'}>Done {new Date(done.marked_at).toLocaleDateString(undefined, { day: 'numeric', month: 'short' })}</Tag>}
      </Stack>
      {done && base && now && (
        <Typography variant="body2" color="text.secondary" sx={tabular}>
          {base.queries?.length
            ? `Of the ${base.queries.length} ${base.queries.length === 1 ? 'prompt' : 'prompts'} this targets, ${base.named} named you when you marked it and ${now.named} ${now.named === 1 ? 'does' : 'do'} now. `
            : ''}
          Score {base.score} then, {now.score} now.
          {!moved && ' Nothing has moved yet; the next run is the one to watch.'}
        </Typography>
      )}
      {err && <Typography variant="body2" sx={{ color: 'error.main' }}>{err}</Typography>}
    </Stack>
  )
}

export function FixesPage() {
  const [done, setDone] = useState<FixDone[]>([])
  useEffect(() => {
    let cancelled = false
    getFixesDone().then((r) => { if (!cancelled) setDone(r.fixes) }).catch(() => {})
    return () => { cancelled = true }
  }, [])
  return (
    <RatingGate>
      {(r, full) => {
        const fixes = r.Fixes ?? []
        const byKey = new Map(done.map((d) => [d.key, d]))
        const total = fixes.reduce((a, f) => a + (f.EstGain || 0), 0)
        return (
          <Stack sx={{ gap: 2, maxWidth: 880 }}>
            <PageHead
              title="Fixes"
              lead={`Ranked by expected gain: each one is your score recomputed with that fix applied, so the order is the order to work in. ${total ? `${total} points available in total.` : ''}`}
              action={<Button component={RouterLink} to={`${full}#artifacts`} variant="outlined" size="small">Paste-ready code</Button>}
            />
            {fixes.length ? fixes.map((f, i) => (
              <Card key={f.ID} sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', sm: '72px 1fr' }, gap: { xs: 1, sm: 2.5 } }}>
                <Stack sx={{ gap: 0.5, alignItems: { xs: 'center', sm: 'flex-start' }, flexDirection: { xs: 'row', sm: 'column' } }}>
                  <Typography color="text.secondary" sx={tabular}>{String(i + 1).padStart(2, '0')}</Typography>
                  <Gain points={f.EstGain} />
                </Stack>
                <Box sx={{ minWidth: 0 }}>
                  <Stack direction="row" sx={{ alignItems: 'center', flexWrap: 'wrap', gap: 1 }}>
                    <Typography variant="h4" component="h2" sx={{ fontSize: 16 }}>{f.Title}</Typography>
                    <Tag tone={categoryTone[f.Category] ?? 'grey'}>{categoryLabel[f.Category] ?? f.Category}</Tag>
                  </Stack>
                  {f.Detail && <Typography sx={{ mt: 1, maxWidth: '75ch' }}>{f.Detail}</Typography>}
                  {(f.Queries?.length || f.Sources?.length || f.Displaces) ? (
                    <Stack direction="row" sx={{ flexWrap: 'wrap', gap: 0.75, mt: 1.5 }}>
                      {f.Displaces && <Tag tone="red">displaces {f.Displaces}</Tag>}
                      {(f.Sources ?? []).map((s) => <Tag key={s} tone="blue">{s}</Tag>)}
                      {(f.Queries ?? []).map((q) => <Tag key={q} tone="grey">{q}</Tag>)}
                    </Stack>
                  ) : null}
                  {f.Artifact && (
                    <Button component={RouterLink} to={`${full}#artifacts`} size="small" variant="text" sx={{ mt: 1.5, ml: -1 }}>
                      Open the ready-to-paste code
                    </Button>
                  )}
                  {f.Key && <Done fix={f} done={byKey.get(f.Key)} onChange={setDone} />}
                </Box>
              </Card>
            )) : (
              <Typography color="text.secondary">Nothing obvious to fix. Track it weekly to keep it that way.</Typography>
            )}
          </Stack>
        )
      }}
    </RatingGate>
  )
}

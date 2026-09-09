import type { ReactNode } from 'react'
import { Link as RouterLink } from 'react-router-dom'
import { Alert, Box, Button, Skeleton, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import { useApp, useSiteRating } from '../AppLayout'
import { BrandRow, Card, Tag, tabular } from '../components/ui'
import { Gain } from '../components/ResultView'
import { NoSite } from './Lists'
import { categoryLabel, sourceTypeLabel, type Rating } from '../api'
import { useTokens, type Tone } from '../theme'

const sourceTone: Record<string, Tone> = {
  review_site: 'orange', listicle: 'orange', news: 'orange', forum: 'blue', competitor: 'violet', docs: 'green', directory: 'grey', other: 'grey',
}
const categoryTone: Record<string, Tone> = { technical: 'grey', entity: 'grey', content: 'orange', presence: 'blue', accuracy: 'red' }

// Every detail page renders the site's rating, so the states before there is
// one to render live here once: no site, a bare site, loading, failed.
export function RatingGate({ children }: { children: (r: Rating, slug: string) => ReactNode }) {
  const { me } = useApp()
  const { slug, row, err } = useSiteRating()
  if (!me.site) return <NoSite />
  if (!slug) {
    return (
      <Card sx={{ p: 3, maxWidth: 560 }}>
        <Typography variant="h3" component="h1">No run yet for {me.site.domain}</Typography>
        <Typography color="text.secondary" sx={{ mt: 1 }}>Run a free rating for this domain and its detail appears here.</Typography>
        <Button component={RouterLink} to="/" variant="contained" sx={{ mt: 2.5 }}>Rate my site</Button>
      </Card>
    )
  }
  if (err) return <Alert severity="error">{err}</Alert>
  if (!row) return <Skeleton variant="rounded" height={420} />
  if (row.status !== 'done' || !row.rating) {
    return <Alert severity="info">The rating for {row.domain} is still running. It usually takes about two minutes.</Alert>
  }
  return <>{children(row.rating, slug)}</>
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
      {(r, slug) => {
        const sources = r.Sources ?? []
        const own = sources.filter((s) => s.Own).reduce((a, s) => a + s.Count, 0)
        const total = sources.reduce((a, s) => a + s.Count, 0)
        return (
          <Stack sx={{ gap: 2, maxWidth: 960 }}>
            <PageHead
              title="Sources"
              lead={`Every site the engines cited when answering your queries, most cited first. ${total ? `${own} of ${total} citations point at you.` : ''} The move column is how to get onto each one.`}
              action={<Button component={RouterLink} to={`/r/${slug}/full#sources`} variant="outlined" size="small">Full report</Button>}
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
                          <TableCell sx={{ fontWeight: s.Own ? 600 : 400 }}><BrandRow name={s.Host} index={s.Own ? 0 : i + 3} /></TableCell>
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

export function FixesPage() {
  return (
    <RatingGate>
      {(r, slug) => {
        const fixes = r.Fixes ?? []
        const total = fixes.reduce((a, f) => a + (f.EstGain || 0), 0)
        return (
          <Stack sx={{ gap: 2, maxWidth: 880 }}>
            <PageHead
              title="Fixes"
              lead={`Ranked by expected gain: each one is your score recomputed with that fix applied, so the order is the order to work in. ${total ? `${total} points available in total.` : ''}`}
              action={<Button component={RouterLink} to={`/r/${slug}/full#artifacts`} variant="outlined" size="small">Paste-ready code</Button>}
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
                    <Button component={RouterLink} to={`/r/${slug}/full#artifacts`} size="small" variant="text" sx={{ mt: 1.5, ml: -1 }}>
                      Open the ready-to-paste code
                    </Button>
                  )}
                </Box>
              </Card>
            )) : (
              <Typography color="text.secondary">Nothing obvious to fix. Track weekly to keep it that way.</Typography>
            )}
          </Stack>
        )
      }}
    </RatingGate>
  )
}

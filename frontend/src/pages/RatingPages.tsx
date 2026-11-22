import type { ReactNode } from 'react'
import { Link as RouterLink, useLocation } from 'react-router-dom'
import { Alert, Box, Button as MuiButton, Link, Skeleton, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import { useEffect, useState } from 'react'
import { ChevronDownIcon } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import { cn } from '@/lib/utils'
import { FixCard, FixRow } from '../components/app/FixCard'
import { useApp, useSiteRating } from '../AppLayout'
import { BrandRow, Card, Eyebrow, PageHead, Scroller, Tag, tabular } from '../components/ui'
import BotMatrix from '../components/BotMatrix'
import { EarnSection } from '../components/Earn'
import { NoSite } from './Lists'
import {
  getFixesDone, pagePath, safeURL, sourceTypeLabel,
  type Fix, type Fixes, type PageNote, type Rating,
} from '../api'
import { converts, rankFixes, unreadLine } from '../overview'
import { useTokens } from '../theme'
import { fullReportLink } from '../plan'


// Every detail page renders the site's rating, so the states before there is
// one to render live here once: no site, a bare site, loading, failed.
export function RatingGate({ children }: { children: (r: Rating, full: string, ranAt?: string) => ReactNode }) {
  const { me } = useApp()
  const { row, full, missing, err } = useSiteRating()
  if (!me.site) return <NoSite />
  if (missing) {
    return (
      <Card sx={{ p: 3, maxWidth: 560 }}>
        <Typography variant="h3" component="h1">No run yet for {me.site.domain}</Typography>
        <Typography color="text.secondary" sx={{ mt: 1 }}>Rate the site from the Overview and its detail appears here.</Typography>
        <MuiButton component={RouterLink} to="/app" variant="contained" sx={{ mt: 2.5 }}>Go to Overview</MuiButton>
      </Card>
    )
  }
  if (err) return <Alert severity="error">{err}</Alert>
  if (!row) return <Skeleton variant="rounded" height={420} />
  if (row.status !== 'done' || !row.rating) {
    return <Alert severity="info">The rating for {row.domain} is still running. It usually takes about two minutes.</Alert>
  }
  return <>{children(row.rating, full, row.created_at)}</>
}

export { PageHead }

export function SourcesPage() {
  const t = useTokens()
  const { me } = useApp()
  return (
    <RatingGate>
      {(r, full) => {
        const report = fullReportLink(me.user, `${full}#sources`)
        const sources = r.Sources ?? []
        const own = sources.filter((s) => s.Own).reduce((a, s) => a + s.Count, 0)
        const total = sources.reduce((a, s) => a + s.Count, 0)
        // Against the most-cited site, not against the total: with twenty
        // sources every bar would be a sliver of the width and the list would
        // read as empty. The leader fills the row, everyone else is measured
        // against the leader.
        const most = Math.max(1, ...sources.map((s) => s.Count))
        const barPct = (n: number) => Math.round((100 * n) / most)
        const pages = r.Pages ?? []
        const byHost = new Map<string, PageNote[]>()
        for (const pg of pages) byHost.set(pg.Host, [...(byHost.get(pg.Host) ?? []), pg])
        const read = pages.filter((pg) => pg.Fetched).length
        return (
          <Stack sx={{ gap: 2.5 }}>
            <PageHead
              title="Sources"
              lead={`Every page the engines cited when answering your prompts, most cited first. ${total ? `${own} of ${total} citations point at you.` : ''} ${
                pages.length ? `This run read ${read} of the ${pages.length} pages cited most, and says why each one wins.` : 'The move column is how to get onto each one.'
              }`}
              action={<MuiButton component={RouterLink} to={report.to} variant="outlined" size="small">{report.label}</MuiButton>}
            />
            {r.Pages == null && sources.length > 0 && (
              <Alert severity="info">
                A tracked run reads the pages the engines cite most and says what each one has that yours does not. That arrives with your next run.
              </Alert>
            )}
            {sources.length ? (
              <Card sx={{ p: 0, overflow: 'hidden' }}>
                {/* A bare overflow box scrolls by touch and by nothing else:
                    no fade to say it scrolls, no focus to reach it from a
                    keyboard. Same component as every other wide table here. */}
                <Scroller note="Scroll sideways for the count and your move">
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
                        // Bar-in-row: the row's own background is this site's
                        // share of every citation in the run, so the shape of
                        // the list is readable before a single number is. The
                        // hairlines stay because these rows run to several
                        // lines — Dub can drop them because its rows are one.
                        <TableRow key={s.Host} data-barrow="1" sx={{
                          background: `linear-gradient(to right, ${s.Own ? t.youWash : t.sunken} ${barPct(s.Count)}%, transparent ${barPct(s.Count)}%)`,
                        }}>
                          <TableCell sx={{ color: 'text.disabled', ...tabular }}>{i + 1}</TableCell>
                          <TableCell sx={{ whiteSpace: 'normal' }}>
                            <BrandRow name={s.Host} own={s.Own} bold={s.Own} wrap />
                            {/* The page, not just the host: this is where the work happens. */}
                            <Stack sx={{ gap: 0.25, mt: 0.5, ml: 3.5 }}>
                              {(s.URLs ?? []).map(safeURL).filter((u): u is string => !!u).map((u) => (
                                <Link key={u} href={u} target="_blank" rel="noopener noreferrer nofollow" variant="caption" sx={{ wordBreak: 'break-all' }}>
                                  {pagePath(u)}
                                </Link>
                              ))}
                            </Stack>
                            {(byHost.get(s.Host) ?? []).map((pg) => <ReadPage key={pg.URL} page={pg} you={r.Profile.name} />)}
                          </TableCell>
                          <TableCell><Tag tone={s.Own ? 'you' : 'neutral'}>{s.Own ? 'Yours' : (sourceTypeLabel[s.Type] ?? s.Type) || 'Other'}</Tag></TableCell>
                          <TableCell align="right" sx={tabular}>{s.Count}</TableCell>
                          <TableCell sx={{ whiteSpace: 'normal', color: 'text.secondary' }}>{s.Own ? 'Already citing you. Keep those pages current.' : s.Action}</TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </Scroller>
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

const moveLabel: Record<string, string> = { beat: 'Beat it', join: 'Join it', pitch: 'Pitch it', listing: 'Fix your listing' }

// One cited page a tracked run read: the move as a tag, who it recommends
// and where you fall, the facts measured on it, then what the writer made of
// them. An unread page shows its counts and why, rather than pretending.
function ReadPage({ page: pg, you }: { page: PageNote; you: string }) {
  const t = useTokens()
  const href = safeURL(pg.URL)
  const facts: string[] = []
  if (pg.Fetched) {
    if (pg.Tables > 0) facts.push(pg.Tables === 1 ? 'a comparison table' : `${pg.Tables} tables`)
    if (pg.Priced) facts.push('prices')
    if (pg.Year) facts.push(pg.Year)
    if (pg.Questions > 0) facts.push(`${pg.Questions} question ${pg.Questions === 1 ? 'heading' : 'headings'}`)
    facts.push(`${pg.Words.toLocaleString()} words`)
  }
  const brands = (pg.Brands ?? []).filter((b) => b !== you)
  return (
    <Box sx={{ mt: 1.25, ml: 3.5, pl: 1.5, borderLeft: 2, borderColor: t.border, whiteSpace: 'normal' }}>
      <Stack direction="row" sx={{ gap: 1, alignItems: 'center', flexWrap: 'wrap' }}>
        {href
          ? <Link href={href} target="_blank" rel="noopener noreferrer nofollow" variant="body2" sx={{ fontWeight: 500 }}>{pg.Title || pagePath(pg.URL)}</Link>
          : <Typography variant="body2" sx={{ fontWeight: 500 }}>{pg.Title || pg.URL}</Typography>}
        {pg.Move && <Tag>{moveLabel[pg.Move] ?? pg.Move}</Tag>}
        <Typography variant="caption" color="text.secondary" sx={tabular}>cited in {pg.Count}</Typography>
      </Stack>
      {!pg.Fetched ? (
        <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mt: 0.25 }}>
          Could not be read{pg.Reason ? `: ${pg.Reason}` : ''}. The counts above still stand.
        </Typography>
      ) : (
        <>
          <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mt: 0.25 }}>
            {brands.length ? `Recommends ${brands.slice(0, 6).join(', ')}${brands.length > 6 ? ` and ${brands.length - 6} more` : ''}` : 'Names no brand we track'}
            {' \u00b7 '}
            {pg.NamesUs ? <Box component="span" sx={{ color: 'success.main', fontWeight: 500 }}>you: #{pg.OurPlace}</Box> : <Box component="span" sx={{ color: 'error.main', fontWeight: 500 }}>you: not named</Box>}
            {facts.length ? ` \u00b7 ${facts.join(', ')}` : ''}
          </Typography>
          {(pg.What || pg.Why || pg.Do) ? (
            <Stack sx={{ gap: 0.75, mt: 0.75 }}>
              {pg.What && <Typography variant="body2">{pg.What}</Typography>}
              {pg.Why && <Box><Eyebrow>Why engines cite it</Eyebrow><Typography variant="body2" color="text.secondary">{pg.Why}</Typography></Box>}
              {pg.Do && <Box><Eyebrow>Your move</Eyebrow><Typography variant="body2">{pg.Do}</Typography></Box>}
            </Stack>
          ) : (
            <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mt: 0.25 }}>The write-up did not come back this run. The facts above are measured and stand.</Typography>
          )}
        </>
      )}
    </Box>
  )
}



// The sentence about what the engines read (spec/31 §3), with the one place
// that shows it. Shared with the Overview.
export function UnreadNote({ r, at }: { r: Rating; at?: string }) {
  const line = unreadLine(r, at)
  if (!line) return null
  return (
    <div className="min-w-0">
      <p className="max-w-[60ch] text-lg leading-relaxed">{line}</p>
      <Button asChild variant="link" size="sm" className="mt-1 px-0">
        <RouterLink to="/app/sources">See the pages they read</RouterLink>
      </Button>
    </div>
  )
}

// Two groups, not four buckets (spec/30 §4): fixes that change answers, as
// cards, and hygiene, as rows that open. Bucket and effort are labels on the
// fix, never headings.
export function FixesPage() {
  const [saved, setSaved] = useState<Fixes>({ fixes: [], candidates: [] })
  const [earnOpen, setEarnOpen] = useState(false)
  // The earn fix links here; ScrollOnNavigate scrolls, this opens (spec/42 §1).
  const { hash, key } = useLocation()
  useEffect(() => { if (hash === '#most-cited') setEarnOpen(true) }, [hash, key])
  useEffect(() => {
    let cancelled = false
    getFixesDone().then((r) => { if (!cancelled) setSaved(r) }).catch(() => {})
    return () => { cancelled = true }
  }, [])
  return (
    <RatingGate>
      {(r, full, ranAt) => {
        // The drafts' own fixes sit beside the run's: copy that is written
        // and waiting to be published (spec/22 §3).
        const fixes = rankFixes([...(r.Fixes ?? []), ...(saved.candidates ?? [])])
        const byKey = new Map(saved.fixes.map((d) => [d.key, d]))
        const answers = fixes.filter((f) => converts(f) > 0)
        const hygiene = fixes.filter((f) => converts(f) === 0)
        const props = (f: Fix) => ({
          fix: f, rating: r, domain: r.Domain,
          done: byKey.get(f.Key), onChange: setSaved, diagnoses: r.Diagnoses,
        })
        return (
          <div className="flex min-w-0 flex-col gap-10">
            <PageHead
              title="Fixes"
              lead={fixes.length ? `${fixes.length} ${fixes.length === 1 ? 'fix' : 'fixes'}` : undefined}
              action={
                <Button asChild variant="outline" size="sm">
                  <RouterLink to={`${full}#artifacts`}>Paste-ready code</RouterLink>
                </Button>
              }
            />
            <UnreadNote r={r} at={ranAt} />

            {fixes.length > 0 && (
              <section className="flex min-w-0 flex-col gap-3">
                <h2 className="text-xl font-normal leading-tight tracking-[-0.018em]">Changes answers</h2>
                {!answers.length && !unreadLine(r, ranAt) && (
                  <p className="text-sm text-muted-foreground">No fix in this run changes an answer. The pages below are where rivals get named.</p>
                )}
                {answers.map((f, i) => <FixCard key={f.Key || f.ID} {...props(f)} lead={i === 0} />)}
                {/* The ranking of cited pages, kept one click away (spec/41 4). */}
                <Collapsible id="most-cited" open={earnOpen} onOpenChange={setEarnOpen} className="scroll-mt-20">
                  <CollapsibleTrigger className="flex items-center gap-1.5 text-sm text-muted-foreground hover:text-ink">
                    <ChevronDownIcon className={cn('size-3.5 transition-transform duration-150', earnOpen && 'rotate-180')} />
                    Most-cited pages
                  </CollapsibleTrigger>
                  <CollapsibleContent className="mt-3">
                    <EarnSection share={r.Overall.ExternalShare} anyCitations={!!r.Sources?.length} />
                  </CollapsibleContent>
                </Collapsible>
              </section>
            )}

            {fixes.length > 0 && (
              <section className="flex min-w-0 flex-col gap-3">
                <div className="min-w-0">
                  <h2 className="text-xl font-normal leading-tight tracking-[-0.018em]">Readable to AI</h2>
                  <p className="mt-1 max-w-[72ch] text-sm text-muted-foreground">
                    These make your site easier for assistants to read. They are worth their points and nothing more.
                  </p>
                </div>
                {hygiene.length > 0 && (
                  <ul className="min-w-0 overflow-hidden rounded-md border border-rule bg-card">
                    {hygiene.map((f) => <FixRow key={f.Key || f.ID} {...props(f)} />)}
                  </ul>
                )}
                <BotMatrix fallback={r.BotAudit} />
              </section>
            )}

            {!fixes.length && (
              <p className="text-sm text-muted-foreground">Nothing obvious to fix. Track it weekly to keep it that way.</p>
            )}
          </div>
        )
      }}
    </RatingGate>
  )
}

import type { ReactNode } from 'react'
import { Link as RouterLink, useLocation } from 'react-router-dom'
import { Alert, Box, Button as MuiButton, Link, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import { useEffect, useState } from 'react'
import { ChevronDownIcon } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import { cn } from '@/lib/utils'
import { FixCard } from '../components/app/FixCard'
import { InsetGroup, Panel } from '../components/app/blocks'
import { PageSkeleton } from '../components/app/PageSkeleton'
import { useApp, useSiteRating } from '../AppLayout'
import { BrandRow, Card, Eyebrow, MetricTabs, PageHead, Scroller, Tag, tabular } from '../components/ui'
import BotMatrix from '../components/BotMatrix'
import { EarnSection } from '../components/Earn'
import { NoSite } from './Lists'
import {
  engineShort,
  bucketLabel, getFixesDone, pagePath, safeURL, sourceTypeLabel,
  type Fix, type Fixes, type PageNote, type Rating,
} from '../api'
import { converts, rankFixes, unreadLine } from '../overview'
import { useTokens } from '../theme'
import { fullReportLink } from '../plan'


// Every detail page renders the site's rating, so the states before there is
// one to render live here once: no site, a bare site, loading, failed.
// `title` and `shape` are what the screen shows while the rating loads: its
// own heading over placeholders in its own layout.
export function RatingGate({ children, title, shape = 'strip-table' }: {
  children: (r: Rating, full: string, ranAt?: string) => ReactNode
  title?: string; shape?: 'strip-table' | 'split' | 'table'
}) {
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
  if (!row) return <PageSkeleton title={title} shape={shape} />
  if (row.status !== 'done' || !row.rating) {
    return <Alert severity="info">The rating for {row.domain} is still running. It usually takes about two minutes.</Alert>
  }
  return <>{children(row.rating, full, row.created_at)}</>
}

export { PageHead }

// Shown from the small breakpoint up: a phone gets the columns that matter.
const smUp = { display: { xs: 'none', sm: 'table-cell' } } as const

export function SourcesPage() {
  const [srcTab, setSrcTab] = useState<'all' | 'others' | 'own'>('all')
  const t = useTokens()
  const { me } = useApp()
  return (
    <RatingGate title="Sources">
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
          <Stack sx={{ gap: 2 }}>
            <PageHead
              title="Sources"
              action={
                <>
                  <Typography sx={{ display: { xs: 'none', sm: 'block' }, fontSize: 13, color: 'text.secondary' }}>Every site the assistants cited for your questions</Typography>
                  <MuiButton component={RouterLink} to={report.to} variant="outlined" size="small">{report.label}</MuiButton>
                </>
              }
            />
            {sources.length > 0 && (
              <Panel bodyClassName="p-0">
                <InsetGroup min={pages.length ? 170 : 110}>
                  <Stat label="Sites cited" value={sources.length} note="Across every answer this run" />
                  <Stat label="Links to your site" value={own} unit={`of ${total} links`} note={total ? `${Math.round((100 * own) / total)}% of every link the assistants gave` : undefined} />
                  <Stat label="Cited most" value={sources[0].Count} unit="citations" note={sources[0].Host} />
                  {pages.length > 0 && <Stat label="Pages read for you" value={read} unit={`of ${pages.length}`} note="We read the most-cited pages and say why each wins" />}
                </InsetGroup>
              </Panel>
            )}
            {sources.length > 0 && (
              <Box><MetricTabs value={srcTab} onChange={setSrcTab} size="sm"
                options={[{ value: 'all' as const, label: `All ${sources.length}` }, { value: 'others' as const, label: `Other sites ${sources.filter((x) => !x.Own).length}` }, { value: 'own' as const, label: `Yours ${sources.filter((x) => x.Own).length}` }]} /></Box>
            )}
            {r.Pages == null && sources.length > 0 && (
              <Typography variant="body2" color="text.secondary">Your next run also reads the most-cited pages and says what each has that yours does not.</Typography>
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
                        <TableCell sx={{ width: 28, ...smUp }}>#</TableCell>
                        <TableCell>Site</TableCell>
                        <TableCell sx={smUp}>Type</TableCell>
                        <TableCell sx={{ width: { sm: 190 } }}>Cited</TableCell>
                        <TableCell sx={{ width: '38%', ...smUp }}>Your move</TableCell>
                      </TableRow>
                    </TableHead>
                    <TableBody>
                      {sources.filter((x) => srcTab === 'all' || (srcTab === 'own') === x.Own).map((s, i) => (
                        // Bar-in-row: the row's own background is this site's
                        // share of every citation in the run, so the shape of
                        // the list is readable before a single number is. The
                        // hairlines stay because these rows run to several
                        // lines — Dub can drop them because its rows are one.
                        <TableRow key={s.Host}>
                          <TableCell sx={{ color: 'text.disabled', ...tabular, ...smUp }}>{i + 1}</TableCell>
                          <TableCell sx={{ whiteSpace: 'normal' }}>
                            <BrandRow name={s.Host} own={s.Own} bold={s.Own} wrap />
                            {/* The page, not just the host: this is where the work happens. */}
                            <Stack sx={{ gap: 0.25, mt: 0.5, ml: 3.5 }}>
                              {(s.URLs ?? []).map(safeURL).filter((u): u is string => !!u).map((u) => (
                                <Link key={u} href={u} target="_blank" rel="noopener noreferrer nofollow" variant="caption" sx={{ overflowWrap: 'anywhere' }}>
                                  {pagePath(u)}
                                </Link>
                              ))}
                            </Stack>
                            {(byHost.get(s.Host) ?? []).map((pg) => <ReadPage key={pg.URL} page={pg} you={r.Profile.name} />)}
                            {/* On a phone the move sits under its site: it is the point of the row. */}
                            <Typography sx={{ display: { xs: 'block', sm: 'none' }, mt: 0.75, fontSize: 14, color: 'text.secondary' }}>{s.Own ? 'Already citing you. Keep those pages current.' : s.Action}</Typography>
                          </TableCell>
                          <TableCell sx={smUp}><Tag tone={s.Own ? 'you' : 'neutral'}>{s.Own ? 'Yours' : (sourceTypeLabel[s.Type] ?? s.Type) || 'Other'}</Tag></TableCell>
                          <TableCell sx={{ ...tabular, verticalAlign: 'top' }}>
                            <Stack direction="row" sx={{ alignItems: 'center', gap: 1, minHeight: 24 }}>
                              <Box sx={{ flex: 1, minWidth: { xs: 40, sm: 0 }, height: { xs: 3, sm: 6 }, borderRadius: 99, bgcolor: t.sunken, overflow: 'hidden' }}><Box sx={{ width: `${barPct(s.Count)}%`, height: '100%', borderRadius: 99, bgcolor: s.Own ? t.you : t.faint }} /></Box>
                              <Box component="span" sx={{ minWidth: 20, textAlign: 'right' }}>{s.Count}</Box>
                            </Stack>
                          </TableCell>
                          <TableCell sx={{ whiteSpace: 'normal', color: 'text.secondary', ...smUp }}>{s.Own ? 'Already citing you. Keep those pages current.' : s.Action}</TableCell>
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
              {pg.Why && <Box><Eyebrow>Why assistants cite it</Eyebrow><Typography variant="body2" color="text.secondary">{pg.Why}</Typography></Box>}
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
    // A notice, not a headline: one line of reading text and where to look.
    <div className="flex min-w-0 flex-wrap items-baseline justify-between gap-x-6 gap-y-1 rounded-md border border-rule bg-card px-4 py-3">
      <p className="min-w-0 max-w-[90ch] text-sm">{line}</p>
      <Button asChild variant="link" size="sm" className="flex-none px-0">
        <RouterLink to="/app/sources">See the pages they read</RouterLink>
      </Button>
    </div>
  )
}

// Two groups, not four buckets (spec/30 §4): fixes that change answers, as
// cards, and hygiene, as rows that open. Bucket and effort are labels on the
// fix, never headings.
// One figure of a screen's summary strip: what it is, the number, what it means.
export function Stat({ label, value, unit, note }: { label: string; value: ReactNode; unit?: string; note?: string }) {
  return (
    <div className="min-w-0">
      <p className="text-[13px] font-medium text-muted-foreground">{label}</p>
      <p className="mt-1 flex items-baseline gap-1.5 whitespace-nowrap">
        <span className="text-[28px] font-medium leading-none tracking-[-0.03em] tabular-nums">{value}</span>
        {unit && <span className="text-sm text-muted-foreground">{unit}</span>}
      </p>
      {note && <p className="mt-1.5 hidden text-[13px] text-muted-foreground sm:block">{note}</p>}
    </div>
  )
}

export function FixesPage() {
  const [saved, setSaved] = useState<Fixes>({ fixes: [], candidates: [] })
  const [earnOpen, setEarnOpen] = useState(false)
  const [tab, setTab] = useState<'open' | 'done'>('open')
  const [pick, setPick] = useState<string | null>(null)
  // The earn fix links here; ScrollOnNavigate scrolls, this opens (spec/42 §1).
  const { hash, key } = useLocation()
  useEffect(() => { if (hash === '#most-cited') setEarnOpen(true) }, [hash, key])
  useEffect(() => {
    let cancelled = false
    getFixesDone().then((r) => { if (!cancelled) setSaved(r) }).catch(() => {})
    return () => { cancelled = true }
  }, [])
  return (
    <RatingGate title="Fixes" shape="split">
      {(r, full, ranAt) => {
        // The drafts' own fixes sit beside the run's: copy that is written
        // and waiting to be published (spec/22 §3).
        const fixes = rankFixes([...(r.Fixes ?? []), ...(saved.candidates ?? [])])
        const byKey = new Map(saved.fixes.map((d) => [d.key, d]))
        const props = (f: Fix) => ({
          fix: f, rating: r, domain: r.Domain,
          done: byKey.get(f.Key), onChange: setSaved, diagnoses: r.Diagnoses,
        })
        const effort = { S: 'Small', M: 'Medium', L: 'Large' } as const
        const open = fixes.filter((f) => !byKey.has(f.Key))
        const doneList = [...saved.fixes].sort((a, c) => +new Date(c.marked_at) - +new Date(a.marked_at))
        const verified = doneList.filter((d) => d.verified_at).length
        const list = tab === 'open' ? open : fixes.filter((f) => byKey.has(f.Key))
        // A wrong claim heads the list, as it does on the Overview: it is work,
        // though the page that deals with it is Perception.
        const claims = tab === 'open' ? r.Claims ?? [] : []
        const sel = list.find((f) => (f.Key || String(f.ID)) === pick) ?? list[0]
        return (
          <div className="flex min-w-0 flex-col gap-4">
            <PageHead
              title="Fixes"
              action={
                <>
                  <p className="hidden text-[13px] text-muted-foreground sm:block">
                    {claims.length > 0 && `${claims.length} wrong ${claims.length === 1 ? 'claim' : 'claims'} · `}{open.length} open · {doneList.length} done{doneList.length > 0 && ` · ${verified} verified live`}
                  </p>
                  <Button asChild variant="outline" size="sm">
                    <RouterLink to={`${full}#artifacts`}>Paste-ready code</RouterLink>
                  </Button>
                </>
              }
            />
            <UnreadNote r={r} at={ranAt} />

            {fixes.length > 0 ? (
              <>
                {/* A work queue: the list on the left, the selected fix with
                    its evidence, its action and Mark done on the right. */}
                <div className="grid min-w-0 gap-4 lg:grid-cols-[minmax(0,5fr)_minmax(0,7fr)]">
                  <Panel
                    title="Queue" bodyClassName="flex flex-col p-0"
                    action={<MetricTabs value={tab} onChange={(v) => { setTab(v); setPick(null) }} size="sm"
                      options={[{ value: 'open' as const, label: `Open ${open.length}` }, { value: 'done' as const, label: `Done ${fixes.length - open.length}` }]} />}
                  >
                    {list.length || claims.length ? (
                      <ol className="min-w-0">
                        {claims.map((c, n) => (
                          <li key={`claim-${n}`} className="border-t border-rule first:border-t-0">
                            <RouterLink to="/app/perception" className="flex w-full min-w-0 items-start gap-3 px-4 py-3 hover:bg-sunken">
                              <span className="mt-px grid size-6 flex-none place-items-center rounded-full bg-background text-xs font-medium tabular-nums">{n + 1}</span>
                              <span className="min-w-0 flex-1">
                                <span className="block text-sm font-medium">Correct what {engineShort[c.Engine] ?? c.Engine} says about you</span>
                                <span className="mt-0.5 line-clamp-2 block text-[13px] text-muted-foreground">“{c.Claim}”</span>
                              </span>
                              <span className="flex-none whitespace-nowrap text-[13px] text-muted-foreground">Perception</span>
                            </RouterLink>
                          </li>
                        ))}
                        {list.map((f, i) => {
                          const n = i + claims.length
                          const k = f.Key || String(f.ID)
                          const on = sel === f
                          return (
                            <li key={k} className="border-t border-rule first:border-t-0">
                              <button type="button" onClick={() => setPick(k)} aria-current={on || undefined}
                                className={cn('flex w-full min-w-0 cursor-pointer items-start gap-3 px-4 py-3 text-left hover:bg-sunken', on && 'bg-sunken')}>
                                <span className={cn('mt-px grid size-6 flex-none place-items-center rounded-full text-xs font-medium tabular-nums', on ? 'bg-ink text-background' : 'bg-background')}>{n + 1}</span>
                                <span className="min-w-0 flex-1">
                                  <span className="block text-sm font-medium">{f.Title}</span>
                                  <span className="mt-0.5 block text-[13px] text-muted-foreground">
                                    {[f.Bucket ? bucketLabel[f.Bucket] : '', f.Effort ? `${effort[f.Effort]} job` : ''].filter(Boolean).join(' · ')}
                                  </span>
                                </span>
                                <span className="flex-none whitespace-nowrap text-right text-[13px] tabular-nums text-muted-foreground">
                                  {converts(f) > 0 ? <><b className="text-sm font-medium text-ink">{converts(f)}</b> of {r.Overall.Attempted}</> : 'Site check'}
                                </span>
                              </button>
                            </li>
                          )
                        })}
                      </ol>
                    ) : (
                      <p className="p-4 text-sm text-muted-foreground">{tab === 'open' ? 'Nothing open. Next Monday’s run may find more.' : 'Nothing marked done yet. A done fix shows here with what moved.'}</p>
                    )}
                    {tab === 'open' && list.length > 0 && <p className="mt-auto border-t border-rule px-4 py-2 text-[13px] text-muted-foreground">The number is how many of this run’s answers the fix reaches.</p>}
                  </Panel>
                  <div className="min-w-0">
                    {sel
                      ? <FixCard key={sel.Key || sel.ID} {...props(sel)} lead />
                      : <Panel><p className="text-sm text-muted-foreground">Pick a fix to see what was found and the work written for it.</p></Panel>}
                  </div>
                </div>

                <div className="grid min-w-0 gap-4 lg:grid-cols-2 [&>*]:h-full">
                  <BotMatrix fallback={r.BotAudit} />
                  {/* The ranking of cited pages, kept one click away (spec/41 4). */}
                  <Panel
                    title="Pages to get onto" sub="Third-party pages the assistants read for your questions"
                    action={<Button asChild variant="link" size="sm" className="px-0"><RouterLink to="/app/sources">Sources</RouterLink></Button>}
                  >
                    <Collapsible id="most-cited" open={earnOpen} onOpenChange={setEarnOpen} className="scroll-mt-20">
                      <CollapsibleTrigger className="flex items-center gap-1.5 text-sm text-muted-foreground hover:text-ink">
                        <ChevronDownIcon className={cn('size-3.5 transition-transform duration-150', earnOpen && 'rotate-180')} />
                        {earnOpen ? 'Hide the most-cited pages' : 'Show the most-cited pages'}
                      </CollapsibleTrigger>
                      <CollapsibleContent className="mt-3">
                        <EarnSection share={r.Overall.ExternalShare} anyCitations={!!r.Sources?.length} />
                      </CollapsibleContent>
                    </Collapsible>
                  </Panel>
                </div>
              </>
            ) : (
              <Panel><p className="text-sm text-muted-foreground">Nothing obvious to fix. Track it weekly to keep it that way.</p></Panel>
            )}
          </div>
        )
      }}
    </RatingGate>
  )
}

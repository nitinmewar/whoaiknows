import { Fragment, useEffect, useState, type ReactNode } from 'react'
import { ChevronDownIcon } from 'lucide-react'
import { Link as RouterLink, useParams } from 'react-router-dom'
import { Alert, Box, Button, Link, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import { useApp } from '../AppLayout'
import Chart, { Legend, type Line } from '../components/Chart'
import { EngineLogo } from '../components/EngineLogo'
import { OppRow } from '../components/Earn'
import { BrandRow, Card, CardHead, MetricCell, PageLink, Scroller, Tag, frozen, initials, tabular } from '../components/ui'
import { CompetitorList, NoSite } from './Lists'
import { PageHead, RatingGate, Stat } from './RatingPages'
import { InsetGroup, Panel } from '../components/app/blocks'
import {
  ApiError, actionable, engineShort, getCompetitors, getOpportunities, getShareTrend, setCompetitors,
  type Change, type Opportunity, type Race, type Rating, type Rival, type SharePoint,
} from '../api'
import { useTokens } from '../theme'
import { fullReportLink, limitsFor } from '../plan'
import { usePageTitle } from '../title'

const shortDate = (iso: string) => new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'short' })

// Our own rank when an answer names us, alongside each rival's AvgRank. It
// needs no brand matching: Position is what the score already measured.
// Columns a narrow screen drops: the table keeps who, how many and what share.
const lgUp = { display: { xs: 'none', lg: 'table-cell' } } as const

function ownRank(r: Rating): number {
  const ranks = r.Results.filter((x) => !x.Missing && x.Mentioned && x.Position > 0).map((x) => x.Position)
  return ranks.length ? ranks.reduce((a, b) => a + b, 0) / ranks.length : 0
}

function shareNow(points: SharePoint[]): Record<string, number> {
  return points.length ? points[points.length - 1].share : {}
}

// One line per brand, the customer first, the five biggest rivals after,
// each rival in its own hue by its place on the board.
function shareLines(points: SharePoint[], own: string, rivals: Rival[]): { lines: Line[]; labels: string[] } {
  const names = [own, ...rivals.slice(0, 5).map((v) => v.Name)]
  const lines = names.map((name, i) => ({
    name, index: i, own: i === 0, slot: i === 0 ? undefined : i - 1,
    values: points.map((p) => (name in p.share ? p.share[name] : null)),
  }))
  return { lines, labels: points.map((p) => shortDate(p.at)) }
}

// The battleground: one row per prompt, one column per brand, each cell the
// number of engines that named that brand on that prompt. It is the densest
// true thing on the page and needs no prose.
const rivalPath = (name: string) => `/app/competitors/${encodeURIComponent(name)}`

function RivalLink({ name, children }: { name: string; children: ReactNode }) {
  return <Link component={RouterLink} to={rivalPath(name)} color="inherit" underline="hover" sx={{ minWidth: 0 }}>{children}</Link>
}

// Tracked on the rating is the list as it stood when the run happened, so the
// list is read again before it is written. 'full' when adding would pass the cap.
async function saveTracked(name: string, on: boolean, max: number): Promise<string[] | 'full'> {
  const { competitors } = await getCompetitors()
  const rest = competitors.filter((x) => x.toLowerCase() !== name.toLowerCase())
  if (on && rest.length >= max) return 'full'
  return (await setCompetitors(on ? [...rest, name] : rest)).competitors
}

// The "vs last run" cell: a real move as a signed count, anything inside the
// noise as "no change", a brand absent last run as "new".
function vsLast(c: Change | undefined): string {
  if (!c) return '–'
  if (c.new) return 'new'
  if (!c.real) return 'no change'
  const d = c.now - c.before
  return d > 0 ? `+${d}` : `\u2212${-d}`
}

// The verdict's sentence for the largest real move, when there is one.
function biggestMove(change: Record<string, Change> | null, own: string | undefined): string {
  const [name, c] = Object.entries(change ?? {})
    .filter(([, c]) => c.real && !c.new)
    .sort(([a, x], [b, y]) => Math.abs(y.now - y.before) - Math.abs(x.now - x.before) || a.localeCompare(b))[0] ?? []
  if (!name || !c) return ''
  const d = c.now - c.before
  const who = name === own ? 'You were' : `${name} was`
  return `${who} named in ${Math.abs(d)} ${d > 0 ? 'more' : 'fewer'} answers than last run.`
}

// Who is ahead on one question, as two counts on the same scale.
function RaceLine({ x }: { x: Race }) {
  return (
    <span className="flex flex-none flex-wrap items-center gap-1.5 text-[13px]">
      {x.Leader && <span className="rounded bg-sunken px-1.5 py-0.5">{x.Leader} <span className="font-mono tabular-nums">{x.Them} of {x.Engines}</span></span>}
      <span className="rounded bg-[var(--wk-you-wash)] px-1.5 py-0.5 text-[var(--wk-you)]">you <span className="font-mono tabular-nums">{x.You} of {x.Engines}</span></span>
    </span>
  )
}

// The prompts a rival holds, read off the grid so nobody has to scan it, and
// under each the most-cited pages on that prompt that do not name you yet
// (spec/43 1). The rank is the page's place in the Fixes page's ranking.
function RacesCard({ races, opps }: { races: Race[]; opps: Opportunity[] }) {
  const losing = races.filter((x) => x.Them > x.You)
  const winning = races.filter((x) => x.You > 0 && x.You >= x.Them)
  const ranked = opps.map((o, rank) => ({ o, rank: rank + 1 }))
  const pagesFor = (q: string) => ranked.filter(({ o }) => o.Answers > 0 && o.Queries?.includes(q) && !o.WithUs && actionable(o)).slice(0, 2)
  if (!losing.length && !winning.length) return null
  return (
    <Card sx={{ p: 2.5 }}>
      <CardHead
        pad={2.5}
        title="Questions you are losing"
        sub={losing.length
          ? 'Where a rival is named by more assistants than you, biggest lead first, with the most-cited pages there that do not name you yet.'
          : 'No rival is named by more assistants than you on any question.'}
      />
      <ul className="-mx-5 min-w-0">
        {losing.map((x) => (
          <li key={x.Query} className="min-w-0 border-t border-rule px-5 py-3 first:border-t-0">
            <div className="flex min-w-0 flex-wrap items-center justify-between gap-x-4 gap-y-1.5">
              <p className="min-w-0 text-sm font-medium">{x.Query}</p>
              <RaceLine x={x} />
            </div>
            {pagesFor(x.Query).map(({ o, rank }) => (
              <div key={o.URL} className="mt-1.5 flex min-w-0 items-baseline gap-2 text-[13px]">
                <span className="flex-none text-muted-foreground">Cited there:</span>
                <span className="min-w-0 max-w-[44ch] truncate" title={o.URL}><PageLink url={o.URL} host={o.Host} /></span>
                <RouterLink to="/app/fixes#most-cited" className="flex-none whitespace-nowrap text-muted-foreground underline decoration-rule underline-offset-[0.2em] hover:text-ink">#{rank} most cited</RouterLink>
              </div>
            ))}
          </li>
        ))}
      </ul>
      {winning.length > 0 && (
        <Box component="details" sx={{ mt: losing.length ? 1.5 : 0, '& > summary': { cursor: 'pointer', color: 'text.secondary', fontSize: 14 } }}>
          <summary>Questions you win ({winning.length})</summary>
          <ul className="mt-2 space-y-2">
            {winning.map((x) => (
              <li key={x.Query} className="flex min-w-0 flex-wrap items-center justify-between gap-x-4 gap-y-1.5">
                <p className="min-w-0 text-sm font-medium">{x.Query}</p>
                <RaceLine x={x} />
              </li>
            ))}
          </ul>
        </Box>
      )}
    </Card>
  )
}

function Battleground({ r, rivals }: { r: Rating; rivals: Rival[] }) {
  const t = useTokens()
  const engines = r.PerEngine.filter((e) => e.Attempted > 0).length || 1
  const shown = rivals.slice(0, 6)
  const oursOn = (q: string) => r.Results.filter((x) => x.Query === q && !x.Missing && x.Mentioned).length
  // A cell is tinted by how many engines named that brand there: the teal
  // wash when it is us, the bad wash when a rival holds a prompt we are
  // missing from. Two fills, both already in the system.
  const Cell = ({ n, tone }: { n: number; tone: 'you' | 'bad' | 'none' }) => {
    const fill = tone === 'none' ? '' : t.tag[tone][0]
    return (
      <TableCell align="center" sx={{
        ...tabular, fontWeight: n ? 600 : 400, px: { xs: 0.75, sm: 1.5 },
        color: n ? 'text.primary' : 'text.disabled',
        bgcolor: n && fill ? `color-mix(in srgb, ${fill} ${Math.round(Math.min(1, n / engines) * 100)}%, transparent)` : 'transparent',
      }}>
        {n || '–'}
      </TableCell>
    )
  }
  return (
    <Card sx={{ p: 0, overflow: 'hidden' }}>
      <Box sx={{ px: 2, pt: 2 }}>
        <CardHead
          title="Question by question"
          sub={`How many of your ${engines} assistants name each brand on each question. A row where you are blank and a rival is not is a question you are losing outright.`}
        />
      </Box>
      {/* mb from the head band already spaces the table below it. */}
      <Scroller note={`${shown.length} rival ${shown.length === 1 ? 'column' : 'columns'} — scroll the grid sideways`}>
        <Table size="small">
          <TableHead>
            <TableRow>
              <TableCell sx={{ minWidth: { xs: 120, sm: 240 }, ...frozen(t) }}>Question</TableCell>
              <TableCell align="center" sx={{ whiteSpace: 'nowrap', px: { xs: 0.75, sm: 1.5 } }}>You</TableCell>
              {shown.map((v) => (
                <TableCell key={v.Name} align="center" sx={{ whiteSpace: 'nowrap', px: { xs: 0.75, sm: 1.5 } }}>
                  <RivalLink name={v.Name}>
                    <Box component="span" sx={{ display: { xs: 'none', sm: 'inline' } }}>{v.Name}</Box>
                    {/* A phone has room for the monogram the board above uses. */}
                    <Box component="span" aria-hidden="true" sx={{ display: { sm: 'none' } }}>{initials(v.Name)}</Box>
                    <Box component="span" className="sr-only" sx={{ display: { sm: 'none' } }}>{v.Name}</Box>
                  </RivalLink>
                </TableCell>
              ))}
            </TableRow>
          </TableHead>
          <TableBody>
            {r.Queries.map((q) => {
              const ours = oursOn(q)
              return (
                <TableRow key={q}>
                  <TableCell sx={{ whiteSpace: 'normal', minWidth: { xs: 120, sm: 240 }, ...frozen(t) }}>{q}</TableCell>
                  <Cell n={ours} tone={ours ? 'you' : 'none'} />
                  {shown.map((v) => (
                    <Cell key={v.Name} n={v.ByPrompt?.[q] ?? 0} tone={!ours && v.ByPrompt?.[q] ? 'bad' : 'none'} />
                  ))}
                </TableRow>
              )
            })}
          </TableBody>
        </Table>
      </Scroller>
    </Card>
  )
}

// The share as a figure with its bar, every row on the leader's scale.
function ShareBar({ pct, top, own }: { pct: number; top: number; own?: boolean }) {
  return (
    <span className="inline-flex items-center justify-end gap-2">
      <span aria-hidden="true" className="hidden h-1.5 w-16 overflow-hidden rounded-full bg-sunken sm:block">
        <span className={own ? 'block h-full rounded-full bg-[var(--wk-you)]' : 'block h-full rounded-full bg-[var(--wk-faint)]'} style={{ width: `${Math.round((100 * pct) / top)}%` }} />
      </span>
      <span className="w-9 text-right">{pct}%</span>
    </span>
  )
}

function VsCell({ c }: { c: Change | undefined }) {
  const s = vsLast(c)
  return (
    <TableCell align="right" sx={{ ...tabular, whiteSpace: 'nowrap', color: c?.real || c?.new ? 'text.primary' : 'text.disabled', display: { xs: 'none', sm: 'table-cell' } }}>{s}</TableCell>
  )
}

function Board({ r, rivals, points, change, tracked, onTrack, err }: {
  r: Rating
  rivals: Rival[]
  points: SharePoint[]
  change: Record<string, Change> | null // null hides the column: nothing to compare
  // The live list, or null until it loads. Rival.Tracked is the list as it
  // stood when the run happened, so it cannot decide the control: a rival
  // untracked since then must offer Track again.
  tracked: string[] | null
  onTrack: (name: string) => void
  err: string | null
}) {
  const t = useTokens()
  const [open, setOpen] = useState<string | null>(null)
  const engines = r.PerEngine.filter((e) => e.Attempted > 0)
  const now = shareNow(points)
  const own = r.ShareOfVoice?.find((x) => x.Own)
  const ourRank = ownRank(r)
  const full = (tracked?.length ?? 0) >= limitsFor(useApp().me.user).rivals
  // Every share bar is drawn against the leader's share, not against 100.
  const topShare = Math.max(1, ...[own?.Brand, ...rivals.map((v) => v.Name)].map((n) => (n ? now[n] ?? 0 : 0)))
  return (
    <Card sx={{ p: 0, overflow: 'hidden' }}>
      <Box sx={{ px: 2, pt: 2 }}>
        <CardHead
          title="The board"
          sub="Answers naming each business and the questions they take from you. Open a row for the count per assistant."
        />
      </Box>
      {err && <Alert severity="error" sx={{ mx: 2, mb: 1 }}>{err}</Alert>}
      {/* Thirteen columns, and the one that must never go missing is the
          brand. It was the one being cut: the board truncated "Sellwood Cycle
          Repair" to "Sellwo…" while spelling it out in full three times
          further down the same page, and TAKES and TOGETHER were simply
          clipped off the right edge with nothing admitting it.

          Three changes, all from how Mercury and Rox handle a wide table.
          The rank moves inside the brand cell so there is one identifier
          column, not two, and it freezes. The six engine columns take their
          engine's mark as the header instead of its name, which is Typefully's
          trick and buys back roughly 250px. And the scroller says so: the
          right edge fades while there is more, and a note under the table
          names what is still out of view. */}
      <Scroller note="Scroll sideways for the rest">
        <Table size="small" sx={{ '& td, & th': { px: { xs: 0.5, sm: 1.5 } } }}>
          <TableHead>
            <TableRow>
              <TableCell sx={{ minWidth: { xs: 100, sm: 190 }, ...frozen(t) }}>Brand</TableCell>
              <TableCell align="right">Answers</TableCell>
              {change && <TableCell align="right" sx={{ whiteSpace: 'nowrap', display: { xs: 'none', sm: 'table-cell' } }} title="Answers naming them against the run before, counted only when larger than the noise">vs last run</TableCell>}
              <TableCell align="right">Share</TableCell>
              <TableCell align="right" sx={lgUp} title="Questions they are named on and you are not">Named without you</TableCell>
              <TableCell align="right" sx={lgUp} title="Questions where one answer named you both, and how often they came first">Ahead of you</TableCell>
              <TableCell align="right"><span className="sr-only">Actions</span></TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            <TableRow>
              <TableCell sx={{ ...frozen(t), whiteSpace: 'normal', minWidth: { xs: 100, sm: 190 } }}>
                <BrandRow name={r.Profile.name || r.Domain} own bold wrap suffix={<Tag tone="you">you</Tag>} />
              </TableCell>
              <TableCell align="right">
                <MetricCell value={r.Overall.Mentioned} />
              </TableCell>
              {change && <VsCell c={own ? change[own.Brand] : undefined} />}
              <TableCell align="right" sx={tabular}>{own && now[own.Brand] !== undefined ? <ShareBar pct={now[own.Brand]} top={topShare} own /> : '–'}</TableCell>
              <TableCell align="right" sx={{ color: 'text.disabled', ...lgUp }}>–</TableCell>
              <TableCell align="right" sx={{ color: 'text.disabled', ...lgUp }}>–</TableCell>
              <TableCell />
            </TableRow>
            {rivals.map((v, i) => {
              const isTracked = tracked === null ? v.Tracked : tracked.some((x) => x.toLowerCase() === v.Name.toLowerCase())
              const both = v.Both?.length ?? 0
              const isOpen = open === v.Name
              return (
                <Fragment key={v.Name}>
                <TableRow hover onClick={() => setOpen(isOpen ? null : v.Name)} sx={{ cursor: 'pointer' }}>
                  <TableCell sx={{ ...frozen(t), whiteSpace: 'normal', minWidth: { xs: 100, sm: 190 } }}>
                    <Stack direction="row" sx={{ alignItems: 'center', gap: 1, minWidth: 0 }}>
                      <Box component="span" sx={{ color: 'text.disabled', width: 14, flex: 'none', ...tabular }}>{i + 1}</Box>
                      <RivalLink name={v.Name}><BrandRow name={v.Name} wrap suffix={isTracked ? <Tag>tracked</Tag> : undefined} /></RivalLink>
                    </Stack>
                  </TableCell>
                  <TableCell align="right">
                    <MetricCell value={v.Mentions} />
                  </TableCell>
                  {change && <VsCell c={change[v.Name]} />}
                  <TableCell align="right" sx={tabular}>{now[v.Name] !== undefined ? <ShareBar pct={now[v.Name]} top={topShare} /> : '–'}</TableCell>
                  <TableCell align="right" sx={{ ...tabular, color: v.Takes?.length ? 'error.main' : 'text.disabled', ...lgUp }}>
                    {v.Takes?.length || '–'}
                  </TableCell>
                  <TableCell align="right" sx={{ ...tabular, ...lgUp }}>
                    {both ? `${v.HeadWins} of ${both}` : <Box component="span" sx={{ color: 'text.disabled' }}>–</Box>}
                  </TableCell>
                  <TableCell align="right" sx={{ whiteSpace: 'nowrap' }}>
                    {!isTracked && (
                      <Button size="small" variant="text" sx={{ display: { xs: 'none', sm: 'inline-flex' } }} disabled={full} onClick={(ev) => { ev.stopPropagation(); onTrack(v.Name) }}>Track</Button>
                    )}
                    <button type="button" aria-expanded={isOpen} aria-label={`${isOpen ? 'Hide' : 'Show'} where ${v.Name} is named`}
                      onClick={(ev) => { ev.stopPropagation(); setOpen(isOpen ? null : v.Name) }}
                      className="ml-1 max-sm:ml-0 inline-grid size-8 cursor-pointer place-items-center rounded align-middle text-muted-foreground hover:text-ink max-sm:size-9">
                      <ChevronDownIcon className={isOpen ? 'size-4 rotate-180' : 'size-4'} />
                    </button>
                  </TableCell>
                </TableRow>
                {isOpen && (
                  <TableRow>
                    <TableCell colSpan={7} sx={{ whiteSpace: 'normal', bgcolor: 'background.default' }}>
                      <div className="sticky left-4 grid min-w-0 max-w-[calc(100vw-66px)] gap-x-8 gap-y-3 py-1 text-sm sm:max-w-none md:grid-cols-[auto_minmax(0,1fr)]">
                        <dl className="space-y-1.5">
                          <div className="flex gap-2"><dt className="text-muted-foreground">Average place in the list</dt><dd className="tabular-nums">{v.AvgRank ? v.AvgRank.toFixed(1) : '–'}{ourRank ? <span className="text-muted-foreground"> · you {ourRank.toFixed(1)}</span> : null}</dd></div>
                          <div className="flex flex-wrap items-center gap-x-4 gap-y-1">
                            <dt className="text-muted-foreground">Answers naming them, by assistant</dt>
                            <dd className="flex flex-wrap items-center gap-x-4 gap-y-1">
                              {engines.map((e) => (
                                <span key={e.Engine} className="inline-flex items-center gap-1.5">
                                  <EngineLogo engine={e.Engine} size={15} />{engineShort[e.Engine] ?? e.Engine}
                                  <span className="font-mono tabular-nums">{v.ByEngine?.[e.Engine] ?? 0}</span>
                                </span>
                              ))}
                            </dd>
                          </div>
                          <div className="flex gap-2"><dt className="text-muted-foreground">Named in the same answer as you</dt><dd className="tabular-nums">{both ? `${both} ${both === 1 ? 'answer' : 'answers'}, ahead of you in ${v.HeadWins}` : 'never'}</dd></div>
                        </dl>
                        <div className="min-w-0">
                          <p className="text-muted-foreground">{v.Takes?.length ? 'Questions they are named on and you are not' : 'They take no question from you.'}</p>
                          {!!v.Takes?.length && <ul className="mt-1 space-y-0.5">{v.Takes.map((q) => <li key={q} className="truncate">{q}</li>)}</ul>}
                          {!isTracked && <Button size="small" variant="outlined" disabled={full} onClick={() => onTrack(v.Name)} sx={{ mt: 1, display: { sm: 'none' } }}>Track</Button>}
                        </div>
                      </div>
                    </TableCell>
                  </TableRow>
                )}
                </Fragment>
              )
            })}
          </TableBody>
        </Table>
      </Scroller>
    </Card>
  )
}

// The share-of-voice board is what every stored rating can show. Ratings from
// before the board existed have no rivals, so they get this and a line saying
// the rest arrives with the next run.
function LegacyBoard({ r }: { r: Rating }) {
  const t = useTokens()
  const sov = [...(r.ShareOfVoice ?? [])].sort((a, b) => b.Total - a.Total)
  const total = sov.reduce((a, x) => a + x.Total, 0) || 1
  if (!sov.length) return <Typography color="text.secondary">No brand was named in this run.</Typography>
  return (
    <>
      <Card sx={{ p: 0, overflow: 'hidden' }}>
        <Box sx={{ overflowX: 'auto' }}>
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell sx={{ width: 28 }}>#</TableCell>
                <TableCell sx={{ width: '100%' }}>Brand</TableCell>
                <TableCell align="right">Answers</TableCell>
                <TableCell align="right">Share</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {sov.map((row, i) => (
                <TableRow key={row.Brand} sx={row.Own ? { bgcolor: t.sunken } : undefined}>
                  <TableCell sx={{ color: 'text.disabled', ...tabular }}>{i + 1}</TableCell>
                  <TableCell sx={{ maxWidth: 0 }}>
                    <BrandRow name={row.Brand} own={row.Own} bold={row.Own} wrap suffix={row.Own ? <Tag tone="you">you</Tag> : undefined} />
                  </TableCell>
                  <TableCell align="right" sx={tabular}>{row.Total}</TableCell>
                  <TableCell align="right" sx={tabular}>{Math.round((100 * row.Total) / total)}%</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Box>
      </Card>
      <Typography variant="body2" color="text.secondary">
        The head to head and the question-by-question grid arrive with your next run.
      </Typography>
    </>
  )
}

export default function CompetitorsPage() {
  const { me } = useApp()
  const maxRivals = limitsFor(me.user).rivals
  const [tracked, setTracked] = useState<string[] | null>(null)
  const [points, setPoints] = useState<SharePoint[]>([])
  const [opps, setOpps] = useState<Opportunity[]>([])
  const [entered, setEntered] = useState<string[]>([])
  const [change, setChange] = useState<Record<string, Change> | null>(null)
  // Which rival the reader has asked to see against your own line.
  const [focus, setFocus] = useState<string | null>(null)
  const [refresh, setRefresh] = useState(0)
  const [err, setErr] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false
    getCompetitors().then((x) => { if (!cancelled) setTracked(x.competitors) }).catch(() => {})
    getShareTrend().then((x) => { if (!cancelled) { setPoints(x.runs); setEntered(x.entered); setChange(x.comparable ? x.change : null) } }).catch(() => {})
    getOpportunities().then((x) => { if (!cancelled) setOpps(x.opportunities) }).catch(() => {})
    return () => { cancelled = true }
  }, [refresh])

  async function track(name: string) {
    setErr(null)
    try {
      const saved = await saveTracked(name, true, maxRivals)
      if (saved === 'full') {
        setErr(`You already track ${maxRivals}. Remove one below to make room.`)
        return
      }
      setTracked(saved)
      setRefresh((n) => n + 1)
    } catch (x) {
      setErr(x instanceof ApiError ? x.message : 'Could not save that. Try again.')
    }
  }

  if (!me.site) return <NoSite />
  return (
    <Stack sx={{ gap: 2 }}>
      <RatingGate title="Competitors">
        {(r, full) => {
          const report = fullReportLink(me.user, `${full}#competitors`)
          const rivals = r.Rivals ?? []
          const ahead = rivals.filter((v) => v.Mentions > r.Overall.Mentioned)
          const never = rivals.filter((v) => !v.Both?.length && v.Mentions > 0)
          const verdict = [
            ahead.length
              ? `${ahead.slice(0, 2).map((v) => v.Name).join(' and ')}${ahead.length > 2 ? ` and ${ahead.length - 2} more` : ''} are named more often than you.`
              : 'No rival is named more often than you.',
            never.length ? `No answer has named you beside ${never[0].Name}.` : '',
            entered.length ? `${entered.slice(0, 2).join(' and ')} turned up for the first time this run.` : '',
            biggestMove(change, r.ShareOfVoice?.find((x) => x.Own)?.Brand),
          ].filter(Boolean).join(' ')
          const sovAll = r.ShareOfVoice ?? []
          const sovSum = sovAll.reduce((a, x) => a + x.Total, 0) || 1
          const own = sovAll.find((x) => x.Own)
          const leader = [...sovAll].filter((x) => !x.Own).sort((a, c) => c.Total - a.Total)[0]
          // The board reads share from the run history; the strip uses the same
          // figure when there is one, so the two never disagree.
          const now = points.length ? shareNow(points) : {}
          const share = (x: typeof own) => Math.round(x ? now[x.Brand] ?? (100 * x.Total) / sovSum : 0)
          const ownPct = share(own)
          const leaderPct = share(leader)
          const moved = (c: Change | undefined) => { const t = vsLast(c); return /^[+−-]?\d/.test(t) ? `${t} answers since the last run` : t }
          const lostRaces = (r.Races ?? []).filter((x) => x.Them > x.You).length
          const { lines, labels } = shareLines(points, r.ShareOfVoice?.find((x) => x.Own)?.Brand ?? r.Domain, rivals)
          return (
            <>
              <PageHead
                title="Competitors"
                action={
                  <>
                    <Typography sx={{ display: { xs: 'none', sm: 'block' }, fontSize: 13, color: 'text.secondary' }}>
                      {rivals.length} named this run · {tracked?.length ?? 0} of {maxRivals} tracked
                    </Typography>
                    <Button component={RouterLink} to={report.to} variant="outlined" size="small">{report.label}</Button>
                  </>
                }
              />
              {rivals.length > 0 && (
                <>
                  <Panel bodyClassName="p-0">
                    <InsetGroup min={170}>
                      <Stat label="Named more than you" value={ahead.length} unit={`of ${rivals.length} rivals`} note={ahead.length ? ahead.slice(0, 2).map((v) => v.Name).join(', ') : 'Nobody is ahead of you'} />
                      <Stat label="Your share of voice" value={`${ownPct}%`} unit={own ? `${own.Total} answers` : undefined} note={moved(own ? change?.[own.Brand] : undefined) || 'Your part of every time a business is named'} />
                      <Stat label={leader ? leader.Brand : 'Leader'} value={`${leaderPct}%`} unit={leader ? `${leader.Total} answers` : undefined} note={(leader && moved(change?.[leader.Brand])) || 'Share of voice of the business named most'} />
                      <Stat label="Questions you lose" value={lostRaces} unit={`of ${r.Queries.length}`} note="A rival is named by more assistants than you" />
                    </InsetGroup>
                    <p className="border-t border-rule px-4 py-2.5 text-[13px] text-muted-foreground">{verdict}</p>
                  </Panel>
                </>
              )}

              {r.Rivals === null || r.Rivals === undefined ? (
                <LegacyBoard r={r} />
              ) : rivals.length === 0 ? (
                <Typography color="text.secondary">
                  No brand was named more often than you this run, and you track none yet. Add one below and the next run measures it.
                </Typography>
              ) : (
                <>
                  {points.length >= 2 && !change && (
                    <Typography variant="body2" color="text.secondary">
                      Your questions or assistants changed, so this run is not compared with the last one.
                    </Typography>
                  )}
                  <Board r={r} rivals={rivals} points={points} change={change} tracked={tracked} onTrack={track} err={err} />
                  <div className="grid min-w-0 gap-4">
                    {points.length >= 2 && (
                      <Card sx={{ p: 2.5 }}>
                        <CardHead title="Share of voice over time" sub={`${points.length} runs. Click a rival to read it against your line.`} />
                        <Chart lines={lines} labels={labels} max={Math.max(20, ...lines.flatMap((l) => l.values.map((v) => v ?? 0)))} suffix="%" focus={focus} onFocus={setFocus} />
                        {/* The end labels name the lines; this is the same switch
                            for the keyboard and for screen readers. */}
                        <Box className="sr-only"><Legend lines={lines} focus={focus} onFocus={setFocus} /></Box>
                      </Card>
                    )}
                    <RacesCard races={r.Races ?? []} opps={opps} />
                  </div>
                  <Battleground r={r} rivals={rivals} />
                </>
              )}
              {points.length < 2 && rivals.length > 0 && (
                <Typography variant="body2" color="text.disabled">
                  Share of voice starts moving on the board once there is a second run to compare against.
                </Typography>
              )}
            </>
          )
        }}
      </RatingGate>
      <Box sx={{ mt: 2 }}>
        <CompetitorList level="section" refresh={refresh} />
      </Box>
    </Stack>
  )
}

// Everything about one rival in one place (spec/43 2). Engine text is
// untrusted: quotes render as plain text, never HTML or Markdown.
export function RivalPage() {
  const name = useParams().name ?? ''
  const { me } = useApp()
  const max = limitsFor(me.user).rivals
  const [tracked, setTracked] = useState<string[] | null>(null)
  const [points, setPoints] = useState<SharePoint[]>([])
  const [opps, setOpps] = useState<Opportunity[]>([])
  const [focus, setFocus] = useState<string | null>(null)
  const [err, setErr] = useState<string | null>(null)
  usePageTitle(name || null)

  useEffect(() => {
    let cancelled = false
    getCompetitors().then((x) => { if (!cancelled) setTracked(x.competitors) }).catch(() => {})
    getShareTrend().then((x) => { if (!cancelled) setPoints(x.runs) }).catch(() => {})
    getOpportunities().then((x) => { if (!cancelled) setOpps(x.opportunities) }).catch(() => {})
    return () => { cancelled = true }
  }, [])

  async function toggle(on: boolean) {
    setErr(null)
    try {
      const saved = await saveTracked(name, on, max)
      if (saved === 'full') setErr(`You already track ${max}. Remove one on the Competitors page to make room.`)
      else setTracked(saved)
    } catch (x) {
      setErr(x instanceof ApiError ? x.message : 'Could not save that. Try again.')
    }
  }

  if (!me.site) return <NoSite />
  const back = <Button component={RouterLink} to="/app/competitors" variant="outlined" size="small">All competitors</Button>
  return (
    <RatingGate>
      {(r) => {
        const rivals = r.Rivals ?? []
        const slot = rivals.findIndex((x) => x.Name === name)
        const v = rivals[slot]
        if (!v) {
          return (
            <Stack sx={{ gap: 2 }}>
              <PageHead title={name} action={back} />
              <Typography color="text.secondary">Not named in your latest run.</Typography>
            </Stack>
          )
        }
        const isTracked = tracked === null ? v.Tracked : tracked.some((x) => x.toLowerCase() === v.Name.toLowerCase())
        const engines = r.PerEngine.filter((e) => e.Attempted > 0)
        const them = (q: string) => v.ByPrompt?.[q] ?? 0
        const races = (r.Races ?? []).filter((x) => x.You > 0 || them(x.Query) > 0)
        const ranked = opps.map((o, i) => ({ o, rank: i + 1 })).filter(({ o }) => o.Answers > 0 && o.Competitors?.includes(v.Name)).slice(0, 10)
        const site = v.Sources?.find((s) => s.Own)
        const why = [['Credited with', v.Credited], ['Where you are both named', v.Edge], ['The move', v.Move]].filter(([, x]) => x)
        const { lines, labels } = shareLines(points, r.ShareOfVoice?.find((x) => x.Own)?.Brand ?? r.Domain, [v])
        // Keep the rival's own hue from the board's chart.
        if (lines[1] && slot < 5) lines[1].slot = slot
        return (
          <Stack sx={{ gap: 2.5 }}>
            <PageHead
              title={v.Name}
              lead={`Named in ${v.Mentions} of ${r.Overall.Attempted} answers${v.AvgRank ? `, average rank ${v.AvgRank.toFixed(1)}` : ''}.`}
              action={<>
                <Button size="small" variant={isTracked ? 'text' : 'contained'} disabled={!isTracked && (tracked?.length ?? 0) >= max} onClick={() => toggle(!isTracked)}>
                  {isTracked ? 'Untrack' : 'Track'}
                </Button>
                {back}
              </>}
            />
            {err && <Alert severity="error">{err}</Alert>}
            <Stack direction="row" sx={{ gap: 2, flexWrap: 'wrap' }}>
              {engines.map((e) => (
                <Stack key={e.Engine} direction="row" sx={{ gap: 0.75, alignItems: 'center', ...tabular, color: v.ByEngine?.[e.Engine] ? 'text.primary' : 'text.disabled' }}
                  title={engineShort[e.Engine] ?? e.Engine}>
                  <EngineLogo engine={e.Engine} size={16} />
                  {v.ByEngine?.[e.Engine] ?? 0}
                </Stack>
              ))}
            </Stack>

            <Card sx={{ p: 0, overflow: 'hidden' }}>
              <Box sx={{ px: 2, pt: 2 }}>
                <CardHead title="You against them, question by question" sub="Assistants naming each of you, on the questions where either of you is named." />
              </Box>
              {races.length ? (
                <Box sx={{ overflowX: 'auto' }}>
                  <Table size="small">
                    <TableHead>
                      <TableRow>
                        <TableCell sx={{ width: '100%' }}>Prompt</TableCell>
                        <TableCell align="center">You</TableCell>
                        <TableCell align="center">{v.Name}</TableCell>
                      </TableRow>
                    </TableHead>
                    <TableBody>
                      {races.map((x) => (
                        <TableRow key={x.Query}>
                          <TableCell sx={{ whiteSpace: 'normal', minWidth: 160 }}>{x.Query}</TableCell>
                          <TableCell align="center" sx={{ ...tabular, color: x.You ? 'text.primary' : 'text.disabled' }}>{x.You || '–'}</TableCell>
                          <TableCell align="center" sx={{ ...tabular, color: them(x.Query) > x.You ? 'error.main' : them(x.Query) ? 'text.primary' : 'text.disabled' }}>{them(x.Query) || '–'}</TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </Box>
              ) : <Typography color="text.secondary" sx={{ px: 2, pb: 2 }}>Neither of you was named on any question this run.</Typography>}
            </Card>

            <Card sx={{ p: 2.5 }}>
              <CardHead pad={2.5} title="What the assistants say about them" />
              {v.Quotes?.length ? (
                <Stack sx={{ gap: 2 }}>
                  {v.Quotes.map((q) => (
                    <Box key={q.Query} component="figure" sx={{ m: 0, minWidth: 0 }}>
                      <Typography component="blockquote" sx={{ m: 0, overflowWrap: 'anywhere' }}>“{q.Text}”</Typography>
                      <Typography component="figcaption" variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>
                        {engineShort[q.Engine] ?? q.Engine} · {q.Query}
                      </Typography>
                    </Box>
                  ))}
                </Stack>
              ) : <Typography color="text.secondary">No answer text this run names them.</Typography>}
            </Card>

            <Stack sx={{ gap: 1.5, minWidth: 0 }}>
              <Typography variant="h4" component="h2">Pages cited when they are named</Typography>
              {site && <Typography variant="body2" color="text.secondary">Their own site, {site.Host}, was cited in {site.Count} {site.Count === 1 ? 'answer' : 'answers'}.</Typography>}
              {ranked.map(({ o, rank }) => <OppRow key={o.URL} o={o} rank={rank} onList={setOpps} />)}
              {!ranked.length && <Typography color="text.secondary">No page in the most-cited ranking names them.</Typography>}
            </Stack>

            {why.length > 0 && (
              <Card sx={{ p: 2.5 }}>
                <CardHead pad={2.5} title="Why they win" />
                <Stack sx={{ gap: 1.5 }}>
                  {why.map(([label, text]) => (
                    <Box key={label}>
                      <Typography variant="body2" color="text.secondary">{label}</Typography>
                      <Typography>{text}</Typography>
                    </Box>
                  ))}
                </Stack>
              </Card>
            )}

            {points.length >= 2 && (
              <Card sx={{ p: 2.5 }}>
                <CardHead pad={2.5} title="Share of voice over time" sub={`Their line against yours, over ${points.length} runs.`} />
                <Chart lines={lines} labels={labels} max={Math.max(20, ...lines.flatMap((l) => l.values.map((x) => x ?? 0)))} suffix="%" focus={focus} onFocus={setFocus} />
                <Box className="sr-only"><Legend lines={lines} focus={focus} onFocus={setFocus} /></Box>
              </Card>
            )}
          </Stack>
        )
      }}
    </RatingGate>
  )
}

import { useEffect, useState, type ReactNode } from 'react'
import { Link as RouterLink, useParams } from 'react-router-dom'
import { Alert, Box, Button, Link, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import { useApp } from '../AppLayout'
import Chart, { Legend, type Line } from '../components/Chart'
import { EngineLogo } from '../components/EngineLogo'
import { OppRow } from '../components/Earn'
import { BrandRow, Card, CardHead, Figure, MetricCell, PageLink, Scroller, Tag, frozen, tabular } from '../components/ui'
import { CompetitorList, NoSite } from './Lists'
import { PageHead, RatingGate } from './RatingPages'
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
function ownRank(r: Rating): number {
  const ranks = r.Results.filter((x) => !x.Missing && x.Mentioned && x.Position > 0).map((x) => x.Position)
  return ranks.length ? ranks.reduce((a, b) => a + b, 0) / ranks.length : 0
}

// The share each brand held in the run before this one, so the board can say
// who gained. Empty until there are two runs to compare.
function lastShare(points: SharePoint[]): Record<string, number> {
  return points.length >= 2 ? points[points.length - 2].share : {}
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
// noise as "no real change", a brand absent last run as "new".
function vsLast(c: Change | undefined): string {
  if (!c) return '–'
  if (c.new) return 'new'
  if (!c.real) return 'no real change'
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

function RaceLine({ x }: { x: Race }) {
  return (
    <Typography variant="body2" color="text.secondary" sx={{ ...tabular }}>
      {x.Leader ? `${x.Leader} on ${x.Them} of ${x.Engines} engines, you on ${x.You}` : `You on ${x.You} of ${x.Engines} engines`}
    </Typography>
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
        title="Prompts you are losing"
        sub={losing.length
          ? 'Where a rival is named by more engines than you, biggest lead first. Under each, the most-cited pages on that prompt that do not name you yet.'
          : 'No rival is named by more engines than you on any prompt.'}
      />
      <Stack sx={{ gap: 2 }}>
        {losing.map((x) => (
          <Box key={x.Query} sx={{ minWidth: 0 }}>
            <Stack direction="row" sx={{ gap: 1, alignItems: 'center', flexWrap: 'wrap' }}>
              <Typography sx={{ fontWeight: 500, minWidth: 0 }}>{x.Query}</Typography>
              {!x.You && <Tag tone="bad">Absent</Tag>}
            </Stack>
            <RaceLine x={x} />
            {pagesFor(x.Query).map(({ o, rank }) => (
              <Stack key={o.URL} direction="row" sx={{ gap: 1, alignItems: 'baseline', flexWrap: 'wrap', mt: 0.75, minWidth: 0, fontSize: 14 }}>
                <PageLink url={o.URL} host={o.Host} />
                <Typography component={RouterLink} to="/app/fixes#most-cited" variant="body2" color="text.secondary" sx={{ ...tabular, whiteSpace: 'nowrap' }}>
                  #{rank} of the most-cited pages
                </Typography>
              </Stack>
            ))}
          </Box>
        ))}
      </Stack>
      {winning.length > 0 && (
        <Box component="details" sx={{ mt: losing.length ? 2.5 : 0, '& > summary': { cursor: 'pointer', color: 'text.secondary', fontSize: 14 } }}>
          <summary>Prompts you win ({winning.length})</summary>
          <Stack sx={{ gap: 1.5, mt: 1.5 }}>
            {winning.map((x) => (
              <Box key={x.Query} sx={{ minWidth: 0 }}>
                <Typography sx={{ fontWeight: 500 }}>{x.Query}</Typography>
                <RaceLine x={x} />
              </Box>
            ))}
          </Stack>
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
        ...tabular, fontWeight: n ? 600 : 400,
        color: n ? 'text.primary' : 'text.disabled',
        bgcolor: n && fill ? `color-mix(in srgb, ${fill} ${Math.round(Math.min(1, n / engines) * 100)}%, transparent)` : 'transparent',
      }}>
        {n || '·'}
      </TableCell>
    )
  }
  return (
    <Card sx={{ p: 0, overflow: 'hidden' }}>
      <Box sx={{ px: 2, pt: 2 }}>
        <CardHead
          title="Prompt by prompt"
          sub={`How many of your ${engines} engines name each brand on each prompt. A row where you are blank and a rival is not is a prompt you are losing outright.`}
        />
      </Box>
      {/* mb from the head band already spaces the table below it. */}
      <Scroller note={`${shown.length} rival ${shown.length === 1 ? 'column' : 'columns'} — scroll the grid sideways`}>
        <Table size="small">
          <TableHead>
            <TableRow>
              <TableCell sx={{ minWidth: 240, ...frozen(t) }}>Prompt</TableCell>
              <TableCell align="center" sx={{ whiteSpace: 'nowrap' }}>You</TableCell>
              {shown.map((v) => (
                <TableCell key={v.Name} align="center" sx={{ whiteSpace: 'nowrap' }}><RivalLink name={v.Name}>{v.Name}</RivalLink></TableCell>
              ))}
            </TableRow>
          </TableHead>
          <TableBody>
            {r.Queries.map((q) => {
              const ours = oursOn(q)
              return (
                <TableRow key={q}>
                  <TableCell sx={{ whiteSpace: 'normal', minWidth: 240, ...frozen(t) }}>{q}</TableCell>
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

function VsCell({ c }: { c: Change | undefined }) {
  const s = vsLast(c)
  return (
    <TableCell align="right" sx={{ ...tabular, whiteSpace: 'nowrap', color: c?.real || c?.new ? 'text.primary' : 'text.disabled' }}>{s}</TableCell>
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
  const engines = r.PerEngine.filter((e) => e.Attempted > 0)
  const now = shareNow(points)
  const was = lastShare(points)
  const own = r.ShareOfVoice?.find((x) => x.Own)
  const ourRank = ownRank(r)
  const full = (tracked?.length ?? 0) >= limitsFor(useApp().me.user).rivals
  const delta = (name: string) => (was[name] === undefined || now[name] === undefined ? undefined : Math.round((now[name] - was[name]) * 10) / 10)
  // Bar-in-row. The fill lives in the frozen brand cell rather than on the
  // whole row because that cell is sticky and paints over everything behind
  // it — and behind the label is where the pattern wants the fill anyway.
  // It has to end in an OPAQUE step (`t.card`, not transparent) or the cell
  // stops occluding the columns that scroll under it.
  // Scaled against the leader's share, not against 100: at a 28% ceiling every
  // bar measured against 100 is a sliver and the column reads as empty.
  const topShare = Math.max(1, ...[own?.Brand, ...rivals.map((v) => v.Name)].map((n) => (n ? now[n] ?? 0 : 0)))
  const bar = (name: string | undefined, isOwn?: boolean) => {
    const pct = Math.round((100 * (name ? now[name] ?? 0 : 0)) / topShare)
    return { background: `linear-gradient(to right, ${isOwn ? t.youWash : t.sunken} ${pct}%, ${t.card} ${pct}%)` }
  }
  return (
    <Card sx={{ p: 0, overflow: 'hidden' }}>
      <Box sx={{ px: 2, pt: 2 }}>
        <CardHead
          title="The board"
          sub="Answers naming each brand, where they sit in the list, and the prompts they take from you. Share moves against the run before."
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
      <Scroller note="Scroll sideways for the per-engine counts, Takes and Together">
        <Table size="small">
          <TableHead>
            <TableRow>
              <TableCell sx={{ minWidth: 190, ...frozen(t) }}>Brand</TableCell>
              <TableCell align="right">Answers</TableCell>
              {change && <TableCell align="right" sx={{ whiteSpace: 'nowrap' }} title="Answers naming them against the run before, counted only when larger than the noise">vs last run</TableCell>}
              <TableCell align="right">Share</TableCell>
              <TableCell align="right" title="Average place in the answer's list of brands">Rank</TableCell>
              {engines.map((e) => (
                <TableCell key={e.Engine} align="center" sx={{ px: 0.5 }}>
                  <Box component="span" sx={{ display: 'inline-flex', verticalAlign: 'middle' }} title={engineShort[e.Engine] ?? e.Engine}>
                    <EngineLogo engine={e.Engine} size={16} />
                    {/* MUI's sizing system reads a unitless `width` of 1 or
                        less as a FRACTION, so `width: 1` is 100%, not 1px —
                        these six labels were rendering full width and adding
                        836px to the board. Pixel strings, like the radii. */}
                    <Box component="span" sx={{
                      position: 'absolute', width: '1px', height: '1px', overflow: 'hidden', clipPath: 'inset(50%)', whiteSpace: 'nowrap',
                    }}>
                      {engineShort[e.Engine] ?? e.Engine}
                    </Box>
                  </Box>
                </TableCell>
              ))}
              <TableCell align="right" title="Prompts they are named on and you are not">Takes</TableCell>
              <TableCell align="right" title="Prompts where one answer named you both, and how often they came first">Together</TableCell>
              <TableCell />
            </TableRow>
          </TableHead>
          <TableBody>
            <TableRow>
              <TableCell data-barrow="1" sx={{ ...frozen(t), ...bar(own?.Brand, true), whiteSpace: 'normal', minWidth: 190 }}>
                <BrandRow name={r.Profile.name || r.Domain} own bold wrap suffix={<Tag tone="you">you</Tag>} />
              </TableCell>
              <TableCell align="right">
                <MetricCell value={r.Overall.Mentioned} delta={delta(own?.Brand ?? '')} deltaSuffix="%" />
              </TableCell>
              {change && <VsCell c={own ? change[own.Brand] : undefined} />}
              <TableCell align="right" sx={tabular}>{own && now[own.Brand] !== undefined ? `${now[own.Brand]}%` : '–'}</TableCell>
              <TableCell align="right" sx={tabular}>{ourRank ? ourRank.toFixed(1) : '–'}</TableCell>
              {engines.map((e) => (
                <TableCell key={e.Engine} align="center" sx={{ px: 0.5, ...tabular }}>{own?.ByEngine?.[e.Engine] ?? 0}</TableCell>
              ))}
              <TableCell align="right" sx={{ color: 'text.disabled' }}>–</TableCell>
              <TableCell align="right" sx={{ color: 'text.disabled' }}>–</TableCell>
              <TableCell />
            </TableRow>
            {rivals.map((v, i) => {
              const isTracked = tracked === null ? v.Tracked : tracked.some((x) => x.toLowerCase() === v.Name.toLowerCase())
              const both = v.Both?.length ?? 0
              return (
                <TableRow key={v.Name}>
                  <TableCell data-barrow="1" sx={{ ...frozen(t), ...bar(v.Name), whiteSpace: 'normal', minWidth: 190 }}>
                    <Stack direction="row" sx={{ alignItems: 'center', gap: 1, minWidth: 0 }}>
                      <Box component="span" sx={{ color: 'text.disabled', width: 14, flex: 'none', ...tabular }}>{i + 1}</Box>
                      <RivalLink name={v.Name}><BrandRow name={v.Name} wrap suffix={isTracked ? <Tag>tracked</Tag> : undefined} /></RivalLink>
                    </Stack>
                  </TableCell>
                  <TableCell align="right">
                    <MetricCell value={v.Mentions} delta={delta(v.Name)} deltaSuffix="%" />
                  </TableCell>
                  {change && <VsCell c={change[v.Name]} />}
                  <TableCell align="right" sx={tabular}>{now[v.Name] !== undefined ? `${now[v.Name]}%` : '–'}</TableCell>
                  <TableCell align="right" sx={tabular}>{v.AvgRank ? v.AvgRank.toFixed(1) : '–'}</TableCell>
                  {engines.map((e) => {
                    const n = v.ByEngine?.[e.Engine] ?? 0
                    return (
                      <TableCell key={e.Engine} align="center" sx={{ px: 0.5, color: n ? 'text.primary' : 'text.disabled', ...tabular }}>{n || '·'}</TableCell>
                    )
                  })}
                  <TableCell align="right" sx={{ ...tabular, color: v.Takes?.length ? 'error.main' : 'text.disabled' }}>
                    {v.Takes?.length || '–'}
                  </TableCell>
                  <TableCell align="right" sx={tabular}>
                    {both ? `${v.HeadWins}/${both}` : <Box component="span" sx={{ color: 'text.disabled' }}>never</Box>}
                  </TableCell>
                  <TableCell align="right">
                    {!isTracked && (
                      <Button size="small" variant="text" disabled={full} onClick={() => onTrack(v.Name)}>Track</Button>
                    )}
                  </TableCell>
                </TableRow>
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
        The head to head and the prompt-by-prompt grid arrive with your next run.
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
    <Stack sx={{ gap: 2.5 }}>
      <RatingGate>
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
          const { lines, labels } = shareLines(points, r.ShareOfVoice?.find((x) => x.Own)?.Brand ?? r.Domain, rivals)
          return (
            <>
              <PageHead
                title="Competitors"
                lead="Who the engines name instead of you, how far ahead they are, and the prompts they take from you."
                action={<Button component={RouterLink} to={report.to} variant="outlined" size="small">{report.label}</Button>}
              />
              {rivals.length > 0 && (
                <Box component="section" sx={{
                  display: 'grid', gridTemplateColumns: { xs: 'minmax(0, 1fr)', md: 'auto minmax(0, 1fr)' },
                  gap: { xs: 2, md: 5 }, alignItems: 'start', pb: 2.5, mb: 0.5, borderBottom: 1, borderColor: 'divider',
                }}>
                  <Figure label="Named more than you" value={ahead.length} unit={`of ${rivals.length}`} size={48} />
                  <Typography sx={{ fontSize: { xs: 15, md: 17 }, lineHeight: 1.5, maxWidth: '62ch', pt: { md: 1.5 } }}>{verdict}</Typography>
                </Box>
              )}

              <RacesCard races={r.Races ?? []} opps={opps} />

              {points.length >= 2 && (
                <Card sx={{ p: 2.5 }}>
                  <CardHead title="Share of voice over time" sub={`${points.length} runs. Your line leads; click a rival to read it against.`} />
                  <Chart lines={lines} labels={labels} max={Math.max(20, ...lines.flatMap((l) => l.values.map((v) => v ?? 0)))} suffix="%" focus={focus} onFocus={setFocus} />
                  {/* The end labels name the lines; this is the same switch
                      for the keyboard and for screen readers. */}
                  <Box className="sr-only"><Legend lines={lines} focus={focus} onFocus={setFocus} /></Box>
                </Card>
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
                      Your questions or engines changed, so this run is not compared with the last one.
                    </Typography>
                  )}
                  <Board r={r} rivals={rivals} points={points} change={change} tracked={tracked} onTrack={track} err={err} />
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
                <CardHead title="You against them, prompt by prompt" sub="Engines naming each of you, on the prompts where either of you is named." />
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
                          <TableCell align="center" sx={{ ...tabular, color: x.You ? 'text.primary' : 'text.disabled' }}>{x.You || '·'}</TableCell>
                          <TableCell align="center" sx={{ ...tabular, color: them(x.Query) > x.You ? 'error.main' : them(x.Query) ? 'text.primary' : 'text.disabled' }}>{them(x.Query) || '·'}</TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </Box>
              ) : <Typography color="text.secondary" sx={{ px: 2, pb: 2 }}>Neither of you was named on any prompt this run.</Typography>}
            </Card>

            <Card sx={{ p: 2.5 }}>
              <CardHead pad={2.5} title="What the engines say about them" />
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

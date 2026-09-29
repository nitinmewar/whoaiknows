import { useEffect, useState } from 'react'
import { Link as RouterLink } from 'react-router-dom'
import { Alert, Box, Button, Link, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import { useApp } from '../AppLayout'
import Chart, { Legend, type Line } from '../components/Chart'
import { EngineLogo } from '../components/EngineLogo'
import { BrandRow, Card, CardHead, Eyebrow, Figure, MetricCell, Scroller, Tag, frozen, tabular } from '../components/ui'
import { CompetitorList, NoSite } from './Lists'
import { PageHead, RatingGate } from './RatingPages'
import {
  ApiError, engineShort, getCompetitors, getShareTrend, pagePath, safeURL, setCompetitors,
  type Competitor, type Rating, type Rival, type SharePoint,
} from '../api'
import { useTokens } from '../theme'
import { fullReportLink, limitsFor } from '../plan'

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

// One line per brand, the customer first, the five biggest rivals after.
function shareLines(points: SharePoint[], own: string, rivals: Rival[]): { lines: Line[]; labels: string[] } {
  const names = [own, ...rivals.slice(0, 5).map((v) => v.Name)]
  const lines = names.map((name, i) => ({
    name, index: i, own: i === 0,
    values: points.map((p) => (name in p.share ? p.share[name] : null)),
  }))
  return { lines, labels: points.map((p) => shortDate(p.at)) }
}

// The battleground: one row per prompt, one column per brand, each cell the
// number of engines that named that brand on that prompt. It is the densest
// true thing on the page and needs no prose.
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
                <TableCell key={v.Name} align="center" sx={{ whiteSpace: 'nowrap' }}>{v.Name}</TableCell>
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

function Board({ r, rivals, points, tracked, onTrack, err }: {
  r: Rating
  rivals: Rival[]
  points: SharePoint[]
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
  const full = (tracked?.length ?? 0) >= limitsFor(useApp().me.user.plan).rivals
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
                      <BrandRow name={v.Name} wrap suffix={isTracked ? <Tag>tracked</Tag> : undefined} />
                    </Stack>
                  </TableCell>
                  <TableCell align="right">
                    <MetricCell value={v.Mentions} delta={delta(v.Name)} deltaSuffix="%" />
                  </TableCell>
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

// Where one rival wins, falls short, and who names it, counted from the run.
// Stored ratings from before spec/32 have no Wins and keep the sentence line.
function Strip({ c }: { c: Competitor }) {
  const lines = (qs: string[]) => qs.map((q) => <Typography key={q} variant="body2" sx={{ overflowWrap: 'anywhere' }}>{q}</Typography>)
  return (
    <Box sx={{
      display: 'grid', gridTemplateColumns: { xs: 'minmax(0, 1fr)', sm: 'repeat(3, minmax(0, 1fr))' },
      gap: { xs: 1.5, sm: 3 }, pb: 1.5, borderBottom: 1, borderColor: 'divider',
    }}>
      <Box sx={{ minWidth: 0 }}>
        <Eyebrow>Wins</Eyebrow>
        <Stack sx={{ gap: 0.5, mt: 0.5 }}>
          {c.Wins?.length ? lines(c.Wins) : <Typography variant="body2" color="text.disabled">No question without you</Typography>}
        </Stack>
      </Box>
      <Box sx={{ minWidth: 0 }}>
        <Eyebrow>Falls short</Eyebrow>
        <Stack sx={{ gap: 0.5, mt: 0.5 }}>
          {c.Absent?.length ? lines(c.Absent) : <Typography variant="body2" color="text.disabled">Named on every question</Typography>}
        </Stack>
      </Box>
      <Box sx={{ minWidth: 0 }}>
        <Eyebrow>Named by</Eyebrow>
        <Stack direction="row" sx={{ flexWrap: 'wrap', gap: 1, mt: 0.75 }}>
          {c.Engines?.length ? c.Engines.map((e) => (
            <Box key={e} component="span" title={engineShort[e] ?? e} sx={{ display: 'inline-flex' }}>
              <EngineLogo engine={e} size={18} />
              <Box component="span" sx={{ position: 'absolute', width: '1px', height: '1px', overflow: 'hidden', clipPath: 'inset(50%)', whiteSpace: 'nowrap' }}>
                {engineShort[e] ?? e}
              </Box>
            </Box>
          )) : <Typography variant="body2" color="text.disabled">No engine</Typography>}
        </Stack>
      </Box>
    </Box>
  )
}

// Why one rival wins: the counted strip (or, on older ratings, the numbers as
// a sentence), then what the model read out of the answers themselves, then
// the pages those answers cited.
function Why({ v, c, tracked }: { v: Rival; c?: Competitor; tracked: boolean }) {
  const strip = c?.Wins !== undefined
  const both = v.Both?.length ?? 0
  const sentences = [
    `Named in ${v.Mentions} ${v.Mentions === 1 ? 'answer' : 'answers'}${v.AvgRank ? `, on average ${v.AvgRank.toFixed(1)} in the list` : ''}.`,
    v.Takes?.length ? `Takes ${v.Takes.length} ${v.Takes.length === 1 ? 'prompt' : 'prompts'} no engine names you on.` : '',
    both ? `Named beside you on ${both} ${both === 1 ? 'prompt' : 'prompts'}, ahead of you on ${v.HeadWins}.` : 'No answer has ever named the two of you together.',
  ].filter(Boolean)
  return (
    <Card>
      <CardHead title={<BrandRow name={v.Name} bold size={22} suffix={tracked ? <Tag>tracked</Tag> : undefined} />} sub={strip ? undefined : sentences.join(' ')} />
      <Stack sx={{ gap: 1.5 }}>
        {strip && <Strip c={c} />}
        {v.Credited && (
          <Box>
            <Eyebrow>What engines credit them with</Eyebrow>
            <Typography sx={{ mt: 0.25 }}>{v.Credited}</Typography>
          </Box>
        )}
        {v.Edge && (
          <Box>
            <Eyebrow>You against them</Eyebrow>
            <Typography sx={{ mt: 0.25 }}>{v.Edge}</Typography>
          </Box>
        )}
        {v.Move && (
          <Box>
            <Eyebrow>Your move</Eyebrow>
            <Typography sx={{ mt: 0.25 }}>{v.Move}</Typography>
          </Box>
        )}
        {!strip && v.Takes?.length ? (
          <Box>
            <Eyebrow>Prompts they take from you</Eyebrow>
            <Stack direction="row" sx={{ flexWrap: 'wrap', gap: 0.75, mt: 0.75 }}>
              {v.Takes.slice(0, 8).map((q) => <Tag key={q}>{q}</Tag>)}
              {v.Takes.length > 8 && <Tag>+{v.Takes.length - 8} more</Tag>}
            </Stack>
          </Box>
        ) : null}
        {v.Sources?.length ? (
          <Box>
            <Eyebrow>The pages engines read about them</Eyebrow>
            <Stack sx={{ gap: 0.25, mt: 0.75 }}>
              {v.Sources.map((s) => {
                const href = safeURL(s.URL)
                return (
                  <Stack key={s.Host} direction="row" sx={{ alignItems: 'baseline', gap: 1, minWidth: 0 }}>
                    <Typography variant="body2" sx={{ fontWeight: 500 }}>{s.Host}</Typography>
                    {href && (
                      <Link href={href} target="_blank" rel="noopener noreferrer nofollow" variant="caption" sx={{ wordBreak: 'break-all' }}>
                        {pagePath(href)}
                      </Link>
                    )}
                    <Typography variant="caption" color="text.disabled" sx={{ ml: 'auto', whiteSpace: 'nowrap', ...tabular }}>
                      cited {s.Count}×
                    </Typography>
                  </Stack>
                )
              })}
            </Stack>
          </Box>
        ) : null}
      </Stack>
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
        The head to head, the prompt-by-prompt grid and the write-up on each rival arrive with your next run.
      </Typography>
    </>
  )
}

export default function CompetitorsPage() {
  const { me } = useApp()
  const maxRivals = limitsFor(me.user.plan).rivals
  const [tracked, setTracked] = useState<string[] | null>(null)
  const [points, setPoints] = useState<SharePoint[]>([])
  const [entered, setEntered] = useState<string[]>([])
  // Which rival the reader has asked to see against your own line.
  const [focus, setFocus] = useState<string | null>(null)
  const [refresh, setRefresh] = useState(0)
  const [err, setErr] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false
    getCompetitors().then((x) => { if (!cancelled) setTracked(x.competitors) }).catch(() => {})
    getShareTrend().then((x) => { if (!cancelled) { setPoints(x.runs); setEntered(x.entered) } }).catch(() => {})
    return () => { cancelled = true }
  }, [refresh])

  // Tracked on the rating is the list as it stood when the run happened, so
  // the list is read again before it is written.
  async function track(name: string) {
    setErr(null)
    try {
      const { competitors } = await getCompetitors()
      if (competitors.length >= maxRivals) {
        setErr(`You already track ${maxRivals}. Remove one below to make room.`)
        return
      }
      const { competitors: saved } = await setCompetitors([...competitors, name])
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
          const withCopy = rivals.filter((v) => v.Credited || v.Edge || v.Move)
          const ahead = rivals.filter((v) => v.Mentions > r.Overall.Mentioned)
          const never = rivals.filter((v) => !v.Both?.length && v.Mentions > 0)
          const verdict = [
            ahead.length
              ? `${ahead.slice(0, 2).map((v) => v.Name).join(' and ')}${ahead.length > 2 ? ` and ${ahead.length - 2} more` : ''} are named more often than you.`
              : 'No rival is named more often than you.',
            never.length ? `No answer has named you beside ${never[0].Name}.` : '',
            entered.length ? `${entered.slice(0, 2).join(' and ')} turned up for the first time this run.` : '',
          ].filter(Boolean).join(' ')
          const { lines, labels } = shareLines(points, r.ShareOfVoice?.find((x) => x.Own)?.Brand ?? r.Domain, rivals)
          return (
            <>
              <PageHead
                title="Competitors"
                lead="Who the engines name instead of you, how far ahead they are, and what they are credited with that you are not."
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

              {points.length >= 2 && (
                <Card sx={{ p: 2.5 }}>
                  <CardHead title="Share of voice over time" sub={`${points.length} runs. Your line leads; pick a rival to read it against.`} />
                  <Chart lines={lines} labels={labels} max={Math.max(20, ...lines.flatMap((l) => l.values.map((v) => v ?? 0)))} suffix="%" focus={focus} />
                  <Legend lines={lines} focus={focus} onFocus={setFocus} />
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
                  <Board r={r} rivals={rivals} points={points} tracked={tracked} onTrack={track} err={err} />
                  <Battleground r={r} rivals={rivals} />
                  {withCopy.length ? withCopy.map((v) => (
                    <Why
                      key={v.Name}
                      v={v}
                      c={r.Competitors?.find((x) => x.Name.toLowerCase() === v.Name.toLowerCase())}
                      tracked={tracked === null ? v.Tracked : tracked.some((x) => x.toLowerCase() === v.Name.toLowerCase())}
                    />
                  )) : (
                    <Typography variant="body2" color="text.secondary">
                      The write-up on each rival did not come back for this run. The numbers above are unaffected.
                    </Typography>
                  )}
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

import { useEffect, useState, type FormEvent } from 'react'
import { Link as RouterLink } from 'react-router-dom'
import { Alert, Box, Button, Skeleton, Stack, Table, TableBody, TableCell, TableHead, TableRow, TextField, Typography } from '@mui/material'
import CalendarTodayRoundedIcon from '@mui/icons-material/CalendarTodayRounded'
import OpenInNewRoundedIcon from '@mui/icons-material/OpenInNewRounded'
import HelpOutlineRoundedIcon from '@mui/icons-material/HelpOutlineRounded'
import { useApp, useSiteRating } from '../AppLayout'
import Chart, { Donut, Legend, type Line } from '../components/Chart'
import { EngineLogo, EngineName } from '../components/EngineLogo'
import {
  BrandMark, BrandRow, Card, CardHead, FilterChip, IconButtonSquare, MetricCell, MetricTabs, OpenIcon,
  RankBadge, Tag, VerdictLine, tabular,
} from '../components/ui'
import { ApiError, band, buckets, buyerLine, categoryLabel, createRating, createSite, earnLine, engineShort, getTrend, sourceTypeLabel, type Rating, type RatingRow, type TrendPoint } from '../api'
import { seriesColor, useTokens, type Tone } from '../theme'
import { citedQueries, losses, wins } from '../overview'
import { ResultStats, ScoreHeader, bandTone } from '../components/ResultView'
import LiveRun, { useRatingPoll } from '../components/LiveRun'

const sourceTone: Record<string, Tone> = {
  review_site: 'orange', listicle: 'orange', news: 'orange', forum: 'blue', competitor: 'violet', docs: 'green', directory: 'grey', other: 'grey',
}
const categoryTone: Record<string, Tone> = { technical: 'grey', entity: 'grey', content: 'orange', presence: 'blue', accuracy: 'red' }

// What a bucket holds, counted from the fix list. Earn is counted from the
// opportunities instead (earnLine): the fix list is capped at eight and the
// Earn section shows every page.
const fixCount = (n: number) => (n ? `${n} ${n === 1 ? 'fix' : 'fixes'}` : null)

const when = (iso?: string) =>
  iso ? new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'short', year: 'numeric' }) : ''

// Claiming attaches the free rating to the account and seeds queries and
// competitors from it. The server checks the email matches; the button only
// appears when it already told us the rating is on offer.
function ClaimCard({ slug, domain, onClaimed }: { slug: string; domain: string; onClaimed: () => Promise<void> }) {
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<string | null>(null)
  async function claim() {
    setBusy(true)
    setErr(null)
    try {
      await createSite({ slug })
      await onClaimed()
    } catch (x) {
      setErr(x instanceof ApiError ? x.message : 'Could not claim the rating. Try again.')
      setBusy(false)
    }
  }
  return (
    <Card sx={{ p: 3, maxWidth: 560 }}>
      <Typography variant="h3" component="h1">Your rating for {domain} is ready</Typography>
      <Typography color="text.secondary" sx={{ mt: 1 }}>
        Attach it to this account to see the score, the competitors that beat you, the sources engines read, and the fixes.
        We copy its queries and competitors in so tracking starts from work already done.
      </Typography>
      {err && <Alert severity="error" sx={{ mt: 2 }}>{err}</Alert>}
      <Stack direction="row" sx={{ gap: 1, mt: 2.5 }}>
        <Button variant="contained" onClick={claim} disabled={busy}>{busy ? 'Attaching' : `Use ${domain}`}</Button>
        <Button component={RouterLink} to={`/r/${slug}`} variant="outlined">See the public page</Button>
      </Stack>
    </Card>
  )
}

// Rating starts here, with the account's email, so nobody has to leave the
// app to get their first scores. A fixed domain (a site with no history yet)
// needs only the button.
function StartCard({ email, domain, onStarted }: { email: string; domain?: string; onStarted: (slug: string) => void }) {
  const [value, setValue] = useState(domain ?? '')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<{ msg: string; field?: string } | null>(null)
  async function submit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setErr(null)
    try {
      const { slug } = await createRating(value, email)
      onStarted(slug)
    } catch (x) {
      setErr(x instanceof ApiError ? { msg: x.message, field: x.field } : { msg: 'Network error, please try again.' })
      setBusy(false)
    }
  }
  return (
    <Card sx={{ p: 3, maxWidth: 560 }}>
      <Typography variant="h3" component="h1">{domain ? `Rate ${domain}` : 'Which site should we track?'}</Typography>
      <Typography color="text.secondary" sx={{ mt: 1 }}>
        We read the site, ask five engines the questions your buyers ask, and score the answers. About two minutes, and you watch it happen.
        The finished rating becomes this account's site.
      </Typography>
      <Stack component="form" onSubmit={submit} direction={{ xs: 'column', sm: 'row' }} sx={{ gap: 1, mt: 2.5 }}>
        {!domain && (
          <TextField
            placeholder="yourcompany.com" value={value} onChange={(e) => setValue(e.target.value)}
            required autoFocus slotProps={{ htmlInput: { maxLength: 253, 'aria-label': 'Your website' } }}
            error={err?.field === 'domain'} helperText={err?.field === 'domain' ? err.msg : ' '}
          />
        )}
        <Button type="submit" variant="contained" size="large" disabled={busy} sx={{ flex: 'none', alignSelf: { xs: 'stretch', sm: 'flex-start' } }}>
          {busy ? 'Starting' : 'Rate my site'}
        </Button>
      </Stack>
      {err && !err.field && <Alert severity="error" sx={{ mt: 1 }}>{err.msg}</Alert>}
      <Typography variant="body2" color="text.disabled" sx={{ mt: domain ? 1.5 : 0 }}>Runs as {email}. One rating per domain a month.</Typography>
    </Card>
  )
}

// The score counts up before the dashboard appears; the site attaches in the
// background so opening the dashboard is one click with nothing to wait for.
function Reveal({ row, slug }: { row: RatingRow; slug: string }) {
  const { reload } = useApp()
  const [claimed, setClaimed] = useState(false)
  const [err, setErr] = useState<string | null>(null)
  useEffect(() => {
    let cancelled = false
    createSite({ slug })
      .then(() => { if (!cancelled) setClaimed(true) })
      .catch((x) => {
        if (cancelled) return
        // Already attached (a second mount, or an earlier click) is not a failure.
        if (x instanceof ApiError && x.status === 409) setClaimed(true)
        else setErr(x instanceof ApiError ? x.message : 'Could not attach the rating to this account.')
      })
    return () => { cancelled = true }
  }, [slug])
  const r = row.rating!
  return (
    <Stack sx={{ gap: 2, maxWidth: 880 }}>
      <Card sx={{ p: 3 }}>
        <ScoreHeader r={r} />
        <Box sx={{ mt: 3, pt: 2.5, borderTop: 1, borderColor: 'divider' }}><ResultStats r={r} /></Box>
      </Card>
      {err ? (
        <Alert severity="error" action={<Button component={RouterLink} to={`/r/${slug}`} size="small">See the public page</Button>}>{err}</Alert>
      ) : (
        <Stack direction="row" sx={{ gap: 1, flexWrap: 'wrap' }}>
          <Button variant="contained" size="large" onClick={reload} disabled={!claimed}>{claimed ? 'Open your dashboard' : 'Attaching to your account'}</Button>
          <Button component={RouterLink} to={`/r/${slug}`} variant="outlined" size="large">Public page</Button>
        </Stack>
      )}
    </Stack>
  )
}

function LiveRating({ slug, onReset }: { slug: string; onReset: () => void }) {
  const { row, err } = useRatingPoll(slug)
  if (err && !row) return <Alert severity="error">{err}</Alert>
  if (!row) return <Skeleton variant="rounded" height={320} />
  if (row.status === 'pending') return <Box sx={{ maxWidth: 960 }}><LiveRun row={row} /></Box>
  if (row.status === 'failed' || !row.rating) {
    return (
      <Card sx={{ p: 3, maxWidth: 560 }}>
        <Typography variant="h3" component="h1">We could not rate {row.domain}</Typography>
        <Typography color="text.secondary" sx={{ mt: 1 }}>
          The crawl or the engines failed on three attempts. Check the site is reachable from the public internet, then try again or try another domain.
        </Typography>
        <Button variant="contained" onClick={onReset} sx={{ mt: 2.5 }}>Try another domain</Button>
      </Card>
    )
  }
  return <Reveal row={row} slug={slug} />
}

export default function Overview() {
  const { me, reload } = useApp()
  const { row, full, missing, err } = useSiteRating()
  const [live, setLive] = useState<string | null>(null)

  if (!me.site) {
    if (live) return <LiveRating slug={live} onReset={() => setLive(null)} />
    if (me.claimable?.status === 'pending') return <LiveRating slug={me.claimable.slug} onReset={reload} />
    if (me.claimable) return <ClaimCard slug={me.claimable.slug} domain={me.claimable.domain} onClaimed={reload} />
    return <StartCard email={me.user.email} onStarted={setLive} />
  }
  if (missing) {
    if (live) return <LiveRating slug={live} onReset={() => setLive(null)} />
    return <StartCard email={me.user.email} domain={me.site.domain} onStarted={setLive} />
  }
  if (err) return <Alert severity="error">{err}</Alert>
  if (!row) return <Skeleton variant="rounded" height={520} />
  if (row.status !== 'done' || !row.rating) return <Box sx={{ maxWidth: 960 }}><LiveRun row={row} /></Box>
  return <Dashboard r={row.rating} full={full} weekly={row.kind !== 'free'} ranAt={row.created_at} />
}

const shortDate = (iso: string) => new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'short' })

// The trend needs two points to be a line. Until then the card shows this
// run's per-engine bars and says so.
// A model change breaks the trend line the way a core update breaks a rank
// tracker. Every run where an engine's model differs from the run before,
// so the reader knows which moves are the model's and which are theirs.
function modelChanges(points: TrendPoint[]): string[] {
  const out: string[] = []
  for (let i = 1; i < points.length; i++) {
    const was = points[i - 1].models, now = points[i].models
    if (!was || !now) continue
    for (const e of Object.keys(now)) {
      if (was[e] && was[e] !== now[e]) out.push(`${shortDate(points[i].at)}: ${engineShort[e] ?? e} moved from ${was[e]} to ${now[e]}`)
    }
  }
  return out
}

function trendLines(points: TrendPoint[]): { lines: Line[]; labels: string[] } {
  const engines = [...new Set(points.flatMap((p) => Object.keys(p.engines)))]
  const lines: Line[] = [
    { name: 'Overall', index: 0, own: true, values: points.map((p) => p.score) },
    ...engines.map((e, i) => ({ name: engineShort[e] ?? e, index: i + 1, values: points.map((p) => p.engines[e] ?? null) })),
  ]
  return { lines, labels: points.map((p) => shortDate(p.at)) }
}

// The facts beside the score. Being recommended and being the source are
// different things: an answer can name you without reading your site, or
// cite your pricing page under a rival's recommendation. Older ratings have
// no split, and say nothing rather than a zero.
function Counts({ r }: { r: Rating }) {
  const o = r.Overall
  if (o.Cited == null || o.Attempted === 0) return null
  const named = r.Results.filter((x) => !x.Missing && x.Named).length
  const citedOnly = r.Results.filter((x) => !x.Missing && x.Cited && !x.Named).length
  return (
    <Typography variant="body2" color="text.secondary" sx={{ mt: -0.5 }}>
      Named in {named} of {o.Attempted} answers. Cited as a source in {o.Cited}.
      {citedOnly > 0 && ` In ${citedOnly}, your page was cited under someone else's recommendation.`}
      {o.Searched != null && o.Searched < o.Attempted && ` ${o.Attempted - o.Searched} answered from memory without reading the web.`}
    </Typography>
  )
}

function Dashboard({ r, full, weekly, ranAt }: { r: Rating; full: string; weekly: boolean; ranAt?: string }) {
  const t = useTokens()
  const [metric, setMetric] = useState<'score' | 'visibility'>('score')
  const [trend, setTrend] = useState<TrendPoint[]>([])
  useEffect(() => {
    let cancelled = false
    getTrend().then((x) => { if (!cancelled) setTrend(x.runs) }).catch(() => {})
    return () => { cancelled = true }
  }, [])
  const hasTrend = trend.length >= 2
  const b = band(r.Overall.Score)
  const engines = r.PerEngine.filter((e) => e.Attempted > 0)
  const guess = buyerLine(r.Profile)

  const sov = [...(r.ShareOfVoice ?? [])].sort((a, c) => c.Total - a.Total)
  const sovTotal = sov.reduce((a, x) => a + x.Total, 0) || 1
  const ownRank = sov.findIndex((x) => x.Own) + 1

  const sources = r.Sources ?? []
  const byType = new Map<string, number>()
  for (const s of sources) byType.set(s.Own ? 'yours' : s.Type || 'other', (byType.get(s.Own ? 'yours' : s.Type || 'other') ?? 0) + s.Count)
  const typeTotal = [...byType.values()].reduce((a, v) => a + v, 0) || 1
  const types = [...byType.entries()].sort((a, c) => c[1] - a[1]).map(([type, n]) => ({
    type, n, pct: Math.round((100 * n) / typeTotal),
    label: type === 'yours' ? 'Yours' : sourceTypeLabel[type] ?? type,
    tone: (type === 'yours' ? 'green' : sourceTone[type] ?? 'grey') as Tone,
  }))
  const ownCites = sources.filter((s) => s.Own).reduce((a, s) => a + s.Count, 0)

  // The top fix in full, then what is waiting in the other buckets, counted
  // from the same list (spec/22 §2).
  // A rating stored before spec 22 has no buckets to summarise, so it keeps
  // the three cards it showed before.
  const allFixes = r.Fixes ?? []
  const fixes = allFixes.slice(0, allFixes.some((f) => f.Bucket) ? 1 : 3)
  const top = allFixes[0]

  // Where you win, where you lose, and which questions read your site
  // (spec/23 §3.4, §3.5), from this run's results.
  const won = wins(r.Results)
  const lost = losses(r.Results)
  const cited = citedQueries(r.Results)
  const namedTotal = r.Results.filter((x) => !x.Missing && (x.Named ?? x.Mentioned)).length
  const others = buckets
    .filter((b) => b !== allFixes[0]?.Bucket)
    .map((b) => ({
      b,
      line: b === 'earn' ? earnLine(r.Opportunities?.length ?? 0) : fixCount(allFixes.filter((f) => f.Bucket === b).length),
    }))
    .filter(({ line }) => line)

  return (
    <Stack sx={{ gap: 1 }}>
      <Stack direction="row" sx={{ alignItems: 'center', justifyContent: 'space-between', gap: 1.5, minHeight: 44, flexWrap: 'wrap' }}>
        <Stack direction="row" sx={{ gap: 1, flexWrap: 'wrap' }}>
          <FilterChip icon={<BrandMark name={r.Domain} index={0} size={16} />}>{r.Domain}</FilterChip>
          <FilterChip icon={<CalendarTodayRoundedIcon sx={{ fontSize: 15, color: 'text.secondary' }} />}>
            {weekly ? 'Latest run' : 'First rating'} · {when(ranAt)}
          </FilterChip>
          <FilterChip icon={
            <Stack direction="row" sx={{ '& > *': { mr: '-3px' } }}>
              {engines.map((e) => <EngineLogo key={e.Engine} engine={e.Engine} size={15} />)}
            </Stack>
          }>
            {engines.length} engines
          </FilterChip>
        </Stack>
        <Stack direction="row" sx={{ gap: 1, alignItems: 'center' }}>
          <IconButtonSquare label="How the score works" href="/#how"><HelpOutlineRoundedIcon /></IconButtonSquare>
          <Button component={RouterLink} to={full} variant="outlined" size="small" startIcon={<OpenInNewRoundedIcon />}>Full report</Button>
        </Stack>
      </Stack>

      <VerdictLine
        prefix="Overview"
        ranks={
          <>
            <RankBadge label="Score" rank={r.Overall.Score} of={100} />
            {ownRank > 0 && <RankBadge label="Share of voice" rank={ownRank} of={sov.length} />}
            <Tag tone={bandTone[b.color]}>{b.label}</Tag>
          </>
        }
      >
        {r.Headline || `Named in ${r.Overall.Mentioned} of ${r.Overall.Attempted} answers across ${engines.length} engines.`}
      </VerdictLine>
      <Counts r={r} />
      {guess && <Typography variant="body2" color="text.secondary" sx={{ mt: -0.5 }}>{guess}</Typography>}
      {top && (
        <Typography variant="body2" sx={{ mt: -0.5 }}>
          <Box component="span" sx={{ fontWeight: 600 }}>Do first:</Box>{' '}
          <Box component={RouterLink} to={`${full}#fixes`} sx={{ color: 'inherit' }}>{top.Title}</Box>
          {top.EstGain > 0 && <Box component="span" sx={{ color: 'success.main', fontWeight: 600, ml: 0.75, ...tabular }}>+{top.EstGain} pts</Box>}
        </Typography>
      )}

      <Box sx={{ display: 'grid', gridTemplateColumns: { xs: 'minmax(0, 1fr)', lg: 'repeat(12, minmax(0, 1fr))' }, gap: 1.5 }}>
        <Card sx={{ gridColumn: { lg: 'span 5' } }}>
          <CardHead title="Share of voice" sub="Answers that name each brand, across every engine" action={<IconButtonSquare label="Open in the full report" href={`${full}#competitors`}><OpenIcon /></IconButtonSquare>} />
          {sov.length ? (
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
                {sov.slice(0, 6).map((row, i) => (
                  <TableRow key={row.Brand} sx={row.Own ? { bgcolor: t.sunken } : undefined}>
                    <TableCell sx={{ color: 'text.disabled', ...tabular }}>{i + 1}</TableCell>
                    <TableCell sx={{ fontWeight: row.Own ? 600 : 400, maxWidth: 0 }}>
                      <BrandRow name={row.Brand} index={row.Own ? 0 : i + 1} suffix={row.Own ? <Tag tone="green">you</Tag> : undefined} />
                    </TableCell>
                    <TableCell align="right">
                      <MetricCell kind="dot" color={seriesColor(t.dark, row.Own ? 0 : i + 1)} value={row.Total} />
                    </TableCell>
                    <TableCell align="right" sx={tabular}>{Math.round((100 * row.Total) / sovTotal)}%</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          ) : (
            <Typography color="text.secondary">No brands were named in these answers.</Typography>
          )}
        </Card>

        <Card sx={{ gridColumn: { lg: 'span 7' } }}>
          <CardHead title="Where you win, where you lose" sub="Your questions, ranked. Ten each at most" action={<IconButtonSquare label="Every question, in the full report" href={`${full}#lose`}><OpenIcon /></IconButtonSquare>} />
          <Box sx={{ display: 'grid', gridTemplateColumns: { xs: 'minmax(0, 1fr)', md: 'repeat(2, minmax(0, 1fr))' }, gap: 2 }}>
            <Stack sx={{ gap: 0.75, minWidth: 0 }}>
              <Typography variant="overline" color="success.main">Win</Typography>
              {won.length ? won.map((w) => (
                <Stack key={w.query} direction="row" sx={{ gap: 1, alignItems: 'baseline', justifyContent: 'space-between' }}>
                  <Typography variant="body2" sx={{ minWidth: 0 }}>{w.query}</Typography>
                  <Typography variant="body2" color="text.secondary" sx={{ flex: 'none', ...tabular }}>
                    {w.named} of {w.attempted}{w.position > 0 && ` · #${w.position}`}
                  </Typography>
                </Stack>
              )) : <Typography variant="body2" color="text.secondary">Named on none. Start with the fixes below.</Typography>}
            </Stack>
            <Stack sx={{ gap: 0.75, minWidth: 0 }}>
              <Typography variant="overline" color="error.main">Lose</Typography>
              {lost.length ? lost.map((l) => (
                <Stack key={l.query} sx={{ minWidth: 0 }}>
                  <Typography variant="body2">{l.query}</Typography>
                  <Typography variant="caption" color="text.secondary">
                    {l.rivals.length ? `${l.rivals.slice(0, 2).join(', ')}${l.rivals.length > 2 ? ` and ${l.rivals.length - 2} more` : ''} took it` : 'Nobody was named here'}
                  </Typography>
                </Stack>
              )) : <Typography variant="body2" color="text.secondary">Named on every question.</Typography>}
            </Stack>
          </Box>
        </Card>

        <Card sx={{ gridColumn: { lg: 'span 5' } }}>
          <CardHead title="Questions that cite you" sub="Answers where an engine read your site and said so" />
          {cited.length ? (
            <Stack sx={{ gap: 1 }}>
              {cited.map((c) => (
                <Stack key={c.query} sx={{ minWidth: 0 }}>
                  <Stack direction="row" sx={{ gap: 1, alignItems: 'baseline', justifyContent: 'space-between' }}>
                    <Typography variant="body2" sx={{ minWidth: 0 }}>{c.query}</Typography>
                    <Stack direction="row" sx={{ flex: 'none', '& > *': { mr: '-3px' } }}>
                      {c.engines.map((e) => <EngineLogo key={e} engine={e} size={15} />)}
                    </Stack>
                  </Stack>
                  {c.url && <Typography variant="caption" color="text.secondary" noWrap>{c.url.replace(/^https?:\/\//, '')}</Typography>}
                </Stack>
              ))}
            </Stack>
          ) : (
            <Typography color="text.secondary">
              Engines named you {namedTotal} {namedTotal === 1 ? 'time' : 'times'} and read your site 0 times.
            </Typography>
          )}
        </Card>

        <Card sx={{ gridColumn: { lg: 'span 7' }, p: 2.5 }}>
          {hasTrend ? (() => {
            const { lines, labels } = trendLines(trend)
            return (
              <>
                <CardHead title="Score over time" sub={`${trend.length} runs, overall and by engine`} />
                <Chart lines={lines} labels={labels} />
                <Legend lines={lines} />
                {modelChanges(trend).map((line) => (
                  <Typography key={line} variant="caption" color="text.secondary" component="p" sx={{ mt: 0.5 }}>
                    Model changed {line}. Compare runs on either side with care.
                  </Typography>
                ))}
              </>
            )
          })() : (<>
          <CardHead
            tabs={<MetricTabs value={metric} onChange={setMetric} options={[{ value: 'score', label: 'Score' }, { value: 'visibility', label: 'Visibility' }]} />}
            action={<Typography variant="caption" color="text.secondary">By engine, this run</Typography>}
          />
          <Stack sx={{ gap: 1.5, py: 1 }}>
            {engines.map((e) => {
              const v = metric === 'score' ? e.Score : Math.round((100 * e.Mentioned) / e.Attempted)
              return (
                <Stack key={e.Engine} direction="row" sx={{ alignItems: 'center', gap: 1.5 }}>
                  <Box sx={{ width: 150, flex: 'none', fontSize: 13, fontWeight: 600 }}><EngineName engine={e.Engine} size={16} /></Box>
                  <Box sx={{ flex: 1, height: 12, bgcolor: t.sunken, borderRadius: 0.5, overflow: 'hidden' }}>
                    <Box sx={{ width: `${v}%`, height: 1, bgcolor: `${band(e.Score).color}.main`, borderRadius: 0.5, transition: 'width 500ms' }} />
                  </Box>
                  <Typography variant="body2" sx={{ width: 56, textAlign: 'right', fontWeight: 600, ...tabular }}>
                    {metric === 'score' ? v : `${e.Mentioned}/${e.Attempted}`}
                  </Typography>
                </Stack>
              )
            })}
          </Stack>
          <Typography variant="body2" color="text.secondary" sx={{ mt: 1.5 }}>
            A trend line appears once there is a second run to compare against.
          </Typography>
          </>)}
        </Card>

        <Card sx={{ gridColumn: { lg: 'span 7' } }}>
          <CardHead title="Where engines get their answers" sub="Every site cited, most cited first" action={<IconButtonSquare label="Open in the full report" href={`${full}#sources`}><OpenIcon /></IconButtonSquare>} />
          {sources.length ? (
            <Table size="small">
              <TableHead>
                <TableRow>
                  <TableCell sx={{ width: 28 }}>#</TableCell>
                  <TableCell sx={{ width: '100%' }}>Domain</TableCell>
                  <TableCell>Type</TableCell>
                  <TableCell align="right">Cited</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {sources.slice(0, 6).map((s, i) => (
                  <TableRow key={s.Host} sx={s.Own ? { bgcolor: t.sunken } : undefined}>
                    <TableCell sx={{ color: 'text.disabled', ...tabular }}>{i + 1}</TableCell>
                    <TableCell sx={{ fontWeight: s.Own ? 600 : 400, maxWidth: 0 }}><BrandRow name={s.Host} index={s.Own ? 0 : i + 3} /></TableCell>
                    <TableCell><Tag tone={s.Own ? 'green' : sourceTone[s.Type] ?? 'grey'}>{s.Own ? 'Yours' : (sourceTypeLabel[s.Type] ?? s.Type) || 'Other'}</Tag></TableCell>
                    <TableCell align="right" sx={tabular}>{s.Count}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          ) : (
            <Typography color="text.secondary">No sources were cited.</Typography>
          )}
        </Card>

        <Card sx={{ gridColumn: { lg: 'span 5' } }}>
          <CardHead title="Sources by type" sub="What kind of page engines read about your category" />
          {types.length ? (
            <Stack direction="row" sx={{ alignItems: 'center', gap: 2.5, mt: 1 }}>
              <Donut
                parts={types.map((x) => ({ label: x.label, value: x.n, color: t.tag[x.tone][1] }))}
                centre={`${Math.round((100 * ownCites) / typeTotal)}%`}
                note="cite you"
                size={140}
              />
              <Stack sx={{ gap: 1, flex: 1, minWidth: 0 }}>
                {types.map((x) => (
                  <Stack key={x.type} direction="row" sx={{ alignItems: 'center', justifyContent: 'space-between', gap: 1 }}>
                    <Stack direction="row" sx={{ alignItems: 'center', gap: 1, minWidth: 0 }}>
                      <Box sx={{ width: 8, height: 8, borderRadius: 0.5, bgcolor: t.tag[x.tone][1], flex: 'none' }} />
                      <Typography variant="body2" noWrap>{x.label}</Typography>
                    </Stack>
                    <Typography variant="body2" sx={{ fontWeight: 600, ...tabular }}>{x.pct}%</Typography>
                  </Stack>
                ))}
              </Stack>
            </Stack>
          ) : (
            <Typography color="text.secondary">No sources were cited.</Typography>
          )}
        </Card>

        <Card sx={{ gridColumn: { lg: 'span 12' } }}>
          <CardHead
            title="What do I change"
            sub="The fix to do first, then what is waiting in the other kinds of work"
            action={<Button component={RouterLink} to={`${full}#fixes`} size="small" variant="text">All fixes and paste-ready code</Button>}
          />
          {fixes.length ? (
            <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', md: `repeat(${fixes.length}, minmax(0, 1fr))` }, gap: 1.5 }}>
              {fixes.map((f) => (
                <Stack key={f.ID} sx={{ gap: 1, p: 1.75, border: 1, borderColor: 'divider', borderRadius: '6px' }}>
                  <Stack direction="row" sx={{ alignItems: 'center', justifyContent: 'space-between', gap: 1 }}>
                    <Tag tone={categoryTone[f.Category] ?? 'grey'}>{categoryLabel[f.Category] ?? f.Category}</Tag>
                    <Typography variant="body2" sx={{ fontWeight: 600, color: 'success.main', ...tabular }}>+{f.EstGain || 0} pts</Typography>
                  </Stack>
                  <Typography sx={{ fontWeight: 600, lineHeight: 1.35 }}>{f.Title}</Typography>
                  {f.Queries?.length ? (
                    <Typography variant="body2" color="text.secondary">
                      Affects {f.Queries.length} {f.Queries.length === 1 ? 'query' : 'queries'}. Detail and code are in the full report.
                    </Typography>
                  ) : null}
                </Stack>
              ))}
            </Box>
          ) : (
            <Typography color="text.secondary">Nothing obvious to fix. Track it weekly to keep it that way.</Typography>
          )}
          {others.length ? (
            <Stack sx={{ gap: 0.5, mt: 1.5 }}>
              {others.map(({ b, line }) => (
                <Typography key={b} variant="body2" color="text.secondary">
                  <Box component="span" sx={{ fontWeight: 600, color: 'text.primary' }}>{b}</Box>
                  {': '}{line}
                </Typography>
              ))}
            </Stack>
          ) : null}
        </Card>
      </Box>
    </Stack>
  )
}

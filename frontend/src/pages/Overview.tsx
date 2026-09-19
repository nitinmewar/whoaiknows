import { useEffect, useState, type FormEvent } from 'react'
import { Link as RouterLink } from 'react-router-dom'
import { Alert, Box, Button, Link, Skeleton, Stack, TextField, Typography } from '@mui/material'
import CalendarTodayRoundedIcon from '@mui/icons-material/CalendarTodayRounded'
import OpenInNewRoundedIcon from '@mui/icons-material/OpenInNewRounded'
import HelpOutlineRoundedIcon from '@mui/icons-material/HelpOutlineRounded'
import { useApp, useSiteRating } from '../AppLayout'
import Chart, { Donut, Legend, type Line } from '../components/Chart'
import { EngineLogo, EngineName } from '../components/EngineLogo'
import {
  BarRows, BrandRow, Card, CardHead, Figure, FilterChip, Group, IconButtonSquare, InsetStats, MetricTabs,
  OpenIcon, PageHead, Tag, tabular,
} from '../components/ui'
import { ApiError, band, bucketLabel, buckets, buyerLine, categoryLabel, createRating, createSite, earnLine, engineShort, getTrend, sourceTypeLabel, type Rating, type RatingRow, type TrendPoint } from '../api'
import { rankColor, useTokens } from '../theme'
import { citedQueries, losses, wins } from '../overview'
import { Gain, ResultStats, ScoreHeader, bandTone } from '../components/ResultView'
import LiveRun, { useRatingPoll } from '../components/LiveRun'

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

// The facts the headline and the stat row do not already carry. "Named in 12
// of 18 answers" was printed twice on this page — once as the headline and
// again in the sentence directly under it — so the count now lives in the
// stat row only, and this line keeps the two things nothing else says: whose
// recommendation your page was cited under, and how many answers never read
// the web at all. Neither true, and it renders nothing.
function Counts({ r }: { r: Rating }) {
  const o = r.Overall
  if (o.Cited == null || o.Attempted === 0) return null
  const citedOnly = r.Results.filter((x) => !x.Missing && x.Cited && !x.Named).length
  const fromMemory = o.Searched != null && o.Searched < o.Attempted ? o.Attempted - o.Searched : 0
  if (!citedOnly && !fromMemory) return null
  return (
    <Typography variant="body2" color="text.secondary" sx={{ mt: 2 }}>
      {citedOnly > 0 && `In ${citedOnly} ${citedOnly === 1 ? 'answer' : 'answers'}, your page was cited under someone else's recommendation.`}
      {citedOnly > 0 && fromMemory > 0 && ' '}
      {fromMemory > 0 && `${fromMemory} answered from memory without reading the web.`}
    </Typography>
  )
}

function Dashboard({ r, full, weekly, ranAt }: { r: Rating; full: string; weekly: boolean; ranAt?: string }) {
  const t = useTokens()
  const [metric, setMetric] = useState<'score' | 'visibility'>('score')
  const [srcView, setSrcView] = useState<'sites' | 'types'>('sites')
  const [trend, setTrend] = useState<TrendPoint[]>([])
  // Which engine the reader has asked to see against Overall. Null is the
  // default and the honest one: Overall alone, with the engines as context.
  const [focus, setFocus] = useState<string | null>(null)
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
    own: type === 'yours',
  }))
  const ownCites = sources.filter((s) => s.Own).reduce((a, s) => a + s.Count, 0)

  // The top fix in full, then what is waiting in the other buckets, counted
  // from the same list (spec/22 §2).
  // A rating stored before spec 22 has no buckets to summarise, so it keeps
  // the three cards it showed before.
  //
  // `top` is named in the band as "Do first" (spec/23), so the list below
  // starts AFTER it — printing the same fix, with the same gain, twice on one
  // page is the duplication rule again, just with a card between the copies.
  const allFixes = r.Fixes ?? []
  const top = allFixes[0]
  const fixes = allFixes.slice(1, allFixes.some((f) => f.Bucket) ? 1 : 3)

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

  const named = r.Results.filter((x) => !x.Missing && x.Named).length
  // The fallback headline sits directly above a stat row whose first cell is
  // "Named in 12 of 18", so it must not be "Named in 12 of 18 answers" — that
  // is the same fact twice, adjacent, which is the whole of the finding. The
  // row counts ANSWERS; this counts ENGINES, which is a different axis and
  // the one thing the row does not carry.
  const naming = engines.filter((e) => e.Mentioned > 0).length
  const fallbackHeadline = naming
    ? `${naming} of ${engines.length} ${naming === 1 ? 'engine names' : 'engines name'} ${r.Domain} at least once.`
    : `No engine named ${r.Domain} in this run.`

  // Ranked lists are measured against the leader, not against the total: with
  // six brands sharing a hundred points every bar against 100 is a sliver.
  const sovMax = Math.max(1, ...sov.map((x) => x.Total))
  const srcMax = Math.max(1, ...sources.map((x) => x.Count))
  const rank = (i: number) => (
    <Box component="span" sx={{ color: 'text.disabled', width: 16, flex: 'none', textAlign: 'right', ...tabular }}>{i + 1}</Box>
  )

  return (
    <Stack sx={{ gap: 2.5 }}>
      {/* The page's own header band. It used to be three chips of identical
          weight, the first of which repeated the domain that is now the first
          thing in the rail. */}
      <PageHead
        title="Overview"
        action={
          <>
            <FilterChip icon={<CalendarTodayRoundedIcon sx={{ fontSize: 15, color: 'text.secondary' }} />}>
              {weekly ? 'Latest run' : 'First rating'} · {when(ranAt)}
            </FilterChip>
            <FilterChip icon={
              // The last mark keeps its own edge: a negative margin on every
              // child reports as 3px of overflow on the chip forever.
              <Stack direction="row" sx={{ '& > *:not(:last-of-type)': { mr: '-3px' } }}>
                {engines.map((e) => <EngineLogo key={e.Engine} engine={e.Engine} size={15} />)}
              </Stack>
            }>
              {engines.length} engines
            </FilterChip>
            <IconButtonSquare label="How the score works" href="/#how"><HelpOutlineRoundedIcon /></IconButtonSquare>
            <Button component={RouterLink} to={full} variant="outlined" size="small" startIcon={<OpenInNewRoundedIcon />}>Full report</Button>
          </>
        }
      />

      {/* One hero, not a seventh equal card. The score, the sentence that
          qualifies it, the line it moves along and the three counts behind it
          are ONE reading, so they are one container — with the chart bled to
          both edges of it, which is the only full-bleed thing on the page and
          therefore the page's single visual moment. */}
      <Card sx={{ p: 0, overflow: 'hidden' }}>
        <Box sx={{
          p: 2.5, borderBottom: 1, borderColor: 'divider',
          display: 'grid', gridTemplateColumns: { xs: 'minmax(0, 1fr)', md: 'auto minmax(0, 1fr)' },
          gap: { xs: 2.5, md: 5 }, alignItems: 'start',
        }}>
          <Box sx={{ minWidth: 0 }}>
            <Figure label="Score" value={r.Overall.Score} unit="/100" size={64} />
            <Box sx={{ mt: 1.5 }}><Tag tone={bandTone[b.color]}>{b.label}</Tag></Box>
          </Box>
          <Box sx={{ minWidth: 0 }}>
            <Typography component="h2" sx={{ fontSize: { xs: 17, md: 20 }, lineHeight: 1.4, maxWidth: '46ch' }}>
              {r.Headline || fallbackHeadline}
            </Typography>
            <Counts r={r} />
            {/* Who the run thinks your buyer is (spec/24). It qualifies every
                number above it, so it sits with them rather than floating
                above the grid as its own orphan line. */}
            {guess && <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>{guess}</Typography>}
            {/* "Know, then act" (spec/23) finishes in the band: the one fix to
                start with, named where the score is. */}
            {top && (
              <Stack direction="row" sx={{ alignItems: 'baseline', gap: 1.25, mt: 2, flexWrap: 'wrap' }}>
                <Typography variant="overline" component="span" color="text.secondary" sx={{ flex: 'none' }}>Do first</Typography>
                <Link component={RouterLink} to={`${full}#fixes`} sx={{ fontSize: 15, minWidth: 0 }}>{top.Title}</Link>
                {top.EstGain > 0 && <Gain points={top.EstGain} />}
              </Stack>
            )}
          </Box>
        </Box>

        <Box sx={{ pt: 2.5 }}>
          {hasTrend ? (() => {
            const { lines, labels } = trendLines(trend)
            return (
              <>
                <Stack direction="row" sx={{ alignItems: 'baseline', justifyContent: 'space-between', gap: 1.5, flexWrap: 'wrap', mb: 1, px: 2.5 }}>
                  <Typography variant="h4" component="h2">Score over time</Typography>
                  <Typography variant="caption" color="text.secondary">{trend.length} runs. Overall leads; pick an engine to read it against.</Typography>
                </Stack>
                {/* Edge to edge — the band pads its own text and leaves the
                    plot unpadded, rather than the plot undoing a padding it
                    would then be wider than. */}
                <Chart lines={lines} labels={labels} focus={focus} />
                <Box sx={{ px: 2.5 }}>
                  <Legend lines={lines} focus={focus} onFocus={setFocus} />
                  {modelChanges(trend).map((line) => (
                    <Typography key={line} variant="caption" color="text.secondary" component="p" sx={{ mt: 0.5 }}>
                      Model changed {line}. Compare runs on either side with care.
                    </Typography>
                  ))}
                </Box>
              </>
            )
          })() : (
            <Box sx={{ px: 2.5 }}>
              <Stack direction="row" sx={{ alignItems: 'center', justifyContent: 'space-between', gap: 1.5, flexWrap: 'wrap', mb: 1.5 }}>
                <MetricTabs value={metric} onChange={setMetric} options={[{ value: 'score', label: 'Score' }, { value: 'visibility', label: 'Visibility' }]} />
                <Typography variant="caption" color="text.secondary">By engine, this run</Typography>
              </Stack>
              <BarRows
                label="By engine, this run"
                rows={engines.map((e) => {
                  const v = metric === 'score' ? e.Score : Math.round((100 * e.Mentioned) / e.Attempted)
                  return {
                    key: e.Engine,
                    pct: v,
                    label: <EngineName engine={e.Engine} size={16} />,
                    value: metric === 'score' ? v : `${e.Mentioned}/${e.Attempted}`,
                  }
                })}
              />
              <Typography variant="body2" color="text.secondary" sx={{ mt: 1.5 }}>
                A trend line appears once there is a second run to compare against.
              </Typography>
            </Box>
          )}
        </Box>

        {/* One group at the card's edges with hairlines between the cells,
            not three cards in a row. */}
        <Box sx={{ mt: 2.5 }}>
          <InsetStats pad={2.5} cols={3} bleed={false}>
          <Figure label="Named in" value={named} unit={`of ${r.Overall.Attempted}`} size={24} />
          <Figure label="Cited as a source" value={r.Overall.Cited ?? '–'} unit={r.Overall.Cited != null ? 'answers' : undefined} size={24} />
            <Figure label="Share of voice" value={ownRank > 0 ? ownRank : '–'} unit={ownRank > 0 ? `of ${sov.length}` : undefined} size={24} />
          </InsetStats>
        </Box>
      </Card>

      <Box sx={{ display: 'grid', gridTemplateColumns: { xs: 'minmax(0, 1fr)', lg: 'repeat(12, minmax(0, 1fr))' }, gap: 2 }}>
        {/* Bar-in-row: the row's background is the brand's share, so the shape
            of the market reads before a single number does. This was a
            four-column table with a rank column, a count and a percentage. */}
        <Card sx={{ gridColumn: { lg: 'span 6' } }}>
          <CardHead title="Share of voice" sub="Answers that name each brand, across every engine" action={<IconButtonSquare label="Open in the full report" href={`${full}#competitors`}><OpenIcon /></IconButtonSquare>} />
          {sov.length ? (
            <BarRows
              label="Share of voice"
              rows={sov.slice(0, 6).map((row, i) => ({
                key: row.Brand,
                pct: (100 * row.Total) / sovMax,
                own: row.Own,
                label: (
                  <Stack direction="row" sx={{ alignItems: 'center', gap: 1, minWidth: 0 }}>
                    {rank(i)}
                    <BrandRow name={row.Brand} own={row.Own} bold={row.Own} suffix={row.Own ? <Tag tone="you">you</Tag> : undefined} />
                  </Stack>
                ),
                value: (
                  <>
                    <Box component="span" sx={{ color: 'text.secondary', mr: 1.25 }}>{row.Total}</Box>
                    {Math.round((100 * row.Total) / sovTotal)}%
                  </>
                ),
              }))}
            />
          ) : (
            <Typography color="text.secondary">No brands were named in these answers.</Typography>
          )}
        </Card>

        {/* Two breakdowns of one subject in one panel, tabbed in the head,
            rather than two cards of equal weight side by side. */}
        <Card sx={{ gridColumn: { lg: 'span 6' } }}>
          <CardHead
            title="Where engines get their answers"
            sub={srcView === 'sites' ? 'Every site cited, most cited first' : 'What kind of page engines read about your category'}
            action={
              <MetricTabs
                size="sm"
                value={srcView}
                onChange={setSrcView}
                options={[{ value: 'sites' as const, label: 'Sites' }, { value: 'types' as const, label: 'Types' }]}
              />
            }
          />
          {!sources.length ? (
            <Typography color="text.secondary">No sources were cited.</Typography>
          ) : srcView === 'sites' ? (
            <BarRows
              label="Sites cited"
              rows={sources.slice(0, 6).map((s, i) => ({
                key: s.Host,
                pct: (100 * s.Count) / srcMax,
                own: s.Own,
                label: (
                  <Stack direction="row" sx={{ alignItems: 'center', gap: 1, minWidth: 0 }}>
                    {rank(i)}
                    <BrandRow name={s.Host} own={s.Own} bold={s.Own} />
                    <Tag tone={s.Own ? 'you' : 'neutral'}>{s.Own ? 'Yours' : (sourceTypeLabel[s.Type] ?? s.Type) || 'Other'}</Tag>
                  </Stack>
                ),
                value: s.Count,
              }))}
            />
          ) : (
            <Stack direction="row" sx={{ alignItems: 'center', gap: 2.5, mt: 1 }}>
              <Donut
                parts={types.map((x, i) => ({ label: x.label, value: x.n, color: rankColor(t.dark, i, x.own) }))}
                centre={`${Math.round((100 * ownCites) / typeTotal)}%`}
                note="cite you"
                size={140}
              />
              <Stack sx={{ gap: 1, flex: 1, minWidth: 0 }}>
                {types.map((x, i) => (
                  <Stack key={x.type} direction="row" sx={{ alignItems: 'center', justifyContent: 'space-between', gap: 1 }}>
                    <Stack direction="row" sx={{ alignItems: 'center', gap: 1, minWidth: 0 }}>
                      <Box sx={{ width: 8, height: 8, borderRadius: '2px', bgcolor: rankColor(t.dark, i, x.own), flex: 'none' }} />
                      <Typography variant="body2" noWrap>{x.label}</Typography>
                    </Stack>
                    <Typography variant="body2" sx={{ fontWeight: 500, ...tabular }}>{x.pct}%</Typography>
                  </Stack>
                ))}
              </Stack>
            </Stack>
          )}
        </Card>

        {/* Two lists, so one container per side with hairline rows — not a
            card with two loose stacks in it. What each side shows is the
            datum: a win carries its count, a loss carries the rivals who
            took it. */}
        <Card sx={{ gridColumn: { lg: 'span 7' }, p: 2, overflow: 'hidden' }}>
          <CardHead
            title="Where you win, where you lose"
            sub="Your questions, ranked. Ten each at most"
            action={<IconButtonSquare label="Every question, in the full report" href={`${full}#lose`}><OpenIcon /></IconButtonSquare>}
          />
          <Box sx={{ mx: -2, mb: -2, display: 'grid', gridTemplateColumns: { xs: 'minmax(0, 1fr)', md: 'repeat(2, minmax(0, 1fr))' } }}>
              <Box sx={{ minWidth: 0, borderRight: { md: 1 }, borderColor: { md: 'divider' } }}>
                <Typography variant="overline" component="p" color="text.secondary" sx={{ px: 2, pb: 1 }}>Win</Typography>
                {won.length ? won.map((w) => (
                  <Stack key={w.query} direction="row" sx={{
                    alignItems: 'baseline', justifyContent: 'space-between', gap: 1.5,
                    px: 2, py: 1.25, borderTop: 1, borderColor: 'divider',
                  }}>
                    <Typography variant="body2" sx={{ minWidth: 0 }}>{w.query}</Typography>
                    <Typography variant="body2" color="text.secondary" sx={{ flex: 'none', whiteSpace: 'nowrap', ...tabular }}>
                      {w.named}/{w.attempted}{w.position > 0 && ` · #${w.position}`}
                    </Typography>
                  </Stack>
                )) : (
                  <Typography variant="body2" color="text.secondary" sx={{ px: 2, pb: 2, borderTop: 1, borderColor: 'divider', pt: 1.25 }}>
                    Named on none. Start with the fixes below.
                  </Typography>
                )}
              </Box>
              {/* Stacked on a phone the two lists run together, so the
                  second one takes the rule the column border gives it on a
                  wide screen. */}
              <Box sx={{ minWidth: 0, borderTop: { xs: 1, md: 0 }, borderColor: 'divider', pt: { xs: 1.5, md: 0 } }}>
                <Typography variant="overline" component="p" color="text.secondary" sx={{ px: 2, pb: 1 }}>Lose</Typography>
                {lost.length ? lost.map((l) => (
                  <Box key={l.query} sx={{ px: 2, py: 1.25, borderTop: 1, borderColor: 'divider', minWidth: 0 }}>
                    <Typography variant="body2">{l.query}</Typography>
                    <Typography variant="caption" color="text.secondary">
                      {l.rivals.length ? `${l.rivals.slice(0, 2).join(', ')}${l.rivals.length > 2 ? ` and ${l.rivals.length - 2} more` : ''} took it` : 'Nobody was named here'}
                    </Typography>
                  </Box>
                )) : (
                  <Typography variant="body2" color="text.secondary" sx={{ px: 2, pb: 2, borderTop: 1, borderColor: 'divider', pt: 1.25 }}>
                    Named on every question.
                  </Typography>
                )}
              </Box>
          </Box>
        </Card>

        {/* The engine marks keep their vendor colours here — that is the
            landing's own rule for a mark, and it is the fastest read of
            which engines did the citing. */}
        <Card sx={{ gridColumn: { lg: 'span 5' }, p: 2, overflow: 'hidden' }}>
          <CardHead title="Questions that cite you" sub="Answers where an engine read your site and said so" />
          <Box sx={{ mx: -2, mb: -2, '& > * + *': { borderTop: 1, borderColor: 'divider' } }}>
            {cited.length ? cited.map((c) => (
              <Box key={c.query} sx={{ px: 2, py: 1.5, minWidth: 0 }}>
                <Stack direction="row" sx={{ alignItems: 'baseline', justifyContent: 'space-between', gap: 1.5 }}>
                  <Typography variant="body2" sx={{ minWidth: 0 }}>{c.query}</Typography>
                  <Stack direction="row" sx={{ flex: 'none', '& > *:not(:last-of-type)': { mr: '-3px' } }}>
                    {c.engines.map((e) => <EngineLogo key={e} engine={e} size={15} />)}
                  </Stack>
                </Stack>
                {c.url && (
                  <Typography variant="caption" color="text.secondary" component="p" noWrap sx={{ mt: 0.25 }}>
                    {c.url.replace(/^https?:\/\//, '')}
                  </Typography>
                )}
              </Box>
            )) : (
              <Typography color="text.secondary" sx={{ p: 2 }}>
                Engines named you {namedTotal} {namedTotal === 1 ? 'time' : 'times'} and read your site 0 times.
              </Typography>
            )}
          </Box>
        </Card>

        {/* One container, hairline rows — never a card per fix. The points
            column runs down the left so the gains can be read without
            reading a word, which is the same anatomy the Fixes page uses. */}
        <Box sx={{ gridColumn: { lg: 'span 12' } }}>
          <Group
            title="What else is waiting"
            lead="After the fix above, the rest of the work by the kind it is"
            action={<Button component={RouterLink} to={`${full}#fixes`} size="small" variant="text">All fixes and paste-ready code</Button>}
          >
            {/* The empty state is about the WHOLE fix list, not about this
                slice: with one bucketed fix the slice is empty because the
                band already named it, and "nothing obvious to fix" there
                would be false. */}
            {allFixes.length ? fixes.map((f) => (
              <Stack key={f.ID} direction="row" sx={{ alignItems: 'baseline', gap: 2.5, px: 2, py: 1.75 }}>
                <Box sx={{ flex: 'none', textAlign: 'right' }}><Gain points={f.EstGain} /></Box>
                <Box sx={{ minWidth: 0, flex: 1 }}>
                  <Stack direction="row" sx={{ alignItems: 'center', gap: 1, flexWrap: 'wrap' }}>
                    <Typography sx={{ fontWeight: 500, lineHeight: 1.35 }}>{f.Title}</Typography>
                    <Tag>{categoryLabel[f.Category] ?? f.Category}</Tag>
                  </Stack>
                  {f.Queries?.length ? (
                    <Typography variant="body2" color="text.secondary" sx={{ mt: 0.25 }}>
                      Affects {f.Queries.length} {f.Queries.length === 1 ? 'query' : 'queries'}. Detail and code are in the full report.
                    </Typography>
                  ) : null}
                </Box>
              </Stack>
            )) : (
              <Typography color="text.secondary" sx={{ p: 2 }}>Nothing obvious to fix. Track it weekly to keep it that way.</Typography>
            )}
            {others.map(({ b, line }) => (
              <Stack key={b} direction="row" sx={{ alignItems: 'baseline', gap: 2.5, px: 2, py: 1.5 }}>
                <Box sx={{ width: 56, flex: 'none' }} />
                <Typography variant="body2" color="text.secondary" sx={{ minWidth: 0 }}>
                  <Box component="span" sx={{ fontWeight: 500, color: 'text.primary' }}>{bucketLabel[b]}</Box>
                  {' · '}{line}
                </Typography>
              </Stack>
            ))}
          </Group>
        </Box>
      </Box>
    </Stack>
  )
}

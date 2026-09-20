import { useEffect, useState, type FormEvent } from 'react'
import { Link as RouterLink, Navigate } from 'react-router-dom'
import { Alert, Box, Button as MuiButton, Skeleton, Stack, TextField, Typography } from '@mui/material'
import { CalendarIcon, ChevronDownIcon, CircleHelpIcon, ExternalLinkIcon, LockIcon } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import { cn } from '@/lib/utils'
import { ArchiveDivider, BarRows, Block, Figure, InsetGroup, Panel } from '../components/app/blocks'
import { FixCard } from '../components/app/FixCard'
import { useApp, useSiteRating } from '../AppLayout'
import Chart, { Donut, Legend, type Line } from '../components/Chart'
import { EngineLogo, EngineName } from '../components/EngineLogo'
import { BrandRow, Card, FilterChip, IconButtonSquare, MetricTabs, PageHead, Tag } from '../components/ui'
import {
  ApiError, band, buyerLine, createRating, createSite, engineShort, getFixesDone, getTrend, sourceTypeLabel,
  type Diagnosis, type FixDone, type Fixes, type FixState, type Rating, type RatingRow, type TrendPoint,
} from '../api'
import { rankColor, useTokens } from '../theme'
import { fullReportLink, planMeta } from '../plan'
import { citedQueries, coverageLine, losses, wins, type Loss } from '../overview'
import { ResultStats, ScoreHeader, bandTone } from '../components/ResultView'
import LiveRun, { useRatingPoll } from '../components/LiveRun'
import { busyAction } from '../components/busy'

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
        <MuiButton variant="contained" onClick={claim} {...busyAction(busy, 'Attaching', `Use ${domain}`)} />
        <MuiButton component={RouterLink} to={`/r/${slug}`} variant="outlined">See the public page</MuiButton>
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
  // No card. This is the whole screen for an account that has not rated
  // anything yet — the only thing on it — and a panel drawn around the only
  // thing on a page frames nothing. It centres in what is left after the rail
  // and the page's own top inset instead, so the ask sits where the eye lands
  // rather than in the top-left corner of an empty field.
  return (
    <Box sx={{
      display: 'grid', placeItems: 'center',
      minHeight: { xs: 'auto', md: 'calc(100dvh - 9rem)' },
      textAlign: 'center', py: { xs: 4, md: 0 },
    }}>
      <Box sx={{ maxWidth: 560, width: '100%' }}>
        <Typography variant="h3" component="h1">{domain ? `Rate ${domain}` : 'Which site should we track?'}</Typography>
        <Typography color="text.secondary" sx={{ mt: 1, mx: 'auto', maxWidth: '46ch' }}>
          We read the site, ask five engines the questions your buyers ask, and score the answers. About two minutes, and you watch it happen.
          The finished rating becomes this account's site.
        </Typography>
        <Stack
          component="form" onSubmit={submit} direction={{ xs: 'column', sm: 'row' }}
          sx={{ gap: 1, mt: 3, justifyContent: 'center', alignItems: 'flex-start' }}
        >
          {!domain && (
            <TextField
              placeholder="yourcompany.com" value={value} onChange={(e) => setValue(e.target.value)}
              required autoFocus slotProps={{ htmlInput: { maxLength: 253, 'aria-label': 'Your website' } }}
              error={err?.field === 'domain'} helperText={err?.field === 'domain' ? err.msg : ' '}
              // The field and the button are one control to the eye, so they
              // are one height. 52px is what the landing's own rate form uses
              // for this exact action; the button was already there and the
              // field was 40, which is the 12px step that read as a mistake.
              sx={{ flex: 1, minWidth: 0, '& .MuiInputBase-root': { height: 52 } }}
            />
          )}
          <MuiButton
            type="submit" variant="contained" size="large"
            sx={{ flex: 'none', height: 52, alignSelf: { xs: 'stretch', sm: 'flex-start' } }}
            {...busyAction(busy, 'Starting', 'Rate my site')}
          />
        </Stack>
        {err && !err.field && <Alert severity="error" sx={{ mt: 1 }}>{err.msg}</Alert>}
        <Typography variant="body2" color="text.disabled" sx={{ mt: domain ? 1.5 : 0 }}>Runs as {email}. One rating per domain a month.</Typography>
      </Box>
    </Box>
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
        <Alert severity="error" action={<MuiButton component={RouterLink} to={`/r/${slug}`} size="small">See the public page</MuiButton>}>{err}</Alert>
      ) : (
        <Stack direction="row" sx={{ gap: 1, flexWrap: 'wrap' }}>
          <MuiButton variant="contained" size="large" onClick={reload} disabled={!claimed}>{claimed ? 'Open your dashboard' : 'Attaching to your account'}</MuiButton>
          <MuiButton component={RouterLink} to={`/r/${slug}`} variant="outlined" size="large">Public page</MuiButton>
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
        <MuiButton variant="contained" onClick={onReset} sx={{ mt: 2.5 }}>Try another domain</MuiButton>
      </Card>
    )
  }
  return <Reveal row={row} slug={slug} />
}

export default function Overview() {
  const { me, reload } = useApp()
  const { row, full, missing, err } = useSiteRating()
  const [live, setLive] = useState<string | null>(null)

  // Paid, with a site, and the questions have never been approved: the four
  // steps are the screen (spec/26 §3). A site that has ever run is already
  // marked onboarded (migration 015), so this catches new customers only.
  if (me.site && !me.site.onboarded_at && planMeta(me.user).entitled) {
    return <Navigate to="/app/onboarding" replace />
  }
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
    ...engines.map((e, i) => ({ name: engineShort[e] ?? e, engine: e, index: i + 1, values: points.map((p) => p.engines[e] ?? null) })),
  ]
  return { lines, labels: points.map((p) => shortDate(p.at)) }
}
// ---------------------------------------------------------------------------
// The Overview is a decision brief: four titled blocks, in this order, and
// nothing above the move (spec/26 §4). What the page used to lead with — the
// trend line, the sources, the questions that cite you — is kept, under a
// divider that says what it is. Nothing was deleted.
// ---------------------------------------------------------------------------

// One row per engine: does it know you, is what it says right, and the wrong
// claim itself when there is one (spec/26 §4.1). The excerpt the spec asks for
// is in the full report's answer text, which this payload does not carry; the
// wrong claim IS the excerpt whenever the judge found one, and the count is
// what stands in for it otherwise.
function EngineRow({ r, engine }: { r: Rating; engine: string }) {
  const [open, setOpen] = useState(false)
  const rows = r.Results.filter((x) => x.Engine === engine && !x.Missing)
  const named = rows.filter((x) => x.Named ?? x.Mentioned).length
  const claims = (r.Claims ?? []).filter((c) => c.Engine === engine)
  const knows = named > 0
  return (
    <li className="min-w-0 border-t border-rule px-4 py-2.5 first:border-t-0">
      <div className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1.5">
        <div className="min-w-0 flex-1 text-sm"><EngineName engine={engine} size={16} /></div>
        <span className="flex-none text-sm text-muted-foreground">
          {knows ? `Knows you · named on ${named} of ${rows.length}` : 'Has never heard of you'}
        </span>
        {knows && (
          <Badge tone={claims.length ? 'warn' : 'good'}>{claims.length ? 'Partly wrong' : 'Accurate'}</Badge>
        )}
      </div>
      {claims.length > 0 && (
        <Collapsible open={open} onOpenChange={setOpen} className="mt-1.5">
          <CollapsibleTrigger className="flex items-center gap-1 text-sm text-muted-foreground underline decoration-rule underline-offset-[0.2em] hover:text-ink">
            <ChevronDownIcon className={cn('size-3.5 transition-transform duration-150', open && 'rotate-180')} />
            {claims.length === 1 ? 'The wrong claim' : `${claims.length} wrong claims`}
          </CollapsibleTrigger>
          <CollapsibleContent>
            <ul className="mt-1.5 space-y-1.5">
              {claims.map((c, i) => (
                <li key={`${c.Query}-${i}`} className="text-sm">
                  <p className="text-ink">&ldquo;{c.Claim}&rdquo;</p>
                  {c.Correction && <p className="text-muted-foreground">Actually: {c.Correction}</p>}
                </li>
              ))}
            </ul>
          </CollapsibleContent>
        </Collapsible>
      )}
    </li>
  )
}

// A question you lose, expandable to its evidence (spec/26 §4.2). The reason
// carries "Likely:" and appears only when the page was actually read; when it
// was not, the row says how many pages could not be read instead of inventing
// a cause. Copy says "after", never the banned causal verb (spec/26 §0)
// — which this comment also avoids spelling, because the spec's check is a
// grep over this whole directory.
function LoseRow({ loss, diag }: { loss: Loss; diag?: Diagnosis }) {
  const [open, setOpen] = useState(false)
  const rivals = loss.rivals.slice(0, 2)
  const unread = (diag?.Pages?.length ?? 0) === 0 && (diag?.Hosts?.length ?? 0) > 0
  return (
    <li className="min-w-0 border-t border-rule first:border-t-0">
      <Collapsible open={open} onOpenChange={setOpen}>
        <CollapsibleTrigger className="flex w-full min-w-0 items-start gap-3 px-4 py-2.5 text-left hover:bg-sunken/60">
          <ChevronDownIcon
            className={cn('mt-1 size-3.5 flex-none text-muted-foreground transition-transform duration-150', open && 'rotate-180')}
          />
          <span className="min-w-0 flex-1">
            <span className="block text-sm">{loss.query}</span>
            <span className="mt-0.5 block text-sm text-muted-foreground">
              {rivals.length ? `${rivals.join(', ')} ${rivals.length === 1 ? 'takes' : 'take'} it` : 'Nobody was named here'}
              {' · '}
              {loss.attempted} {loss.attempted === 1 ? 'engine answered' : 'engines answered'}
            </span>
          </span>
        </CollapsibleTrigger>
        <CollapsibleContent>
          <div className="min-w-0 space-y-1.5 px-4 pb-3 pl-10 text-sm">
            {diag?.Hosts?.length ? (
              <p className="min-w-0 break-words text-muted-foreground">
                Cited: <span className="text-ink">{diag.Hosts.slice(0, 3).join(', ')}</span>
              </p>
            ) : null}
            {diag?.Why ? (
              <p className="max-w-[75ch] text-muted-foreground">Likely: {diag.Why}</p>
            ) : unread ? (
              <p className="text-muted-foreground">
                The engines cited {diag?.Hosts?.length} {diag?.Hosts?.length === 1 ? 'page' : 'pages'} we could not read.
              </p>
            ) : (
              <p className="text-muted-foreground">No page was cited on this question.</p>
            )}
          </div>
        </CollapsibleContent>
      </Collapsible>
    </li>
  )
}

// 4.4: one row per fix marked done, newest first. Before and after are stated
// in COUNTS, never in score — a score move on four questions is noise, and
// the customer is owed the thing they can check.
const daysSince = (iso: string) => Math.floor((Date.now() - new Date(iso).getTime()) / 86400000)

// The baseline and the `now` state are NOT the same shape on the wire. `now`
// has json tags and serialises lowercase; the stored baseline does not, so it
// arrives as `{"Score": 42}` with Go field names and, on the real account, with
// no counts at all. Read either spelling and return nothing when neither is
// there, because the alternative is what the real data actually printed:
// "named on undefined of undefined answers before".
function counts(s: FixState | undefined): { named: number; attempted: number } | null {
  if (!s) return null
  const raw = s as unknown as Record<string, unknown>
  const named = typeof s.named === 'number' ? s.named : raw.Named
  const attempted = typeof s.attempted === 'number' ? s.attempted : raw.Attempted
  if (typeof named !== 'number' || typeof attempted !== 'number' || !attempted) return null
  return { named, attempted }
}

// A done fix is no longer in the run's fix list — Go drops what is finished.
// The server now freezes the title into the baseline and sends it back, so
// this is only reached by rows marked before that shipped.
function humanKey(key: string): string {
  const last = key.split(':').pop() ?? key
  const words = last.replace(/[-_]/g, ' ').trim()
  return words.charAt(0).toUpperCase() + words.slice(1)
}

function DoneRow({ done, title }: { done: FixDone; title: string }) {
  const before = counts(done.baseline)
  const after = counts(done.now)
  const days = daysSince(done.marked_at)
  const qs = done.baseline?.queries?.length ?? 0
  return (
    <li className="min-w-0 border-t border-rule px-4 py-3 first:border-t-0">
      <div className="flex min-w-0 flex-wrap items-baseline gap-x-2 gap-y-1">
        <span className="min-w-0 flex-1 text-sm font-medium">{title}</span>
        <span className="flex-none text-sm text-muted-foreground">
          marked done {days === 0 ? 'today' : `${days} ${days === 1 ? 'day' : 'days'} ago`}
        </span>
      </div>
      <p className={cn('mt-1 text-sm', done.verified_at ? 'text-good' : 'text-muted-foreground')}>
        {done.verified_at
          ? `Verified live on ${shortDate(done.verified_at)}.`
          // The note is the server's own sentence and is not always a miss —
          // on the real account it reads "Score moved 42 to 45 over the two
          // runs after this was marked done." Wrapping that in "Not found
          // yet:" states something the server never said, so it is printed as
          // written.
          : done.verify_note
            ? done.verify_note
            : days <= 1
              ? 'Checking within a day.'
              : 'Not verified yet.'}
      </p>
      {before && after ? (
        <p className="mt-1 text-sm text-muted-foreground">
          {qs ? `On its ${qs} ${qs === 1 ? 'question' : 'questions'}: n` : 'N'}
          {`amed on ${before.named} of ${before.attempted} answers before, ${after.named} of ${after.attempted} after.`}
          {days < 14 && after.named === before.named && ' No visibility change yet. Engines take 2 to 6 weeks to reflect a page change; we check every Monday.'}
        </p>
      ) : (
        // No baseline counts were stored for this fix, so there is nothing
        // honest to compare. Score is NOT the fallback: 4.4 states the move in
        // counts, never in score.
        <p className="mt-1 text-sm text-muted-foreground">
          No before-and-after counts were recorded for this one.
        </p>
      )}
    </li>
  )
}

// Exported so the dev fixture route can render it without a session: spec/26
// §8 asks for the block checks against a fixture rating, and a real run costs
// money at six engines.
export function Dashboard({ r, full, weekly, ranAt }: { r: Rating; full: string; weekly: boolean; ranAt?: string }) {
  const { me } = useApp()
  // Offered where it can be read, sold where it cannot. An account with no
  // plan used to get this same button and a silent bounce off the report.
  const report = fullReportLink(me.user, full)
  const t = useTokens()
  const [metric, setMetric] = useState<'score' | 'visibility'>('score')
  const [srcView, setSrcView] = useState<'sites' | 'types'>('sites')
  const [trend, setTrend] = useState<TrendPoint[]>([])
  const [saved, setSaved] = useState<Fixes>({ fixes: [], candidates: [] })
  const [focus, setFocus] = useState<string | null>(null)
  const [nextOpen, setNextOpen] = useState(false)
  useEffect(() => {
    let cancelled = false
    getTrend().then((x) => { if (!cancelled) setTrend(x.runs) }).catch(() => {})
    getFixesDone().then((x) => { if (!cancelled) setSaved(x) }).catch(() => {})
    return () => { cancelled = true }
  }, [])
  const hasTrend = trend.length >= 2
  const b = band(r.Overall.Score)
  const engines = r.PerEngine.filter((e) => e.Attempted > 0)
  const guess = buyerLine(r.Profile)

  const sov = [...(r.ShareOfVoice ?? [])].sort((a, c) => c.Total - a.Total)
  const sovTotal = sov.reduce((a, x) => a + x.Total, 0) || 1
  const sovMax = Math.max(1, ...sov.map((x) => x.Total))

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
  const srcMax = Math.max(1, ...sources.map((x) => x.Count))

  // The three counts. Recommended is named FIRST, Named is named in the text,
  // Cited is your site read as a source — three distinct words that are never
  // mixed (spec/26 §0), and "mentioned" is not one of them.
  const answered = r.Results.filter((x) => !x.Missing)
  const named = answered.filter((x) => x.Named ?? x.Mentioned).length
  const recommended = r.Overall.Recommended ?? answered.filter((x) => x.Recommended).length
  const cited = r.Overall.Cited ?? answered.filter((x) => x.Cited).length
  const attempted = answered.length || r.Overall.Attempted

  const lost = losses(r.Results, 5)
  const won = wins(r.Results)
  const citedQs = citedQueries(r.Results)
  const diagBy = new Map((r.Diagnoses ?? []).map((d) => [d.Query, d]))

  const allFixes = [...(r.Fixes ?? []), ...(saved.candidates ?? [])]
  const doneBy = new Map(saved.fixes.map((d) => [d.key, d]))
  const openFixes = allFixes.filter((f) => !doneBy.has(f.Key))
  const top = openFixes[0]
  const nextTwo = openFixes.slice(1, 3)
  const doneRows = [...saved.fixes].sort((a, c) => +new Date(c.marked_at) - +new Date(a.marked_at))
  // The fix's own title, in order of how much it is worth trusting: what the
  // server froze when it was marked done, then the open fix list if it is
  // somehow still there, then the humanised key for rows older than either.
  const titleFor = (d: FixDone) =>
    d.title || allFixes.find((f) => f.Key === d.key)?.Title || humanKey(d.key)

  const rank = (i: number) => (
    <span className="w-4 flex-none text-right font-mono tabular-nums text-faint">{i + 1}</span>
  )

  return (
    <div className="flex min-w-0 flex-col gap-7">
      <PageHead
        title="Overview"
        action={
          <>
            <FilterChip icon={<CalendarIcon className="size-[15px] text-muted-foreground" />}>
              {weekly ? 'Latest run' : 'First rating'} · {when(ranAt)}
            </FilterChip>
            <FilterChip icon={
              <span className="flex [&>*:not(:last-child)]:-mr-[3px]">
                {engines.map((e) => <EngineLogo key={e.Engine} engine={e.Engine} size={15} />)}
              </span>
            }>
              {engines.length} engines
            </FilterChip>
            <IconButtonSquare label="How the score works" href="/#how"><CircleHelpIcon /></IconButtonSquare>
            <Button asChild variant="outline" size="sm">
              <RouterLink to={report.to}>
                {report.label === 'Full report' ? <ExternalLinkIcon /> : <LockIcon />}
                {report.label}
              </RouterLink>
            </Button>
          </>
        }
      />

      {/* ------------------------------------------------------------ 4.1 */}
      <Block title="Where do I stand" first>
        <div className="flex min-w-0 flex-col gap-3">
          <div className="min-w-0 overflow-hidden rounded-md border border-rule bg-card">
            <div className="grid min-w-0 gap-5 p-5 md:grid-cols-[auto_minmax(0,1fr)] md:gap-10">
              <div className="min-w-0">
                <Figure label="Score" value={r.Overall.Score} unit="/100" size={64} />
                <div className="mt-3"><Badge tone={bandTone[b.color]}>{b.label}</Badge></div>
              </div>
              <div className="min-w-0">
                <p className="max-w-[46ch] text-[17px] leading-relaxed md:text-xl">{r.Headline}</p>
                {guess && <p className="mt-2 text-sm text-muted-foreground">{guess}</p>}
              </div>
            </div>
            {/* The three counts, each with the one line that defines it. */}
            <InsetGroup min={210}>
              <Figure label="Recommended" value={recommended} unit={`of ${attempted}`} size={24}
                note="Named first in the answer" />
              <Figure label="Named" value={named} unit={`of ${attempted}`} size={24}
                note="Named anywhere in the text" />
              <Figure label="Cited" value={cited} unit={`of ${attempted}`} size={24}
                note="Your site read as a source" />
            </InsetGroup>
          </div>
          {/* The sentence for when the three disagree. */}
          {named > 0 && cited === 0 && (
            <p className="text-sm text-muted-foreground">Engines name you but never read your site.</p>
          )}
          <p className="text-sm text-muted-foreground">{coverageLine(r, trend.at(-1)?.models, weekly ? undefined : 'Your baseline. Next run Monday')}</p>

          <div className="grid min-w-0 gap-3 lg:grid-cols-2">
            <Panel title="Who AI thinks you are" sub="One row per engine, this run" bodyClassName="">
              <ul className="min-w-0">
                {engines.map((e) => <EngineRow key={e.Engine} r={r} engine={e.Engine} />)}
              </ul>
            </Panel>
            <Panel title="Share of voice" sub="Answers that name each brand, across every engine">
              {sov.length ? (
                <BarRows
                  label="Share of voice"
                  rows={sov.slice(0, 5).map((row, i) => ({
                    key: row.Brand,
                    pct: (100 * row.Total) / sovMax,
                    own: row.Own,
                    label: (
                      <span className="flex min-w-0 items-center gap-2">
                        {rank(i)}
                        <BrandRow name={row.Brand} own={row.Own} bold={row.Own} suffix={row.Own ? <Tag tone="you">you</Tag> : undefined} />
                      </span>
                    ),
                    value: (
                      <>
                        <span className="mr-3 text-muted-foreground">{row.Total}</span>
                        {Math.round((100 * row.Total) / sovTotal)}%
                      </>
                    ),
                  }))}
                />
              ) : (
                <p className="text-sm text-muted-foreground">No brands were named in these answers.</p>
              )}
            </Panel>
          </div>
        </div>
      </Block>

      {/* ------------------------------------------------------------ 4.2 */}
      <Block
        title="Why am I losing"
        link={
          <Button asChild variant="link" size="sm" className="px-0">
            <RouterLink to="/app/queries">All {r.Queries.length} questions</RouterLink>
          </Button>
        }
      >
        {lost.length ? (
          <Panel bodyClassName="">
            <ul className="min-w-0">
              {lost.map((l) => <LoseRow key={l.query} loss={l} diag={diagBy.get(l.query)} />)}
            </ul>
          </Panel>
        ) : (
          <Panel>
            <p className="text-sm text-muted-foreground">
              Named on every question. The move below is about being named first.
            </p>
          </Panel>
        )}
      </Block>

      {/* ------------------------------------------------------------ 4.3 */}
      <Block
        title="What should I change this week"
        link={
          <Button asChild variant="link" size="sm" className="px-0">
            <RouterLink to="/app/fixes">
              {allFixes.some((f) => f.Bucket) ? 'All fixes, in four buckets' : 'All fixes'}
            </RouterLink>
          </Button>
        }
      >
        {top ? (
          <div className="flex min-w-0 flex-col gap-3">
            <FixCard
              fix={top}
              rating={r}
              domain={r.Domain}
              done={doneBy.get(top.Key)}
              onChange={setSaved}
              diagnoses={r.Diagnoses}
            />
            {/* When nothing has been marked done yet, 4.4 is absent and this
                card carries the promise instead (spec/26 §4.4). */}
            {!doneRows.length && (
              <p className="text-sm text-muted-foreground">
                When you mark this done we re-read the page within a day and re-ask its questions.
              </p>
            )}
            {nextTwo.length > 0 && (
              <Collapsible open={nextOpen} onOpenChange={setNextOpen}>
                <CollapsibleTrigger className="flex items-center gap-1.5 text-sm text-muted-foreground hover:text-ink">
                  <ChevronDownIcon className={cn('size-3.5 transition-transform duration-150', nextOpen && 'rotate-180')} />
                  Next two: {nextTwo.map((f) => f.Title).join(' · ')}
                </CollapsibleTrigger>
                <CollapsibleContent>
                  <ul className="mt-2 min-w-0 overflow-hidden rounded-md border border-rule bg-card">
                    {nextTwo.map((f) => (
                      <li key={f.Key || f.ID} className="flex min-w-0 flex-wrap items-center gap-2 border-t border-rule px-4 py-3 first:border-t-0">
                        <span className="min-w-0 flex-1 text-sm">{f.Title}</span>
                        {f.Effort && <Badge tone="outline">{f.Effort}</Badge>}
                        {f.EstGain > 0 && (
                          <span className="flex-none font-mono text-[11px] tabular-nums text-muted-foreground">+{f.EstGain} points expected</span>
                        )}
                      </li>
                    ))}
                  </ul>
                </CollapsibleContent>
              </Collapsible>
            )}
          </div>
        ) : (
          <Panel>
            <p className="text-sm text-muted-foreground">Nothing obvious to fix. Track it weekly to keep it that way.</p>
          </Panel>
        )}
      </Block>

      {/* ------------------------------------------------------------ 4.4
          Omitted entirely when nothing is marked done — an empty block here
          would be a blank card, which spec/26 §0 forbids. */}
      {doneRows.length > 0 && (
        <Block title="Did my last change work">
          <Panel bodyClassName="">
            <ul className="min-w-0">
              {doneRows.map((d) => <DoneRow key={d.key} done={d} title={titleFor(d)} />)}
            </ul>
          </Panel>
        </Block>
      )}

      {/* ------------------------------------------------------- the archive
          Everything the Overview used to lead with. Kept, not deleted. */}
      <ArchiveDivider />

      <div className="grid min-w-0 gap-3 lg:grid-cols-12">
        <Panel
          className="lg:col-span-12"
          title="Score over time"
          sub={hasTrend ? `${trend.length} runs. Overall leads; pick an engine to read it against.` : 'By engine, this run'}
          action={!hasTrend && (
            <MetricTabs value={metric} onChange={setMetric} size="sm"
              options={[{ value: 'score' as const, label: 'Score' }, { value: 'visibility' as const, label: 'Visibility' }]} />
          )}
          bodyClassName="py-4"
        >
          {hasTrend ? (() => {
            const { lines, labels } = trendLines(trend)
            return (
              <>
                <Chart lines={lines} labels={labels} focus={focus} />
                <div className="px-4">
                  <Legend lines={lines} focus={focus} onFocus={setFocus} />
                  {modelChanges(trend).map((line) => (
                    <p key={line} className="mt-1 text-xs text-muted-foreground">
                      Model changed {line}. Compare runs on either side with care.
                    </p>
                  ))}
                </div>
              </>
            )
          })() : (
            <div className="px-4">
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
              <p className="mt-3 text-sm text-muted-foreground">
                A trend line appears once there is a second run to compare against.
              </p>
            </div>
          )}
        </Panel>

        <Panel
          className="lg:col-span-6"
          title="Where engines get their answers"
          sub={srcView === 'sites' ? 'Every site cited, most cited first' : 'What kind of page engines read about your category'}
          action={
            <MetricTabs size="sm" value={srcView} onChange={setSrcView}
              options={[{ value: 'sites' as const, label: 'Sites' }, { value: 'types' as const, label: 'Types' }]} />
          }
        >
          {!sources.length ? (
            <p className="text-sm text-muted-foreground">No sources were cited.</p>
          ) : srcView === 'sites' ? (
            <BarRows
              label="Sites cited"
              rows={sources.slice(0, 6).map((s, i) => ({
                key: s.Host,
                pct: (100 * s.Count) / srcMax,
                own: s.Own,
                label: (
                  <span className="flex min-w-0 items-center gap-2">
                    {rank(i)}
                    <BrandRow name={s.Host} own={s.Own} bold={s.Own} />
                    <Tag tone={s.Own ? 'you' : 'neutral'}>{s.Own ? 'Yours' : (sourceTypeLabel[s.Type] ?? s.Type) || 'Other'}</Tag>
                  </span>
                ),
                value: s.Count,
              }))}
            />
          ) : (
            <div className="flex min-w-0 items-center gap-5">
              <Donut
                parts={types.map((x, i) => ({ label: x.label, value: x.n, color: rankColor(t.dark, i, x.own) }))}
                centre={`${Math.round((100 * ownCites) / typeTotal)}%`}
                note="cite you"
                size={140}
              />
              <ul className="flex min-w-0 flex-1 flex-col gap-2">
                {types.map((x, i) => (
                  <li key={x.type} className="flex min-w-0 items-center justify-between gap-2">
                    <span className="flex min-w-0 items-center gap-2">
                      <span className="size-2 flex-none rounded-sm" style={{ background: rankColor(t.dark, i, x.own) }} />
                      <span className="min-w-0 truncate text-sm">{x.label}</span>
                    </span>
                    <span className="flex-none font-mono text-sm tabular-nums font-medium">{x.pct}%</span>
                  </li>
                ))}
              </ul>
            </div>
          )}
        </Panel>

        <Panel
          className="lg:col-span-6"
          title="Questions that cite you"
          sub="Answers where an engine read your site and said so"
          bodyClassName=""
        >
          <ul className="min-w-0">
            {citedQs.length ? citedQs.map((c) => (
              <li key={c.query} className="min-w-0 border-t border-rule px-4 py-3 first:border-t-0">
                <div className="flex min-w-0 items-baseline justify-between gap-3">
                  <span className="min-w-0 text-sm">{c.query}</span>
                  <span className="flex flex-none [&>*:not(:last-child)]:-mr-[3px]">
                    {c.engines.map((e) => <EngineLogo key={e} engine={e} size={15} />)}
                  </span>
                </div>
                {c.url && (
                  <p className="mt-0.5 truncate text-xs text-muted-foreground">{c.url.replace(/^https?:\/\//, '')}</p>
                )}
              </li>
            )) : (
              <li className="px-4 py-3 text-sm text-muted-foreground">
                Engines named you {named} {named === 1 ? 'time' : 'times'} and read your site 0 times.
              </li>
            )}
          </ul>
        </Panel>

        <Panel
          className="lg:col-span-12"
          title="Where you win"
          sub="Questions at least one engine named you on, most engines first"
          bodyClassName=""
        >
          <ul className="min-w-0">
            {won.length ? won.map((w) => (
              <li key={w.query} className="flex min-w-0 items-baseline justify-between gap-3 border-t border-rule px-4 py-2.5 first:border-t-0">
                <span className="min-w-0 text-sm">{w.query}</span>
                <span className="flex-none whitespace-nowrap font-mono text-sm tabular-nums text-muted-foreground">
                  {w.named}/{w.attempted}{w.position > 0 && ` · #${w.position}`}
                </span>
              </li>
            )) : (
              <li className="px-4 py-3 text-sm text-muted-foreground">Named on none. Start with the move above.</li>
            )}
          </ul>
        </Panel>
      </div>
    </div>
  )
}

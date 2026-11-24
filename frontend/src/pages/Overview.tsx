import { useEffect, useState, type FormEvent, type ReactNode } from 'react'
import { Link as RouterLink, Navigate } from 'react-router-dom'
import { Alert, Box, Button as MuiButton, Skeleton, Stack, TextField, Typography } from '@mui/material'
import { CircleHelpIcon, ExternalLinkIcon, LockIcon } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import { InsetGroup, Panel } from '../components/app/blocks'
import { QuestionTable } from '../components/app/QuestionTable'
import { PageSkeleton } from '../components/app/PageSkeleton'
import { useApp, useSiteRating } from '../AppLayout'
import { EngineName } from '../components/EngineLogo'
import { Card, IconButtonSquare, PageHead } from '../components/ui'
import {
  ApiError, band, createRating, createSite, engineShort, getFixesDone, getRunReport, getTrend,
  type FixDone, type Fixes, type FixState, type Rating, type RatingRow, type TrendPoint,
} from '../api'
import { fullReportLink, planMeta } from '../plan'
import { coverageLine, domainAgeDays, rankFixes, reaches, unreadLine } from '../overview'
import { UnreadNote } from './RatingPages'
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
  if (!row) return <PageSkeleton title="Overview" shape="overview" />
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

// ---------------------------------------------------------------------------
// The Overview is a decision brief: four titled blocks, in this order, and
// nothing above the move (spec/26 §4). What the page used to lead with — the
// trend line, the sources, the questions that cite you — is kept, under a
// divider that says what it is. Nothing was deleted.
// ---------------------------------------------------------------------------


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
    <li className="min-w-0 border-t border-rule py-3 first:border-t-0">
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
// A heading inside a block. Type size and spacing do the separating; there is
// no box around what it heads.
// How a number moved since the last run: green up, red down, grey when it did
// not. `bare` drops the words, for a table cell.
function Delta({ now, was, bare }: { now: number; was: number; bare?: boolean }) {
  const d = now - was
  return (
    <span className={cn('whitespace-nowrap text-[13px] font-medium tabular-nums', d > 0 ? 'text-[var(--wk-good)]' : d < 0 ? 'text-[var(--wk-bad)]' : 'font-normal text-muted-foreground')}>
      {d > 0 ? `+${d}` : d < 0 ? `−${-d}` : bare ? '0' : 'no change'}{!bare && d !== 0 && ' since last run'}
    </span>
  )
}

// One of the three counts under the score: the figure, what it is out of, how
// it moved, and what it means in plain words.
function Kpi({ label, value, of, was, note }: { label: string; value: number; of: number; was?: number; note: string }) {
  return (
    <div className="min-w-0">
      <p className="text-[13px] font-medium text-muted-foreground">{label}</p>
      <p className="mt-1 flex items-baseline gap-1.5 whitespace-nowrap">
        <span className="text-[28px] font-medium leading-none tracking-[-0.03em] tabular-nums">{value}</span>
        <span className="text-sm text-muted-foreground">of {of}</span>
      </p>
      <p className="mt-1.5 min-h-5">{was === undefined ? null : <Delta now={value} was={was} />}</p>
      <p className="hidden text-[13px] text-muted-foreground sm:block">{note}</p>
      {/* The same figure as a share of the answers. */}
      <div aria-hidden="true" className="mt-2.5 h-1 overflow-hidden rounded-full bg-sunken">
        <div className="h-full rounded-full bg-[var(--wk-you)]" style={{ width: `${of ? (100 * value) / of : 0}%` }} />
      </div>
    </div>
  )
}

// The weekly run is a Monday 06:00 UTC schedule (railway.cron.json): the date
// of the next one, in the reader's own time zone.
function nextWeeklyRun(): string {
  const d = new Date()
  d.setUTCDate(d.getUTCDate() + (((8 - d.getUTCDay()) % 7) || 7))
  d.setUTCHours(6, 0, 0, 0)
  return d.toLocaleDateString('en-US', { weekday: 'short', month: 'short', day: 'numeric' })
}

export function Dashboard({ r, full, weekly, ranAt }: { r: Rating; full: string; weekly: boolean; ranAt?: string }) {
  const { me } = useApp()
  // Offered where it can be read, sold where it cannot. An account with no
  // plan used to get this same button and a silent bounce off the report.
  const report = fullReportLink(me.user, full)
  const [trend, setTrend] = useState<TrendPoint[]>([])
  const [saved, setSaved] = useState<Fixes>({ fixes: [], candidates: [] })
  const [prevR, setPrevR] = useState<Rating | null>(null)
  useEffect(() => {
    let cancelled = false
    getTrend().then((x) => { if (!cancelled) setTrend(x.runs) }).catch(() => {})
    getFixesDone().then((x) => { if (!cancelled) setSaved(x) }).catch(() => {})
    return () => { cancelled = true }
  }, [])
  const prevId = trend.length >= 2 ? trend[trend.length - 2].id : null
  useEffect(() => {
    if (prevId === null) return
    let cancelled = false
    getRunReport(prevId).then((x) => { if (!cancelled && x.rating) setPrevR(x.rating) }).catch(() => {})
    return () => { cancelled = true }
  }, [prevId])
  // Two points draw a line that says nothing; the chart waits for a third run.
  const b = band(r.Overall.Score)
  const engines = r.PerEngine.filter((e) => e.Attempted > 0)

  const sov = [...(r.ShareOfVoice ?? [])].sort((a, c) => c.Total - a.Total)
  const sovTotal = sov.reduce((a, x) => a + x.Total, 0) || 1
  const ownSov = sov.find((x) => x.Own)
  const wrongEngines = [...new Set((r.Claims ?? []).map((c) => c.Engine))]

  // The three counts. Recommended is named FIRST, Named is named in the text,
  // Cited is your site read as a source — three distinct words that are never
  // mixed (spec/26 §0), and "mentioned" is not one of them.
  const answered = r.Results.filter((x) => !x.Missing)
  const named = answered.filter((x) => x.Named ?? x.Mentioned).length
  const recommended = r.Overall.Recommended ?? answered.filter((x) => x.Recommended).length
  const cited = r.Overall.Cited ?? answered.filter((x) => x.Cited).length
  const attempted = answered.length || r.Overall.Attempted


  const allFixes = [...(r.Fixes ?? []), ...(saved.candidates ?? [])]
  const doneBy = new Map(saved.fixes.map((d) => [d.key, d]))
  const openFixes = rankFixes(allFixes.filter((f) => !doneBy.has(f.Key)))
  const unread = unreadLine(r, ranAt) !== null
  const age = domainAgeDays(r, ranAt)
  const doneRows = [...saved.fixes].sort((a, c) => +new Date(c.marked_at) - +new Date(a.marked_at))
  // The fix's own title, in order of how much it is worth trusting: what the
  // server froze when it was marked done, then the open fix list if it is
  // somehow still there, then the humanised key for rows older than either.
  const wrongClaims = r.Claims ?? []
  const titleFor = (d: FixDone) =>
    d.title || allFixes.find((f) => f.Key === d.key)?.Title || humanKey(d.key)

  // The run before this one, read once, so every number can say how it moved
  // and every question can say whether it was gained or lost. Absent on a
  // first run, or when the report cannot be read: then nothing is compared.
  const prevStats = prevR ? (() => {
    const a = prevR.Results.filter((x) => !x.Missing)
    return {
      named: a.filter((x) => x.Named ?? x.Mentioned).length,
      recommended: prevR.Overall.Recommended ?? a.filter((x) => x.Recommended).length,
      cited: prevR.Overall.Cited ?? a.filter((x) => x.Cited).length,
    }
  })() : null
  const prev = trend.length >= 2 ? trend[trend.length - 2].score : null
  const pct = (n: number) => (attempted ? `${Math.round((100 * n) / attempted)}%` : '')

  // What to do this week, most damaging first, numbered. Every row is a fact
  // of this run with the screen that deals with it.
  const todo: { key: string; title: ReactNode; sub: string; to: string; cta: string }[] = [
    ...wrongClaims.map((c, n) => ({
      key: `claim-${n}`,
      title: <span className="flex min-w-0 flex-wrap items-center gap-x-1.5">Correct what <EngineName engine={c.Engine} size={14} /> says about you</span>,
      sub: `“${c.Claim}”`, to: '/app/perception', cta: 'Open',
    })),
    ...openFixes.map((f) => ({
      key: `fix-${f.Key || f.ID}`, title: f.Title,
      sub: [reaches(f, r.Overall.Attempted), f.Effort ? { S: 'Small job', M: 'Medium job', L: 'Large job' }[f.Effort] : ''].filter(Boolean).join(' · '),
      to: '/app/fixes', cta: 'Open',
    })),
  ].slice(0, 5)

  return (
    <div className="flex min-w-0 flex-col gap-4">
      <PageHead
        title="Overview"
        action={
          <>
            {/* Facts about the run are text, not chips: nothing here is a control. */}
            <p className="hidden min-w-0 text-[13px] text-muted-foreground sm:block">
              {weekly ? 'Run of' : 'First rating,'} {when(ranAt)}
              {weekly && <> · next run {nextWeeklyRun()}</>}
              {' · '}{engines.length} assistants
              {/* An old domain is not news (spec/33 §2). */}
              {age !== null && age < 730 && <> · domain since {new Date(r.Detail.Registered!).toLocaleDateString('en-US', { month: 'short', year: 'numeric', timeZone: 'UTC' })}</>}
            </p>
            <IconButtonSquare label="How the score works" href="/#questions"><CircleHelpIcon /></IconButtonSquare>
            <Button asChild variant="outline" size="sm">
              <RouterLink to={report.to}>
                {report.label === 'Full report' ? <ExternalLinkIcon /> : <LockIcon />}
                {report.label}
              </RouterLink>
            </Button>
          </>
        }
      />
      <p className="-mt-1 text-[13px] text-muted-foreground sm:hidden">
        {weekly ? 'Run of' : 'First rating,'} {when(ranAt)}{weekly && <> · next run {nextWeeklyRun()}</>}
      </p>

      {/* The first screen: how you are doing, and what to do about it. */}
      <div className="grid min-w-0 gap-4 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
        <Panel bodyClassName="flex flex-col p-0">
          <div className="flex min-w-0 flex-1 flex-wrap items-center gap-x-8 gap-y-3 px-4 pb-5 pt-3.5">
            <div className="flex-none">
              <p className="text-[13px] font-medium text-muted-foreground">Score</p>
              <p className="mt-1 flex items-baseline gap-1.5 whitespace-nowrap">
                <span className="text-[64px] font-medium leading-none tracking-[-0.04em] tabular-nums">{r.Overall.Score}</span>
                <span className="text-lg text-muted-foreground">/ 100</span>
              </p>
              <p className="mt-2 text-[13px] text-muted-foreground">
                {prev === null ? 'First run' : <><Delta now={r.Overall.Score} was={prev} /> · was {prev}</>}
              </p>
            </div>
            <div className="min-w-0 flex-1 basis-[260px]">
              <Badge tone={bandTone[b.color]}>{b.label}</Badge>
              <p className="mt-2 text-[15px] leading-snug">{r.Headline}</p>
            </div>
          </div>
          <div className="border-t border-rule">
            <InsetGroup min={100}>
              <Kpi label="Named" value={named} of={attempted} was={prevStats?.named} note={`${pct(named)} of answers name you`} />
              <Kpi label="Recommended" value={recommended} of={attempted} was={prevStats?.recommended} note="Named first in the answer" />
              <Kpi label="Cited" value={cited} of={attempted} was={prevStats?.cited} note="Your site read as a source" />
            </InsetGroup>
          </div>
          <p className="border-t border-rule px-5 py-2.5 text-[13px] text-muted-foreground">
            {coverageLine({ ...r, Models: null }, {}, weekly ? undefined : 'Your baseline. Next run Monday').replace(/\.$/, '')}.
            {' '}With {attempted} answers, a move of one or two is noise.
            {modelChanges(trend).map((line) => <span key={line}> Model changed {line}; compare runs on either side with care.</span>)}
          </p>
        </Panel>

        <Panel title="To do this week" sub={todo.length ? 'Most damaging first, the same list as Fixes' : undefined} bodyClassName="p-0"
          action={<Button asChild variant="link" size="sm" className="px-0"><RouterLink to="/app/fixes">All fixes</RouterLink></Button>}>
          {todo.length ? (
            <ol className="min-w-0">
              {todo.map((a, n) => (
                <li key={a.key} className="flex min-w-0 items-start gap-3 border-t border-rule px-4 py-3 first:border-t-0">
                  <span className={cn('mt-px grid size-6 flex-none place-items-center rounded-full text-xs font-medium tabular-nums', n === 0 ? 'bg-ink text-background' : 'bg-sunken')}>{n + 1}</span>
                  <div className="min-w-0 flex-1">
                    <p className="text-sm font-medium">{a.title}</p>
                    {a.sub && <p className="mt-0.5 line-clamp-2 text-[13px] text-muted-foreground">{a.sub}</p>}
                  </div>
                  <Button asChild variant={n === 0 ? 'default' : 'outline'} size="sm" className="flex-none"><RouterLink to={a.to}>{a.cta}</RouterLink></Button>
                </li>
              ))}
            </ol>
          ) : (
            <p className="p-4 text-sm text-muted-foreground">Nothing needs you this week. Named on every question, and no wrong claims.</p>
          )}
        </Panel>
      </div>

      {/* When no engine read the site, the change is the pages they did read
          (spec/30 §4): the sentence says so. */}
      {unread && <UnreadNote r={r} at={ranAt} />}

      <Panel
        title="Question by question"
        sub={prevR ? 'Who each assistant named, and what changed since the last run' : 'Who each assistant named'}
        action={<Button asChild variant="link" size="sm" className="px-0"><RouterLink to="/app/queries">Edit questions</RouterLink></Button>}
        bodyClassName="p-0"
      >
        <QuestionTable r={r} prev={prevR} />
      </Panel>

      {/* Rivals and accuracy have screens of their own; here each is one line. */}
      <Panel bodyClassName="p-0">
        <InsetGroup min={280}>
          <RouterLink to="/app/competitors" className="group block min-w-0">
            <p className="text-[13px] font-medium text-muted-foreground">Against your rivals</p>
            <p className="mt-1 text-sm">
              {ownSov
                ? <>Your share of voice is {Math.round((100 * ownSov.Total) / sovTotal)}%{sov[0] && !sov[0].Own ? `; ${sov[0].Brand} leads with ${Math.round((100 * sov[0].Total) / sovTotal)}%` : ', the largest of anyone named'}.</>
                : 'No answer named you this run.'}
            </p>
            <p className="mt-1.5 text-[13px] text-muted-foreground underline decoration-rule underline-offset-[0.2em] group-hover:text-ink">Competitors</p>
          </RouterLink>
          <RouterLink to="/app/perception" className="group block min-w-0">
            <p className="text-[13px] font-medium text-muted-foreground">What assistants say about you</p>
            <p className="mt-1 text-sm">
              {wrongEngines.length
                ? <>{wrongEngines.map((e) => engineShort[e] ?? e).join(', ')} got {wrongClaims.length === 1 ? 'one thing' : `${wrongClaims.length} things`} wrong about you. The rest describe you correctly.</>
                : 'Nothing an assistant said about you contradicted your site.'}
            </p>
            <p className="mt-1.5 text-[13px] text-muted-foreground underline decoration-rule underline-offset-[0.2em] group-hover:text-ink">Perception</p>
          </RouterLink>
        </InsetGroup>
      </Panel>

      {/* Omitted entirely when nothing is marked done (spec/26 §0: no blank card). */}
      {doneRows.length > 0 && (
        <Panel title="Did my last change work" sub="Fixes you marked done, before and after" bodyClassName="px-4 py-1">
          <ul className="min-w-0">
            {doneRows.map((d) => <DoneRow key={d.key} done={d} title={titleFor(d)} />)}
          </ul>
        </Panel>
      )}
    </div>
  )
}

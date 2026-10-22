import { useEffect, useState } from 'react'
import { Box, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography, Alert } from '@mui/material'
import CheckRoundedIcon from '@mui/icons-material/CheckRounded'
import CloseRoundedIcon from '@mui/icons-material/CloseRounded'
import { motion, useMotionValue, useTransform, animate, useReducedMotion } from 'motion/react'
import { Link as RouterLink } from 'react-router-dom'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { band, buyerLine, engineShort, pageHost, type Lost, type Rating, type Result, type SOVRow } from '../api'
import { coverageLine } from '../overview'
import { PLANS } from '../plan'
import { COUNTRIES, LANGUAGES, marketName } from '../markets'
import { ease, mono } from '../theme'
import { EngineLogo, EngineName } from './EngineLogo'
import { BarRows, Figure, InsetGroup, Panel } from './app/blocks'
import { BrandRow, Card, MetricCell, PageLink, SiteMark, Stat, StatRow, Tag, tabular } from './ui'
import { EarnTeaser } from './Earn'
import { PlansDialog } from './PlansDialog'
import type { Tone } from '../theme'

export const bandTone: Record<string, Tone> = { success: 'good', warning: 'warn', error: 'bad' }

// The score ring fills once on load: the page's single state transition, and
// the only place mono type appears outside code.
export function ScoreRing({ value, size = 128 }: { value: number; size?: number }) {
  const reduce = useReducedMotion()
  const mv = useMotionValue(reduce ? value : 0)
  const text = useTransform(mv, (v) => Math.round(v).toString())
  const r = 46
  const circ = 2 * Math.PI * r
  const dash = useTransform(mv, (v) => circ * (1 - Math.max(0, Math.min(100, v)) / 100))
  useEffect(() => {
    if (reduce) {
      mv.set(value)
      return
    }
    const c = animate(mv, value, { duration: 0.7, ease })
    return () => c.stop()
  }, [value, reduce, mv])
  const color = `${band(value).color}.main`
  return (
    <Box sx={{ position: 'relative', width: size, height: size, flex: 'none', color }}>
      <svg viewBox="0 0 100 100" width={size} height={size} style={{ transform: 'rotate(-90deg)' }} aria-hidden>
        <circle cx="50" cy="50" r={r} fill="none" stroke="currentColor" strokeOpacity="0.15" strokeWidth="6" />
        <motion.circle cx="50" cy="50" r={r} fill="none" stroke="currentColor" strokeWidth="6" strokeLinecap="round" strokeDasharray={circ} style={{ strokeDashoffset: dash }} />
      </svg>
      <Box sx={{ position: 'absolute', inset: 0, display: 'grid', placeItems: 'center' }}>
        <motion.span style={{ fontFamily: mono, fontSize: size * 0.34, fontWeight: 500, letterSpacing: '-0.04em', lineHeight: 1 }}>{text}</motion.span>
      </Box>
    </Box>
  )
}

export function ScoreHeader({ r, compact = false }: { r: Rating; compact?: boolean }) {
  const b = band(r.Overall.Score)
  const guess = buyerLine(r.Profile)
  return (
    <Stack direction="row" sx={{ alignItems: 'center', gap: compact ? 2.5 : 3.5 }}>
      <ScoreRing value={r.Overall.Score} size={compact ? 88 : 128} />
      <Box sx={{ minWidth: 0 }}>
        <Stack direction="row" sx={{ alignItems: 'center', gap: 1.25, flexWrap: 'wrap' }}>
          <Typography
            variant={compact ? 'h3' : 'h2'}
            component={compact ? 'p' : 'h1'}
            sx={{ fontSize: compact ? undefined : { xs: 22, sm: 28 }, wordBreak: 'break-word', minWidth: 0 }}
          >
            {r.Domain}
          </Typography>
          <Tag tone={bandTone[b.color]}>{b.label}</Tag>
        </Stack>
        {r.Headline && (
          <Typography sx={{ fontSize: compact ? 15 : 16, lineHeight: 1.5, mt: 1, maxWidth: '62ch' }}>{r.Headline}</Typography>
        )}
        <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>
          Named in {r.Overall.Mentioned} of {r.Overall.Attempted} AI answers.
        </Typography>
        {guess && <Typography variant="body2" color="text.secondary" sx={{ mt: 1, maxWidth: '62ch' }}>{guess}</Typography>}
        {measuredFor(r) && <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>{measuredFor(r)}</Typography>}
      </Box>
    </Stack>
  )
}

// The per-engine numbers are a table, not a loose strip: same anatomy as every
// other table in the product.
export function EngineStrip({ r }: { r: Rating }) {
  return (
    <Table size="small">
      <TableHead>
        <TableRow>
          <TableCell>Engine</TableCell>
          <TableCell>Score</TableCell>
          <TableCell align="right">Visible in</TableCell>
        </TableRow>
      </TableHead>
      <TableBody>
        {r.PerEngine.map((e) => (
          <TableRow key={e.Engine}>
            <TableCell><EngineName engine={e.Engine} size={18} bold /></TableCell>
            {e.Attempted === 0 ? (
              <TableCell colSpan={2} sx={{ color: 'text.disabled' }}>no result</TableCell>
            ) : (
              <>
                <TableCell><MetricCell value={e.Score} tone={`${band(e.Score).color}.main`} /></TableCell>
                <TableCell align="right" sx={tabular}>{e.Mentioned}/{e.Attempted}</TableCell>
              </>
            )}
          </TableRow>
        ))}
      </TableBody>
    </Table>
  )
}

// The ONE way a gain is rendered. Two hand-rolled copies of this shape used
// to exist — one in Overview's "what do I change" row, one in the Fixes
// bucket header — which is why the ink rule reached only some of them and a
// fixed 56px column reached none.
//
// `pts` never leaves its number: the pair is one unbreakable token, and the
// box reserves `8ch` of the mono face so "+8", "+11" and "+100" all occupy
// the same column and the rows keep a shared baseline. `ch` is exact here
// because `tabular` sets the monospace face, where every glyph is one advance.
//
// Ink, always. `+11 pts` is a measurement, not good news — green made it the
// third unrelated hue on a page whose system has one accent.
//
// Not on the free page: a visitor cannot act on a points figure and it reads
// as a promise (spec/26 §2, "what leaves the page").
export function Gain({ points, size = 'md' }: { points: number; size?: 'sm' | 'md' }) {
  return (
    <Box component="span" sx={{
      display: 'inline-block', minWidth: '8ch', whiteSpace: 'nowrap',
      fontWeight: 500, fontSize: size === 'sm' ? 12 : 13, ...tabular,
    }}>
      +{points || 0} pts
    </Box>
  )
}

function grid(r: Rating): Result[][] {
  const engines = r.PerEngine.map((e) => e.Engine)
  const key = (e: string, q: string) => `${e} ${q}`
  const byKey = new Map(r.Results.map((res) => [key(res.Engine, res.Query), res]))
  return r.Queries.map((q) => engines.map((e) => byKey.get(key(e, q)) ?? ({ Engine: e, Query: q, Missing: true } as Result)))
}

// The tick means NAMED, which is what the heading over this grid says. It
// used to mean Mentioned — named OR cited — so a page could print "Named in 0
// of 6" above a grid of green ticks. Three words, never mixed (spec/26 §0);
// a rating stored before spec 15 has no Named and keeps the older fact.
export function QueryGrid({ r, limit }: { r: Rating; limit?: number }) {
  const engines = r.PerEngine.map((e) => e.Engine)
  const rows = grid(r)
  const shown = limit ? rows.slice(0, limit) : rows
  return (
    <Box sx={{ overflowX: 'auto' }}>
      <Table size="small">
        <TableHead>
          <TableRow>
            <TableCell>Query</TableCell>
            {engines.map((e) => (
              <TableCell key={e} align="center">
                <Stack direction="row" sx={{ justifyContent: 'center' }}>
                  <EngineName engine={e} size={15} bold />
                </Stack>
              </TableCell>
            ))}
          </TableRow>
        </TableHead>
        <TableBody>
          {shown.map((cells, i) => (
            <TableRow key={i}>
              <TableCell sx={{ minWidth: 200, whiteSpace: 'normal' }}>{r.Queries[i]}</TableCell>
              {cells.map((c) => (
                <TableCell key={c.Engine} align="center" sx={tabular}>
                  {c.Missing ? (
                    <Box component="span" sx={{ color: 'text.disabled' }}>–</Box>
                  ) : (c.Named ?? c.Mentioned) ? (
                    <Box component="span" sx={{ color: 'success.main', display: 'inline-flex', alignItems: 'center', gap: 0.25 }}>
                      <CheckRoundedIcon sx={{ fontSize: 14 }} />#{c.Position}
                    </Box>
                  ) : (
                    <CloseRoundedIcon sx={{ fontSize: 14, color: 'error.main', verticalAlign: 'middle' }} />
                  )}
                </TableCell>
              ))}
            </TableRow>
          ))}
        </TableBody>
      </Table>
      {limit && rows.length > limit && (
        <Typography variant="body2" color="text.secondary" sx={{ mt: 1.5 }}>and {rows.length - limit} more queries</Typography>
      )}
    </Box>
  )
}

// The four stats of the claim screen (Overview's Reveal). The free result page
// does NOT carry these: its "points available from fixes" is the figure spec/26
// §2 takes off that page.
export function ResultStats({ r }: { r: Rating }) {
  const b = band(r.Overall.Score)
  const totalGain = (r.Fixes ?? []).reduce((a, f) => a + (f.EstGain || 0), 0)
  const ahead = (r.Competitors ?? []).filter((c) => c.Mentions > r.Overall.Mentioned).length
  const claims = r.Claims?.length ?? 0
  return (
    <StatRow>
      <Stat label="answers name you" value={`${r.Overall.Mentioned}/${r.Overall.Attempted}`} tone={`${b.color}.main`} />
      <Stat label={ahead === 1 ? 'competitor named more' : 'competitors named more'} value={String(ahead)} tone={ahead ? 'error.main' : 'success.main'} />
      <Stat label="points available from fixes" value={`+${totalGain}`} />
      <Stat label={claims === 1 ? 'wrong claim about you' : 'wrong claims about you'} value={String(claims)} tone={claims ? 'warning.main' : 'success.main'} />
    </StatRow>
  )
}

// ---------------------------------------------------------------------------
// The free rating result, spec/26 §2. Above the fold, in this order: the
// verdict line · the three counts · the rival who wins · one question lost in
// full · the move, locked · the offer. Below it, what the page carried before.
//
// Three words, never mixed (spec/26 §0): Recommended is named FIRST, Named is
// named in the text, Cited is the site read as a source. The fourth word is
// not used here at all.
// ---------------------------------------------------------------------------

// Answers that named a brand which is not us. Mirrors report.rivalAnswers in
// Go, which the Monday mail counts the same way: Brands is the judge's
// ordered list and Position is our place in it, so the others are the list
// minus us.
function rivalAnswers(rows: Result[]): number {
  return rows.filter((x) => {
    const brands = x.Brands?.length ?? 0
    const us = (x.Named ?? x.Mentioned) && x.Position > 0 && x.Position <= brands ? 1 : 0
    return brands - us > 0
  }).length
}

// Share of voice, five rows, you among them. A run stored before spec 21 has
// no ShareOfVoice, and the competitor counts are the same fact in a smaller
// shape, so the list is built from those instead of showing nothing.
function shareRows(r: Rating, named: number): SOVRow[] {
  const rows: SOVRow[] = r.ShareOfVoice?.length
    ? [...r.ShareOfVoice]
    : [
      ...(r.Competitors ?? []).map((c) => ({ Brand: c.Name, Own: false, ByEngine: {}, Total: c.Mentions })),
      { Brand: r.Profile.name || r.Domain, Own: true, ByEngine: {}, Total: named },
    ]
  rows.sort((a, b) => b.Total - a.Total || a.Brand.localeCompare(b.Brand))
  const five = rows.slice(0, 5)
  // You are the point of the table. Outside the top five you take the last
  // row rather than being left off it.
  const own = rows.find((x) => x.Own)
  if (own && !five.some((x) => x.Own)) five[Math.max(0, five.length - 1)] = own
  return five
}

// A brand's real mark, on the public page only (see SiteMark for why there).
// A share-of-voice row carries a NAME, never a domain, and a guessed
// `${name}.com` would print a stranger's logo beside a brand. So the mark is
// only ever one the run itself vouches for: yours is the rated domain, an
// assistant is its vendor mark from this repository, and anyone else is a
// host the engines cited whose label IS the brand's name ("Mem0" and
// mem0.ai, "River City Bicycles" and rivercitybicycles.com). No match keeps
// the monogram.
// ponytail: exact label match only, so "Notion Labs" misses notion.so; carry
// a domain per competitor from the judge if the misses start to show.
const assistants: Record<string, string> = {
  chatgpt: 'chatgpt', openai: 'chatgpt', claude: 'claude', anthropic: 'claude',
  gemini: 'gemini', googlegemini: 'gemini', perplexity: 'perplexity', perplexityai: 'perplexity',
}
const squash = (s: string) => s.toLowerCase().replace(/[^a-z0-9]/g, '')

function brandHost(name: string, hosts: string[]): string | undefined {
  const n = squash(name)
  if (n.length < 3) return undefined
  return hosts
    .filter((h) => h.replace(/^www\./, '').split('.').slice(0, -1).some((l) => squash(l) === n))
    .sort((a, b) => a.length - b.length)[0]
}

function brandMark(row: SOVRow, r: Rating, size = 20): React.ReactNode {
  if (row.Own) return <SiteMark domain={r.Domain} size={size} />
  const engine = assistants[squash(row.Brand)]
  if (engine) return <EngineLogo engine={engine} size={size} />
  const host = brandHost(row.Brand, (r.Sources ?? []).filter((x) => !x.Own).map((x) => x.Host))
  return host ? <SiteMark domain={host} size={size} own={false} /> : undefined
}

// The winner's name, marked, in an engine's own words. The text is untrusted
// engine output: it is rendered as text, and only the name is wrapped.
function Marked({ text, name }: { text: string; name: string }) {
  const low = name.trim().toLowerCase()
  if (!low) return <>{text}</>
  const out: React.ReactNode[] = []
  let rest = text
  for (let i = rest.toLowerCase().indexOf(low); i >= 0; i = rest.toLowerCase().indexOf(low)) {
    out.push(rest.slice(0, i))
    out.push(
      <mark key={out.length} className="rounded-sm bg-sunken px-1 font-medium text-ink">
        {rest.slice(i, i + low.length)}
      </mark>
    )
    rest = rest.slice(i + low.length)
  }
  out.push(rest)
  return <>{out}</>
}

// ratedAgo is how old a rating reads on its page: whole days elapsed for a
// month, then the date. internal/api/pages.go ratedAgo is the same rule.
export function ratedAgo(created: string, now = Date.now()): string {
  const days = Math.floor((now - Date.parse(created)) / 86_400_000)
  if (days < 1) return 'today'
  if (days === 1) return 'yesterday'
  if (days < 30) return `${days} days ago`
  return new Date(created).toLocaleDateString('en-GB', { day: 'numeric', month: 'long', year: 'numeric', timeZone: 'UTC' })
}

// `fullHref` is set for a reader who can open the full report, and only then.
// Everyone else gets the plans in a dialog, on this page: the CTA used to
// send them to /r/:slug/full to be told there, a page later, that it costs
// $129 — one plan, when three are sold. `paywall` opens that dialog on
// arrival, for a reader the full report's 402 sent back here.
// `created` is the run date for the head row; `shared` is set when the rate
// call handed back someone else's rating (spec/34 §3).
export default function ResultView({ r, lost, fullHref, opportunitiesTotal = 0, paywall = false, created, shared = false }: {
  r: Rating; lost?: Lost | null; fullHref?: string; opportunitiesTotal?: number; paywall?: boolean; created?: string; shared?: boolean
}) {
  const [plans, setPlans] = useState(paywall)
  const b = band(r.Overall.Score)
  const guess = buyerLine(r.Profile)
  const answered = r.Results.filter((x) => !x.Missing)
  const attempted = answered.length || r.Overall.Attempted
  const named = answered.filter((x) => x.Named ?? x.Mentioned).length
  const recommended = r.Overall.Recommended ?? answered.filter((x) => x.Recommended).length
  const cited = r.Overall.Cited ?? answered.filter((x) => x.Cited).length
  const rivals = rivalAnswers(answered)

  // The sentence for when the three counts disagree.
  const disagree =
    named > 0 && cited === 0 ? 'Engines name you but never read your site.'
      : named > 0 && recommended === 0 ? 'Engines name you, but never first.'
        : cited > 0 && named === 0 ? 'Engines read your site without naming you in the answer.'
          : null

  const five = shareRows(r, named)
  const top = five.find((x) => !x.Own)
  const sovMax = Math.max(1, ...five.map((x) => x.Total))

  // The move: the first fix, its effort, and one line of why built from what
  // the run measured — never the fix itself, which is behind the lock.
  const move = r.Fixes?.[0]
  const moveQuery = move?.Queries?.[0]
  const moveWinner = move?.Displaces || (moveQuery ? r.Diagnoses?.find((d) => d.Query === moveQuery)?.Winners?.[0] : '')
  const moreQueries = (move?.Queries?.length ?? 0) - 1

  return (
    <Stack sx={{ gap: 5 }}>
      {/* 1 · the verdict, and 2 · the three counts under it. */}
      <div className="flex min-w-0 flex-col gap-3">
        {/* From `lg` the three counts stand beside the verdict instead of
            under it. Under it, the verdict's 62ch measure ended halfway across
            an 84rem card and the right half was bare paper; the counts are
            the verdict's evidence, so they take that half. The InsetGroup is
            auto-fit, so a 300px column stacks it with no second layout. */}
        <div className="grid min-w-0 overflow-hidden rounded-md border border-rule bg-card lg:grid-cols-[minmax(0,1fr)_300px]">
          <div className="grid min-w-0 content-start gap-5 p-5 md:grid-cols-[auto_minmax(0,1fr)] md:gap-10">
            <div className="min-w-0">
              <Figure label="Score" value={r.Overall.Score} unit="/100" size={64} />
              <div className="mt-3"><Badge tone={bandTone[b.color]}>{b.label}</Badge></div>
              {created && <p className="mt-2 text-sm text-muted-foreground">Rated {ratedAgo(created)}</p>}
            </div>
            <div className="min-w-0">
              {/* The verdict line, spec/26 §2.1. The domain is said once: it is
                  the subject of the sentence, not a label above it. */}
              <h1 className="flex min-w-0 items-center gap-2.5 text-[22px] font-normal leading-tight tracking-[-0.018em] sm:text-[26px]">
                <SiteMark domain={r.Domain} size={26} />
                <span className="min-w-0 break-words">{r.Domain} scores {r.Overall.Score} of 100</span>
              </h1>
              <p className="mt-2 max-w-[62ch] text-[17px] leading-relaxed">
                Named in {named} of {attempted} answers; competitors appear in {rivals}.
              </p>
              {r.Headline && <p className="mt-2 max-w-[72ch] text-sm text-muted-foreground">{r.Headline}</p>}
              {guess && <p className="mt-2 max-w-[72ch] text-sm text-muted-foreground">{guess}</p>}
              {measuredFor(r) && <p className="mt-2 text-sm text-muted-foreground">{measuredFor(r)}</p>}
            </div>
          </div>
          <InsetGroup min={210} className="lg:auto-rows-fr lg:[&>*]:content-center">
            <Figure label="Recommended" value={recommended} unit={`of ${attempted}`} size={24}
              note="Named first in the answer" />
            <Figure label="Named" value={named} unit={`of ${attempted}`} size={24}
              note="Named anywhere in the text" />
            <Figure label="Cited" value={cited} unit={`of ${attempted}`} size={24}
              note="Your site read as a source" />
          </InsetGroup>
        </div>
        {shared && created && (
          <div className="flex min-w-0 flex-wrap items-center gap-3">
            <p className="text-sm">Someone rated this site {ratedAgo(created)}; this is that rating.</p>
            {!fullHref && <Button onClick={() => setPlans(true)}>Rate it fresh and track it every Monday</Button>}
          </div>
        )}
        {disagree && <p className="text-sm text-muted-foreground">{disagree}</p>}
        {/* Coverage on every report (spec/26 §0). A free rating promises no
            next run, so it does not mention one. */}
        <p className="text-sm text-muted-foreground">{coverageLine(r)}</p>
      </div>

      {r.Overall.Unreliable && (
        <Alert severity="warning">Fewer than half the engine calls succeeded, so treat this score as indicative.</Alert>
      )}

      {/* 3 · the rival who wins, then the table. */}
      <Panel
        titleAs="h2"
        title="Who wins instead"
        sub={top ? `${top.Brand} is named in ${top.Total} of ${attempted} answers.` : undefined}
      >
        {five.length ? (
          <BarRows
            label="Share of voice"
            rows={five.map((row, i) => ({
              key: row.Brand,
              pct: (100 * row.Total) / sovMax,
              own: row.Own,
              label: (
                <span className="flex min-w-0 items-center gap-2">
                  <span className="w-4 flex-none text-right font-mono tabular-nums text-faint">{i + 1}</span>
                  <BrandRow name={row.Brand} own={row.Own} bold={row.Own} mark={brandMark(row, r)} suffix={row.Own ? <Tag tone="you">you</Tag> : undefined} />
                </span>
              ),
              value: <span className="text-muted-foreground">{row.Total}</span>,
            }))}
          />
        ) : (
          <p className="text-sm text-muted-foreground">No brands were named in these answers.</p>
        )}
      </Panel>

      {/* 4 · one question you lose, in full. */}
      <Panel titleAs="h2" title="One question you lose" sub={lost ? `${engineShort[lost.Engine] ?? lost.Engine} answered this one` : undefined}>
        {lost ? (
          <div className="min-w-0">
            <p className="max-w-[62ch] text-[17px] leading-snug">&ldquo;{lost.Query}&rdquo;</p>
            <p className="mt-1.5 text-sm text-muted-foreground">
              <span className="text-ink">{lost.Winner}</span> is named here. You are not.
            </p>
            <blockquote className="mt-3 min-w-0 border-l-2 border-rule pl-3 text-sm leading-relaxed text-muted-foreground">
              &hellip;<Marked text={lost.Excerpt} name={lost.Winner} />&hellip;
            </blockquote>
            {lost.Page && (
              <p className="mt-3 flex min-w-0 flex-wrap items-center gap-x-1.5 gap-y-1 text-sm text-muted-foreground">
                It cited <SiteMark domain={pageHost(lost.Page)} size={16} own={false} />
                <PageLink url={lost.Page} host={pageHost(lost.Page)} />
              </p>
            )}
          </div>
        ) : (
          <p className="text-sm text-muted-foreground">
            {named === attempted && attempted > 0
              ? 'Every answer in this run named you, so there is no lost question to quote.'
              : 'This rating was stored without the answer text, so there is no passage to quote.'}
          </p>
        )}
      </Panel>

      {/* 5 · the move, locked. */}
      <Panel titleAs="h2" title="This week&rsquo;s move">
        {move ? (
          <div className="min-w-0">
            <div className="flex min-w-0 flex-wrap items-baseline gap-x-2 gap-y-1.5">
              <h3 className="min-w-0 text-base font-medium leading-snug">{move.Title}</h3>
              {move.Effort && <Badge tone="outline">{move.Effort}</Badge>}
            </div>
            {moveQuery && (
              <p className="mt-2 max-w-[75ch] text-sm text-muted-foreground">
                <span className="text-ink">&ldquo;{moveQuery}&rdquo;</span>
                {moveWinner ? ` · ${moveWinner} is named there` : ' · no engine named you there'}
                {moreQueries > 0 ? `, and ${moreQueries} more ${moreQueries === 1 ? 'question' : 'questions'} like it` : ''}.
              </p>
            )}
            {!moveQuery && moveWinner && (
              <p className="mt-2 max-w-[75ch] text-sm text-muted-foreground">{moveWinner} is named where you are not.</p>
            )}
            <p className="mt-3 max-w-[75ch] text-sm">
              The full fix, the page to change and the text to paste come with the plan.
            </p>
          </div>
        ) : (
          <p className="text-sm text-muted-foreground">Nothing obvious to fix. Track it weekly to keep it that way.</p>
        )}
      </Panel>

      {/* 6 · the offer. */}
      <Panel titleAs="h2" title={`Track ${r.Domain}`}>
        <div className="min-w-0">
          <p className="max-w-[62ch] text-[17px] leading-relaxed">
            Track the questions your buyers actually ask, see why rivals win them, get every fix with
            the text to paste, then see whether it moved.
          </p>
          <div className="mt-4 flex min-w-0 flex-wrap items-center gap-3">
            {fullHref ? (
              <Button asChild size="lg"><RouterLink to={fullHref}>Open the full report</RouterLink></Button>
            ) : (
              <Button size="lg" onClick={() => setPlans(true)}>Track {r.Domain}</Button>
            )}
            <p className="text-sm text-muted-foreground">
              Plans start at {PLANS[0].price}. The first run starts as soon as you approve your questions.
            </p>
          </div>
        </div>
      </Panel>

      <PlansDialog open={plans} onOpenChange={setPlans} domain={r.Domain} />

      {/* Below the fold, as today. */}
      <Card sx={{ p: 0, overflow: 'hidden' }}><EngineStrip r={r} /></Card>

      <Box>
        <Typography variant="h3" component="h2" sx={{ mb: 1.5 }}>What buyers ask, and who gets named</Typography>
        <Card sx={{ p: 0, overflow: 'hidden' }}><QueryGrid r={r} /></Card>
      </Box>

      <Box>
        <Card>
          <Typography variant="h4" component="h2" sx={{ mb: 1.5 }}>Where engines get their answers</Typography>
          {r.Sources?.length ? (
            <Stack sx={{ gap: 0 }}>
              {r.Sources.slice(0, 5).map((s, i) => (
                <Stack key={s.Host} direction="row" sx={{
                  alignItems: 'center', justifyContent: 'space-between', gap: 2, py: 1,
                  borderBottom: i < Math.min(r.Sources!.length, 5) - 1 ? 1 : 0, borderColor: 'divider',
                }}>
                  <Stack direction="row" sx={{ alignItems: 'center', gap: 1, minWidth: 0 }}>
                    <SiteMark domain={s.Host} size={16} own={s.Own} />
                    <Typography noWrap>{s.Host}</Typography>
                    {s.Own && <Tag tone="you">yours</Tag>}
                  </Stack>
                  <Typography variant="body2" color="text.secondary" sx={tabular}>{s.Count}</Typography>
                </Stack>
              ))}
            </Stack>
          ) : (
            <Typography color="text.secondary">No sources were cited.</Typography>
          )}
        </Card>
        <EarnTeaser list={r.Opportunities ?? []} total={opportunitiesTotal} />
      </Box>
    </Stack>
  )
}

// ---------------------------------------------------------------------------
// Loading. The page used to wait behind ONE 320px grey slab, which says
// "something" and then jumps to a layout it gave no hint of. These are the
// page's own boxes — the same grid, the same panels, the same row heights —
// with bones where the words go, so the content lands where the eye already
// is and nothing moves when it does. Anything that changes the layout above
// changes it here.
// ---------------------------------------------------------------------------

// A panel with its head band drawn and bones in the body.
export function PanelSkeleton({ children, sub = true }: { children: React.ReactNode; sub?: boolean }) {
  return (
    <section className="flex min-w-0 flex-col overflow-hidden rounded-md border border-rule bg-card">
      <header className="border-b border-rule px-4 py-3">
        <Skeleton className="h-[22px] w-44 max-w-full" />
        {sub && <Skeleton className="mt-1.5 h-4 w-64 max-w-full" />}
      </header>
      <div className="min-w-0 p-4">{children}</div>
    </section>
  )
}

function FigureSkeleton({ size }: { size: number }) {
  return (
    <div className="min-w-0">
      <Skeleton className="h-3 w-24" />
      <Skeleton className="mt-1.5" style={{ height: size, width: size * 1.6 }} />
      {size < 40 && <Skeleton className="mt-2 h-4 w-40 max-w-full" />}
    </div>
  )
}

export function ResultSkeleton() {
  return (
    <div className="flex min-w-0 flex-col gap-10">
      <span className="sr-only" role="status">Loading the rating</span>
      <div className="flex min-w-0 flex-col gap-3">
        <div className="grid min-w-0 overflow-hidden rounded-md border border-rule bg-card lg:grid-cols-[minmax(0,1fr)_300px]">
          <div className="grid min-w-0 content-start gap-5 p-5 md:grid-cols-[auto_minmax(0,1fr)] md:gap-10">
            <div className="min-w-0">
              <FigureSkeleton size={64} />
              <Skeleton className="mt-3 h-[22px] w-24" />
            </div>
            <div className="min-w-0">
              <Skeleton className="h-8 w-80 max-w-full" />
              <Skeleton className="mt-3 h-5 w-[28rem] max-w-full" />
              <Skeleton className="mt-3 h-4 w-full max-w-[72ch]" />
              <Skeleton className="mt-2 h-4 w-3/4 max-w-[60ch]" />
            </div>
          </div>
          <InsetGroup min={210} className="lg:auto-rows-fr lg:[&>*]:content-center">
            <FigureSkeleton size={24} />
            <FigureSkeleton size={24} />
            <FigureSkeleton size={24} />
          </InsetGroup>
        </div>
        <Skeleton className="h-4 w-96 max-w-full" />
      </div>

      {/* Who wins instead: five bars, the same 36px rows and 4px gaps. */}
      <PanelSkeleton>
        <div className="flex min-w-0 flex-col gap-1">
          {[100, 78, 78, 62, 18].map((w, i) => (
            <Skeleton key={i} className="h-9 rounded-sm" style={{ width: `${w}%` }} />
          ))}
        </div>
      </PanelSkeleton>

      {/* One question you lose: the question, who is named, the passage. */}
      <PanelSkeleton>
        <Skeleton className="h-6 w-[32rem] max-w-full" />
        <Skeleton className="mt-2.5 h-4 w-56 max-w-full" />
        <div className="mt-3 border-l-2 border-rule pl-3">
          <Skeleton className="h-4 w-full max-w-[70ch]" />
          <Skeleton className="mt-2 h-4 w-2/3 max-w-[48ch]" />
        </div>
      </PanelSkeleton>

      {/* This week's move. */}
      <PanelSkeleton sub={false}>
        <Skeleton className="h-5 w-96 max-w-full" />
        <Skeleton className="mt-3 h-4 w-full max-w-[75ch]" />
        <Skeleton className="mt-2 h-4 w-80 max-w-full" />
      </PanelSkeleton>

      {/* The offer: the pitch, then the button and its line. */}
      <PanelSkeleton sub={false}>
        <Skeleton className="h-5 w-full max-w-[62ch]" />
        <Skeleton className="mt-2 h-5 w-1/2 max-w-[40ch]" />
        <div className="mt-4 flex min-w-0 flex-wrap items-center gap-3">
          <Skeleton className="h-10 w-44" />
          <Skeleton className="h-4 w-72 max-w-full" />
        </div>
      </PanelSkeleton>

      <TableSkeleton rows={5} />
    </div>
  )
}

// A table's bones: a head band and `rows` rows of a name and two figures.
export function TableSkeleton({ rows }: { rows: number }) {
  return (
    <div className="min-w-0 overflow-hidden rounded-md border border-rule bg-card">
      <div className="border-b border-rule px-4 py-2.5"><Skeleton className="h-4 w-20" /></div>
      {Array.from({ length: rows }, (_, i) => (
        <div key={i} className="flex min-w-0 items-center gap-3 border-b border-rule px-4 py-2.5 last:border-b-0">
          <Skeleton className="size-[18px] flex-none rounded-sm" />
          <Skeleton className="h-4 w-28" />
          <Skeleton className="ml-auto h-4 w-10" />
          <Skeleton className="h-4 w-12" />
        </div>
      ))}
    </div>
  )
}

// measuredFor names the market the rating asked in, so a wrong inference is
// visible and the visitor can rate again with the right one. Null when none.
function measuredFor(r: Rating): string | null {
  const { country, language } = r.Profile
  if (!country) return null
  return `Measured for buyers in ${marketName(COUNTRIES, country)}` + (language ? `, in ${marketName(LANGUAGES, language)}` : '')
}

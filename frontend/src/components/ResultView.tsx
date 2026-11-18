import { useEffect, useState } from 'react'
import { Box, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import CheckRoundedIcon from '@mui/icons-material/CheckRounded'
import CloseRoundedIcon from '@mui/icons-material/CloseRounded'
import { motion, useMotionValue, useTransform, animate, useReducedMotion } from 'motion/react'
import { Link as RouterLink } from 'react-router-dom'
import { Skeleton } from '@/components/ui/skeleton'
import { band, buyerLine, citedIn, engineShort, kindLabel, pageHost, type Lost, type Rating, type Result, type SOVRow } from '../api'
import { coverageLine } from '../overview'
import { PLANS } from '../plan'
import { COUNTRIES, LANGUAGES, marketName } from '../markets'
import { ease, mono } from '../theme'
import { EngineLogo, EngineName } from './EngineLogo'
import { BrandMark, MetricCell, PageLink, SiteMark, Stat, StatRow, Tag, tabular } from './ui'
import { PlansDialog } from './PlansDialog'
import type { Tone } from '../theme'
import '../pages/fonts.css'
import '../pages/landing.css'
import '../pages/report.css'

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

const tagTone: Record<string, string> = { success: 'win', warning: 'amber', error: 'lose' }
const effortLabel: Record<string, string> = { S: 'Small job', M: 'Medium job', L: 'Large job' }

// An engine's answer is Markdown; the excerpt is a slice of it, so it can open
// mid-table. The marks are dropped and the words kept, in their order.
function plain(text: string): string {
  return text
    .replace(/\|\s*:?-{2,}:?\s*(?=\|)/g, '')
    .replace(/\*\*|__|`|#{1,6}\s/g, '')
    .replace(/\s*\|\s*(\|\s*)*/g, ' · ')
    .replace(/\s{2,}/g, ' ')
    .replace(/\s*\(\[[^\]]*$/, '')
    .replace(/^[a-z]\S*\s/, '')
    .replace(/^[\s·]+|[\s·]+$/g, '')
}

function CopyLink() {
  const [ok, setOk] = useState(false)
  return (
    <button type="button" className="btn btn-line btn-sm" onClick={() => {
      navigator.clipboard.writeText(window.location.href).then(() => {
        setOk(true)
        setTimeout(() => setOk(false), 1500)
      })
    }}>
      {ok ? 'Copied' : 'Copy link'}
    </button>
  )
}

// `fullHref` is set for a reader who can open the full report, and only then.
// Everyone else gets the plans in a dialog, on this page: the CTA used to
// send them to /r/:slug/full to be told there, a page later, that it costs
// $129 — one plan, when three are sold. `paywall` opens that dialog on
// arrival, for a reader the full report's 402 sent back here.
// `created` is the run date for the head row; `shared` is set when the rate
// call handed back someone else's rating (spec/34 §3).
//
// Drawn in the landing's system (2026-11-19), so it sits inside a
// `.wk-landing` element: the page a visitor reaches from "See a real report"
// used to be the dashboard's panels under the landing's header.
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
  const pct = (n: number) => `${attempted ? (100 * n) / attempted : 0}%`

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

  const engines = r.PerEngine.map((e) => e.Engine)
  const rows = grid(r)
  const sources = (r.Sources ?? []).slice(0, 5)
  const srcMax = Math.max(1, ...sources.map((s) => s.Count))
  const opps = r.Opportunities ?? []
  const moreOpps = opportunitiesTotal - opps.length
  const market = measuredFor(r)

  const cta = fullHref
    ? <RouterLink className="btn btn-ink" to={fullHref}>Open the full report</RouterLink>
    : <button type="button" className="btn btn-ink" onClick={() => setPlans(true)}>Track {r.Domain}</button>

  return (
    <div className="wk-landing rp">
      {/* 1 · the verdict, and 2 · the three counts beside the score. */}
      <header className="rp-head">
        <p className="kicker">AI visibility report{created ? ` · Rated ${ratedAgo(created)}` : ''}</p>
        {/* The verdict line, spec/26 §2.1. The domain is said once: it is the
            subject of the sentence, not a label above it. */}
        <h1><SiteMark domain={r.Domain} size={44} /><span>{r.Domain} scores {r.Overall.Score} of 100</span></h1>
        <p className="rp-lead">Named in {named} of {attempted} answers; competitors appear in {rivals}.</p>
      </header>

      {shared && created && (
        <div className="rp-note rp-shared">
          <p>Someone rated this site {ratedAgo(created)}; this is that rating.</p>
          {!fullHref && <button type="button" className="btn btn-ink btn-sm" onClick={() => setPlans(true)}>Rate it fresh and track it every Monday</button>}
        </div>
      )}
      {r.Overall.Unreliable && (
        <p className="rp-note rp-warn" role="alert">Fewer than half the engine calls succeeded, so treat this score as indicative.</p>
      )}

      <div className="sc-card rp-score">
        <div className="sc-total">
          <p className="sc-big">{r.Overall.Score}<small>/100</small></p>
          <p><em className={`tag ${tagTone[b.color]}`}>{b.label}</em></p>
        </div>
        <div className="rp-right">
        {r.Headline && <p className="rp-headline">{r.Headline}</p>}
        <ol className="sc-parts">
          <li><p className="sc-n">{recommended}<small>of {attempted}</small></p><span className="meter" aria-hidden="true"><i style={{ width: pct(recommended) }}></i></span><h2>Recommended</h2><p>Named first in the answer</p></li>
          <li><p className="sc-n">{named}<small>of {attempted}</small></p><span className="meter" aria-hidden="true"><i style={{ width: pct(named) }}></i></span><h2>Named</h2><p>Named anywhere in the text</p></li>
          <li><p className="sc-n">{cited}<small>of {attempted}</small></p><span className="meter" aria-hidden="true"><i style={{ width: pct(cited) }}></i></span><h2>Cited</h2><p>Your site read as a source</p></li>
        </ol>
        </div>
      </div>
      <div className="rp-fine">
        {disagree && <p>{disagree}</p>}
        {guess && <p>{guess}</p>}
        {market && <p>{market}</p>}
        {/* Coverage on every report (spec/26 §0). A free rating promises no
            next run, so it does not mention one. */}
        <p>{coverageLine(r)}</p>
      </div>

      <div className="rp-duo">
        {/* 3 · the rival who wins, then the table. */}
        <section className="cell st-amber rp-rivals" aria-labelledby="rp-rivals-h">
          <h2 id="rp-rivals-h" className="cell-k">Who wins instead</h2>
          {top && <p className="rp-cell-sub">{top.Brand} is named in {top.Total} of {attempted} answers.</p>}
          {five.length ? (
            <ol className="bars" aria-label="Share of voice">
              {five.map((row, i) => (
                <li key={row.Brand} className={row.Own ? 'you' : undefined}>
                  <span className="rp-brand">
                    <i>{i + 1}</i>
                    {brandMark(row, r, 24) ?? <BrandMark name={row.Brand} size={24} own={row.Own} />}
                    <span className="rp-name">{row.Brand}</span>
                    {row.Own && <em className="tag">you</em>}
                  </span>
                  <span className="meter" aria-hidden="true"><i style={{ width: `${(100 * row.Total) / sovMax}%` }}></i></span>
                  <b>{row.Total}</b>
                </li>
              ))}
            </ol>
          ) : (
            <p className="rp-cell-sub">No brands were named in these answers.</p>
          )}
        </section>

        {/* 4 · one question you lose, in full. */}
        <section className="cell st-ink rp-lost" aria-labelledby="rp-lost-h">
          <h2 id="rp-lost-h" className="cell-k">One question you lose</h2>
          {lost ? (
            <>
              <article className="chat" aria-label={`${engineShort[lost.Engine] ?? lost.Engine}'s answer`}>
                <header><EngineLogo engine={lost.Engine} size={22} />{engineShort[lost.Engine] ?? lost.Engine}</header>
                <p className="ask">{lost.Query}</p>
                <blockquote className="rp-excerpt">&hellip;<Marked text={plain(lost.Excerpt)} name={lost.Winner} />&hellip;</blockquote>
                {lost.Page && (
                  <p className="rp-cited">
                    It cited <SiteMark domain={pageHost(lost.Page)} size={16} own={false} />
                    <PageLink url={lost.Page} host={pageHost(lost.Page)} />
                  </p>
                )}
              </article>
              <p className="pin"><em className="tag lose">Not named</em></p>
              <p className="cell-foot"><b>{lost.Winner}</b> is named here. You are not.</p>
            </>
          ) : (
            <p className="cell-s">
              {named === attempted && attempted > 0
                ? 'Every answer in this run named you, so there is no lost question to quote.'
                : 'This rating was stored without the answer text, so there is no passage to quote.'}
            </p>
          )}
        </section>
      </div>

      {/* 5 · the move, locked, and 6 · the offer beside it. */}
      <div className="stage st-sand rp-move">
        <section className="fixcard" aria-labelledby="rp-move-h">
          <p className="fx-top">
            <span id="rp-move-h" role="heading" aria-level={2} className="rp-k">This week&rsquo;s move</span>
            {move?.Effort && <em className="tag amber">{effortLabel[move.Effort] ?? move.Effort}</em>}
          </p>
          {move ? (
            <>
              <h3>{move.Title}</h3>
              {moveQuery && (
                <p className="fx-q">
                  &ldquo;{moveQuery}&rdquo;
                  <span>
                    {moveWinner ? `${moveWinner} is named there` : 'No engine named you there'}
                    {moreQueries > 0 ? `, and ${moreQueries} more ${moreQueries === 1 ? 'question' : 'questions'} like it` : ''}.
                  </span>
                </p>
              )}
              {!moveQuery && moveWinner && <p className="fx-q">{moveWinner} is named where you are not.</p>}
              <p className="rp-lock">
                <svg viewBox="0 0 24 24" aria-hidden="true"><rect x="5" y="11" width="14" height="9" rx="2" /><path d="M8 11V8a4 4 0 0 1 8 0v3" /></svg>
                The full fix, the page to change and the text to paste come with the plan.
              </p>
            </>
          ) : (
            <h3>Nothing obvious to fix. Track it weekly to keep it that way.</h3>
          )}
        </section>
        <section className="rp-offer" aria-labelledby="rp-offer-h">
          <h2 id="rp-offer-h">Track {r.Domain}</h2>
          <p className="sub">
            Track the questions your buyers actually ask, see why rivals win them, get every fix with
            the text to paste, then see whether it moved.
          </p>
          <p className="cta-row">{cta}</p>
          <p className="fine">Plans start at {PLANS[0].price}. The first run starts as soon as you approve your questions.</p>
        </section>
      </div>

      <PlansDialog open={plans} onOpenChange={setPlans} domain={r.Domain} />

      {/* Below the fold: the run in full. */}
      <section className="rp-sec" aria-labelledby="rp-eng-h">
        <h2 id="rp-eng-h">Score by assistant</h2>
        <ul className="rp-engines">
          {r.PerEngine.map((e) => (
            <li key={e.Engine}>
              <p className="rp-eng"><EngineLogo engine={e.Engine} size={26} />{engineShort[e.Engine] ?? e.Engine}</p>
              {e.Attempted === 0 ? (
                <p className="rp-none">No result</p>
              ) : (
                <>
                  <p className="sc-n">{e.Score}<small>/100</small></p>
                  <span className="meter" aria-hidden="true"><i style={{ width: `${e.Score}%` }}></i></span>
                  <p className="rp-vis">Visible in {e.Mentioned} of {e.Attempted} answers</p>
                </>
              )}
            </li>
          ))}
        </ul>
      </section>

      <section className="rp-sec" aria-labelledby="rp-grid-h">
        <h2 id="rp-grid-h">What buyers ask, and who gets named</h2>
        <div className="cmp-card">
          <table className="rp-grid">
            <thead>
              <tr>
                <th scope="col">Question</th>
                {engines.map((e) => (
                  <th key={e} scope="col"><span className="rp-th"><EngineLogo engine={e} size={18} />{engineShort[e] ?? e}</span></th>
                ))}
              </tr>
            </thead>
            <tbody>
              {rows.map((cells, i) => (
                <tr key={i}>
                  <th scope="row">{r.Queries[i]}</th>
                  {cells.map((c) => (
                    <td key={c.Engine}>
                      <span className="rp-td-l" aria-hidden="true"><EngineLogo engine={c.Engine} size={16} />{engineShort[c.Engine] ?? c.Engine}</span>
                      {/* The tick means NAMED, which is what the heading says. */}
                      {c.Missing ? <span className="rp-miss">No answer</span>
                        : (c.Named ?? c.Mentioned) ? <em className="tag win">Named #{c.Position}</em>
                          : <span className="rp-miss">Not named</span>}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      <div className="rp-pair">
        <section className="ab-card" aria-labelledby="rp-src-h">
          <h2 id="rp-src-h">Where engines get their answers</h2>
          {sources.length ? (
            <ul className="rp-list">
              {sources.map((s) => (
                <li key={s.Host} className={s.Own ? 'you' : undefined}>
                  <span className="rp-host"><SiteMark domain={s.Host} size={20} own={s.Own} /><span className="rp-name">{s.Host}</span>{s.Own && <em className="tag">yours</em>}</span>
                  <span className="meter" aria-hidden="true"><i style={{ width: `${(100 * s.Count) / srcMax}%` }}></i></span>
                  <b>{s.Count}</b>
                </li>
              ))}
            </ul>
          ) : (
            <p>No sources were cited.</p>
          )}
        </section>
        {/* The free rating shows the first three pages and says how many it is
            holding back (spec/22 0). */}
        {opps.length > 0 && (
          <section className="ab-card" aria-labelledby="rp-earn-h">
            <h2 id="rp-earn-h">Pages to earn a mention on</h2>
            <ul className="rp-list rp-earn">
              {opps.map((o) => (
                <li key={o.URL}>
                  <span className="rp-host"><SiteMark domain={o.Host} size={20} own={false} /><PageLink url={o.URL} host={o.Host} /></span>
                  <span className="rp-why">{o.Kind !== 'other' && `${kindLabel[o.Kind] ?? o.Kind} · `}{citedIn(o.Answers)}</span>
                </li>
              ))}
            </ul>
            {moreOpps > 0 && <p className="rp-more">and {moreOpps} more with the plan</p>}
          </section>
        )}
      </div>

      <div className="close-stage rp-close">
        <h2>See whether <em>{r.Domain}</em> moves.</h2>
        <p className="cta-row">
          {fullHref
            ? <RouterLink className="btn btn-paper" to={fullHref}>Open the full report</RouterLink>
            : <button type="button" className="btn btn-paper" onClick={() => setPlans(true)}>Track {r.Domain}</button>}
        </p>
        <ul className="assure">
          <li>Asked again every Monday</li>
          <li>Every fix with the text to paste</li>
          <li>Cancel any time</li>
        </ul>
      </div>

      {/* spec/26 §2: what the page says about itself, and the way to send it. */}
      <div className="rp-share">
        <p>Public page. Shows the domain and the score, never your email.</p>
        <CopyLink />
      </div>
    </div>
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

export function ResultSkeleton() {
  return (
    <div className="wk-landing rp">
      <span className="sr" role="status">Loading the rating</span>
      <div className="rp-head">
        <Skeleton className="h-4 w-48" />
        <Skeleton className="mt-4 h-12 w-[36rem] max-w-full" />
        <Skeleton className="mt-4 h-6 w-[26rem] max-w-full" />
      </div>
      <div className="sc-card rp-score">
        <div className="sc-total">
          <Skeleton className="h-32 w-44" />
          <Skeleton className="h-6 w-32" />
        </div>
        <div className="sc-parts">
          {[0, 1, 2].map((i) => <Skeleton key={i} className="h-52 rounded-2xl" />)}
        </div>
      </div>
      <div className="rp-duo">
        <Skeleton className="h-96 rounded-3xl" />
        <Skeleton className="h-96 rounded-3xl" />
      </div>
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

// The Overview's "where you win, where you lose" and "questions that cite
// you" lists (spec/23 §3), derived from the run's results so every stored
// run has them. Ranking rules live here, not in JSX.
import { engineShort, type Fix, type Rating, type Result } from './api'

// "58 of 60 answers; 2 Gemini calls failed and were excluded." Every report
// carries this (spec/26 §0), under the verdict and not on a methodology page,
// so it lives beside the other derivations rather than inside one page.
// `models` overrides the run's own list (the Overview reads the trend's), and
// `tail` is the sentence about the next run, which only a tracked site has.
export function coverageLine(r: Rating, models?: Record<string, string> | null, tail?: string): string {
  const total = r.Results.length
  const failed = r.Results.filter((x) => x.Missing)
  const byEngine = new Map<string, number>()
  for (const x of failed) byEngine.set(x.Engine, (byEngine.get(x.Engine) ?? 0) + 1)
  const parts = [`${total - failed.length} of ${total} answers`]
  if (failed.length) {
    const named = [...byEngine.entries()]
      .map(([e, n]) => `${n} ${engineShort[e] ?? e} ${n === 1 ? 'call' : 'calls'}`)
      .join(', ')
    parts.push(`${named} failed and ${failed.length === 1 ? 'was' : 'were'} excluded`)
  }
  const used = Object.values(models ?? r.Models ?? {}).filter(Boolean)
  if (used.length) parts.push(`Models: ${[...new Set(used)].join(', ')}`)
  if (tail) parts.push(tail)
  return parts.join('; ') + '.'
}

export type Win = { query: string; named: number; attempted: number; position: number }
export type Loss = { query: string; rivals: string[]; attempted: number; searched: number }
export type CitedQuery = { query: string; engines: string[]; url?: string }

// Ratings stored before spec 15 have no Named/Cited split; Mentioned is the
// closest fact they carry.
const named = (x: Result) => x.Named ?? x.Mentioned

function byQuery(results: Result[]): Map<string, Result[]> {
  const m = new Map<string, Result[]>()
  for (const x of results) {
    if (x.Missing) continue
    const list = m.get(x.Query)
    if (list) list.push(x)
    else m.set(x.Query, [x])
  }
  return m
}

// Queries named on at least one engine, most engines first, then the best
// position reached. Position is 1-based and 0 when unknown.
export function wins(results: Result[], n = 10): Win[] {
  const out: Win[] = []
  for (const [query, rs] of byQuery(results)) {
    const hit = rs.filter(named)
    if (!hit.length) continue
    const positions = hit.map((x) => x.Position).filter((p) => p > 0)
    out.push({ query, named: hit.length, attempted: rs.length, position: positions.length ? Math.min(...positions) : 0 })
  }
  return out
    .sort((a, b) => b.named - a.named || (a.position || 99) - (b.position || 99) || a.query.localeCompare(b.query))
    .slice(0, n)
}

// Queries no engine named you on: the crowd you are missing from, biggest
// first, then the ones engines actually searched for. Every brand named
// there is a rival by construction.
export function losses(results: Result[], n = 10): Loss[] {
  const out: Loss[] = []
  for (const [query, rs] of byQuery(results)) {
    if (rs.some(named)) continue
    const count = new Map<string, number>()
    for (const x of rs) for (const b of x.Brands ?? []) count.set(b, (count.get(b) ?? 0) + 1)
    const rivals = [...count.entries()].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0])).map(([b]) => b)
    out.push({ query, rivals, attempted: rs.length, searched: rs.filter((x) => x.Searched).length })
  }
  return out
    .sort((a, b) => b.rivals.length - a.rivals.length || b.searched - a.searched || a.query.localeCompare(b.query))
    .slice(0, n)
}

// Queries where your own site was among the citations, with the engines
// that read it and the first page they cited (runs after spec 23 §2.3).
export function citedQueries(results: Result[]): CitedQuery[] {
  const out: CitedQuery[] = []
  for (const [query, rs] of byQuery(results)) {
    const hit = rs.filter((x) => x.Cited)
    if (!hit.length) continue
    out.push({ query, engines: hit.map((x) => x.Engine), url: hit.map((x) => x.OwnURLs?.[0]).find(Boolean) })
  }
  return out.sort((a, b) => b.engines.length - a.engines.length || a.query.localeCompare(b.query))
}

// Answers a fix flips (spec/30 §2). A rating stored before spec 30 has no
// count: a fix aimed at questions reads as changing answers, one without as
// hygiene.
export const converts = (f: Fix): number => f.Converts ?? (f.Queries?.length ? 1 : 0)

// What a fix is worth to a reader: the answers that left you out and that it
// reaches. A count, never points (spec/42 §2); a signal-only fix has none.
export const reaches = (f: Fix, attempted: number): string =>
  f.Converts ? `Reaches ${f.Converts} of ${attempted} answers` : ''

// Fixes that change answers first, each group by points. The Overview's top
// fix and the Fixes page's first card are the same fix because of this.
export const rankFixes = (fixes: Fix[]): Fix[] =>
  [...fixes].sort((a, b) => Number(converts(b) > 0) - Number(converts(a) > 0) || b.EstGain - a.EstGain)

const and = (xs: string[]) => xs.length > 1 ? `${xs.slice(0, -1).join(', ')} and ${xs.at(-1)}` : xs[0] ?? ''

// The domain's age in whole days when the run was made (`at`, else now), from
// the registration date the crawl read (spec/33). Null when unknown.
export function domainAgeDays(r: Rating, at?: string): number | null {
  const reg = r.Detail?.Registered
  if (!reg) return null
  const days = Math.floor(((at ? Date.parse(at) : Date.now()) - Date.parse(reg)) / 86400000)
  return Number.isFinite(days) && days >= 0 ? days : null
}

// The one sentence a human would open with about what the engines read, by
// case (spec/31 §3). Null in any other case, and on a rating too old to know.
// Under 180 days old, the "why they rank" clause names the site's own age.
export function unreadLine(r: Rating, at?: string): string | null {
  const { Cited, Named, Searched, Attempted: n } = r.Overall
  if (Cited === undefined) return null
  if (Cited > 0) {
    return Named === 0
      ? `Assistants read your site on ${Cited} of ${n} answers and never named you. What they read did not answer the question. The fixes below change that text.`
      : null
  }
  if (Searched === 0) {
    return 'No assistant searched the web for these answers; they answered from memory. No page change reaches a memory answer. The Monday runs watch for the day they start searching.'
  }
  const others = (r.Sources ?? []).filter((s) => !s.Own).sort((a, b) => b.Count - a.Count)
  const open = others.filter((s) => !s.Rival).slice(0, 3).map((s) => s.Host)
  const rivals = others.filter((s) => s.Rival).slice(0, 2).map((s) => s.Host)
  const lead = `No assistant read your site in any of the ${n} answers.`
  const age = domainAgeDays(r, at)
  const young = age !== null && age < 180 ? `Your domain is ${age} ${age === 1 ? 'day' : 'days'} old; the pages they read have ranked for years` : ''
  if (open.length) {
    return `${lead} They read the pages that rank for these questions: ${and(open)}. ${young || 'Those domains are established and well linked, which is why they rank'}.` +
      (rivals.length ? ` Your rivals' own sites (${and(rivals)}) were read too; nobody gets listed there.` : '') +
      ` A mention on ${open[0]} is the change that reaches these answers.`
  }
  if (rivals.length) {
    return `${lead} Every page they read was a rival's own site: ${and(rivals)}. ${young || 'Those rank because the domains are established and well linked'}, and nobody gets listed there. The way in is a third-party page that ranks for these questions, a review site, a roundup or a directory. The Sources page lists what each answer read.`
  }
  return null
}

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

// Fixes that change answers first, each group by points. The Overview's top
// fix and the Fixes page's first card are the same fix because of this.
export const rankFixes = (fixes: Fix[]): Fix[] =>
  [...fixes].sort((a, b) => Number(converts(b) > 0) - Number(converts(a) > 0) || b.EstGain - a.EstGain)

// When no answer read our site, the one sentence a human would say
// (spec/30 §4): which hosts the engines read instead. Null when any answer
// cited us, or on a rating too old to know.
export function unreadLine(r: Rating): string | null {
  if (r.Overall.Cited !== 0) return null
  const hosts = (r.Sources ?? []).filter((s) => !s.Own).sort((a, b) => b.Count - a.Count).slice(0, 3).map((s) => s.Host)
  const list = hosts.length > 1 ? `${hosts.slice(0, -1).join(', ')} and ${hosts.at(-1)}` : hosts[0]
  return `No assistant read your site in any of the ${r.Overall.Attempted} answers.` +
    (list ? ` They answered from ${list}.` : '') +
    ' Getting on those pages is the only change that reaches these answers.'
}

// The Overview's "where you win, where you lose" and "questions that cite
// you" lists (spec/23 §3), derived from the run's results so every stored
// run has them. Ranking rules live here, not in JSX.
import type { Result } from './api'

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

import type { BotAudit, BotResult } from './api'

// The crawler matrix (spec/22 §5): what each AI crawler got for each audited
// URL. Pure, so the classification can be checked without a browser.

export type CellState = 'allowed' | 'robots' | 'refused' | 'broken' | 'unknown'
export type BotCell = { state: CellState; status: number }

// What an edge returns to a bot it does not want, and what is gone for
// everyone. Same two tables as crawl.findings in Go.
const refused = new Set([403, 429, 503])
const dead = new Set([404, 410, 500])

// Our own crawler's row: it is what tells a block from an outage, so it is
// read for the refusal test and never shown as a row of its own.
export const controlBot = 'control'

export function matrix(a: BotAudit): { bots: string[]; urls: string[]; cells: BotCell[][] } {
  const bots: string[] = []
  const urls = [...(a.urls ?? [])]
  const by = new Map<string, BotResult>()
  for (const r of a.results ?? []) {
    by.set(r.bot + ' ' + r.url, r)
    if (r.bot !== controlBot && !bots.includes(r.bot)) bots.push(r.bot)
    if (!urls.includes(r.url)) urls.push(r.url)
  }
  return { bots, urls, cells: bots.map((b) => urls.map((u) => cell(by.get(b + ' ' + u), by.get(controlBot + ' ' + u)))) }
}

// robots.txt comes first: a disallowed URL is one a well-behaved crawler never
// asks for, whatever the server would have answered.
function cell(r: BotResult | undefined, control: BotResult | undefined): BotCell {
  if (!r || r.err || !r.status) return { state: 'unknown', status: r?.status ?? 0 }
  if (!r.allowed) return { state: 'robots', status: r.status }
  if (r.status >= 200 && r.status < 300) return { state: 'allowed', status: r.status }
  if (refused.has(r.status) && control?.status === 200) return { state: 'refused', status: r.status }
  if (dead.has(r.status)) return { state: 'broken', status: r.status }
  return { state: 'unknown', status: r.status }
}

// Cells say what happened in words; the colour only repeats it.
export function cellLabel(c: BotCell): string {
  switch (c.state) {
    case 'allowed': return 'allowed'
    case 'robots': return 'blocked'
    case 'unknown': return c.status ? `unknown ${c.status}` : 'not fetched'
    default: return `${c.state} ${c.status}`
  }
}

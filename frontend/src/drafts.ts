import type { RewriteBody } from './api'

// A draft as Markdown: what the customer pastes into their CMS. Pure
// functions over the stored body, one per block plus the whole document, so
// a block's Copy button and "Copy all" cannot drift apart.

type Passage = NonNullable<RewriteBody['passages']>[number]
type QA = NonNullable<RewriteBody['faq']>[number]

export const passageMd = (p: Passage) => `## ${p.heading || p.question}\n\n${p.text}`

export const faqMd = (faq: QA[]) =>
  `## Questions buyers ask\n\n${faq.map((f) => `**${f.q}**\n\n${f.a}`).join('\n\n')}`

// A cell may carry a pipe or a newline; escaping both is the difference
// between a table and a broken row wherever this lands.
const cell = (s: string) => s.replace(/\|/g, '\\|').replace(/\s*\n\s*/g, ' ')

export function comparisonMd(t: RewriteBody['comparison']): string {
  const rows = t?.rows ?? []
  if (!rows.length) return ''
  const cols = t?.columns ?? []
  const width = Math.max(cols.length, ...rows.map((r) => r.length))
  const line = (cells: string[]) =>
    `| ${Array.from({ length: width }, (_, i) => cell(cells[i] ?? '')).join(' | ')} |`
  const rule = Array.from({ length: width }, () => '---')
  return ['## How we compare', '', line(cols), line(rule), ...rows.map(line)].join('\n')
}

// The notes are not copy to publish: they say what the page would have to
// state before a block could be written, so they follow a rule, the way the
// FAQ artifact's gaps do in Go.
export const notesMd = (notes: string[]) =>
  `---\n\n## Not written yet, and what the page is missing\n\n${notes.map((n) => `- ${n}`).join('\n')}`

export function toMarkdown(body: RewriteBody): string {
  const blocks = (body.passages ?? []).map(passageMd)
  if (body.faq?.length) blocks.push(faqMd(body.faq))
  const table = comparisonMd(body.comparison)
  if (table) blocks.push(table)
  if (body.notes?.length) blocks.push(notesMd(body.notes))
  return blocks.join('\n\n')
}

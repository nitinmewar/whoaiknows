import { Fragment, useState } from 'react'
import { ChevronDownIcon, XIcon } from 'lucide-react'
import { cn } from '@/lib/utils'
import { EngineLogo, EngineName } from '../EngineLogo'
import { MetricTabs } from '../ui'
import { engineShort, type Rating, type Result } from '../../api'

// Every tracked question against every assistant, as one table: a mark per
// answer, how many named you, how that moved since the run before, and who is
// named most. The Overview and the Queries page both draw it, so a question
// reads the same in both places.
//
// A row opens onto what each assistant actually did with the question: whether
// it named you and where, who else it named, which of your pages it read, and
// the answer's own words when the run kept them.

const named = (x: Result) => x.Named ?? x.Mentioned

type Row = {
  q: string; cells: Map<string, Result>; named: number; answered: number
  leader?: [string, number]; why: string; change: number | null
}

export function questionRows(r: Rating, prev?: Rating | null, questions: string[] = r.Queries): Row[] {
  const prevNamed = new Map<string, number>()
  for (const x of prev?.Results ?? []) if (!x.Missing && named(x)) prevNamed.set(x.Query, (prevNamed.get(x.Query) ?? 0) + 1)
  const prevAsked = new Set(prev?.Queries ?? [])
  const why = new Map((r.Diagnoses ?? []).map((d) => [d.Query, d.Why]))
  // An answer's brand list can carry your own name; you do not beat yourself.
  const own = new Set([r.Profile?.name, r.Domain, ...(r.ShareOfVoice ?? []).filter((x) => x.Own).map((x) => x.Brand)].filter(Boolean).map((x) => x!.toLowerCase()))
  return questions.map((q) => {
    const rs = r.Results.filter((x) => x.Query === q)
    const live = rs.filter((x) => !x.Missing)
    const hit = live.filter(named).length
    const count = new Map<string, number>()
    for (const x of live) for (const b of x.Brands ?? []) if (!own.has(b.toLowerCase())) count.set(b, (count.get(b) ?? 0) + 1)
    return {
      q, cells: new Map(rs.map((x) => [x.Engine, x])), named: hit, answered: live.length,
      leader: [...count.entries()].sort((a, c) => c[1] - a[1] || a[0].localeCompare(c[0]))[0],
      why: why.get(q) ?? '',
      change: prevAsked.has(q) ? hit - (prevNamed.get(q) ?? 0) : null,
    }
  })
}

function Mark({ x }: { x?: Result }) {
  if (!x || x.Missing) return <span className="inline-block h-px w-2 bg-faint align-middle" />
  return <span className={cn('inline-block size-2.5 rounded-full align-middle', named(x) ? 'bg-[var(--wk-you)]' : 'border-2 border-faint')} />
}

function Moved({ d }: { d: number | null }) {
  if (d === null) return <span className="text-[13px] text-muted-foreground">new</span>
  return (
    <span className={cn('font-mono text-[13px] tabular-nums', d > 0 ? 'font-medium text-[var(--wk-good)]' : d < 0 ? 'font-medium text-[var(--wk-bad)]' : 'text-muted-foreground')}>
      {d > 0 ? `+${d}` : d < 0 ? `−${-d}` : '–'}
    </span>
  )
}

// `edit` makes the table the list itself: its rows are the questions as they
// stand in the editor (a new one has no answers until the next run), and each
// row can be removed.
export function QuestionTable({ r, prev, filters = true, edit }: {
  r: Rating; prev?: Rating | null; filters?: boolean
  edit?: { questions: string[]; onRemove: (q: string) => void }
}) {
  const [show, setShow] = useState<'all' | 'losing' | 'winning'>('all')
  const [sort, setSort] = useState<{ key: 'named' | 'change'; asc: boolean }>({ key: 'named', asc: true })
  const [open, setOpen] = useState<string | null>(null)
  const engines = r.PerEngine.filter((e) => e.Attempted > 0).map((e) => e.Engine)
  const all = questionRows(r, prev, edit?.questions)
  const losing = all.filter((x) => x.answered > 0 && x.named === 0).length
  const winning = all.filter((x) => x.named > 0).length
  // A question not asked yet sorts after every measured one.
  const val = { named: (x: Row) => (x.answered ? x.named / x.answered : 2), change: (x: Row) => x.change ?? 0 }
  const rows = all
    .filter((x) => show === 'all' || (show === 'losing' ? x.answered > 0 && x.named === 0 : x.named > 0))
    .sort((a, c) => (val[sort.key](a) - val[sort.key](c)) * (sort.asc ? 1 : -1) || a.q.localeCompare(c.q))
  const ownNames = new Set([r.Profile?.name, r.Domain].filter(Boolean).map((x) => x!.toLowerCase()))
  const answers = new Map((r.Answers ?? []).map((a) => [`${a.engine}|${a.query}`, a.text]))
  const sortBy = (key: 'named' | 'change', label: string) => (
    <button type="button" onClick={() => setSort({ key, asc: sort.key === key ? !sort.asc : true })} aria-label={`Sort by ${label}`}
      className={cn('inline-flex cursor-pointer items-center gap-1 font-mono text-xs uppercase tracking-[0.05em] hover:text-ink', sort.key === key && 'text-ink')}>
      {label}<span aria-hidden="true" className="w-2 text-[9px]">{sort.key === key ? (sort.asc ? '▲' : '▼') : '↕'}</span>
    </button>
  )
  const cols = engines.length + (prev ? 5 : 4)
  return (
    <>
      {filters && (
        <div className="flex min-w-0 flex-wrap items-center justify-between gap-2 border-b border-rule px-4 py-2">
          <MetricTabs value={show} onChange={setShow} size="sm"
            options={[{ value: 'all' as const, label: `All ${all.length}` }, { value: 'losing' as const, label: `Not named ${losing}` }, { value: 'winning' as const, label: `Named ${winning}` }]} />
          <p className="text-[13px] text-muted-foreground">Open a question to see what each assistant said.</p>
        </div>
      )}
      <table className="w-full border-collapse text-sm max-sm:block">
        <thead className="max-sm:block">
          <tr className="h-9 bg-sunken max-sm:flex max-sm:items-center max-sm:pl-3.5 text-left font-mono text-xs uppercase tracking-[0.05em] text-ink/80">
            <th className="px-4 py-2 font-normal max-sm:hidden">Question</th>
            {engines.map((e) => <th key={e} title={engineShort[e] ?? e} className="w-8 px-0.5 py-2 text-center font-normal sm:w-10"><EngineLogo engine={e} size={15} /><span className="sr-only">{engineShort[e] ?? e}</span></th>)}
            <th className="px-3 py-2 text-right font-normal max-sm:ml-auto">{sortBy('named', 'Named')}</th>
            {prev && <th className="hidden px-3 py-2 text-right font-normal sm:table-cell">{sortBy('change', 'Change')}</th>}
            <th className="hidden px-4 py-2 font-normal md:table-cell">Who beats you</th>
            <th className="px-2 py-2"><span className="sr-only">Details</span></th>
          </tr>
        </thead>
        <tbody className="max-sm:block">
          {rows.map((row) => {
            const isOpen = open === row.q
            return (
              <Fragment key={row.q}>
                <tr onClick={() => setOpen(isOpen ? null : row.q)}
                  className={cn('cursor-pointer border-b border-rule hover:bg-sunken max-sm:flex max-sm:flex-wrap max-sm:items-center max-sm:pl-3.5', isOpen && 'bg-sunken', !isOpen && 'last:border-b-0')}>
                  <td className="px-4 py-2.5 max-sm:w-full max-sm:px-0.5 max-sm:pb-0 max-sm:pr-4">{row.q}</td>
                  {engines.map((e) => {
                    const x = row.cells.get(e)
                    return (
                      <td key={e} className="px-0.5 py-2.5 text-center max-sm:w-8" title={`${engineShort[e] ?? e}: ${!x || x.Missing ? 'no answer' : named(x) ? 'named you' : 'did not name you'}`}>
                        <Mark x={x} />
                      </td>
                    )
                  })}
                  <td className="whitespace-nowrap px-3 py-2.5 text-right font-mono tabular-nums max-sm:ml-auto">{row.answered ? <>{row.named}<span className="text-muted-foreground"> of {row.answered}</span></> : <span className="font-sans text-[13px] text-muted-foreground">next run</span>}</td>
                  {prev && <td className="hidden whitespace-nowrap px-3 py-2.5 text-right sm:table-cell"><Moved d={row.change} /></td>}
                  <td className="hidden px-4 py-2.5 md:table-cell">
                    {row.leader
                      ? <span className="flex min-w-0 items-center gap-2"><span className="min-w-0 truncate">{row.leader[0]}</span><span className="flex-none font-mono text-[13px] tabular-nums text-muted-foreground">{row.leader[1]} of {row.answered}</span></span>
                      : <span className="text-muted-foreground">–</span>}
                  </td>
                  <td className="whitespace-nowrap px-2 py-2.5 text-right">
                    {edit && (
                      <button type="button" aria-label={`Remove: ${row.q}`} onClick={(ev) => { ev.stopPropagation(); edit.onRemove(row.q) }}
                        className="mr-1 inline-grid size-8 cursor-pointer place-items-center rounded align-middle text-muted-foreground hover:bg-sunken hover:text-ink max-sm:size-10">
                        <XIcon className="size-4" />
                      </button>
                    )}
                    <button type="button" aria-expanded={isOpen} aria-label={`${isOpen ? 'Hide' : 'Show'} what each assistant said for: ${row.q}`}
                      onClick={(ev) => { ev.stopPropagation(); setOpen(isOpen ? null : row.q) }}
                      className="inline-grid size-8 cursor-pointer place-items-center rounded align-middle text-muted-foreground hover:text-ink max-sm:size-10">
                      <ChevronDownIcon className={cn('size-4 transition-transform duration-150', isOpen && 'rotate-180')} />
                    </button>
                  </td>
                </tr>
                {isOpen && (
                  <tr className="border-b border-rule last:border-b-0 max-sm:block">
                    <td colSpan={cols} className="bg-background px-4 py-3 max-sm:block">
                      {row.why && <p className="mb-3 max-w-[80ch] text-sm"><span className="text-muted-foreground">Likely cause: </span>{row.why}</p>}
                      <ul className="grid min-w-0 gap-3 md:grid-cols-2">
                        {engines.map((e) => {
                          const x = row.cells.get(e)
                          const text = answers.get(`${e}|${row.q}`)
                          const others = (x?.Brands ?? []).filter((b) => !ownNames.has(b.toLowerCase())).slice(0, 4)
                          return (
                            <li key={e} className="min-w-0 rounded-md border border-rule bg-card p-3">
                              <p className="flex min-w-0 items-center justify-between gap-2 text-sm font-medium">
                                <EngineName engine={e} size={15} />
                                <span className={cn('flex-none rounded px-1.5 py-0.5 text-xs', !x || x.Missing ? 'bg-sunken text-muted-foreground' : named(x) ? 'bg-[var(--wk-you-wash)] text-[var(--wk-you)]' : 'bg-sunken')}>
                                  {!x || x.Missing ? 'No answer' : named(x) ? (x.Position > 0 ? `Named you, #${x.Position}` : 'Named you') : 'Did not name you'}
                                </span>
                              </p>
                              {x && !x.Missing && named(x) && !others.length && !(x.OwnURLs ?? []).length && !(x.Claims ?? []).length && <p className="mt-2 text-[13px] text-muted-foreground">Named no other business.</p>}
                              {x && !x.Missing && (
                                <dl className="mt-2 space-y-1 text-[13px]">
                                  {others.length > 0 && <div className="flex gap-2"><dt className="flex-none text-muted-foreground">Named</dt><dd className="min-w-0">{others.join(', ')}</dd></div>}
                                  {(x.OwnURLs ?? []).length > 0 && <div className="flex gap-2"><dt className="flex-none text-muted-foreground">Read your page</dt><dd className="min-w-0 break-all">{x.OwnURLs![0].replace(/^https?:\/\//, '')}</dd></div>}
                                  {(x.Claims ?? []).map((c) => <div key={c.claim} className="flex gap-2"><dt className="flex-none text-[var(--wk-bad)]">Got wrong</dt><dd className="min-w-0">{c.claim}</dd></div>)}
                                </dl>
                              )}
                              {/* Engine text is untrusted: shown as plain text only. */}
                              {text && <p className="mt-2 line-clamp-6 whitespace-pre-line border-t border-rule pt-2 text-[13px] text-muted-foreground">{text}</p>}
                            </li>
                          )
                        })}
                      </ul>
                    </td>
                  </tr>
                )}
              </Fragment>
            )
          })}
          {!rows.length && <tr><td colSpan={cols} className="px-4 py-6 text-center text-sm text-muted-foreground">No questions in this view.</td></tr>}
        </tbody>
      </table>
      <p className="flex flex-wrap items-center gap-x-4 gap-y-1 border-t border-rule px-4 py-2 text-[13px] text-muted-foreground">
        <span className="flex items-center gap-1.5"><span className="size-2.5 rounded-full bg-[var(--wk-you)]" />Named you</span>
        <span className="flex items-center gap-1.5"><span className="size-2.5 rounded-full border-2 border-faint" />Did not name you</span>
        <span className="flex items-center gap-1.5"><span className="h-px w-2 bg-faint" />No answer</span>
      </p>
    </>
  )
}

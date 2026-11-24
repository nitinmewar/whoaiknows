import { useState, type ReactNode } from 'react'
import { Link as RouterLink, useNavigate } from 'react-router-dom'
import { CheckIcon, ChevronDownIcon, CopyIcon, ExternalLinkIcon } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import { cn } from '@/lib/utils'
import { useApp } from '../../AppLayout'
import { planMeta } from '../../plan'
import {
  ApiError, markFixDone, requestOutreach, requestRewrite, unmarkFix,
  type Bucket, type Diagnosis, type Fix, type FixDone, type Fixes, type Rating,
} from '../../api'
import { busyAction } from '../busy'
import { reaches } from '../../overview'

// The fix, spec/30 §4: the SAME component on the Overview and the Fixes page.
// A fix that changes answers is a card (`FixCard`); hygiene is a one-line row
// that opens (`FixRow`). Both open onto one body: why, the questions, the one
// action, Mark done, and how we verify, in that order and without labels —
// type size and spacing carry the order, not boxes inside the card.

const shortDate = (iso: string) =>
  new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'short' })

// One sentence per fix kind. Three kinds of fix cannot be checked by
// re-reading the customer's own site, and saying "we re-read it within a day"
// about them would be a promise the worker never keeps.
// ponytail: duplicated in Go when the Monday brief ships — move it, do not copy it.
const unverifiable = (key: string) => key === 'comparison' || key === 'accuracy' || key === 'presence' || key.startsWith('presence:')

const verifyLine = (f: Fix, page: string): string => {
  const where = page ? page.replace(/^https?:\/\//, '') : 'the page'
  if (unverifiable(f.Key)) {
    return 'We cannot check this from your site, so the Monday runs are the proof: we watch whether the engines start naming you on its questions.'
  }
  switch (f.Category) {
    case 'technical':
      return `We re-read ${where} within a day and check the setting is live; then we re-ask its ${count(f, 'question')}.`
    case 'entity':
      return `We re-read ${where} within a day and look for a plain sentence naming the business and what it does; then we re-ask its ${count(f, 'question')}.`
    case 'content':
      return `We re-read ${where} within a day and look for the new section; then we re-ask its ${count(f, 'question')}.`
    case 'accuracy':
      return `We re-read ${where} within a day and check the corrected fact is stated there; then we re-ask its ${count(f, 'question')}.`
    case 'presence':
      return 'We cannot check someone else’s site for you, so this one is proved by the Monday runs: we watch whether the engines start naming you on its questions.'
    default:
      return `We re-read ${where} within a day, then re-ask its ${count(f, 'question')}.`
  }
}

const count = (f: Fix, noun: string) => {
  const n = f.Queries?.length ?? 0
  return n ? `${n} ${n === 1 ? noun : noun + 's'}` : `${noun}s`
}

// Go already knows the page for a rewrite and for the signals measured on the
// homepage; everything else is "a new page".
const homepageFix = ['definition', 'structure', 'faq', 'accuracy']
function fixTarget(key: string, domain: string): string {
  if (!domain) return ''
  if (key.startsWith('rewrite:')) {
    const page = key.slice('rewrite:'.length)
    return page.startsWith('/') ? `https://${domain}${page}` : `https://${page}`
  }
  return homepageFix.includes(key) ? `https://${domain}/` : ''
}

// When Go has not told us the exact page, the category still says what KIND
// of page this acts on, and it is the only thing we know.
function whichPage(f: Fix): string {
  switch (f.Category) {
    case 'content': return 'A new page.'
    case 'presence': return 'Pages on other sites, not your own.'
    case 'entity':
    case 'technical':
    case 'accuracy': return 'An existing page on your site.'
    default: return 'The page is not identified yet.'
  }
}

// The audit's findings carry their artifact as content; every other fix
// carries the KIND of one of the run's artifacts, looked up here so the
// content can be shown in place instead of linked to.
const fromAudit = (key: string) => key === 'sitemap' || key.startsWith('bot_blocked:') || key.startsWith('broken:')

function artifactBody(f: Fix, artifacts: Rating['Artifacts']): { title: string; body: string } | null {
  if (!f.Artifact) return null
  if (fromAudit(f.Key)) {
    return { title: f.Key.startsWith('broken:') ? 'The pages' : f.Key === 'sitemap' ? 'Your robots.txt, corrected' : 'The setting', body: f.Artifact }
  }
  if (f.Key.startsWith('rewrite:')) return null
  const a = artifacts?.find((x) => x.Kind === f.Artifact)
  return a ? { title: a.Title || 'Ready to paste', body: a.Content } : null
}

// One click costs one model call, so the button holds while the job is queued
// and then opens the draft, which waits for the worker on its own. Rewrite
// and outreach are the same shape: ask, then open the draft.
function DraftButton({ busyVerb, label, start }: { busyVerb: string; label: string; start: () => Promise<{ id: number }> }) {
  const navigate = useNavigate()
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<string | null>(null)
  return (
    <>
      <Button
        size="sm"
        {...busyAction(busy, busyVerb, label)}
        onClick={async () => {
          setBusy(true)
          setErr(null)
          try {
            navigate(`/app/drafts/${(await start()).id}`)
          } catch (x) {
            setErr(x instanceof ApiError ? x.message : 'Could not start that draft.')
            setBusy(false)
          }
        }}
      />
      {err && <p className="w-full text-sm text-bad">{err}</p>}
    </>
  )
}

function CopyLine({ text }: { text: string }) {
  const [ok, setOk] = useState(false)
  return (
    <Button
      variant="outline"
      size="sm"
      onClick={() => navigator.clipboard.writeText(text).then(() => {
        setOk(true)
        setTimeout(() => setOk(false), 1500)
      })}
    >
      {ok ? <CheckIcon /> : <CopyIcon />}
      {ok ? 'Copied' : 'Copy'}
    </Button>
  )
}

const effortLabel: Record<string, string> = { S: 'Small job', M: 'Medium job', L: 'Large job' }

type Props = {
  fix: Fix
  rating: Pick<Rating, 'Artifacts' | 'Sources' | 'Overall'>
  domain: string
  done?: FixDone
  onChange: (r: Fixes) => void
  diagnoses?: Diagnosis[] | null
}

// The small labels: what kind of work, how big. Never sections (spec/30 §4).
// Where the work happens. A rating stored before spec 22 has no Bucket, so
// it is derived from the Category the fix does carry.
const whereLabel: Record<Bucket, string> = {
  earn: 'On another site', create: 'A new page', refresh: 'An existing page', technical: 'Technical',
}
const bucketOf = (f: Fix): Bucket =>
  f.Bucket ?? (f.Category === 'presence' ? 'earn' : f.Category === 'entity' ? 'create' : f.Category === 'technical' ? 'technical' : 'refresh')

// The count is shown only when the run counted it: `converts()`'s fallback
// for older ratings decides the grouping and never reaches the screen.
function meta(f: Fix, attempted: number): string[] {
  return [
    reaches(f, attempted),
    whereLabel[bucketOf(f)],
    f.Effort ? effortLabel[f.Effort] : '',
  ].filter(Boolean)
}

// A fix worth answers: title first, the rest under it.
export function FixCard({ lead, ...p }: Props & { lead?: boolean }) {
  const f = p.fix
  return (
    <article className="h-full min-w-0 rounded-md border border-rule bg-card p-4 md:p-5">
      <div className="flex min-w-0 items-baseline gap-3">
        <h3 className={cn('min-w-0 flex-1 font-medium leading-snug', lead ? 'text-lg' : 'text-base')}>{f.Title}</h3>
      </div>
      <p className="mt-1 text-[13px] text-muted-foreground">{meta(f, p.rating.Overall.Attempted).join(' · ')}</p>
      <FixBody {...p} />
    </article>
  )
}

// A hygiene fix: one line that opens onto the same body. Rendered inside the
// caller's one bordered list, so it draws no box of its own.
export function FixRow(p: Props) {
  const [open, setOpen] = useState(false)
  const f = p.fix
  return (
    <li className="min-w-0 border-t border-rule first:border-t-0">
      <Collapsible open={open} onOpenChange={setOpen}>
        <CollapsibleTrigger className="flex w-full min-w-0 items-center gap-3 px-4 py-3 text-left hover:bg-sunken/60">
          <ChevronDownIcon className={cn('size-3.5 flex-none text-muted-foreground transition-transform duration-150', open && 'rotate-180')} />
          <span className="min-w-0 flex-1 text-sm">{f.Title}</span>
          {p.done && <Badge tone={p.done.verified_at ? 'good' : 'neutral'}>{p.done.verified_at ? 'Verified' : 'Done'}</Badge>}
        </CollapsibleTrigger>
        <CollapsibleContent>
          <div className="min-w-0 px-4 pb-4 pl-10">
            <p className="text-[13px] text-muted-foreground">{meta(f, p.rating.Overall.Attempted).join(' · ')}</p>
            <FixBody {...p} />
          </div>
        </CollapsibleContent>
      </Collapsible>
    </li>
  )
}

function FixBody({ fix: f, rating, domain, done, onChange, diagnoses }: Props) {
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<string | null>(null)
  const [pasteOpen, setPasteOpen] = useState(false)
  const [allQs, setAllQs] = useState(false)
  // Both callers are /app pages, so the layout's account is in context.
  const entitled = planMeta(useApp().me.user).entitled

  const target = fixTarget(f.Key, domain)
  const art = artifactBody(f, rating.Artifacts)
  const diagBy = new Map((diagnoses ?? []).map((d) => [d.Query, d]))
  const qs = f.Queries ?? []
  const shownQs = allQs ? qs : qs.slice(0, 3)
  const likely = qs.map((q) => diagBy.get(q)?.Why).find(Boolean)
  // A presence fix names a host; outreach needs one of its pages the run cited.
  const outreachURL = f.Key.startsWith('presence:')
    ? rating.Sources?.find((s) => s.Host === f.Sources?.[0])?.URLs?.[0]
    : undefined

  async function toggle() {
    setBusy(true)
    setErr(null)
    try {
      onChange(done ? await unmarkFix(f.Key) : await markFixDone(f.Key))
    } catch {
      setErr('Could not save that. Try again.')
    } finally {
      setBusy(false)
    }
  }

  // The one action, whichever the fix has: an open draft, paste, outreach, or
  // a rewrite. Rewrite and outreach are model calls, so they need a live plan.
  let action: ReactNode = null
  if (f.Key === 'presence') {
    // The earn fix is the ranking's summary; the pages and their pitches are there (spec/42 §1).
    action = <Button asChild size="sm"><RouterLink to="/app/fixes#most-cited">See the most-cited pages</RouterLink></Button>
  } else if (f.Key.startsWith('rewrite:') && f.Artifact) {
    action = <Button asChild size="sm"><RouterLink to={`/app/drafts/${f.Artifact}`}>Open the draft</RouterLink></Button>
  } else if (art) {
    action = (
      <CollapsibleTrigger asChild>
        <Button size="sm">
          <ChevronDownIcon className={cn('transition-transform duration-150', pasteOpen && 'rotate-180')} />
          Ready to paste
        </Button>
      </CollapsibleTrigger>
    )
  } else if (outreachURL && entitled) {
    action = <DraftButton busyVerb="Drafting" label="Draft outreach" start={() => requestOutreach(outreachURL)} />
  } else if (target && entitled) {
    action = <DraftButton busyVerb="Reading the page" label="Rewrite this page" start={() => requestRewrite(target, f.Key)} />
  }

  return (
    <Collapsible open={pasteOpen} onOpenChange={setPasteOpen} className="min-w-0">
      {f.Detail && <><p className="mt-4 font-mono text-[11px] uppercase tracking-[0.06em] text-muted-foreground">What we found</p><p className="mt-1 max-w-[72ch] text-[15px] leading-snug">{f.Detail}</p></>}

      {qs.length > 0 && <p className="mt-4 font-mono text-[11px] uppercase tracking-[0.06em] text-muted-foreground">{qs.length === 1 ? 'The question it reaches' : 'The questions it reaches'}</p>}
      {qs.length > 0 && (
        <ul className="mt-1 min-w-0 divide-y divide-rule text-sm">
          {shownQs.map((q) => {
            const winner = diagBy.get(q)?.Winners?.[0]
            return (
              <li key={q} className="flex min-w-0 flex-wrap items-baseline justify-between gap-x-3 py-1.5">
                <span className="min-w-0 break-words">{q}</span>
                {winner && <span className="flex-none text-[13px] text-muted-foreground">{winner} is named</span>}
              </li>
            )
          })}
          {qs.length > 3 && (
            <li>
              <button type="button" onClick={() => setAllQs(!allQs)}
                className="text-sm text-muted-foreground underline decoration-rule underline-offset-[0.2em] hover:text-ink">
                {allQs ? 'Show fewer' : `${qs.length - 3} more ${qs.length - 3 === 1 ? 'question' : 'questions'}`}
              </button>
            </li>
          )}
        </ul>
      )}
      {/* "Likely:" and only when we read the page (spec/26 §0). */}
      {likely && <><p className="mt-4 font-mono text-[11px] uppercase tracking-[0.06em] text-muted-foreground">Likely cause</p><p className="mt-1 max-w-[72ch] text-[15px] leading-snug">{likely}</p></>}

      <p className="mt-3 min-w-0 break-words text-[13px] text-muted-foreground">
        {target ? (
          <a className="underline decoration-rule underline-offset-[0.2em] hover:text-ink hover:decoration-current"
            href={target} target="_blank" rel="noopener noreferrer">
            {target.replace(/^https?:\/\//, '')}
            <ExternalLinkIcon className="ml-1 inline size-3 align-[-1px]" />
          </a>
        ) : whichPage(f)}
      </p>

      {/* Marking one done queues a re-crawl and freezes the baseline, so it
          needs a live plan. A plan that ended can still take a fix back —
          DELETE queues nothing — so only the arm that spends is locked. */}
      <div className="mt-5 flex min-w-0 flex-wrap items-center gap-2 border-t border-rule pt-4">
        {action}
        {art && pasteOpen && <CopyLine text={art.body} />}
        {entitled || done ? (
          <Button
            variant={done ? 'ghost' : 'outline'}
            size="sm"
            onClick={toggle}
            {...busyAction(busy, done ? 'Taking it back' : 'Marking done', done ? 'Not done after all' : 'Mark done')}
          />
        ) : (
          <>
            <Button asChild variant="outline" size="sm">
              <RouterLink to="/app/billing">Start the plan</RouterLink>
            </Button>
            <span className="text-sm text-muted-foreground">Marking a fix done starts the check that it went live.</span>
          </>
        )}
        {done && (
          <Badge tone={done.verified_at ? 'good' : 'neutral'}>
            {done.verified_at ? `Verified live ${shortDate(done.verified_at)}` : `Done ${shortDate(done.marked_at)} · checking within a day`}
          </Badge>
        )}
        {err && <span className="text-sm text-bad">{err}</span>}
      </div>

      {art && (
        <CollapsibleContent>
          <p className="mt-3 text-[13px] text-muted-foreground">{art.title}</p>
          <pre className="mt-1 max-h-96 overflow-auto rounded-md bg-sunken p-3 font-mono text-[13px] leading-relaxed whitespace-pre-wrap break-words">
            {art.body}
          </pre>
        </CollapsibleContent>
      )}

      <p className="mt-3 max-w-[72ch] text-[13px] text-muted-foreground">{verifyLine(f, target)}</p>
    </Collapsible>
  )
}

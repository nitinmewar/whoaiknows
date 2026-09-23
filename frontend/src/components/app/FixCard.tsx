import { useState } from 'react'
import { Link as RouterLink, useNavigate } from 'react-router-dom'
import { CheckIcon, ChevronDownIcon, CopyIcon, ExternalLinkIcon } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import { cn } from '@/lib/utils'
import { useApp } from '../../AppLayout'
import { planMeta } from '../../plan'
import {
  ApiError, bucketLabel, categoryLabel, markFixDone, requestRewrite, unmarkFix,
  type Artifact, type Diagnosis, type Fix, type FixDone, type Fixes,
} from '../../api'
import { busyAction } from '../busy'

// The fix card, spec/26 §5: a work item with six fields in a fixed order, and
// the SAME component on the Overview and the Fixes page. It used to be a row
// whose artifact was a link to a tab on another page — "Never a link to an
// artifacts area" is the spec's word, so the artifact is inline behind a
// disclosure here.
//
// The six, in order: title as an instruction · chips · Why · Change this ·
// How we'll verify · Mark done.

const shortDate = (iso: string) =>
  new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'short' })

// Field 5. One sentence per fix kind. Spec/26 PR 1 puts this table in Go so
// the Monday brief can read it too; until that PR lands it lives here, which
// is the whole of what the frontend needs and none of what it does not.
// ponytail: duplicated in Go when the brief ships — move it, do not copy it.
//
// `unverifiable` is carried over verbatim from the Fixes page this card
// replaced: three kinds of fix cannot be checked by re-reading the customer's
// own site, and saying "we re-read it within a day" about them would be a
// promise the worker never keeps.
const unverifiable = (key: string) => key === 'comparison' || key === 'accuracy' || key.startsWith('presence:')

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

// Field 4's target. Go already knows the page for a rewrite and for the
// signals measured on the homepage; everything else is "a new page".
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
// of page this acts on — and it is the only thing we know. "A new page." was
// printed for all three fixes on the real account, where it was true of one:
// a third-party presence fix is about somebody else's site, and correcting
// what engines get wrong is about a page that already exists.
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
// carries the KIND of one of the run's artifacts, which is looked up here so
// the content can be shown in place instead of linked to.
const fromAudit = (key: string) => key === 'sitemap' || key.startsWith('bot_blocked:') || key.startsWith('broken:')

function artifactBody(f: Fix, artifacts: Artifact[] | null | undefined): { title: string; body: string } | null {
  if (!f.Artifact) return null
  if (fromAudit(f.Key)) {
    return { title: f.Key.startsWith('broken:') ? 'The pages' : f.Key === 'sitemap' ? 'Your robots.txt, corrected' : 'The setting', body: f.Artifact }
  }
  if (f.Key.startsWith('rewrite:')) return null
  const a = artifacts?.find((x) => x.Kind === f.Artifact)
  return a ? { title: a.Title || 'Ready to paste', body: a.Content } : null
}

// One click costs one model call, so the button holds while the job is queued
// and then opens the draft, which waits for the worker on its own.
function Rewrite({ fix, url }: { fix: Fix; url: string }) {
  const navigate = useNavigate()
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<string | null>(null)
  return (
    <>
      <Button
        variant="outline"
        size="sm"
        {...busyAction(busy, 'Reading the page', 'Rewrite this page')}
        onClick={async () => {
          setBusy(true)
          setErr(null)
          try {
            navigate(`/app/drafts/${(await requestRewrite(url, fix.Key)).id}`)
          } catch (x) {
            setErr(x instanceof ApiError ? x.message : 'Could not start that rewrite.')
            setBusy(false)
          }
        }}
      />
      {err && <p className="mt-1 w-full text-sm text-bad">{err}</p>}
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

// A labelled field. The label is the mono ui-label at 11px, which is the one
// uppercase appearance a block is allowed.
function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="min-w-0 border-t border-rule px-4 py-3">
      <p className="font-mono text-[11px] uppercase tracking-[0.06em] text-muted-foreground">{label}</p>
      <div className="mt-1.5 min-w-0 text-sm">{children}</div>
    </div>
  )
}

export function FixCard({ fix: f, rating, domain, done, onChange, diagnoses, rank }: {
  fix: Fix
  rating: { Artifacts?: Artifact[] | null }
  domain: string
  done?: FixDone
  onChange: (r: Fixes) => void
  diagnoses?: Diagnosis[] | null
  rank?: number
}) {
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<string | null>(null)
  const [open, setOpen] = useState(false)
  // Both callers are /app pages, so the layout's account is in context.
  const entitled = planMeta(useApp().me.user).entitled

  const target = fixTarget(f.Key, domain)
  const art = artifactBody(f, rating.Artifacts)
  // Field 3's second line: the question this fix is about, and who wins it.
  const diag = diagnoses?.find((d) => f.Queries?.includes(d.Query))
  const winner = diag?.Winners?.[0] || f.Displaces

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

  return (
    <article className="min-w-0 rounded-md border border-rule bg-card">
      {/* 1 · the title, as an instruction. 2 · the chips, gain last and
          smallest, because it is the least certain thing on the card. */}
      <header className="min-w-0 px-4 py-3">
        <div className="flex min-w-0 items-baseline gap-2">
          {rank != null && (
            <span className="flex-none font-mono text-[13px] tabular-nums text-faint">
              {String(rank).padStart(2, '0')}
            </span>
          )}
          <h3 className="min-w-0 text-base font-medium leading-snug">{f.Title}</h3>
        </div>
        <div className="mt-2 flex flex-wrap items-center gap-1.5">
          <Badge>{f.Bucket ? bucketLabel[f.Bucket] : categoryLabel[f.Category] ?? f.Category}</Badge>
          {f.Effort && <Badge tone="outline">{f.Effort}</Badge>}
          {!!f.Queries?.length && (
            <Badge tone="outline">{f.Queries.length} of your questions</Badge>
          )}
          {f.EstGain > 0 && (
            <span className="ml-auto flex-none font-mono text-[11px] tabular-nums text-muted-foreground">
              +{f.EstGain} points expected
            </span>
          )}
        </div>
      </header>

      {/* 3 · Why. Two lines of evidence: what the run measured, then the
          question lost and who took it. */}
      {(f.Detail || winner || diag) && (
        <Field label="Why">
          {f.Detail && <p className="max-w-[75ch] text-muted-foreground">{f.Detail}</p>}
          {diag && (
            <p className="mt-1 max-w-[75ch] text-muted-foreground">
              <span className="text-ink">&ldquo;{diag.Query}&rdquo;</span>
              {winner ? ` · ${winner} is named there` : ' · no engine named you there'}
              {diag.Hosts?.length ? `, citing ${diag.Hosts[0]}` : ''}.
            </p>
          )}
          {/* "Likely:" and only when we read the page — spec/26 §0. */}
          {diag?.Why && <p className="mt-1 max-w-[75ch] text-muted-foreground">Likely: {diag.Why}</p>}
        </Field>
      )}

      {/* 4 · Change this: the exact page, and the artifact INLINE behind a
          disclosure. Never a link to an artifacts area (spec/26 §5). */}
      <Field label="Change this">
        <p className="break-words">
          {target ? (
            <a className="text-ink underline decoration-rule underline-offset-[0.2em] hover:decoration-current"
              href={target} target="_blank" rel="noopener noreferrer">
              {target.replace(/^https?:\/\//, '')}
              <ExternalLinkIcon className="ml-1 inline size-3 align-[-1px]" />
            </a>
          ) : (
            <span className="text-muted-foreground">{whichPage(f)}</span>
          )}
        </p>
        <div className="mt-2 flex flex-wrap items-center gap-2">
          {f.Key.startsWith('rewrite:') && f.Artifact && (
            <Button asChild variant="outline" size="sm">
              <RouterLink to={`/app/drafts/${f.Artifact}`}>Open the draft</RouterLink>
            </Button>
          )}
          {/* A rewrite is a model call, so it belongs to a live plan like the
              rest of the spending. A plan that ended keeps the fix and the
              paste-ready artifact below; what it loses is having us write a
              new one. The footer carries the single offer, so this goes
              quietly rather than adding a second pitch to the same card. */}
          {target && entitled && !f.Key.startsWith('rewrite:') && <Rewrite fix={f} url={target} />}
        </div>
        {art && (
          <Collapsible open={open} onOpenChange={setOpen} className="mt-2">
            <div className="flex flex-wrap items-center gap-2">
              <CollapsibleTrigger asChild>
                <Button variant="outline" size="sm">
                  <ChevronDownIcon className={cn('transition-transform duration-150', open && 'rotate-180')} />
                  Ready to paste
                </Button>
              </CollapsibleTrigger>
              {open && <CopyLine text={art.body} />}
            </div>
            <CollapsibleContent>
              <p className="mt-2 font-mono text-[11px] uppercase tracking-[0.06em] text-muted-foreground">{art.title}</p>
              <pre className="mt-1 max-h-96 overflow-auto rounded-md bg-sunken p-3 font-mono text-[13px] leading-relaxed whitespace-pre-wrap break-words">
                {art.body}
              </pre>
            </CollapsibleContent>
          </Collapsible>
        )}
      </Field>

      {/* 5 · How we'll verify. */}
      <Field label="How we&rsquo;ll verify">
        <p className="max-w-[75ch] text-muted-foreground">{verifyLine(f, target)}</p>
      </Field>

      {/* 6 · Mark done. Marking one queues a re-crawl of the page and
          freezes the baseline the next run is judged against, so it needs a
          live plan (POST /api/site/fixes/done is `active`). A plan that ended
          still reads this whole card and can still take the fix back — DELETE
          queues nothing — so only the one arm that spends is locked, and it is
          locked rather than left to answer 402 under the customer's hand. */}
      <footer className="flex min-w-0 flex-wrap items-center gap-2 border-t border-rule px-4 py-3">
        {entitled || done ? (
          <Button
            variant={done ? 'ghost' : 'default'}
            size="sm"
            onClick={toggle}
            {...busyAction(busy, done ? 'Taking it back' : 'Marking done', done ? 'Not done after all' : 'Mark done')}
          />
        ) : (
          <>
            <Button asChild variant="outline" size="sm">
              <RouterLink to="/app/billing">Start the plan</RouterLink>
            </Button>
            <span className="text-sm text-muted-foreground">
              Marking a fix done starts the check that it went live.
            </span>
          </>
        )}
        {done && (
          <Badge tone={done.verified_at ? 'good' : 'neutral'}>
            {done.verified_at ? `Verified live ${shortDate(done.verified_at)}` : `Done ${shortDate(done.marked_at)} · checking within a day`}
          </Badge>
        )}
        {err && <span className="text-sm text-bad">{err}</span>}
      </footer>
    </article>
  )
}


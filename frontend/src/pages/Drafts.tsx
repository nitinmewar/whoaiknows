import { useEffect, useState } from 'react'
import { Link as RouterLink, useParams } from 'react-router-dom'
import {
  Alert, Box, Button, Link, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography,
} from '@mui/material'
import { useApp } from '../AppLayout'
import { Card, CopyButton, Eyebrow, PageLink, Tag, tabular } from '../components/ui'
import { PageHead } from './RatingPages'
import { NoSite } from './Lists'
import { getDraft, getDrafts, pageHost, pagePath, safeURL, type Draft, type OutreachBody, type OutreachRow, type RewriteBody } from '../api'
import { comparisonMd, faqMd, passageMd, toMarkdown } from '../drafts'
import { useTokens } from '../theme'
import { Panel } from '../components/app/blocks'
import { PageSkeleton } from '../components/app/PageSkeleton'

const name = (d: Draft) => d.kind === 'outreach' ? pageHost(d.target) : pagePath(d.target)
const draftKind = (d: Draft) => d.kind === 'outreach' ? 'Outreach' : 'Page rewrite'

const when = (iso: string) => new Date(iso).toLocaleString(undefined, { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' })

// What a finished draft came back with, in the customer's units: blocks to
// paste, or the length of the one message, never tokens or bytes.
function summary(b: RewriteBody | OutreachBody): string {
  if ('body' in b) return `${b.body.split(/\s+/).filter(Boolean).length} words to paste`
  const parts: string[] = []
  if (b.passages?.length) parts.push(`${b.passages.length} ${b.passages.length === 1 ? 'passage' : 'passages'}`)
  if (b.faq?.length) parts.push(`${b.faq.length} FAQ`)
  if (b.comparison?.rows?.length) parts.push(`${b.comparison.rows.length} comparison rows`)
  return parts.join(', ') || 'nothing to publish'
}

export function DraftsPage() {
  const { me } = useApp()
  const [drafts, setDrafts] = useState<Draft[] | null>(null)
  const [err, setErr] = useState<string | null>(null)
  useEffect(() => {
    if (!me.site) return
    let cancelled = false
    getDrafts()
      .then((r) => { if (!cancelled) setDrafts(r.drafts) })
      .catch(() => { if (!cancelled) setErr('Could not load your drafts.') })
    return () => { cancelled = true }
  }, [me.site])

  if (!me.site) return <NoSite />
  if (err) return <Alert severity="error">{err}</Alert>
  if (!drafts) return <PageSkeleton title="Drafts" />
  return (
    <Stack sx={{ gap: 3 }}>
      <PageHead
        title="Drafts"
        lead="Copy we have written for you, newest first: blocks for your own pages, and messages for the pages that already cite your rivals. Nothing is published or sent for you: open a draft, copy it, paste it in yourself."
        action={<Button component={RouterLink} to="/app/fixes" variant="outlined" size="small">Fixes</Button>}
      />
      {drafts.length ? (
        <Card sx={{ p: 0, overflow: 'hidden' }}>
          <Box sx={{ overflowX: 'auto' }}>
            <Table size="small">
              <TableHead>
                <TableRow>
                  <TableCell>Target</TableCell>
                  <TableCell>Kind</TableCell>
                  <TableCell>Written</TableCell>
                  <TableCell>What came back</TableCell>
                  <TableCell />
                </TableRow>
              </TableHead>
              <TableBody>
                {drafts.map((d) => (
                  <TableRow key={d.id}>
                    <TableCell sx={{ fontWeight: 500 }}>{name(d)}</TableCell>
                    <TableCell sx={{ color: 'text.secondary' }}>{draftKind(d)}</TableCell>
                    <TableCell sx={tabular}>{when(d.created_at)}</TableCell>
                    <TableCell sx={{ whiteSpace: 'normal', color: 'text.secondary' }}>
                      {d.error
                        ? <Tag tone="bad">{d.error}</Tag>
                        : d.body ? summary(d.body) : <Tag>Writing</Tag>}
                    </TableCell>
                    <TableCell align="right">
                      <Button component={RouterLink} to={`/app/drafts/${d.id}`} size="small" variant="text">Open</Button>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </Box>
        </Card>
      ) : (
        <Typography color="text.secondary">
          No drafts yet. A fix in the refresh group offers to rewrite the page it is about.
        </Typography>
      )}
    </Stack>
  )
}

// One block of copy: the heading, the words, and the one way it leaves the
// app. Every block is readable at rest; nothing here waits on a script.
function Block({ title, copy, label, children }: { title: string; copy: string; label?: string; children: React.ReactNode }) {
  return (
    <Card sx={{ minWidth: 0 }}>
      <Stack direction="row" sx={{ alignItems: 'flex-start', justifyContent: 'space-between', gap: 1.5, mb: 1 }}>
        <Typography variant="h4" component="h3" sx={{ fontSize: 16, minWidth: 0 }}>{title}</Typography>
        <Box sx={{ flex: 'none' }}><CopyButton text={copy} label={label} /></Box>
      </Stack>
      {children}
    </Card>
  )
}

function Blocks({ body, jsonld }: { body: RewriteBody; jsonld?: string }) {
  const table = comparisonMd(body.comparison)
  const rows = body.comparison?.rows ?? []
  return (
    <Stack sx={{ gap: 2, minWidth: 0 }}>
      {(body.passages ?? []).map((p, i) => (
        <Block key={i} title={p.heading || p.question} copy={passageMd(p)}>
          {p.question && <Eyebrow>Answers: {p.question}</Eyebrow>}
          <Typography sx={{ mt: 0.5, whiteSpace: 'pre-wrap' }}>{p.text}</Typography>
        </Block>
      ))}
      {body.faq?.length ? (
        <Block title="Questions buyers ask" copy={faqMd(body.faq)}>
          <Stack sx={{ gap: 1.5 }}>
            {body.faq.map((f, i) => (
              <Box key={i}>
                <Typography sx={{ fontWeight: 500 }}>{f.q}</Typography>
                <Typography color="text.secondary">{f.a}</Typography>
              </Box>
            ))}
          </Stack>
          {jsonld && (
            <Box sx={{ mt: 1.5 }}><CopyButton text={jsonld} label="Copy FAQ JSON-LD" /></Box>
          )}
        </Block>
      ) : null}
      {rows.length ? (
        <Block title="How we compare" copy={table}>
          <Box sx={{ overflowX: 'auto' }}>
            <Table size="small">
              {body.comparison?.columns?.length ? (
                <TableHead>
                  <TableRow>{body.comparison.columns.map((c, i) => <TableCell key={i}>{c}</TableCell>)}</TableRow>
                </TableHead>
              ) : null}
              <TableBody>
                {rows.map((r, i) => (
                  <TableRow key={i}>{r.map((c, j) => <TableCell key={j} sx={{ whiteSpace: 'normal' }}>{c}</TableCell>)}</TableRow>
                ))}
              </TableBody>
            </Table>
          </Box>
        </Block>
      ) : null}
      {body.notes?.length ? (
        <Notes notes={body.notes} sub="Nothing here is on your page, so nothing here was written. State the fact somewhere quotable and ask for the rewrite again." />
      ) : null}
    </Stack>
  )
}

// What could not be written, and why. Not copy to publish: it says what the
// page or the run's own facts would have to state first.
function Notes({ notes, sub }: { notes: string[]; sub: string }) {
  return (
    <Card sx={{ minWidth: 0 }}>
      <Typography variant="h4" component="h3" sx={{ fontSize: 16 }}>Left out, and why</Typography>
      <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>{sub}</Typography>
      <Stack component="ul" sx={{ gap: 0.5, mt: 1, mb: 0, pl: 2.5 }}>
        {notes.map((n, i) => <Typography key={i} component="li" variant="body2">{n}</Typography>)}
      </Stack>
    </Card>
  )
}

// A pipe inside a cell would split it into two columns in their table.
const rowMd = (r: OutreachRow) => `| ${[r.best_for, r.wins, r.falls_short].map((c) => c.replace(/\|/g, '\\|')).join(' | ')} |`

// A note from the writer reads as a sentence, not a log line.
const noteText = (n: string) => { const t = n.replace(/^removed:\s*/i, '').trim(); return t.charAt(0).toUpperCase() + t.slice(1) }

// One message for one page we do not own. The message is the page: it sits
// alone in the reading column at letter measure, with the one button that
// takes it away. Where it goes, the optional table row and what was kept out
// of it stand beside it as plain notes, not as more cards.
function Outreach({ draft }: { draft: Draft }) {
  const body = draft.body as OutreachBody | undefined
  if (!body) return <Alert severity="info">We are writing the message. This takes about a minute.</Alert>
  const row = body.row
  const words = body.body.split(/\s+/).filter(Boolean).length
  return (
    <div className="grid min-w-0 items-start gap-x-10 gap-y-6 lg:grid-cols-[minmax(0,1fr)_300px]">
      <Panel bodyClassName="p-0">
        <div className="flex min-w-0 flex-wrap items-center justify-between gap-3 border-b border-rule px-5 py-3">
          <p className="min-w-0 text-[13px] text-muted-foreground">To the editor of <span className="font-medium text-ink">{pageHost(draft.target)}</span> · {words} words</p>
          <CopyButton text={body.body} label="Copy message" />
        </div>
        <p className="max-w-[68ch] whitespace-pre-wrap break-words px-5 py-6 text-[16px] leading-[1.65]">{body.body}</p>
        {row && (
          <div className="border-t border-rule px-5 py-4">
            <div className="flex min-w-0 flex-wrap items-center justify-between gap-3">
              <p className="text-sm font-medium">If their page has a comparison table, offer this row</p>
              <CopyButton text={rowMd(row)} label="Copy row" />
            </div>
            <dl className="mt-3 grid min-w-0 gap-x-6 gap-y-3 sm:grid-cols-3">
              {([['Best for', row.best_for], ['Where it wins', row.wins], ['Where it falls short', row.falls_short]] as const).map(([k, v]) => (
                <div key={k} className="min-w-0">
                  <dt className="text-[13px] text-muted-foreground">{k}</dt>
                  <dd className="mt-0.5 text-sm">{v}</dd>
                </div>
              ))}
            </dl>
          </div>
        )}
      </Panel>

      <aside className="min-w-0 space-y-6 text-sm">
        <div>
          <p className="text-[13px] font-medium text-muted-foreground">Where it goes</p>
          <p className="mt-1 break-words"><PageLink url={draft.target} host={pageHost(draft.target)} /></p>
          <p className="mt-1.5 text-[13px] text-muted-foreground">Find the author or the contact page there, and send it from your own address.</p>
        </div>
        {!!body.notes?.length && (
          <div>
            <p className="text-[13px] font-medium text-muted-foreground">Kept out of the message</p>
            <ul className="mt-1 space-y-1">
              {body.notes.map((n, i) => <li key={i}>{noteText(n)}</li>)}
            </ul>
            <p className="mt-1.5 text-[13px] text-muted-foreground">Your last run did not measure these, so they were left out rather than guessed.</p>
          </div>
        )}
        <div>
          <p className="text-[13px] font-medium text-muted-foreground">Sending</p>
          <p className="mt-1">We never post this for you. Paste it yourself, and keep the disclosure.</p>
        </div>
        <p className="text-[13px] text-muted-foreground">Written {when(draft.created_at)}, from what your last run counted about this page.</p>
      </aside>
    </div>
  )
}

export function DraftPage() {
  const t = useTokens()
  const { me } = useApp()
  const id = Number(useParams().id)
  const [draft, setDraft] = useState<Draft | null>(null)
  const [err, setErr] = useState<string | null>(null)
  const settled = !!draft && (!!draft.body || !!draft.error)

  // The rewrite runs in the worker, so the page waits for it instead of
  // asking the customer to reload; the poll stops the moment it has landed.
  useEffect(() => {
    if (!me.site || !id || settled) return
    let cancelled = false
    const load = () => getDraft(id)
      .then((r) => { if (!cancelled) setDraft(r.draft) })
      .catch(() => { if (!cancelled) setErr('Could not load this draft.') })
    load()
    const timer = setInterval(load, 4000)
    return () => { cancelled = true; clearInterval(timer) }
  }, [id, me.site, settled])

  if (!me.site) return <NoSite />
  if (err) return <Alert severity="error">{err}</Alert>
  if (!draft) return <PageSkeleton title="Draft" shape="split" />
  const href = safeURL(draft.target)
  return (
    <Stack sx={{ gap: 3 }}>
      <PageHead
        title={draft.kind === 'outreach' ? `Message for ${name(draft)}` : name(draft)}
        lead={draft.kind === 'outreach'
          ? undefined
          : `Rewritten from this page's own words on ${when(draft.created_at)}. Nothing is published for you: copy a block and paste it in, then mark the fix done and we will check the page for it.`}
        action={
          <Stack direction="row" sx={{ gap: 1, flex: 'none', flexWrap: 'wrap', justifyContent: 'flex-end' }}>
            <Button component={RouterLink} to="/app/fixes" variant="text" size="small">Back to Fixes</Button>
            <Button component={RouterLink} to="/app/drafts" variant="text" size="small">All drafts</Button>
            {draft.kind === 'rewrite' && draft.body && <CopyButton text={toMarkdown(draft.body)} label="Copy all as Markdown" />}
          </Stack>
        }
      />
      {draft.kind !== 'outreach' && href && (
        <Link href={href} target="_blank" rel="noopener noreferrer" variant="body2" sx={{ wordBreak: 'break-all' }}>{draft.target}</Link>
      )}
      {draft.error ? (
        <Alert severity="warning">{draft.error}</Alert>
      ) : draft.kind === 'outreach' ? (
        <Outreach draft={draft} />
      ) : !draft.body ? (
        <Alert severity="info">We are reading the page and writing the blocks. This takes about a minute.</Alert>
      ) : (
        <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', md: 'minmax(0, 1fr) minmax(0, 1.1fr)' }, gap: 2, alignItems: 'start' }}>
          <Card sx={{ minWidth: 0, position: { md: 'sticky' }, top: 16 }}>
            <Eyebrow>The page as we read it</Eyebrow>
            <Box sx={{
              mt: 1, p: 1.5, bgcolor: t.sunken, maxHeight: 620, overflow: 'auto',
              whiteSpace: 'pre-wrap', wordBreak: 'break-word', fontSize: 14, lineHeight: 1.6,
            }}>
              {draft.body.page_text || 'We did not keep this page’s text with the draft.'}
            </Box>
          </Card>
          <Blocks body={draft.body} jsonld={draft.faq_jsonld} />
        </Box>
      )}
    </Stack>
  )
}

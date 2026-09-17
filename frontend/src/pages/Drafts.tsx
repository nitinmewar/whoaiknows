import { useEffect, useState } from 'react'
import { Link as RouterLink, useParams } from 'react-router-dom'
import {
  Alert, Box, Button, Link, Skeleton, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography,
} from '@mui/material'
import { useApp } from '../AppLayout'
import { Card, CopyButton, Eyebrow, Tag, tabular } from '../components/ui'
import { PageHead } from './RatingPages'
import { NoSite } from './Lists'
import { getDraft, getDrafts, pagePath, safeURL, type Draft, type RewriteBody } from '../api'
import { comparisonMd, faqMd, passageMd, toMarkdown } from '../drafts'
import { useTokens } from '../theme'

const when = (iso: string) => new Date(iso).toLocaleString(undefined, { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' })

// What a finished draft came back with, in the customer's units: blocks to
// paste, not tokens or bytes.
function blockCount(b: RewriteBody): string {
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
  if (!drafts) return <Skeleton variant="rounded" height={320} />
  return (
    <Stack sx={{ gap: 2, maxWidth: 880 }}>
      <PageHead
        title="Drafts"
        lead="Pages we have rewritten into the blocks engines quote, newest first. Nothing is published for you: open a draft, copy the blocks, paste them into your CMS."
        action={<Button component={RouterLink} to="/app/fixes" variant="outlined" size="small">Fixes</Button>}
      />
      {drafts.length ? (
        <Card sx={{ p: 0, overflow: 'hidden' }}>
          <Box sx={{ overflowX: 'auto' }}>
            <Table size="small">
              <TableHead>
                <TableRow>
                  <TableCell>Page</TableCell>
                  <TableCell>Written</TableCell>
                  <TableCell>What came back</TableCell>
                  <TableCell />
                </TableRow>
              </TableHead>
              <TableBody>
                {drafts.map((d) => (
                  <TableRow key={d.id}>
                    <TableCell sx={{ fontWeight: 600 }}>{pagePath(d.target)}</TableCell>
                    <TableCell sx={tabular}>{when(d.created_at)}</TableCell>
                    <TableCell sx={{ whiteSpace: 'normal', color: 'text.secondary' }}>
                      {d.error
                        ? <Tag tone="red">{d.error}</Tag>
                        : d.body ? blockCount(d.body) : <Tag tone="blue">Writing</Tag>}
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
                <Typography sx={{ fontWeight: 600 }}>{f.q}</Typography>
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
        <Card sx={{ minWidth: 0 }}>
          <Typography variant="h4" component="h3" sx={{ fontSize: 16 }}>Left out, and why</Typography>
          <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>
            Nothing here is on your page, so nothing here was written. State the fact somewhere quotable and ask for the rewrite again.
          </Typography>
          <Stack component="ul" sx={{ gap: 0.5, mt: 1, mb: 0, pl: 2.5 }}>
            {body.notes.map((n, i) => <Typography key={i} component="li" variant="body2">{n}</Typography>)}
          </Stack>
        </Card>
      ) : null}
    </Stack>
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
  if (!draft) return <Skeleton variant="rounded" height={420} />
  const href = safeURL(draft.target)
  return (
    <Stack sx={{ gap: 2, maxWidth: 1080 }}>
      <PageHead
        title={pagePath(draft.target)}
        lead={`Rewritten from this page's own words on ${when(draft.created_at)}. Nothing is published for you: copy a block and paste it in, then mark the fix done and we will check the page for it.`}
        action={
          <Stack direction="row" sx={{ gap: 1, flex: 'none', flexWrap: 'wrap', justifyContent: 'flex-end' }}>
            <Button component={RouterLink} to="/app/drafts" variant="text" size="small">All drafts</Button>
            {draft.body && <CopyButton text={toMarkdown(draft.body)} label="Copy all as Markdown" />}
          </Stack>
        }
      />
      {href && (
        <Link href={href} target="_blank" rel="noopener noreferrer" variant="body2" sx={{ wordBreak: 'break-all' }}>{draft.target}</Link>
      )}
      {draft.error ? (
        <Alert severity="warning">{draft.error}</Alert>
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

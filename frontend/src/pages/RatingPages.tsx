import type { ReactNode } from 'react'
import { Link as RouterLink, useNavigate } from 'react-router-dom'
import { Alert, Box, Button, Link, Skeleton, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import { useEffect, useState } from 'react'
import { useApp, useSiteRating } from '../AppLayout'
import { BrandRow, Card, CopyButton, Eyebrow, Group, PageHead, Scroller, Tag, tabular } from '../components/ui'
import { Gain } from '../components/ResultView'
import BotMatrix from '../components/BotMatrix'
import { EarnSection } from '../components/Earn'
import { NoSite } from './Lists'
import {
  ApiError, bucketLabel, buckets, categoryLabel, getFixesDone, markFixDone, pagePath, requestRewrite, safeURL,
  sourceTypeLabel, unmarkFix, type Fix, type FixDone, type Fixes, type PageNote, type Rating,
} from '../api'
import { mono, useTokens } from '../theme'


// Every detail page renders the site's rating, so the states before there is
// one to render live here once: no site, a bare site, loading, failed.
export function RatingGate({ children }: { children: (r: Rating, full: string) => ReactNode }) {
  const { me } = useApp()
  const { row, full, missing, err } = useSiteRating()
  if (!me.site) return <NoSite />
  if (missing) {
    return (
      <Card sx={{ p: 3, maxWidth: 560 }}>
        <Typography variant="h3" component="h1">No run yet for {me.site.domain}</Typography>
        <Typography color="text.secondary" sx={{ mt: 1 }}>Rate the site from the Overview and its detail appears here.</Typography>
        <Button component={RouterLink} to="/app" variant="contained" sx={{ mt: 2.5 }}>Go to Overview</Button>
      </Card>
    )
  }
  if (err) return <Alert severity="error">{err}</Alert>
  if (!row) return <Skeleton variant="rounded" height={420} />
  if (row.status !== 'done' || !row.rating) {
    return <Alert severity="info">The rating for {row.domain} is still running. It usually takes about two minutes.</Alert>
  }
  return <>{children(row.rating, full)}</>
}

export { PageHead }

export function SourcesPage() {
  const t = useTokens()
  return (
    <RatingGate>
      {(r, full) => {
        const sources = r.Sources ?? []
        const own = sources.filter((s) => s.Own).reduce((a, s) => a + s.Count, 0)
        const total = sources.reduce((a, s) => a + s.Count, 0)
        // Against the most-cited site, not against the total: with twenty
        // sources every bar would be a sliver of the width and the list would
        // read as empty. The leader fills the row, everyone else is measured
        // against the leader.
        const most = Math.max(1, ...sources.map((s) => s.Count))
        const barPct = (n: number) => Math.round((100 * n) / most)
        const pages = r.Pages ?? []
        const byHost = new Map<string, PageNote[]>()
        for (const pg of pages) byHost.set(pg.Host, [...(byHost.get(pg.Host) ?? []), pg])
        const read = pages.filter((pg) => pg.Fetched).length
        return (
          <Stack sx={{ gap: 2.5 }}>
            <PageHead
              title="Sources"
              lead={`Every page the engines cited when answering your prompts, most cited first. ${total ? `${own} of ${total} citations point at you.` : ''} ${
                pages.length ? `This run read ${read} of the ${pages.length} pages cited most, and says why each one wins.` : 'The move column is how to get onto each one.'
              }`}
              action={<Button component={RouterLink} to={`${full}#sources`} variant="outlined" size="small">Full report</Button>}
            />
            {r.Pages == null && sources.length > 0 && (
              <Alert severity="info">
                A tracked run reads the pages the engines cite most and says what each one has that yours does not. That arrives with your next run.
              </Alert>
            )}
            {sources.length ? (
              <Card sx={{ p: 0, overflow: 'hidden' }}>
                {/* A bare overflow box scrolls by touch and by nothing else:
                    no fade to say it scrolls, no focus to reach it from a
                    keyboard. Same component as every other wide table here. */}
                <Scroller note="Scroll sideways for the count and your move">
                  <Table size="small">
                    <TableHead>
                      <TableRow>
                        <TableCell sx={{ width: 28 }}>#</TableCell>
                        <TableCell>Site</TableCell>
                        <TableCell>Type</TableCell>
                        <TableCell align="right">Cited</TableCell>
                        <TableCell sx={{ width: '45%' }}>Your move</TableCell>
                      </TableRow>
                    </TableHead>
                    <TableBody>
                      {sources.map((s, i) => (
                        // Bar-in-row: the row's own background is this site's
                        // share of every citation in the run, so the shape of
                        // the list is readable before a single number is. The
                        // hairlines stay because these rows run to several
                        // lines — Dub can drop them because its rows are one.
                        <TableRow key={s.Host} data-barrow="1" sx={{
                          background: `linear-gradient(to right, ${s.Own ? t.youWash : t.sunken} ${barPct(s.Count)}%, transparent ${barPct(s.Count)}%)`,
                        }}>
                          <TableCell sx={{ color: 'text.disabled', ...tabular }}>{i + 1}</TableCell>
                          <TableCell sx={{ whiteSpace: 'normal' }}>
                            <BrandRow name={s.Host} own={s.Own} bold={s.Own} wrap />
                            {/* The page, not just the host: this is where the work happens. */}
                            <Stack sx={{ gap: 0.25, mt: 0.5, ml: 3.5 }}>
                              {(s.URLs ?? []).map(safeURL).filter((u): u is string => !!u).map((u) => (
                                <Link key={u} href={u} target="_blank" rel="noopener noreferrer nofollow" variant="caption" sx={{ wordBreak: 'break-all' }}>
                                  {pagePath(u)}
                                </Link>
                              ))}
                            </Stack>
                            {(byHost.get(s.Host) ?? []).map((pg) => <ReadPage key={pg.URL} page={pg} you={r.Profile.name} />)}
                          </TableCell>
                          <TableCell><Tag tone={s.Own ? 'you' : 'neutral'}>{s.Own ? 'Yours' : (sourceTypeLabel[s.Type] ?? s.Type) || 'Other'}</Tag></TableCell>
                          <TableCell align="right" sx={tabular}>{s.Count}</TableCell>
                          <TableCell sx={{ whiteSpace: 'normal', color: 'text.secondary' }}>{s.Own ? 'Already citing you. Keep those pages current.' : s.Action}</TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </Scroller>
              </Card>
            ) : (
              <Typography color="text.secondary">No sources were cited in this run.</Typography>
            )}
          </Stack>
        )
      }}
    </RatingGate>
  )
}

const moveLabel: Record<string, string> = { beat: 'Beat it', join: 'Join it', pitch: 'Pitch it', listing: 'Fix your listing' }

// One cited page a tracked run read: the move as a tag, who it recommends
// and where you fall, the facts measured on it, then what the writer made of
// them. An unread page shows its counts and why, rather than pretending.
function ReadPage({ page: pg, you }: { page: PageNote; you: string }) {
  const t = useTokens()
  const href = safeURL(pg.URL)
  const facts: string[] = []
  if (pg.Fetched) {
    if (pg.Tables > 0) facts.push(pg.Tables === 1 ? 'a comparison table' : `${pg.Tables} tables`)
    if (pg.Priced) facts.push('prices')
    if (pg.Year) facts.push(pg.Year)
    if (pg.Questions > 0) facts.push(`${pg.Questions} question ${pg.Questions === 1 ? 'heading' : 'headings'}`)
    facts.push(`${pg.Words.toLocaleString()} words`)
  }
  const brands = (pg.Brands ?? []).filter((b) => b !== you)
  return (
    <Box sx={{ mt: 1.25, ml: 3.5, pl: 1.5, borderLeft: 2, borderColor: t.border, whiteSpace: 'normal' }}>
      <Stack direction="row" sx={{ gap: 1, alignItems: 'center', flexWrap: 'wrap' }}>
        {href
          ? <Link href={href} target="_blank" rel="noopener noreferrer nofollow" variant="body2" sx={{ fontWeight: 500 }}>{pg.Title || pagePath(pg.URL)}</Link>
          : <Typography variant="body2" sx={{ fontWeight: 500 }}>{pg.Title || pg.URL}</Typography>}
        {pg.Move && <Tag>{moveLabel[pg.Move] ?? pg.Move}</Tag>}
        <Typography variant="caption" color="text.secondary" sx={tabular}>cited in {pg.Count}</Typography>
      </Stack>
      {!pg.Fetched ? (
        <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mt: 0.25 }}>
          Could not be read{pg.Reason ? `: ${pg.Reason}` : ''}. The counts above still stand.
        </Typography>
      ) : (
        <>
          <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mt: 0.25 }}>
            {brands.length ? `Recommends ${brands.slice(0, 6).join(', ')}${brands.length > 6 ? ` and ${brands.length - 6} more` : ''}` : 'Names no brand we track'}
            {' \u00b7 '}
            {pg.NamesUs ? <Box component="span" sx={{ color: 'success.main', fontWeight: 500 }}>you: #{pg.OurPlace}</Box> : <Box component="span" sx={{ color: 'error.main', fontWeight: 500 }}>you: not named</Box>}
            {facts.length ? ` \u00b7 ${facts.join(', ')}` : ''}
          </Typography>
          {(pg.What || pg.Why || pg.Do) ? (
            <Stack sx={{ gap: 0.75, mt: 0.75 }}>
              {pg.What && <Typography variant="body2">{pg.What}</Typography>}
              {pg.Why && <Box><Eyebrow>Why engines cite it</Eyebrow><Typography variant="body2" color="text.secondary">{pg.Why}</Typography></Box>}
              {pg.Do && <Box><Eyebrow>Your move</Eyebrow><Typography variant="body2">{pg.Do}</Typography></Box>}
            </Stack>
          ) : (
            <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mt: 0.25 }}>The write-up did not come back this run. The facts above are measured and stand.</Typography>
          )}
        </>
      )}
    </Box>
  )
}

const shortDate = (iso: string) => new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'short' })

// These keys come from the engines' answers, not the site, so no re-crawl can
// ever confirm them (the set is pinned by TestVerifyReadsTheSignalsAgain).
const unverifiable = (key: string) => key === 'comparison' || key === 'accuracy' || key.startsWith('presence:')

// verification is what the re-crawl found: a date it went live, what is still
// missing, or that this fix is not one the site can answer for (spec/21 §4.1).
// Empty until the worker has looked.
function verification(key: string, done: FixDone): string {
  if (done.verified_at) return `Verified live on ${shortDate(done.verified_at)}.`
  if (unverifiable(key)) return "We can't verify this from your site; the Monday runs will show it."
  return done.verify_note ? `Not found yet: ${done.verify_note}.` : ''
}

// Done is the only proof the product can offer that the work paid off: the
// prompts a fix targets, how they stood when the customer marked it, and how
// they stand in the newest run.
function Done({ fix, done, onChange }: { fix: Fix; done?: FixDone; onChange: (r: Fixes) => void }) {
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<string | null>(null)
  async function toggle() {
    setBusy(true)
    setErr(null)
    try {
      onChange(done ? await unmarkFix(fix.Key) : await markFixDone(fix.Key))
    } catch {
      setErr('Could not save that. Try again.')
    } finally {
      setBusy(false)
    }
  }
  const base = done?.baseline
  const now = done?.now
  const moved = base && now && (now.named !== base.named || now.score !== base.score)
  const checked = done ? verification(fix.Key, done) : ''
  return (
    <Stack sx={{ gap: 0.75, mt: 1.5 }}>
      <Stack direction="row" sx={{ alignItems: 'center', gap: 1.5, flexWrap: 'wrap' }}>
        <Button size="small" variant={done ? 'text' : 'outlined'} onClick={toggle} disabled={busy}>
          {done ? 'Not done after all' : 'I have done this'}
        </Button>
        {done && <Tag tone={moved ? 'good' : 'neutral'}>Done {shortDate(done.marked_at)}</Tag>}
      </Stack>
      {checked && (
        <Typography variant="body2" sx={{ color: done?.verified_at ? 'success.main' : 'text.secondary' }}>{checked}</Typography>
      )}
      {done && base && now && (
        <Typography variant="body2" color="text.secondary" sx={tabular}>
          {base.queries?.length
            ? `Of the ${base.queries.length} ${base.queries.length === 1 ? 'prompt' : 'prompts'} this targets, ${base.named} named you when you marked it and ${now.named} ${now.named === 1 ? 'does' : 'do'} now. `
            : ''}
          Score {base.score} then, {now.score} now.
          {!moved && ' Nothing has moved yet; the next run is the one to watch.'}
        </Typography>
      )}
      {err && <Typography variant="body2" sx={{ color: 'error.main' }}>{err}</Typography>}
    </Stack>
  )
}

// The bot audit's findings carry their artifact as content (spec/22 §5), not
// as the kind of one of the run's artifacts, so the card shows it here instead
// of sending the customer to the report's tabs. Three shapes: a corrected
// robots.txt, the one sentence naming the edge setting, the dead URLs.
const fromAudit = (key: string) => key === 'sitemap' || key.startsWith('bot_blocked:') || key.startsWith('broken:')

function AuditArtifact({ fix: f }: { fix: Fix }) {
  const t = useTokens()
  const urls = f.Key.startsWith('broken:')
  const lines = f.Artifact.split('\n').map((l) => l.trim()).filter(Boolean)
  const sentence = !urls && lines.length === 1
  return (
    <Box sx={{ mt: 1.5 }}>
      <Stack direction="row" sx={{ alignItems: 'center', justifyContent: 'space-between', gap: 1, mb: 0.75 }}>
        <Eyebrow>{urls ? 'The pages' : sentence ? 'The setting' : 'Your robots.txt, corrected'}</Eyebrow>
        <CopyButton text={f.Artifact} />
      </Stack>
      {sentence && <Typography variant="body2">{f.Artifact}</Typography>}
      {urls && (
        <Stack component="ul" sx={{ gap: 0.25, m: 0, pl: 2.5 }}>
          {lines.map((u) => (
            <Typography key={u} component="li" variant="body2" sx={{ fontFamily: mono, fontSize: 13, wordBreak: 'break-all' }}>{u}</Typography>
          ))}
        </Stack>
      )}
      {!sentence && !urls && (
        <Box component="pre" sx={{
          m: 0, p: 1.5, borderRadius: '6px', bgcolor: t.sunken, overflowX: 'auto',
          fontFamily: mono, fontSize: 13, lineHeight: 1.55,
        }}>
          {f.Artifact}
        </Box>
      )}
    </Box>
  )
}

// The page a fix is about, when Go already knows which one it is: a draft's
// key carries its host and path (an older one carries a bare path, which is
// this site), and the signals the refresh bucket is made of are all measured
// on the homepage (rating.Run reads the first page it crawled).
const homepageFix = ['definition', 'structure', 'faq', 'accuracy']
function fixTarget(key: string, domain: string): string {
  if (!domain) return ''
  if (key.startsWith('rewrite:')) {
    const page = key.slice('rewrite:'.length)
    return page.startsWith('/') ? `https://${domain}${page}` : `https://${page}`
  }
  return homepageFix.includes(key) ? `https://${domain}/` : ''
}

// One click costs one model call, so the button holds while the job is queued
// and then opens the draft, which waits for the worker on its own.
function Rewrite({ fix, url }: { fix: Fix; url: string }) {
  const navigate = useNavigate()
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<string | null>(null)
  async function start() {
    setBusy(true)
    setErr(null)
    try {
      navigate(`/app/drafts/${(await requestRewrite(url, fix.Key)).id}`)
    } catch (x) {
      setErr(x instanceof ApiError ? x.message : 'Could not start that rewrite.')
      setBusy(false)
    }
  }
  return (
    <Box sx={{ mt: 1.5 }}>
      <Button size="small" variant="text" disabled={busy} onClick={start} sx={{ ml: -1 }}>
        {busy ? 'Reading the page\u2026' : 'Rewrite this page'}
      </Button>
      {err && <Typography variant="body2" sx={{ color: 'error.main' }}>{err}</Typography>}
    </Box>
  )
}

// A fix is a row in its bucket's container, not a card of its own. Three
// fixes used to mean three floating boxes with three borders and three
// shadows' worth of visual weight for what is one ranked list — the author's
// standing rule, and the shape Netflix's preferences and Polar's billing
// settings both use: one container per section, hairline rows inside.
//
// The points sit in their own column on the left with the rank, so the eye
// can run down the gains without reading a word, and they are ink: `+7 pts`
// is a measurement, not good news, and green here was the third unrelated
// hue on the page.
function FixRow({ fix: f, rank, full, domain, done, onChange }: {
  fix: Fix; rank: number; full: string; domain: string; done?: FixDone; onChange: (r: Fixes) => void
}) {
  const target = fixTarget(f.Key, domain)
  return (
    <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', sm: '84px 1fr' }, gap: { xs: 1, sm: 2.5 }, px: 2, py: 2 }}>
      <Stack sx={{ alignItems: { xs: 'center', sm: 'flex-start' }, flexDirection: { xs: 'row', sm: 'column' }, gap: { xs: 1.5, sm: 0.25 } }}>
        <Typography variant="body2" color="text.disabled" sx={tabular}>{String(rank).padStart(2, '0')}</Typography>
        <Gain points={f.EstGain} />
      </Stack>
      <Box sx={{ minWidth: 0 }}>
        <Stack direction="row" sx={{ alignItems: 'center', flexWrap: 'wrap', gap: 1 }}>
          <Typography variant="h4" component="h3" sx={{ fontSize: 16 }}>{f.Title}</Typography>
          <Tag>{categoryLabel[f.Category] ?? f.Category}</Tag>
        </Stack>
        {f.Detail && <Typography sx={{ mt: 0.75, maxWidth: '75ch', color: 'text.secondary' }}>{f.Detail}</Typography>}
        {(f.Queries?.length || f.Sources?.length || f.Displaces) ? (
          <Stack direction="row" sx={{ flexWrap: 'wrap', gap: 0.75, mt: 1.5 }}>
            {f.Displaces && <Tag tone="bad">displaces {f.Displaces}</Tag>}
            {(f.Sources ?? []).map((s) => <Tag key={s}>{s}</Tag>)}
            {(f.Queries ?? []).map((q) => <Tag key={q}>{q}</Tag>)}
          </Stack>
        ) : null}
        {f.Key.startsWith('rewrite:') ? (
          <Button component={RouterLink} to={`/app/drafts/${f.Artifact}`} size="small" variant="text" sx={{ mt: 1.5, ml: -1 }}>
            Open the draft
          </Button>
        ) : (
          <>
            {f.Artifact && (fromAudit(f.Key) ? <AuditArtifact fix={f} /> : (
              <Button component={RouterLink} to={`${full}#artifacts`} size="small" variant="text" sx={{ mt: 1.5, ml: -1 }}>
                Open the ready-to-paste code
              </Button>
            ))}
            {target && <Rewrite fix={f} url={target} />}
          </>
        )}
        {f.Key && <Done fix={f} done={done} onChange={onChange} />}
      </Box>
    </Box>
  )
}

export function FixesPage() {
  const { me } = useApp()
  const [saved, setSaved] = useState<Fixes>({ fixes: [], candidates: [] })
  useEffect(() => {
    let cancelled = false
    getFixesDone().then((r) => { if (!cancelled) setSaved(r) }).catch(() => {})
    return () => { cancelled = true }
  }, [])
  return (
    <RatingGate>
      {(r, full) => {
        // The drafts' own fixes sit beside the run's: copy that is written
        // and waiting to be published (spec/22 §3).
        const fixes = [...(r.Fixes ?? []), ...(saved.candidates ?? [])]
        const byKey = new Map(saved.fixes.map((d) => [d.key, d]))
        const total = fixes.reduce((a, f) => a + (f.EstGain || 0), 0)
        const card = (f: Fix) => (
          <FixRow key={f.Key || f.ID} fix={f} rank={fixes.indexOf(f) + 1} full={full} domain={me.site?.domain ?? ''}
            done={byKey.get(f.Key)} onChange={setSaved} />
        )
        // A bucket with nothing in it is left out, except technical and earn:
        // the crawler matrix lives in one and the pages to earn a mention on in
        // the other, and neither is a fix card. Fixes from a rating stored
        // before spec 22 carry no bucket at all and keep the old flat list.
        const all = buckets.map((b) => [b, fixes.filter((f) => f.Bucket === b)] as const)
        const groups = all.some(([, list]) => list.length)
          ? all.filter(([b, list]) => list.length || b === 'technical' || b === 'earn')
          : []
        const loose = fixes.filter((f) => !f.Bucket || !buckets.includes(f.Bucket))
        return (
          <Stack sx={{ gap: 3 }}>
            <PageHead
              title="Fixes"
              lead={`Grouped by the kind of work, cheapest to own first, and ranked inside each group. ${total ? `${total} points available in total.` : ''}`}
              action={<Button component={RouterLink} to={`${full}#artifacts`} variant="outlined" size="small">Paste-ready code</Button>}
            />
            {groups.map(([b, list]) => (
              <Stack key={b} sx={{ gap: 2 }}>
                {list.length ? (
                  <Group title={bucketLabel[b]} action={
                    <Box sx={{ pt: 0.5, color: 'text.secondary' }}>
                      <Gain points={list.reduce((a, f) => a + (f.EstGain || 0), 0)} />
                    </Box>
                  }>
                    {list.map(card)}
                  </Group>
                ) : (
                  <Typography variant="h4" component="h2">{bucketLabel[b]}</Typography>
                )}
                {b === 'technical' && <BotMatrix fallback={r.BotAudit} />}
                {!list.length && b === 'technical' && <Typography color="text.secondary">Nothing to fix here.</Typography>}
                {b === 'earn' && <EarnSection share={r.Overall.ExternalShare} anyCitations={!!r.Sources?.length} />}
              </Stack>
            ))}
            {loose.length ? <Group>{loose.map(card)}</Group> : null}
            {!fixes.length && <Typography color="text.secondary">Nothing obvious to fix. Track it weekly to keep it that way.</Typography>}
          </Stack>
        )
      }}
    </RatingGate>
  )
}

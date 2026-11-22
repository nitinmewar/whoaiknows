import { useEffect, useState, type ReactNode } from 'react'
import { Link as RouterLink, useNavigate, useParams } from 'react-router-dom'
import {
  Accordion, AccordionDetails, AccordionSummary, Box, Button, Divider, Link, Paper, Stack, Tab, Tabs,
  Table, TableBody, TableCell, TableHead, TableRow, Typography,
} from '@mui/material'
import ExpandMoreRoundedIcon from '@mui/icons-material/ExpandMoreRounded'
import CheckRoundedIcon from '@mui/icons-material/CheckRounded'
import CloseRoundedIcon from '@mui/icons-material/CloseRounded'
import {
  ApiError, band, categoryLabel, engineShort, getFullRating, getRunReport, signalRows, sourceTypeLabel,
  type Answer, type Artifact, type Rating, type RatingRow, type Result,
} from '../api'
import { EngineStrip, PanelSkeleton, QueryGrid, ScoreRing, TableSkeleton, bandTone } from '../components/ResultView'
import { Skeleton } from '@/components/ui/skeleton'
import { usePageTitle } from '../title'
import { reaches } from '../overview'
import { EngineName } from '../components/EngineLogo'
import { Card, CopyButton, Stat, StatRow, Tag, tabular } from '../components/ui'
import { mono, useTokens } from '../theme'

const sections = [
  ['verdict', 'Verdict'], ['lose', 'Where you lose'], ['fixes', 'Fixes'], ['artifacts', 'Ready to paste'],
  ['accuracy', 'Accuracy'], ['competitors', 'Share of voice'], ['sources', 'Sources'], ['answers', 'Answers'],
] as const

const artifactHint: Record<string, string> = {
  jsonld_org: 'Paste inside <head> of your homepage in a <script type="application/ld+json"> tag. Validated against schema.org structure.',
  jsonld_faq: 'Paste inside <head> of the FAQ page. Google retired FAQ rich results in May 2026, so this is for machine readability, not a search feature.',
  llms_txt: 'Save as /llms.txt at your domain root. Optional: Google ignores it, so treat it as a courtesy to developer-facing agents.',
  entity_page: 'Publish as /about or /who-we-are. Replace bracketed placeholders with real facts.',
  faq_page: 'Publish as a FAQ page. Every tracked query is answered in your voice, with the question as the heading and answers at the length engines quote.',
  comparison: 'A publishable comparison page for the "vs" prompts. Check every claim against your own facts before publishing.',
}

function Section({ id, title, lead, children }: { id: string; title: string; lead?: string; children: ReactNode }) {
  return (
    <Box component="section" id={id} sx={{ scrollMarginTop: 72 }}>
      <Typography variant="h3" component="h2" sx={{ mb: lead ? 0.75 : 2 }}>{title}</Typography>
      {lead && <Typography color="text.secondary" sx={{ mb: 2, maxWidth: '70ch' }}>{lead}</Typography>}
      {children}
    </Box>
  )
}

function Signal({ ok, label, note, weight }: { ok: boolean; label: string; note: string; weight: number }) {
  return (
    <Stack direction="row" spacing={1.5} sx={{ alignItems: 'flex-start' }}>
      {ok ? <CheckRoundedIcon fontSize="small" color="success" /> : <CloseRoundedIcon fontSize="small" color="error" />}
      <Box sx={{ minWidth: 0 }}>
        <Stack direction="row" sx={{ alignItems: 'baseline', gap: 1, flexWrap: 'wrap' }}>
          <Typography sx={{ fontWeight: 500 }}>{label}</Typography>
          {!ok && weight > 0 && (
            <Typography variant="caption" color="text.secondary" sx={tabular}>worth {weight}</Typography>
          )}
        </Stack>
        <Typography variant="body2" color="text.secondary">{note}</Typography>
      </Box>
    </Stack>
  )
}

function ArtifactTabs({ artifacts, selected, onSelect }: { artifacts: Artifact[]; selected: number; onSelect: (i: number) => void }) {
  const a = artifacts[Math.min(selected, artifacts.length - 1)]
  return (
    <Paper sx={{ overflow: 'hidden' }}>
      <Tabs value={Math.min(selected, artifacts.length - 1)} onChange={(_, v) => onSelect(v)} variant="scrollable" scrollButtons="auto" sx={{ borderBottom: 1, borderColor: 'divider', px: 1 }}>
        {artifacts.map((x) => <Tab key={x.Kind} label={x.Title} sx={{ minHeight: 48 }} />)}
      </Tabs>
      <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1.5} sx={{ alignItems: { sm: 'center' }, justifyContent: 'space-between', px: 2, py: 1.5, borderBottom: 1, borderColor: 'divider' }}>
        <Typography variant="body2" color="text.secondary">{artifactHint[a.Kind] ?? ''}</Typography>
        <CopyButton text={a.Content} />
      </Stack>
      <Box component="pre" sx={{
        m: 0, p: 2.5, maxHeight: 520, overflow: 'auto', whiteSpace: 'pre-wrap', wordBreak: 'break-word',
        fontFamily: a.Lang === 'json' ? mono : 'inherit', fontSize: a.Lang === 'json' ? 13 : 15, lineHeight: 1.55,
      }}>
        {a.Content}
      </Box>
    </Paper>
  )
}

function AnswerBlock({ a, res }: { a: Answer; res?: Result }) {
  return (
    <Box sx={{ py: 2 }}>
      <Stack direction="row" spacing={1} sx={{ alignItems: 'center', flexWrap: 'wrap', mb: 1 }}>
        <Box sx={{ mr: 1 }}><EngineName engine={a.engine} size={16} bold /></Box>
        {a.err ? (
          <Tag>no result</Tag>
        ) : res?.Mentioned ? (
          <>
            <Tag tone="good">named, position {res.Position}</Tag>
            {res.Sentiment && res.Sentiment !== 'neutral' && <Tag>{res.Sentiment}</Tag>}
            {res.Accuracy && res.Accuracy !== 'ok' && <Tag tone="warn">accuracy: {res.Accuracy}</Tag>}
          </>
        ) : (
          <Tag tone="bad">not named</Tag>
        )}
      </Stack>
      {a.err ? (
        <Typography variant="body2" color="text.secondary">{a.err}</Typography>
      ) : (
        <>
          <Typography variant="body2" sx={{ whiteSpace: 'pre-wrap', maxHeight: 320, overflowY: 'auto' }}>{a.text || '(empty answer)'}</Typography>
          {res?.Brands?.length ? (
            <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>Brands named, in order: {res.Brands.join(', ')}</Typography>
          ) : null}
          {a.cited_urls?.length ? (
            <Stack component="ul" spacing={0.25} sx={{ pl: 2.5, m: 0, mt: 1 }}>
              {a.cited_urls.map((u) => (
                <Typography component="li" variant="body2" key={u} sx={{ wordBreak: 'break-all' }}>
                  <Link href={u} target="_blank" rel="noopener noreferrer">{u}</Link>
                </Typography>
              ))}
            </Stack>
          ) : (
            <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>No sources cited.</Typography>
          )}
        </>
      )}
    </Box>
  )
}

function Report({ r, slug }: { r: Rating; slug?: string }) {
  const t = useTokens()
  const [artifact, setArtifact] = useState(0)
  const resultFor = (e: string, q: string) => r.Results.find((x) => x.Engine === e && x.Query === q)
  const answersFor = (q: string) => (r.Answers ?? []).filter((a) => a.query === q)
  const secs = Math.round(r.Duration / 1e9)
  const b = band(r.Overall.Score)
  const engines = r.PerEngine.map((e) => e.Engine)
  const sov = r.ShareOfVoice ?? []
  const sovMax = Math.max(1, ...sov.flatMap((row) => engines.map((e) => row.ByEngine[e] ?? 0)))
  const aheadOfYou = sov.filter((row) => !row.Own && row.Total > (sov[0]?.Total ?? 0)).length
  const fixCount = r.Fixes?.length ?? 0
  const artifacts = r.Artifacts ?? []
  const openArtifact = (kind: string) => {
    const i = artifacts.findIndex((a) => a.Kind === kind)
    if (i >= 0) setArtifact(i)
  }

  return (
    <Stack sx={{ gap: 6 }}>
      <Box component="nav" sx={{
        position: 'sticky', top: 0, zIndex: 2, mx: -2, px: 2, py: 1, bgcolor: 'background.default',
        borderBottom: 1, borderColor: 'divider', display: 'flex', gap: 0.5, overflowX: 'auto', whiteSpace: 'nowrap',
      }}>
        {sections.map(([id, label]) => (
          <Link key={id} href={`#${id}`} underline="none" color="text.secondary" variant="body2" sx={{
            fontWeight: 500, px: 1.25, py: 0.75, borderRadius: '2px',
            '&:hover': { color: 'text.primary', bgcolor: t.sunken },
          }}>{label}</Link>
        ))}
      </Box>

      <Box id="verdict" sx={{ scrollMarginTop: 72 }}>
        {slug
          ? <Link component={RouterLink} to={`/r/${slug}`} variant="body2">Public score page</Link>
          : <Link component={RouterLink} to="/app" variant="body2">Back to the dashboard</Link>}
        <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', md: 'auto 1fr' }, gap: { xs: 3, md: 5 }, alignItems: 'center', mt: 2 }}>
          <ScoreRing value={r.Overall.Score} size={160} />
          <Box sx={{ minWidth: 0 }}>
            <Tag tone={bandTone[b.color]}>{b.label}</Tag>
            <Typography variant="h1" component="h1" sx={{ fontSize: 'clamp(1.6rem, 3vw, 2.25rem)', mt: 1 }}>{r.Domain}</Typography>
            <Typography sx={{ fontSize: 16, lineHeight: 1.5, mt: 1.5, maxWidth: '62ch' }}>{r.Headline}</Typography>
            <Typography variant="body2" color="text.secondary" sx={{ mt: 1.5 }}>
              {(r.Profile?.what || r.Profile?.name || r.Domain).replace(/\.$/, '')}. {r.Queries.length} buyer queries on {engines.length} engines, {secs} seconds.
            </Typography>
          </Box>
        </Box>
        <Box sx={{ mt: 4, pt: 3, borderTop: 1, borderColor: 'divider' }}>
          <StatRow>
            <Stat label="answers name you" value={`${r.Overall.Mentioned}/${r.Overall.Attempted}`} tone={`${b.color}.main`} />
            <Stat label={aheadOfYou === 1 ? 'competitor named more' : 'competitors named more'} value={String(aheadOfYou)} tone={aheadOfYou ? 'error.main' : 'success.main'} />
            <Stat label={fixCount === 1 ? 'fix to make' : 'fixes to make'} value={String(fixCount)} />
            <Stat label={r.Claims?.length === 1 ? 'wrong claim about you' : 'wrong claims about you'} value={String(r.Claims?.length ?? 0)} tone={r.Claims?.length ? 'warning.main' : 'success.main'} />
          </StatRow>
        </Box>
        <Card sx={{ mt: 3, p: 0, overflow: 'hidden' }}><EngineStrip r={r} /></Card>
      </Box>

      <Section id="lose" title="Where you lose" lead="Every query at least one engine answered without naming you: who took the slot and what the engine read.">
        {r.Diagnoses?.length ? (
          <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', md: '1fr 1fr' }, gap: 2 }}>
            {r.Diagnoses.map((d) => (
              <Paper key={d.Query} sx={{ p: 2.5, display: 'flex', flexDirection: 'column', gap: 1.25 }}>
                <Stack direction="row" spacing={2} sx={{ alignItems: 'baseline', justifyContent: 'space-between' }}>
                  <Typography sx={{ fontWeight: 500 }}>{d.Query}</Typography>
                  <Typography variant="body2" sx={{ whiteSpace: 'nowrap', color: d.Named ? 'warning.main' : 'error.main', ...tabular }}>{d.Named}/{d.Attempted} named</Typography>
                </Stack>
                <Typography variant="body2">{d.Why}</Typography>
                <Stack direction="row" sx={{ flexWrap: 'wrap', gap: 0.75 }}>
                  {(d.Winners ?? []).map((w) => <Tag key={w}>{w}</Tag>)}
                  {(d.Hosts ?? []).map((h) => <Tag key={h}>{h}</Tag>)}
                </Stack>
              </Paper>
            ))}
          </Box>
        ) : (
          <Typography color="text.secondary">Every engine named you on every query. Nothing to diagnose.</Typography>
        )}
        <Box sx={{ mt: 4 }}>
          <Typography variant="h4" component="h3" sx={{ mb: 1.5 }}>Mention grid</Typography>
          <Card sx={{ p: 0, overflow: 'hidden' }}><QueryGrid r={r} /></Card>
        </Box>
      </Section>

      <Section id="fixes" title="Fixes, in the order to work in" lead="Each count is the answers that left you out and that the fix reaches.">
        {r.Fixes?.length ? (
          <Stack spacing={2}>
            {r.Fixes.map((f, i) => {
              const art = f.Artifact ? artifacts.find((a) => a.Kind === f.Artifact) : undefined
              return (
                <Paper key={f.ID} sx={{ p: { xs: 2, md: 3 }, display: 'grid', gridTemplateColumns: { xs: '1fr', sm: 'auto 1fr' }, gap: { xs: 1.5, sm: 3 } }}>
                  <Box sx={{ display: 'flex', flexDirection: { xs: 'row', sm: 'column' }, gap: 1, alignItems: { xs: 'center', sm: 'flex-start' }, minWidth: 96 }}>
                    <Typography color="text.secondary" sx={tabular}>{String(i + 1).padStart(2, '0')}</Typography>
                  </Box>
                  <Box sx={{ minWidth: 0 }}>
                    <Stack direction="row" sx={{ alignItems: 'center', flexWrap: 'wrap', gap: 1 }}>
                      <Typography variant="h4" component="h3" sx={{ fontSize: 16 }}>{f.Title}</Typography>
                      <Tag>{categoryLabel[f.Category] ?? f.Category}</Tag>
                    </Stack>
                    {f.Converts ? <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>{reaches(f, r.Overall.Attempted)}</Typography> : null}
                    <Typography sx={{ mt: 1, maxWidth: '75ch' }}>{f.Detail}</Typography>
                    {(f.Queries?.length || f.Sources?.length || f.Displaces) ? (
                      <Stack direction="row" sx={{ flexWrap: 'wrap', gap: 0.75, mt: 1.5 }}>
                        {f.Displaces && <Tag tone="bad">displaces {f.Displaces}</Tag>}
                        {(f.Sources ?? []).map((s) => <Tag key={s}>{s}</Tag>)}
                        {(f.Queries ?? []).map((q) => <Tag key={q}>{q}</Tag>)}
                      </Stack>
                    ) : null}
                    {art && (
                      <Button size="small" href="#artifacts" sx={{ mt: 1.5, ml: -1 }} onClick={() => openArtifact(art.Kind)}>
                        Open the ready-to-paste {art.Title}
                      </Button>
                    )}
                  </Box>
                </Paper>
              )
            })}
          </Stack>
        ) : (
          <Typography color="text.secondary">Nothing obvious to fix.</Typography>
        )}
        <Box sx={{ mt: 5 }}>
          <Typography variant="h4" component="h3" sx={{ mb: 0.5 }}>AI-readable signals</Typography>
          <Typography color="text.secondary" variant="body2" sx={{ mb: 2.5 }}>
            Fifteen of the hundred points. Heaviest first; the number is what each one is worth.
          </Typography>
          <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', md: '1fr 1fr' }, gap: 3 }}>
            {signalRows(r).map((s) => <Signal key={s.key} ok={s.ok} label={s.label} note={s.note} weight={s.weight} />)}
          </Box>
        </Box>
      </Section>

      <Section id="artifacts" title="Ready to paste" lead="Written from your own site's facts. Bracketed placeholders mark facts the crawl could not find.">
        {artifacts.length ? <ArtifactTabs artifacts={artifacts} selected={artifact} onSelect={setArtifact} /> : <Typography color="text.secondary">No artifacts were generated for this run.</Typography>}
      </Section>

      <Section id="accuracy" title="What engines get wrong" lead="Statements about you that contradict your own site. Each one is a fact to state more plainly.">
        {r.Claims?.length ? (
          <Stack divider={<Divider />} sx={{ border: 1, borderColor: 'divider', borderRadius: '6px', bgcolor: 'background.paper' }}>
            {r.Claims.map((c, i) => (
              <Box key={i} sx={{ p: 2, display: 'grid', gridTemplateColumns: { xs: '1fr', md: '120px 1fr 1fr' }, gap: { xs: 0.5, md: 3 } }}>
                <Typography variant="body2" color="text.secondary">{engineShort[c.Engine] ?? c.Engine}</Typography>
                <Typography sx={{ color: 'error.main' }}>“{c.Claim}”</Typography>
                <Typography>{c.Correction}</Typography>
              </Box>
            ))}
          </Stack>
        ) : (
          <Typography color="text.secondary">No statement about you contradicted your site. Good.</Typography>
        )}
      </Section>

      <Section id="competitors" title="Share of voice" lead="How many answers per engine name each brand. You are the first row.">
        {sov.length ? (
          <Box sx={{ overflowX: 'auto' }}>
            <Table size="small">
              <TableHead>
                <TableRow>
                  <TableCell >Brand</TableCell>
                  {engines.map((e) => <TableCell key={e} sx={{ minWidth: 110 }}>{engineShort[e] ?? e}</TableCell>)}
                  <TableCell align="right" >Total</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {sov.map((row) => (
                  <TableRow key={row.Brand} sx={row.Own ? { bgcolor: 'action.hover' } : undefined}>
                    <TableCell sx={{ fontWeight: row.Own ? 600 : 400, whiteSpace: 'nowrap' }}>{row.Brand}{row.Own ? ' (you)' : ''}</TableCell>
                    {engines.map((e) => {
                      const n = row.ByEngine[e] ?? 0
                      return (
                        <TableCell key={e} sx={{ position: 'relative' }}>
                          <Box sx={{ position: 'absolute', left: 0, top: 6, bottom: 6, width: `${(100 * n) / sovMax}%`, bgcolor: row.Own ? 'primary.main' : 'text.primary', opacity: row.Own ? 0.18 : 0.08, borderRadius: 1 }} />
                          <Typography component="span" variant="body2" sx={{ position: 'relative', ...tabular }}>{n}</Typography>
                        </TableCell>
                      )
                    })}
                    <TableCell align="right" sx={{ fontWeight: row.Own ? 600 : 400 }}>{row.Total}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </Box>
        ) : (
          <Typography color="text.secondary">No competitors were named.</Typography>
        )}
      </Section>

      <Section id="sources" title="Where engines get their answers" lead="Every site the engines cited, most cited first, with what kind of site it is and the move that gets you onto it.">
        {r.Sources?.length ? (
          <Box sx={{ overflowX: 'auto' }}>
            <Table size="small">
              <TableHead>
                <TableRow>
                  <TableCell >Site</TableCell>
                  <TableCell align="right" >Cited</TableCell>
                  <TableCell >Type</TableCell>
                  <TableCell >Your move</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {r.Sources.slice(0, 25).map((s) => (
                  <TableRow key={s.Host}>
                    <TableCell sx={{ whiteSpace: 'nowrap', fontWeight: s.Own ? 600 : 400 }}>{s.Host}{s.Own ? ' (you)' : ''}</TableCell>
                    <TableCell align="right">{s.Count}</TableCell>
                    <TableCell>{s.Own ? <Tag tone="you">Yours</Tag> : s.Type ? <Tag>{sourceTypeLabel[s.Type] ?? s.Type}</Tag> : null}</TableCell>
                    <TableCell sx={{ color: 'text.secondary' }}>{s.Own ? 'Already citing you. Keep those pages current.' : s.Action}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
            {r.Sources.length > 25 && (
              <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>and {r.Sources.length - 25} more sites cited once or twice</Typography>
            )}
          </Box>
        ) : (
          <Typography color="text.secondary">No sources were cited.</Typography>
        )}
      </Section>

      <Section id="answers" title="What each engine actually said" lead="The evidence behind everything above: exact answers, who was named, what was cited.">
        {r.Queries.map((q) => {
          const named = engines.filter((e) => resultFor(e, q)?.Mentioned).length
          const attemptedQ = engines.filter((e) => resultFor(e, q) && !resultFor(e, q)?.Missing).length
          return (
            <Accordion key={q} disableGutters variant="outlined" sx={{ '&:before': { display: 'none' } }}>
              <AccordionSummary expandIcon={<ExpandMoreRoundedIcon />}>
                <Stack direction="row" spacing={2} sx={{ alignItems: 'center', width: '100%', pr: 1 }}>
                  <Typography sx={{ flex: 1 }}>{q}</Typography>
                  <Typography variant="body2" sx={{ color: named ? 'success.main' : 'error.main', whiteSpace: 'nowrap', ...tabular }}>{named}/{attemptedQ} named</Typography>
                </Stack>
              </AccordionSummary>
              <AccordionDetails sx={{ pt: 0 }}>
                <Stack divider={<Divider />}>
                  {answersFor(q).map((a) => <AnswerBlock key={a.engine} a={a} res={resultFor(a.engine, q)} />)}
                </Stack>
              </AccordionDetails>
            </Accordion>
          )
        })}
      </Section>
    </Stack>
  )
}

// A 402 used to end in `nav('/app/billing', { replace: true })` and a 403 in
// the same silent bounce: the button vanished, the billing page appeared, and
// nothing anywhere said why. It read as a broken link. The report says what
// happened, in place, so the URL still works and the back button still means
// what it says.
//
// This is the signed-in app's wall only. The public slug's 402 goes back to
// the rating with the plans dialog open (FullReportPage below). The button
// names no price: three plans are sold, the Billing page lists them, and
// "Start the plan for $129" offered a reader the dearest one as if it were the
// only one.
function LockedReport({ back }: { back: { label: string; to: string } }) {
  return (
    <Card sx={{ p: 3, maxWidth: 560 }}>
      <Typography variant="h3" component="h1">The full report needs a live plan</Typography>
      <Typography color="text.secondary" sx={{ mt: 1.5 }}>
        Every answer each engine gave in full, the pages they cited, and the judge's read of each
        one. Your score, your history and your fix list stay where they are — this is the layer
        underneath them.
      </Typography>
      <Stack direction="row" sx={{ gap: 1, mt: 2.5, flexWrap: 'wrap' }}>
        <Button component={RouterLink} to="/app/billing" variant="contained">See the plans</Button>
        <Button component={RouterLink} to={back.to} variant="outlined">{back.label}</Button>
      </Stack>
    </Card>
  )
}

// The report's own bones, in the report's own order: the section strip, the
// ring beside the verdict, the four stats, the engine table, then a section of
// two-up cards. It was one 400px slab.
function ReportSkeleton() {
  return (
    <div className="flex min-w-0 flex-col gap-12">
      <span className="sr-only" role="status">Loading the report</span>
      <div className="flex min-w-0 gap-2 overflow-hidden border-b border-rule py-2">
        {[64, 104, 48, 112, 80, 112, 72, 72].map((w, i) => <Skeleton key={i} className="h-7 flex-none" style={{ width: w }} />)}
      </div>
      <div className="min-w-0">
        <Skeleton className="h-4 w-32" />
        <div className="mt-4 grid min-w-0 items-center gap-6 md:grid-cols-[auto_minmax(0,1fr)] md:gap-10">
          <Skeleton className="size-40 rounded-full" />
          <div className="min-w-0">
            <Skeleton className="h-[22px] w-28" />
            <Skeleton className="mt-2.5 h-9 w-72 max-w-full" />
            <Skeleton className="mt-4 h-4 w-full max-w-[62ch]" />
            <Skeleton className="mt-2 h-4 w-2/3 max-w-[44ch]" />
          </div>
        </div>
        <div className="mt-8 grid min-w-0 grid-cols-2 gap-x-5 gap-y-5 border-t border-rule pt-6 md:grid-cols-4">
          {[0, 1, 2, 3].map((i) => (
            <div key={i} className="min-w-0">
              <Skeleton className="h-4 w-36 max-w-full" />
              <Skeleton className="mt-1.5 h-7 w-16" />
            </div>
          ))}
        </div>
        <div className="mt-6"><TableSkeleton rows={5} /></div>
      </div>
      <div className="min-w-0">
        <Skeleton className="h-7 w-48" />
        <Skeleton className="mt-2.5 h-4 w-full max-w-[70ch]" />
        <div className="mt-4 grid min-w-0 gap-4 md:grid-cols-2">
          {[0, 1, 2, 3].map((i) => (
            <PanelSkeleton key={i} sub={false}>
              <Skeleton className="h-4 w-full" />
              <Skeleton className="mt-2 h-4 w-4/5" />
              <Skeleton className="mt-3 h-[22px] w-40" />
            </PanelSkeleton>
          ))}
        </div>
      </div>
    </div>
  )
}

export default function FullReportPage() {
  const { slug = '' } = useParams()
  const nav = useNavigate()
  const [row, setRow] = useState<RatingRow | null>(null)
  const [err, setErr] = useState<string | null>(null)

  useEffect(() => {
    const here = `/r/${slug}/full`
    getFullRating(slug)
      .then(setRow)
      .catch((x) => {
        if (!(x instanceof ApiError)) return setErr('Could not load the report.')
        // Not signed in: sign in and come back. Signed in, not paying: back
        // to the rating with the plans dialog open over it. That is not the
        // silent bounce LockedReport's comment describes — the dialog IS the
        // reason — and it replaces a dead-end page whose only ways out were
        // the $129 plan or Back.
        if (x.status === 401) return nav(`/login?next=${encodeURIComponent(here)}`, { replace: true })
        if (x.status === 402) return nav(`/r/${slug}`, { replace: true, state: { paywall: true } })
        if (x.status === 404) return setErr('There is no rating at this address.')
        return setErr(x.message)
      })
  }, [slug, nav])

  usePageTitle(row ? `Full report: ${row.domain}` : null)

  if (err) {
    return (
      <Stack spacing={2}>
        <Typography variant="h2" component="h1">{err}</Typography>
        <Button component={RouterLink} to="/" variant="outlined" sx={{ alignSelf: 'flex-start' }}>Rate a site</Button>
      </Stack>
    )
  }
  if (!row) return <ReportSkeleton />
  if (row.status !== 'done' || !row.rating) {
    return (
      <Stack spacing={2}>
        <Typography variant="h2" component="h1">The rating for {row.domain} is not finished yet</Typography>
        <Button component={RouterLink} to={`/r/${slug}`} variant="outlined" sx={{ alignSelf: 'flex-start' }}>Back to the rating</Button>
      </Stack>
    )
  }
  return <Report r={row.rating} slug={slug} />
}

// The same report for a tracked run, which has no public page: it belongs to
// the account, so it is read through the app rather than by slug.
export function RunReportPage() {
  const { id = '' } = useParams()
  const nav = useNavigate()
  const [row, setRow] = useState<RatingRow | null>(null)
  const [err, setErr] = useState<string | null>(null)
  const [locked, setLocked] = useState(false)

  useEffect(() => {
    getRunReport(Number(id))
      .then(setRow)
      .catch((x) => {
        if (!(x instanceof ApiError)) return setErr('Could not load the report.')
        // 402 on both walls now: `s.active` and the public slug's full report
        // ask the same function and answer the same number. 403 here means
        // the report is another account's, which is not a paywall.
        if (x.status === 402) return setLocked(true)
        if (x.status === 404) return setErr('There is no report for this run.')
        return setErr(x.message)
      })
  }, [id, nav])

  usePageTitle(row ? `Full report: ${row.domain}` : null)

  if (locked) return <LockedReport back={{ label: 'Back to runs', to: '/app/runs' }} />
  if (err) {
    return (
      <Stack spacing={2}>
        <Typography variant="h3" component="h1">{err}</Typography>
        <Button component={RouterLink} to="/app/runs" variant="outlined" sx={{ alignSelf: 'flex-start' }}>Back to runs</Button>
      </Stack>
    )
  }
  if (!row?.rating) return <ReportSkeleton />
  return <Report r={row.rating} />
}

import { useEffect, useState, type ReactNode } from 'react'
import { Link as RouterLink, useParams } from 'react-router-dom'
import {
  Accordion, AccordionDetails, AccordionSummary, Box, Button, Chip, Divider, Link, Paper, Skeleton, Stack, Tab, Tabs,
  Table, TableBody, TableCell, TableHead, TableRow, Typography,
} from '@mui/material'
import ExpandMoreRoundedIcon from '@mui/icons-material/ExpandMoreRounded'
import CheckRoundedIcon from '@mui/icons-material/CheckRounded'
import CloseRoundedIcon from '@mui/icons-material/CloseRounded'
import ContentCopyRoundedIcon from '@mui/icons-material/ContentCopyRounded'
import {
  ApiError, band, categoryLabel, engineLabel, engineShort, getFullRating, signalRows, sourceTypeLabel,
  type Answer, type Artifact, type Rating, type RatingRow, type Result,
} from '../api'
import { EngineStrip, Gain, QueryGrid, ScoreRing } from '../components/ResultView'
import { mono } from '../theme'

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
  comparison: 'Outline for the comparison page that wins the "vs" queries. Fill each section from your own facts.',
}

function Section({ id, title, lead, children }: { id: string; title: string; lead?: string; children: ReactNode }) {
  return (
    <Box component="section" id={id} sx={{ scrollMarginTop: 72 }}>
      <Typography variant="h2" sx={{ mb: lead ? 0.5 : 2.5 }}>{title}</Typography>
      {lead && <Typography color="text.secondary" sx={{ mb: 2.5, maxWidth: '70ch' }}>{lead}</Typography>}
      {children}
    </Box>
  )
}

function CopyButton({ text }: { text: string }) {
  const [ok, setOk] = useState(false)
  return (
    <Button size="small" variant="outlined" startIcon={<ContentCopyRoundedIcon />} onClick={() => {
      navigator.clipboard.writeText(text).then(() => {
        setOk(true)
        setTimeout(() => setOk(false), 1500)
      })
    }}>
      {ok ? 'Copied' : 'Copy'}
    </Button>
  )
}

function Stat({ label, value, tone }: { label: string; value: string; tone?: string }) {
  return (
    <Box>
      <Typography sx={{ fontFamily: mono, fontSize: 26, fontWeight: 600, lineHeight: 1.1, color: tone ?? 'text.primary' }}>{value}</Typography>
      <Typography variant="body2" color="text.secondary">{label}</Typography>
    </Box>
  )
}

function Signal({ ok, label, note, weight }: { ok: boolean; label: string; note: string; weight: number }) {
  return (
    <Stack direction="row" spacing={1.5} sx={{ alignItems: 'flex-start' }}>
      {ok ? <CheckRoundedIcon fontSize="small" color="success" /> : <CloseRoundedIcon fontSize="small" color="error" />}
      <Box sx={{ minWidth: 0 }}>
        <Stack direction="row" sx={{ alignItems: 'baseline', gap: 1, flexWrap: 'wrap' }}>
          <Typography sx={{ fontWeight: 600 }}>{label}</Typography>
          {!ok && weight > 0 && (
            <Typography sx={{ fontFamily: mono, fontSize: 12, color: 'text.secondary' }}>worth {weight}</Typography>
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
    <Paper sx={{ borderRadius: 3, overflow: 'hidden' }}>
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
        <Typography sx={{ fontWeight: 600, mr: 1 }}>{engineLabel[a.engine] ?? a.engine}</Typography>
        {a.err ? (
          <Chip size="small" label="no result" />
        ) : res?.Mentioned ? (
          <>
            <Chip size="small" color="success" variant="outlined" label={`named, position ${res.Position}`} />
            {res.Sentiment && res.Sentiment !== 'neutral' && <Chip size="small" variant="outlined" label={res.Sentiment} />}
            {res.Accuracy && res.Accuracy !== 'ok' && <Chip size="small" color="warning" variant="outlined" label={`accuracy: ${res.Accuracy}`} />}
          </>
        ) : (
          <Chip size="small" color="error" variant="outlined" label="not named" />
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

function Report({ r, slug }: { r: Rating; slug: string }) {
  const [artifact, setArtifact] = useState(0)
  const resultFor = (e: string, q: string) => r.Results.find((x) => x.Engine === e && x.Query === q)
  const answersFor = (q: string) => (r.Answers ?? []).filter((a) => a.query === q)
  const secs = Math.round(r.Duration / 1e9)
  const b = band(r.Overall.Score)
  const engines = r.PerEngine.map((e) => e.Engine)
  const sov = r.ShareOfVoice ?? []
  const sovMax = Math.max(1, ...sov.flatMap((row) => engines.map((e) => row.ByEngine[e] ?? 0)))
  const aheadOfYou = sov.filter((row) => !row.Own && row.Total > (sov[0]?.Total ?? 0)).length
  const totalGain = (r.Fixes ?? []).reduce((a, f) => a + f.EstGain, 0)
  const artifacts = r.Artifacts ?? []
  const openArtifact = (kind: string) => {
    const i = artifacts.findIndex((a) => a.Kind === kind)
    if (i >= 0) setArtifact(i)
  }

  return (
    <Stack spacing={9}>
      <Box component="nav" sx={{
        position: 'sticky', top: 0, zIndex: 2, mx: -2, px: 2, py: 1.25, bgcolor: 'background.default',
        borderBottom: 1, borderColor: 'divider', display: 'flex', gap: 3, overflowX: 'auto', whiteSpace: 'nowrap',
      }}>
        {sections.map(([id, label]) => (
          <Link key={id} href={`#${id}`} underline="hover" color="text.secondary" variant="body2" sx={{ fontWeight: 500 }}>{label}</Link>
        ))}
      </Box>

      <Box id="verdict" sx={{ scrollMarginTop: 72 }}>
        <Link component={RouterLink} to={`/r/${slug}`} variant="body2">Public score page</Link>
        <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', md: 'auto 1fr' }, gap: { xs: 3, md: 5 }, alignItems: 'center', mt: 2 }}>
          <ScoreRing value={r.Overall.Score} size={160} />
          <Box sx={{ minWidth: 0 }}>
            <Typography variant="body2" sx={{ color: `${b.color}.main`, fontWeight: 600 }}>{b.label}</Typography>
            <Typography variant="h1" component="h1" sx={{ fontSize: 'clamp(1.6rem, 3vw, 2.4rem)', mt: 0.5 }}>{r.Domain}</Typography>
            <Typography sx={{ fontSize: { xs: 17, md: 20 }, lineHeight: 1.45, mt: 1.5, maxWidth: '62ch', fontWeight: 500 }}>{r.Headline}</Typography>
            <Typography variant="body2" color="text.secondary" sx={{ mt: 1.5 }}>
              {(r.Profile?.what || r.Profile?.name || r.Domain).replace(/\.$/, '')}. {r.Queries.length} buyer queries on {engines.length} engines, {secs} seconds.
            </Typography>
          </Box>
        </Box>
        <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr 1fr', md: 'repeat(4, 1fr)' }, gap: 3, mt: 5, pt: 4, borderTop: 1, borderColor: 'divider' }}>
          <Stat label="answers name you" value={`${r.Overall.Mentioned}/${r.Overall.Attempted}`} tone={`${b.color}.main`} />
          <Stat label={aheadOfYou === 1 ? 'competitor named more than you' : 'competitors named more than you'} value={String(aheadOfYou)} tone={aheadOfYou ? 'error.main' : 'success.main'} />
          <Stat label="points available from fixes" value={`+${totalGain}`} />
          <Stat label={r.Claims?.length === 1 ? 'wrong claim about you' : 'wrong claims about you'} value={String(r.Claims?.length ?? 0)} tone={r.Claims?.length ? 'warning.main' : 'success.main'} />
        </Box>
        <Box sx={{ mt: 5 }}><EngineStrip r={r} /></Box>
      </Box>

      <Section id="lose" title="Where you lose" lead="Every query at least one engine answered without naming you: who took the slot and what the engine read.">
        {r.Diagnoses?.length ? (
          <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', md: '1fr 1fr' }, gap: 2 }}>
            {r.Diagnoses.map((d) => (
              <Paper key={d.Query} sx={{ p: 2.5, borderRadius: 2.5, display: 'flex', flexDirection: 'column', gap: 1.25 }}>
                <Stack direction="row" spacing={2} sx={{ alignItems: 'baseline', justifyContent: 'space-between' }}>
                  <Typography sx={{ fontWeight: 600 }}>{d.Query}</Typography>
                  <Typography sx={{ fontFamily: mono, fontSize: 13, whiteSpace: 'nowrap', color: d.Named ? 'warning.main' : 'error.main' }}>{d.Named}/{d.Attempted} named</Typography>
                </Stack>
                <Typography variant="body2">{d.Why}</Typography>
                <Stack direction="row" sx={{ flexWrap: 'wrap', gap: 0.75 }}>
                  {(d.Winners ?? []).map((w) => <Chip key={w} size="small" label={w} />)}
                  {(d.Hosts ?? []).map((h) => <Chip key={h} size="small" variant="outlined" label={h} />)}
                </Stack>
              </Paper>
            ))}
          </Box>
        ) : (
          <Typography color="text.secondary">Every engine named you on every query. Nothing to diagnose.</Typography>
        )}
        <Box sx={{ mt: 4 }}>
          <Typography variant="h3" sx={{ mb: 1.5 }}>Mention grid</Typography>
          <QueryGrid r={r} />
        </Box>
      </Section>

      <Section id="fixes" title="Fixes, ranked by expected gain" lead="Each gain is your score recomputed with that fix applied, so the order is the order to work in.">
        {r.Fixes?.length ? (
          <Stack spacing={2}>
            {r.Fixes.map((f, i) => {
              const art = f.Artifact ? artifacts.find((a) => a.Kind === f.Artifact) : undefined
              return (
                <Paper key={f.ID} sx={{ p: { xs: 2, md: 3 }, borderRadius: 3, display: 'grid', gridTemplateColumns: { xs: '1fr', sm: 'auto 1fr' }, gap: { xs: 1.5, sm: 3 } }}>
                  <Box sx={{ display: 'flex', flexDirection: { xs: 'row', sm: 'column' }, gap: 1, alignItems: { xs: 'center', sm: 'flex-start' }, minWidth: 96 }}>
                    <Typography sx={{ fontFamily: mono, color: 'text.secondary' }}>{String(i + 1).padStart(2, '0')}</Typography>
                    <Gain points={f.EstGain} />
                  </Box>
                  <Box sx={{ minWidth: 0 }}>
                    <Stack direction="row" sx={{ alignItems: 'center', flexWrap: 'wrap', gap: 1 }}>
                      <Typography variant="h3" component="h3">{f.Title}</Typography>
                      <Chip size="small" label={categoryLabel[f.Category] ?? f.Category} />
                    </Stack>
                    <Typography sx={{ mt: 1, maxWidth: '75ch' }}>{f.Detail}</Typography>
                    {(f.Queries?.length || f.Sources?.length || f.Displaces) ? (
                      <Stack direction="row" sx={{ flexWrap: 'wrap', gap: 0.75, mt: 1.5 }}>
                        {f.Displaces && <Chip size="small" color="error" variant="outlined" label={`displaces ${f.Displaces}`} />}
                        {(f.Sources ?? []).map((s) => <Chip key={s} size="small" color="primary" variant="outlined" label={s} />)}
                        {(f.Queries ?? []).map((q) => <Chip key={q} size="small" variant="outlined" label={q} />)}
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
          <Typography variant="h3" sx={{ mb: 0.5 }}>AI-readable signals</Typography>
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
          <Stack divider={<Divider />} sx={{ border: 1, borderColor: 'divider', borderRadius: 2.5, bgcolor: 'background.paper' }}>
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
            <Table size="small" sx={{ '& td, & th': { borderColor: 'divider' } }}>
              <TableHead>
                <TableRow>
                  <TableCell sx={{ color: 'text.secondary', fontWeight: 500 }}>Brand</TableCell>
                  {engines.map((e) => <TableCell key={e} sx={{ color: 'text.secondary', fontWeight: 500, minWidth: 110 }}>{engineShort[e] ?? e}</TableCell>)}
                  <TableCell align="right" sx={{ color: 'text.secondary', fontWeight: 500 }}>Total</TableCell>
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
                          <Typography component="span" sx={{ fontFamily: mono, fontSize: 13, position: 'relative' }}>{n}</Typography>
                        </TableCell>
                      )
                    })}
                    <TableCell align="right" sx={{ fontFamily: mono, fontWeight: row.Own ? 600 : 400 }}>{row.Total}</TableCell>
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
            <Table size="small" sx={{ '& td, & th': { borderColor: 'divider' } }}>
              <TableHead>
                <TableRow>
                  <TableCell sx={{ color: 'text.secondary', fontWeight: 500 }}>Site</TableCell>
                  <TableCell align="right" sx={{ color: 'text.secondary', fontWeight: 500 }}>Cited</TableCell>
                  <TableCell sx={{ color: 'text.secondary', fontWeight: 500 }}>Type</TableCell>
                  <TableCell sx={{ color: 'text.secondary', fontWeight: 500 }}>Your move</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {r.Sources.slice(0, 25).map((s) => (
                  <TableRow key={s.Host}>
                    <TableCell sx={{ whiteSpace: 'nowrap', fontWeight: s.Own ? 600 : 400 }}>{s.Host}{s.Own ? ' (you)' : ''}</TableCell>
                    <TableCell align="right" sx={{ fontFamily: mono }}>{s.Count}</TableCell>
                    <TableCell>{s.Own ? <Chip size="small" color="success" variant="outlined" label="Yours" /> : s.Type ? <Chip size="small" variant="outlined" label={sourceTypeLabel[s.Type] ?? s.Type} /> : null}</TableCell>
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
                  <Typography variant="body2" sx={{ fontFamily: mono, color: named ? 'success.main' : 'error.main', whiteSpace: 'nowrap' }}>{named}/{attemptedQ} named</Typography>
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

export default function FullReportPage() {
  const { slug = '' } = useParams()
  const [row, setRow] = useState<RatingRow | null>(null)
  const [err, setErr] = useState<string | null>(null)

  useEffect(() => {
    getFullRating(slug).then(setRow).catch((x) => setErr(x instanceof ApiError && x.status === 404 ? 'There is no rating at this address.' : 'Could not load the report.'))
  }, [slug])

  useEffect(() => {
    if (row) document.title = `Full report: ${row.domain}`
  }, [row])

  if (err) {
    return (
      <Stack spacing={2}>
        <Typography variant="h2" component="h1">{err}</Typography>
        <Button component={RouterLink} to="/" variant="outlined" sx={{ alignSelf: 'flex-start' }}>Rate a site</Button>
      </Stack>
    )
  }
  if (!row) return <Skeleton variant="rounded" height={400} />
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

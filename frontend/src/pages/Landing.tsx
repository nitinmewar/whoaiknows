import { useCallback, useEffect, useLayoutEffect, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { Link as RouterLink, useNavigate } from 'react-router-dom'
import { Alert, Box, Button, Paper, Stack, TextField, Typography } from '@mui/material'
import { useReducedMotion } from 'motion/react'
import { ApiError, createRating, engineShort } from '../api'
import { sample } from '../sample'
import { brands, fixes, weeks } from '../preview'
import ResultView from '../components/ResultView'
import Chart, { type Line } from '../components/Chart'
import { EngineLogo, EngineName, engineOrder as engines, useEngineInk } from '../components/EngineLogo'
import { BrandRow, Card, Eyebrow, MetricCell, Tag, tabular } from '../components/ui'
import { easeCss, seriesColor, shadow, useTokens } from '../theme'
import { useSession } from '../session'

// FAQ content rendered on the page and emitted as FAQPage JSON-LD, so the
// answers are citable by the same engines the product measures (spec 11).
const faqs = [
  {
    q: 'What is generative engine optimization (GEO)?',
    a: 'Generative engine optimization, or GEO, is the practice of making a business visible in the answers AI assistants give when a buyer asks a question. Unlike classic SEO, which targets the ten blue links on a Google results page, GEO targets the prose answer a chatbot reads out — whether the business is named, how accurately it is described, and which sources the engine cited to get there.',
  },
  {
    q: 'How does Who AI Knows measure AI search visibility?',
    a: 'Who AI Knows crawls your website, writes the buyer questions your customers ask an AI assistant, runs each question on ChatGPT, Gemini, Perplexity, Claude and Google AI Overviews, and scores the answers. The score combines visibility (how often you are named), position (first or last among the brands named), accuracy (whether what engines say is true), and AI-readability signals on your site.',
  },
  {
    q: 'Which AI engines does it track?',
    a: 'ChatGPT, Gemini, Perplexity, Claude and Google AI Overviews. Each is asked through its own native web search, so what we score is what a real user sees — not a logged-out or free-tier model that answers differently.',
  },
  {
    q: 'How is this different from traditional SEO tools?',
    a: 'Traditional SEO tools track where you rank on a list of links. Who AI Knows tracks whether an AI assistant recommends you in a sentence — a different surface, a different metric, and a different set of fixes. A site can rank first on Google and never be named by ChatGPT, because the engine reads different sources and answers in prose.',
  },
  {
    q: 'What does a fix look like?',
    a: 'A fix is one change to make, in plain language, with a paste-ready artifact attached: Organization JSON-LD, an entity page, an FAQ page with FAQPage schema, or a comparison draft. Every gain is your score recomputed with that fix applied — never a guess — so the order of the list is the order to work in.',
  },
  {
    q: 'How often does it run?',
    a: 'A free rating runs once and takes about two minutes. A paid plan runs every Monday automatically, plus up to three runs a week you start yourself, one a day, so a fix marked done can be verified within a day instead of waiting a week.',
  },
]

const faqJsonLd = {
  '@context': 'https://schema.org',
  '@type': 'FAQPage',
  mainEntity: faqs.map((f) => ({
    '@type': 'Question',
    name: f.q,
    acceptedAnswer: { '@type': 'Answer', text: f.a },
  })),
}

function JsonLd({ data }: { data: unknown }) {
  return <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: JSON.stringify(data) }} />
}


const weights = [
  { label: 'Visibility', pct: 50, note: 'How often you are named at all.' },
  { label: 'Position', pct: 20, note: 'Whether you come first or last among the brands named.' },
  { label: 'Accuracy', pct: 15, note: 'Whether what engines say about you is true.' },
  { label: 'AI-readable signals', pct: 15, note: 'Schema, an entity page, crawlers not blocked.' },
]

// The engine name in the headline is the pitch: we ask the engine your buyers
// use. It cycles so the claim covers all five without listing them in the H1.
const engineShortName = (e: string) => engineShort[e] ?? e

// The first line is one centred unit: "Does" plus the engine. All six names
// are always rendered, stacked in one grid cell, and CSS crossfades them; the
// slot's width is transitioned to the active name's measured width, so "Does"
// glides to the new centre instead of jumping. CSS, not Motion: transitions
// finish on their own even where animation frames are throttled, and the line
// is centred at rest with no script at all once widths are known.
function EngineHeadline() {
  const reduce = useReducedMotion()
  const [i, setI] = useState(0)
  const prev = useRef(engines[0])
  const refs = useRef<Record<string, HTMLSpanElement | null>>({})
  const [widths, setWidths] = useState<Record<string, number>>({})

  // Natural width of each name. Read before first paint, again when the
  // fonts land or the viewport (and so the clamp()ed font size) changes, and
  // on every rotation, so a stale width never outlives one cycle.
  const read = useCallback(() => {
    setWidths(Object.fromEntries(engines.map((e) => [e, refs.current[e]?.offsetWidth ?? 0])))
  }, [])
  useLayoutEffect(() => {
    read()
    document.fonts?.ready.then(read)
    window.addEventListener('resize', read)
    return () => window.removeEventListener('resize', read)
  }, [read])
  useEffect(() => {
    if (reduce) return
    const id = setInterval(() => {
      read()
      setI((n) => (n + 1) % engines.length)
    }, 2600)
    return () => clearInterval(id)
  }, [reduce, read])

  const engine = engines[reduce ? 0 : i]
  useEffect(() => {
    prev.current = engine
  }, [engine])
  const w = widths[engine]

  return (
    // overflow clip: the waiting names are wider than the slot and would
    // otherwise add horizontal scroll on a phone.
    <Box sx={{ display: 'flex', justifyContent: 'center', alignItems: 'baseline', flexWrap: 'wrap', columnGap: '0.3em', width: '100%', overflow: 'clip' }}>
      <Box component="span">Does</Box>
      <Box component="span" sx={{
        display: 'grid', justifyItems: 'start', width: w ? `${w}px` : 'auto',
        transition: reduce ? 'none' : `width 320ms ${easeCss}`,
      }}>
        {engines.map((e) => (
          <EngineWord
            key={e} engine={e} active={e === engine} leaving={e === prev.current} reduce={!!reduce}
            refFn={(el) => { refs.current[e] = el }}
          />
        ))}
      </Box>
    </Box>
  )
}

// The active name is in place; the one leaving rises out; the rest wait below.
function EngineWord({ engine, active, leaving, reduce, refFn }: {
  engine: string; active: boolean; leaving: boolean; reduce: boolean; refFn: (el: HTMLSpanElement | null) => void
}) {
  const ink = useEngineInk(engine)
  return (
    <Box component="span" ref={refFn} aria-hidden={!active} sx={{
      gridArea: '1 / 1', display: 'inline-flex', alignItems: 'center', gap: '0.22em', whiteSpace: 'nowrap', color: ink,
      opacity: active ? 1 : 0, transform: active ? 'none' : `translateY(${leaving ? '-0.3em' : '0.3em'})`,
      transition: reduce ? 'none' : `opacity 280ms ${easeCss}, transform 280ms ${easeCss}`,
      pointerEvents: active ? 'auto' : 'none',
    }}>
      <EngineLogo engine={engine} size="0.82em" />
      {engineShortName(engine)}
    </Box>
  )
}

function FeatureRow({ eyebrow, title, body, action, children }: {
  eyebrow: string; title: string; body: string; action?: ReactNode; children: ReactNode
}) {
  return (
    <Box sx={{
      display: 'grid', gridTemplateColumns: { xs: 'minmax(0, 1fr)', md: '4fr 8fr' }, gap: { xs: 3, md: 6 },
      alignItems: 'center', py: { xs: 5, md: 7 }, borderTop: 1, borderColor: 'divider',
    }}>
      <Box sx={{ minWidth: 0 }}>
        <Eyebrow>{eyebrow}</Eyebrow>
        <Typography variant="h3" component="h3" sx={{ mt: 1, fontSize: 22 }}>{title}</Typography>
        <Typography color="text.secondary" sx={{ mt: 1, maxWidth: '40ch' }}>{body}</Typography>
        {action && <Box sx={{ mt: 2 }}>{action}</Box>}
      </Box>
      <Box sx={{ minWidth: 0 }}>{children}</Box>
    </Box>
  )
}

export default function Landing() {
  const nav = useNavigate()
  const t = useTokens()
  const session = useSession()
  const [domain, setDomain] = useState('')
  const [email, setEmail] = useState('')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<{ msg: string; field?: string } | null>(null)

  useEffect(() => {
    if (session) setEmail((e) => e || session.user.email)
  }, [session])

  async function submit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setErr(null)
    try {
      const { slug, existing } = await createRating(domain, email)
      // A signed-in customer rating with their own address watches it in the
      // app, where the finished rating attaches itself. Anyone else gets the
      // public page.
      const own = session && !existing && email.trim().toLowerCase() === session.user.email
      nav(own ? '/app' : `/r/${slug}`)
    } catch (x) {
      setErr(x instanceof ApiError ? { msg: x.message, field: x.field } : { msg: 'Network error, please try again.' })
      setBusy(false)
    }
  }

  const lines: Line[] = brands.map((b) => ({ name: b.name, index: b.index, own: b.own, values: b.score }))
  const ranked = [...brands].sort((a, b) => b.score[7] - a.score[7])

  return (
    <Stack sx={{ gap: { xs: 6, md: 10 } }}>
      {/* HERO — unchanged: the rotating engine headline and the rating form. */}
      <Stack sx={{ alignItems: 'center', textAlign: 'center', gap: 2.5, pt: { xs: 2, md: 4 } }}>
        <Stack direction="row" sx={{
          alignItems: 'center', gap: 1, px: 1.5, py: 0.75, borderRadius: '999px',
          border: 1, borderColor: 'divider', bgcolor: 'background.paper', fontSize: 13,
        }}>
          <Box sx={{ width: 6, height: 6, borderRadius: '50%', bgcolor: 'success.main' }} />
          Free rating, ready in about two minutes
        </Stack>

        <Typography variant="h1" component="h1" sx={{ alignSelf: 'stretch' }}>
          <EngineHeadline />
          <Box component="span" sx={{ color: 'text.secondary' }}>recommend your business?</Box>
        </Typography>

        <Typography variant="subtitle1" color="text.secondary" sx={{ maxWidth: '56ch', mx: 'auto' }}>
          We ask the engines your buyers use what your buyers ask, score how you come out,
          and hand you the fixes with code you can paste.
        </Typography>
        <Stack direction="row" sx={{ gap: 1, flexWrap: 'wrap', justifyContent: 'center', mt: -1 }}>
          <Tag tone="blue">Visibility</Tag>
          <Tag tone="violet">Position</Tag>
          <Tag tone="green">Accuracy</Tag>
        </Stack>

        <Stack component="form" onSubmit={submit} direction={{ xs: 'column', sm: 'row' }} sx={{ gap: 1, width: '100%', maxWidth: 620, mt: 1 }}>
          <TextField
            placeholder="yourcompany.com" value={domain} onChange={(e) => setDomain(e.target.value)}
            required slotProps={{ htmlInput: { maxLength: 253, 'aria-label': 'Your website' } }}
            error={err?.field === 'domain'} helperText={err?.field === 'domain' ? err.msg : ' '}
          />
          <TextField
            placeholder="you@yourcompany.com" type="email" value={email} onChange={(e) => setEmail(e.target.value)}
            required slotProps={{ htmlInput: { maxLength: 254, 'aria-label': 'Email' } }}
            error={err?.field === 'email'} helperText={err?.field === 'email' ? err.msg : ' '}
          />
          <Button type="submit" variant="contained" size="large" disabled={busy} sx={{ flex: 'none', alignSelf: { xs: 'stretch', sm: 'flex-start' } }}>
            {busy ? 'Starting' : 'Rate my site'}
          </Button>
        </Stack>
        {err && !err.field && <Alert severity="error">{err.msg}</Alert>}
        <Typography variant="body2" color="text.disabled" sx={{ mt: -1 }}>
          One rating per domain a month. We email the fix list, nothing else.
        </Typography>

        <Stack direction="row" sx={{ gap: { xs: 2, md: 3 }, flexWrap: 'wrap', justifyContent: 'center', mt: 1 }}>
          {engines.map((e) => (
            <Box key={e} sx={{ fontSize: 14 }}><EngineName engine={e} size={18} /></Box>
          ))}
        </Stack>
      </Stack>

      {/* DEFINITION — a citable paragraph in the first screen of content,
          so an engine that lands here has a plain "Who AI Knows is …" sentence. */}
      <Box id="what" sx={{ scrollMarginTop: 24, maxWidth: 760, mx: 'auto' }}>
        <Typography component="p" sx={{ fontSize: { xs: 18, md: 20 }, lineHeight: 1.55, color: 'text.primary' }}>
          <strong>Who AI Knows</strong> is an AI search visibility tool that measures whether ChatGPT,
          Gemini, Perplexity, Claude and Google AI Overviews recommend your business when a buyer
          asks a question, and hands you the fixes — with paste-ready code — to change the answer.
        </Typography>
      </Box>

      {/* SAMPLE REPORT */}
      <Paper id="sample" sx={{ p: { xs: 2.5, md: 4 }, boxShadow: shadow(t.dark), scrollMarginTop: 24 }}>
        <Stack direction="row" sx={{ alignItems: 'center', justifyContent: 'space-between', mb: 2.5 }}>
          <Eyebrow>A finished rating</Eyebrow>
          <Tag tone="grey">example</Tag>
        </Stack>
        <ResultView r={sample} compact />
      </Paper>

      {/* HOW IT WORKS — four numbered steps, question-shaped headings, each
          with a citable sentence answering the heading. */}
      <Box id="how" sx={{ scrollMarginTop: 24 }}>
        <Eyebrow>How it works</Eyebrow>
        <Typography variant="h2" component="h2" sx={{ mt: 1, mb: 1 }}>How AI search visibility is measured</Typography>
        <Typography color="text.secondary" sx={{ maxWidth: '62ch', mb: 4 }}>
          Four steps turn a domain into a score and a fix list. Each one is real work the worker
          records, so a running rating can be watched live and a finished one stands on its evidence.
        </Typography>
        <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', md: 'repeat(4, 1fr)' }, gap: { xs: 3, md: 3 } }}>
          {[
            { n: 1, h: 'How does it read your site?', p: 'We crawl your homepage and up to ten internal pages, extract a profile — name, category, what it does, location, competitors — and check eight AI-readability signals: AI crawlers allowed, content readable without JavaScript, a definition sentence up front, Organization JSON-LD, and more.' },
            { n: 2, h: 'How does it write the questions?', p: 'The profile goes to a model that writes ten buyer-voice prompts — first person, twelve to thirty words, never containing your brand name — the way a person actually types into an assistant. You can edit the list, add your own, or keep what we generate.' },
            { n: 3, h: 'How does it ask the engines?', p: 'Each question runs once on ChatGPT, Gemini, Perplexity, Claude and Google AI Overviews, each through its own native web search. We match mentions deterministically, then judge position, sentiment and accuracy per answer — never trusting the model to grade itself.' },
            { n: 4, h: 'How does it score and fix?', p: 'The score is one number out of a hundred: fifty percent visibility, twenty percent position, fifteen percent accuracy, fifteen percent signals. Then we build the report — diagnoses, ranked fixes with computed gains, and paste-ready artifacts.' },
          ].map((s) => (
            <Box key={s.n} sx={{ minWidth: 0 }}>
              <Stack direction="row" sx={{ alignItems: 'center', gap: 1.25, mb: 1 }}>
                <Box sx={{
                  width: 28, height: 28, flex: 'none', borderRadius: '50%', border: 1, borderColor: 'divider',
                  display: 'grid', placeItems: 'center', fontSize: 13, fontWeight: 600, ...tabular,
                }}>{s.n}</Box>
                <Typography variant="overline" component="span" color="text.secondary">Step {s.n}</Typography>
              </Stack>
              <Typography variant="h3" component="h3" sx={{ fontSize: 17, mb: 0.75 }}>{s.h}</Typography>
              <Typography variant="body2" color="text.secondary" sx={{ lineHeight: 1.6 }}>{s.p}</Typography>
            </Box>
          ))}
        </Box>
      </Box>

      {/* THE SCORE — question heading + the weighted bar + the four factors. */}
      <Box id="score" sx={{ scrollMarginTop: 24 }}>
        <Eyebrow>The score</Eyebrow>
        <Typography variant="h2" component="h2" sx={{ mt: 1, mb: 1 }}>What makes up the AI visibility score?</Typography>
        <Typography color="text.secondary" sx={{ maxWidth: '62ch', mb: 3.5 }}>
          The score is one number out of a hundred, built from four measured factors so you know
          exactly what to move. Cited and searched counts are shown beside it, never inside it.
        </Typography>
        <Stack direction="row" sx={{ height: 10, borderRadius: '999px', overflow: 'hidden', gap: '2px', mb: 3 }}>
          {weights.map((w, i) => (
            <Box key={w.label} sx={{ flex: w.pct, bgcolor: 'text.primary', opacity: 1 - i * 0.2 }} />
          ))}
        </Stack>
        <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', sm: '1fr 1fr', md: 'repeat(4, 1fr)' }, gap: 3 }}>
          {weights.map((w) => (
            <Box key={w.label}>
              <Typography sx={{ fontSize: 22, fontWeight: 600, letterSpacing: '-0.02em', ...tabular }}>{w.pct}%</Typography>
              <Typography sx={{ fontWeight: 600 }}>{w.label}</Typography>
              <Typography variant="body2" color="text.secondary">{w.note}</Typography>
            </Box>
          ))}
        </Box>
      </Box>

      {/* FEATURES — three rows, each a question an engine can cite. */}
      <Box>
        <FeatureRow
          eyebrow="Measure"
          title="What is your score against your competitors?"
          body="The same queries on the same engines, for you and five competitors. One line per brand, and the verdict written out in plain language above it — so you know who is ahead and whether the gap is closing."
        >
          <Card sx={{ p: 2.5 }}>
            <Chart lines={lines} labels={weeks} height={200} />
          </Card>
        </FeatureRow>

        <FeatureRow
          eyebrow="Compare"
          title="Who gets recommended instead, and by how much?"
          body="Rank within your tracked set, per metric, with the change since last week. The number you repeat to your boss, backed by the answers the engines actually gave."
        >
          <Card>
            <Stack sx={{ gap: 0 }}>
              {ranked.map((b, i) => (
                <Stack key={b.name} direction="row" sx={{
                  alignItems: 'center', gap: 2, py: 1.25,
                  borderBottom: i < ranked.length - 1 ? 1 : 0, borderColor: 'divider',
                }}>
                  <Typography variant="body2" color="text.disabled" sx={{ width: 16, ...tabular }}>{i + 1}</Typography>
                  <Box sx={{ flex: 1, minWidth: 0 }}>
                    <BrandRow name={b.name} index={b.index} bold={b.own} suffix={b.own ? <Tag tone="green">you</Tag> : undefined} />
                  </Box>
                  <MetricCell kind="dot" color={seriesColor(t.dark, b.index)} value={b.score[7]} delta={b.score[7] - b.score[6]} />
                  <Box sx={{ width: 84, display: { xs: 'none', sm: 'block' } }}>
                    <MetricCell value={`${b.visibility[7]}%`} delta={b.visibility[7] - b.visibility[6]} />
                  </Box>
                </Stack>
              ))}
            </Stack>
          </Card>
        </FeatureRow>

        <FeatureRow
          eyebrow="Fix"
          title="What should you change first?"
          body="Every gain is your score recomputed with that fix applied, so the order is the order to work in. Artifacts come ready to paste: JSON-LD, entity pages, FAQ pages with schema, comparison drafts."
        >
          <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', md: 'repeat(3, minmax(0, 1fr))' }, gap: 1.5 }}>
            {fixes.map((f) => (
              <Card key={f.title} sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
                <Stack direction="row" sx={{ alignItems: 'center', justifyContent: 'space-between', gap: 1 }}>
                  <Tag tone={f.tone}>{f.category}</Tag>
                  <Typography variant="body2" sx={{ fontWeight: 600, color: 'success.main', ...tabular }}>+{f.gain} pts</Typography>
                </Stack>
                <Typography sx={{ fontWeight: 600, lineHeight: 1.35 }}>{f.title}</Typography>
                <Typography variant="body2" color="text.secondary">{f.detail}</Typography>
              </Card>
            ))}
          </Box>
        </FeatureRow>
      </Box>

      {/* FAQ — rendered as content and as FAQPage JSON-LD for the engines. */}
      <Box id="faq" sx={{ scrollMarginTop: 24, maxWidth: 820, mx: 'auto' }}>
        <Eyebrow>FAQ</Eyebrow>
        <Typography variant="h2" component="h2" sx={{ mt: 1, mb: 1 }}>Frequently asked questions</Typography>
        <Typography color="text.secondary" sx={{ maxWidth: '62ch', mb: 4 }}>
          The questions a marketing lead asks before buying, answered in plain language.
        </Typography>
        <Stack sx={{ gap: 0, borderTop: 1, borderColor: 'divider' }}>
          {faqs.map((f) => (
            <Box key={f.q} sx={{
              py: 3, borderBottom: 1, borderColor: 'divider',
            }}>
              <Typography variant="h3" component="h3" sx={{ fontSize: 17, mb: 1 }}>{f.q}</Typography>
              <Typography color="text.secondary" sx={{ lineHeight: 1.6, maxWidth: '70ch' }}>{f.a}</Typography>
            </Box>
          ))}
        </Stack>
        <JsonLd data={faqJsonLd} />
      </Box>

      {/* PRICING — one plan, honest copy, no promised feature the code lacks. */}
      <Box id="pricing" sx={{ scrollMarginTop: 24 }}>
        <Eyebrow>Pricing</Eyebrow>
        <Typography variant="h2" component="h2" sx={{ mt: 1, mb: 1 }}>Track it weekly, get every fix</Typography>
        <Typography color="text.secondary" sx={{ maxWidth: '62ch', mb: 3.5 }}>
          One plan. Fifty tracked queries, five competitors, five engines, a run every Monday plus
          up to three a week you start yourself, and the full fix list with code you can paste.
        </Typography>
        <Paper sx={{ p: { xs: 2.5, md: 4 }, display: 'grid', gridTemplateColumns: { xs: '1fr', md: '2fr 1fr' }, gap: { xs: 3, md: 5 } }}>
          <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', sm: '1fr 1fr' }, gap: 3 }}>
            <Box>
              <Typography variant="h4" component="h3" sx={{ mb: 1.25 }}>Measure</Typography>
              <Stack sx={{ gap: 0.75 }}>
                {[
                  'Weekly score per engine, with last week’s diff',
                  'Competitor share of voice on your queries',
                  'Accuracy check: what engines get wrong about you',
                  'Source map of every page engines cite',
                  'The winning pages read, with the move for each',
                ].map((s) => <Typography key={s} variant="body2" color="text.secondary">{s}</Typography>)}
              </Stack>
            </Box>
            <Box>
              <Typography variant="h4" component="h3" sx={{ mb: 1.25 }}>Fix</Typography>
              <Stack sx={{ gap: 0.75 }}>
                {[
                  'Prioritised fix list tied to the queries it affects',
                  'Validated JSON-LD, entity and FAQ page drafts',
                  'Technical crawl: AI crawler blocks, sitemap, schema',
                  'Report email, leading with what changed',
                ].map((s) => <Typography key={s} variant="body2" color="text.secondary">{s}</Typography>)}
              </Stack>
            </Box>
          </Box>
          <Stack sx={{
            gap: 2, borderLeft: { md: 1 }, borderTop: { xs: 1, md: 0 }, borderColor: 'divider',
            pl: { md: 4 }, pt: { xs: 3, md: 0 },
          }}>
            <Box>
              <Typography sx={{ fontSize: 40, fontWeight: 600, letterSpacing: '-0.03em', lineHeight: 1, ...tabular }}>$129</Typography>
              <Typography color="text.secondary" variant="body2" sx={{ mt: 0.5 }}>per month, one domain, cancel anytime</Typography>
            </Box>
            <Button component={RouterLink} to={session ? '/app/billing' : `/signup?next=${encodeURIComponent('/app/billing')}`} variant="contained" size="large">
              Start the plan
            </Button>
            <Typography variant="body2" color="text.secondary">
              Not ready? Start with the free rating above.
            </Typography>
          </Stack>
        </Paper>
      </Box>
    </Stack>
  )
}

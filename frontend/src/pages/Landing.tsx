import { useEffect, useState, type FormEvent, type ReactNode } from 'react'
import { useNavigate } from 'react-router-dom'
import { Alert, Box, Button, Paper, Stack, TextField, Typography } from '@mui/material'
import { AnimatePresence, motion, useReducedMotion } from 'motion/react'
import { ApiError, createRating, engineShort } from '../api'
import { sample } from '../sample'
import { brands, fixes, weeks } from '../preview'
import ResultView from '../components/ResultView'
import Chart, { type Line } from '../components/Chart'
import { EngineLogo, EngineName, engineOrder as engines, useEngineInk } from '../components/EngineLogo'
import { BrandRow, Card, Eyebrow, MetricCell, Tag, tabular } from '../components/ui'
import { ease, seriesColor, shadow, useTokens } from '../theme'


const weights = [
  { label: 'Visibility', pct: 50, note: 'How often you are named at all.' },
  { label: 'Position', pct: 20, note: 'Whether you come first or last among the brands named.' },
  { label: 'Accuracy', pct: 15, note: 'Whether what engines say about you is true.' },
  { label: 'AI-readable signals', pct: 15, note: 'Schema, an entity page, crawlers not blocked.' },
]

// The engine name in the headline is the pitch: we ask the engine your buyers
// use. It cycles so the claim covers all five without listing them in the H1.
const engineShortName = (e: string) => engineShort[e] ?? e

// "Does" and the engine sit either side of the headline's centre line: "Does"
// is right-aligned in the left half, the engine left-aligned in the right half.
// Both halves are exactly half the headline, so neither depends on how long the
// current engine name is. Nothing on the page moves when the name changes,
// which is the whole point, and it needs no width measurement at all.
//
// `mode="wait"` runs the old name out before the new one comes in, so two names
// never overlap and smear. The animated child must be a bare motion element,
// since wrapping one in a MUI component stops its animation props reaching it.
function EngineHeadline() {
  const reduce = useReducedMotion()
  const [i, setI] = useState(0)

  useEffect(() => {
    if (reduce) return
    const id = setInterval(() => setI((n) => (n + 1) % engines.length), 2600)
    return () => clearInterval(id)
  }, [reduce])

  const engine = engines[reduce ? 0 : i]
  const ink = useEngineInk(engine)

  return (
    <Box sx={{
      display: { xs: 'flex', md: 'grid' },
      gridTemplateColumns: '1fr 1fr',
      justifyContent: 'center', flexWrap: 'wrap',
      alignItems: 'baseline', columnGap: '0.3em', width: '100%',
    }}>
      <Box component="span" sx={{ textAlign: 'right' }}>Does</Box>
      <Box component="span" sx={{ textAlign: 'left', minWidth: 0 }}>
        <AnimatePresence initial={false} mode="wait">
          <motion.span
            key={engine}
            initial={reduce ? false : { opacity: 0, y: '0.3em' }}
            animate={{ opacity: 1, y: 0 }}
            exit={reduce ? undefined : { opacity: 0, y: '-0.3em' }}
            transition={{ duration: 0.28, ease }}
            style={{
              display: 'inline-flex', alignItems: 'center',
              gap: '0.22em', whiteSpace: 'nowrap', color: ink,
            }}
          >
            <EngineLogo engine={engine} size="0.82em" />
            {engineShortName(engine)}
          </motion.span>
        </AnimatePresence>
      </Box>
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
  const [domain, setDomain] = useState('')
  const [email, setEmail] = useState('')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<{ msg: string; field?: string } | null>(null)

  async function submit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setErr(null)
    try {
      const { slug } = await createRating(domain, email)
      nav(`/r/${slug}`)
    } catch (x) {
      setErr(x instanceof ApiError ? { msg: x.message, field: x.field } : { msg: 'Network error, please try again.' })
      setBusy(false)
    }
  }

  const lines: Line[] = brands.map((b) => ({ name: b.name, index: b.index, own: b.own, values: b.score }))
  const ranked = [...brands].sort((a, b) => b.score[7] - a.score[7])

  return (
    <Stack sx={{ gap: { xs: 6, md: 10 } }}>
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
            placeholder="yourcompany.com" aria-label="Your website" value={domain} onChange={(e) => setDomain(e.target.value)}
            required slotProps={{ htmlInput: { maxLength: 253 } }}
            error={err?.field === 'domain'} helperText={err?.field === 'domain' ? err.msg : ' '}
          />
          <TextField
            placeholder="you@yourcompany.com" aria-label="Email" type="email" value={email} onChange={(e) => setEmail(e.target.value)}
            required slotProps={{ htmlInput: { maxLength: 254 } }}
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

      <Paper id="sample" sx={{ p: { xs: 2.5, md: 4 }, boxShadow: shadow(t.dark), scrollMarginTop: 24 }}>
        <Stack direction="row" sx={{ alignItems: 'center', justifyContent: 'space-between', mb: 2.5 }}>
          <Eyebrow>A finished rating</Eyebrow>
          <Tag tone="grey">example</Tag>
        </Stack>
        <ResultView r={sample} compact />
      </Paper>

      <Box id="how" sx={{ scrollMarginTop: 24 }}>
        <Eyebrow>How the score works</Eyebrow>
        <Typography variant="h2" sx={{ mt: 1, mb: 1 }}>Forty answers, one number</Typography>
        <Typography color="text.secondary" sx={{ maxWidth: '62ch', mb: 3.5 }}>
          We crawl your site, write ten questions a buyer would ask an AI assistant, run each on four engines, and score the forty answers.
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

      <Box>
        <FeatureRow
          eyebrow="Measure"
          title="Your score against theirs, every week"
          body="The same hundred queries on the same engines, for you and five competitors. One line per brand, and the verdict written out in plain language above it."
        >
          <Card sx={{ p: 2.5 }}>
            <Chart lines={lines} labels={weeks} height={200} />
          </Card>
        </FeatureRow>

        <FeatureRow
          eyebrow="Compare"
          title="Who gets recommended instead, and by how much"
          body="Rank within your tracked set, per metric, with the change since last week. The number you repeat to your boss."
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
          title="A ranked list, not a lecture"
          body="Every gain is your score recomputed with that fix applied, so the order is the order to work in. Artifacts come ready to paste."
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

      <Box id="pricing" sx={{ scrollMarginTop: 24 }}>
        <Eyebrow>Pricing</Eyebrow>
        <Typography variant="h2" sx={{ mt: 1, mb: 1 }}>Track it weekly, get every fix</Typography>
        <Typography color="text.secondary" sx={{ maxWidth: '62ch', mb: 3.5 }}>
          One plan. One hundred tracked queries, five competitors, four engines of your choice, a weekly run, and the full fix list with code you can paste.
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
                  'Alerts when you drop or a competitor overtakes',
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
                  'Weekly report email and PDF export',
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
            <Button variant="contained" size="large" href="mailto:hello@example.com?subject=GEO%20tracking%20early%20access">
              Get early access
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

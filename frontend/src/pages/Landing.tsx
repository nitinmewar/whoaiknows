import { useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import { Box, Button, Paper, Stack, TextField, Typography, Alert, Divider, Link } from '@mui/material'
import { motion, useReducedMotion } from 'motion/react'
import { ApiError, createRating } from '../api'
import { sample } from '../sample'
import ResultView from '../components/ResultView'
import { mono } from '../theme'

const weights = [
  { label: 'Mention rate', pct: 50, note: 'How often you are named at all.' },
  { label: 'Position', pct: 20, note: 'Whether you come first or last among the brands named.' },
  { label: 'Accuracy', pct: 15, note: 'Whether what engines say about you is true.' },
  { label: 'AI-readable signals', pct: 15, note: 'Schema, llms.txt, an entity page, crawlers not blocked.' },
]

const ease = [0.16, 1, 0.3, 1] as const

export default function Landing() {
  const nav = useNavigate()
  const reduce = useReducedMotion()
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

  const enter = (delay: number) =>
    reduce ? {} : { initial: { opacity: 0, y: 16 }, animate: { opacity: 1, y: 0 }, transition: { duration: 0.6, delay, ease } }

  return (
    <Stack spacing={{ xs: 8, md: 14 }}>
      <Box sx={{ display: 'grid', gridTemplateColumns: { xs: 'minmax(0, 1fr)', md: 'minmax(0, 5fr) minmax(0, 6fr)' }, gap: { xs: 5, md: 8 }, alignItems: 'center' }}>
        <Stack component={motion.div} {...enter(0)} spacing={3} sx={{ minWidth: 0 }}>
          <Typography variant="h1" component="h1">Do AI engines recommend your business?</Typography>
          <Typography color="text.secondary" sx={{ maxWidth: '40ch' }}>
            We ask ChatGPT, Gemini, Perplexity and Google AI Overviews what your customers ask, then score how often you come up.
          </Typography>
          <Stack component="form" onSubmit={submit} spacing={2} sx={{ maxWidth: 420 }}>
            <TextField
              label="Your website" placeholder="example.com" value={domain} onChange={(e) => setDomain(e.target.value)}
              required slotProps={{ htmlInput: { maxLength: 253 } }}
              error={err?.field === 'domain'} helperText={err?.field === 'domain' ? err.msg : ' '}
            />
            <TextField
              label="Email" type="email" placeholder="you@example.com" value={email} onChange={(e) => setEmail(e.target.value)}
              required slotProps={{ htmlInput: { maxLength: 254 } }}
              error={err?.field === 'email'} helperText={err?.field === 'email' ? err.msg : 'We send the fix list here. No newsletter.'}
            />
            {err && !err.field && <Alert severity="error" variant="outlined">{err.msg}</Alert>}
            <Button type="submit" variant="contained" size="large" disabled={busy} sx={{ alignSelf: 'flex-start' }}>
              {busy ? 'Starting' : 'Rate my site'}
            </Button>
          </Stack>
        </Stack>
        <Paper component={motion.div} {...enter(0.15)} sx={{ p: { xs: 2.5, md: 3.5 }, borderRadius: 3, minWidth: 0 }}>
          <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>Sample result</Typography>
          <ResultView r={sample} compact />
        </Paper>
      </Box>

      <Box>
        <Typography variant="h2" sx={{ mb: 1 }}>How the score works</Typography>
        <Typography color="text.secondary" sx={{ maxWidth: '60ch', mb: 4 }}>
          We crawl your site, write ten questions a buyer would ask an AI assistant, run each on four engines, and score the forty answers.
        </Typography>
        <Box sx={{ display: 'flex', height: 12, borderRadius: 999, overflow: 'hidden', gap: '2px', mb: 3 }}>
          {weights.map((w, i) => (
            <Box key={w.label} sx={{ flex: w.pct, bgcolor: 'primary.main', opacity: 1 - i * 0.22 }} />
          ))}
        </Box>
        <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', sm: '1fr 1fr', md: 'repeat(4, 1fr)' }, gap: 3 }}>
          {weights.map((w) => (
            <Box key={w.label}>
              <Typography sx={{ fontFamily: mono, fontSize: 22, fontWeight: 600 }}>{w.pct}%</Typography>
              <Typography sx={{ fontWeight: 600 }}>{w.label}</Typography>
              <Typography variant="body2" color="text.secondary">{w.note}</Typography>
            </Box>
          ))}
        </Box>
      </Box>

      <Box id="pricing">
        <Typography variant="h2" sx={{ mb: 1 }}>Track it weekly, get every fix</Typography>
        <Typography color="text.secondary" sx={{ maxWidth: '60ch', mb: 4 }}>
          One plan. Fifty tracked queries, five competitors, every engine, a weekly run, and the full fix list with code you can paste.
        </Typography>
        <Paper sx={{ p: { xs: 3, md: 4 }, borderRadius: 3, display: 'grid', gridTemplateColumns: { xs: '1fr', md: '2fr 1fr' }, gap: 4 }}>
          <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', sm: '1fr 1fr' }, gap: 3 }}>
            <Box>
              <Typography variant="h3" sx={{ mb: 1 }}>Measure</Typography>
              <Stack spacing={0.75} color="text.secondary">
                <Typography variant="body2">Weekly score per engine, with last week's diff</Typography>
                <Typography variant="body2">Competitor share of voice on your queries</Typography>
                <Typography variant="body2">Accuracy check: what engines get wrong about you</Typography>
                <Typography variant="body2">Source map of every page engines cite</Typography>
                <Typography variant="body2">Alerts when you drop or a competitor overtakes</Typography>
              </Stack>
            </Box>
            <Box>
              <Typography variant="h3" sx={{ mb: 1 }}>Fix</Typography>
              <Stack spacing={0.75} color="text.secondary">
                <Typography variant="body2">Prioritised fix list tied to the queries it affects</Typography>
                <Typography variant="body2">Validated JSON-LD, llms.txt, entity and FAQ page drafts</Typography>
                <Typography variant="body2">Technical crawl: AI crawler blocks, sitemap, schema</Typography>
                <Typography variant="body2">Weekly report email and PDF export</Typography>
              </Stack>
            </Box>
          </Box>
          <Stack spacing={2} sx={{ borderLeft: { md: 1 }, borderTop: { xs: 1, md: 0 }, borderColor: 'divider', pl: { md: 4 }, pt: { xs: 3, md: 0 } }}>
            <Box>
              <Typography sx={{ fontFamily: mono, fontSize: 40, fontWeight: 600, lineHeight: 1 }}>$129</Typography>
              <Typography color="text.secondary" variant="body2">per month, one domain, cancel anytime</Typography>
            </Box>
            <Divider />
            <Button variant="contained" size="large" href="mailto:hello@example.com?subject=GEO%20tracking%20early%20access">Get early access</Button>
            <Typography variant="body2" color="text.secondary">
              Not ready?{' '}
              <Link href="/" onClick={(e) => { e.preventDefault(); window.scrollTo({ top: 0, behavior: reduce ? 'auto' : 'smooth' }) }}>
                Start with the free rating.
              </Link>
            </Typography>
          </Stack>
        </Paper>
      </Box>
    </Stack>
  )
}

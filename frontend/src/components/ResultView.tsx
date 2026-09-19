import { useEffect } from 'react'
import { Box, Button, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography, Alert } from '@mui/material'
import CheckRoundedIcon from '@mui/icons-material/CheckRounded'
import CloseRoundedIcon from '@mui/icons-material/CloseRounded'
import { motion, useMotionValue, useTransform, animate, useReducedMotion } from 'motion/react'
import { Link as RouterLink } from 'react-router-dom'
import { band, buyerLine, type Rating, type Result } from '../api'
import { ease, mono } from '../theme'
import { EngineName } from './EngineLogo'
import { Card, MetricCell, Stat, StatRow, Tag, tabular } from './ui'
import { EarnTeaser } from './Earn'
import type { Tone } from '../theme'

export const bandTone: Record<string, Tone> = { success: 'good', warning: 'warn', error: 'bad' }

// The score ring fills once on load: the page's single state transition, and
// the only place mono type appears outside code.
export function ScoreRing({ value, size = 128 }: { value: number; size?: number }) {
  const reduce = useReducedMotion()
  const mv = useMotionValue(reduce ? value : 0)
  const text = useTransform(mv, (v) => Math.round(v).toString())
  const r = 46
  const circ = 2 * Math.PI * r
  const dash = useTransform(mv, (v) => circ * (1 - Math.max(0, Math.min(100, v)) / 100))
  useEffect(() => {
    if (reduce) {
      mv.set(value)
      return
    }
    const c = animate(mv, value, { duration: 0.7, ease })
    return () => c.stop()
  }, [value, reduce, mv])
  const color = `${band(value).color}.main`
  return (
    <Box sx={{ position: 'relative', width: size, height: size, flex: 'none', color }}>
      <svg viewBox="0 0 100 100" width={size} height={size} style={{ transform: 'rotate(-90deg)' }} aria-hidden>
        <circle cx="50" cy="50" r={r} fill="none" stroke="currentColor" strokeOpacity="0.15" strokeWidth="6" />
        <motion.circle cx="50" cy="50" r={r} fill="none" stroke="currentColor" strokeWidth="6" strokeLinecap="round" strokeDasharray={circ} style={{ strokeDashoffset: dash }} />
      </svg>
      <Box sx={{ position: 'absolute', inset: 0, display: 'grid', placeItems: 'center' }}>
        <motion.span style={{ fontFamily: mono, fontSize: size * 0.34, fontWeight: 500, letterSpacing: '-0.04em', lineHeight: 1 }}>{text}</motion.span>
      </Box>
    </Box>
  )
}

export function ScoreHeader({ r, compact = false }: { r: Rating; compact?: boolean }) {
  const b = band(r.Overall.Score)
  const guess = buyerLine(r.Profile)
  return (
    <Stack direction="row" sx={{ alignItems: 'center', gap: compact ? 2.5 : 3.5 }}>
      <ScoreRing value={r.Overall.Score} size={compact ? 88 : 128} />
      <Box sx={{ minWidth: 0 }}>
        <Stack direction="row" sx={{ alignItems: 'center', gap: 1.25, flexWrap: 'wrap' }}>
          <Typography
            variant={compact ? 'h3' : 'h2'}
            component={compact ? 'p' : 'h1'}
            sx={{ fontSize: compact ? undefined : { xs: 22, sm: 28 }, wordBreak: 'break-word', minWidth: 0 }}
          >
            {r.Domain}
          </Typography>
          <Tag tone={bandTone[b.color]}>{b.label}</Tag>
        </Stack>
        {r.Headline && (
          <Typography sx={{ fontSize: compact ? 15 : 16, lineHeight: 1.5, mt: 1, maxWidth: '62ch' }}>{r.Headline}</Typography>
        )}
        <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>
          Named in {r.Overall.Mentioned} of {r.Overall.Attempted} AI answers.
        </Typography>
        {guess && <Typography variant="body2" color="text.secondary" sx={{ mt: 1, maxWidth: '62ch' }}>{guess}</Typography>}
      </Box>
    </Stack>
  )
}

// The per-engine numbers are a table, not a loose strip: same anatomy as every
// other table in the product.
export function EngineStrip({ r }: { r: Rating }) {
  return (
    <Table size="small">
      <TableHead>
        <TableRow>
          <TableCell>Engine</TableCell>
          <TableCell>Score</TableCell>
          <TableCell align="right">Visible in</TableCell>
        </TableRow>
      </TableHead>
      <TableBody>
        {r.PerEngine.map((e) => (
          <TableRow key={e.Engine}>
            <TableCell><EngineName engine={e.Engine} size={18} bold /></TableCell>
            {e.Attempted === 0 ? (
              <TableCell colSpan={2} sx={{ color: 'text.disabled' }}>no result</TableCell>
            ) : (
              <>
                <TableCell><MetricCell value={e.Score} tone={`${band(e.Score).color}.main`} /></TableCell>
                <TableCell align="right" sx={tabular}>{e.Mentioned}/{e.Attempted}</TableCell>
              </>
            )}
          </TableRow>
        ))}
      </TableBody>
    </Table>
  )
}

// The ONE way a gain is rendered. Two hand-rolled copies of this shape used
// to exist — one in Overview's "what do I change" row, one in the Fixes
// bucket header — which is why the ink rule reached only some of them and a
// fixed 56px column reached none.
//
// `pts` never leaves its number: the pair is one unbreakable token, and the
// box reserves `8ch` of the mono face so "+8", "+11" and "+100" all occupy
// the same column and the rows keep a shared baseline. `ch` is exact here
// because `tabular` sets the monospace face, where every glyph is one advance.
//
// Ink, always. `+11 pts` is a measurement, not good news — green made it the
// third unrelated hue on a page whose system has one accent.
export function Gain({ points, size = 'md' }: { points: number; size?: 'sm' | 'md' }) {
  return (
    <Box component="span" sx={{
      display: 'inline-block', minWidth: '8ch', whiteSpace: 'nowrap',
      fontWeight: 500, fontSize: size === 'sm' ? 12 : 13, ...tabular,
    }}>
      +{points || 0} pts
    </Box>
  )
}

function grid(r: Rating): Result[][] {
  const engines = r.PerEngine.map((e) => e.Engine)
  const key = (e: string, q: string) => `${e} ${q}`
  const byKey = new Map(r.Results.map((res) => [key(res.Engine, res.Query), res]))
  return r.Queries.map((q) => engines.map((e) => byKey.get(key(e, q)) ?? ({ Engine: e, Query: q, Missing: true } as Result)))
}

export function QueryGrid({ r, limit }: { r: Rating; limit?: number }) {
  const engines = r.PerEngine.map((e) => e.Engine)
  const rows = grid(r)
  const shown = limit ? rows.slice(0, limit) : rows
  return (
    <Box sx={{ overflowX: 'auto' }}>
      <Table size="small">
        <TableHead>
          <TableRow>
            <TableCell>Query</TableCell>
            {engines.map((e) => (
              <TableCell key={e} align="center">
                <Stack direction="row" sx={{ justifyContent: 'center' }}>
                  <EngineName engine={e} size={15} bold />
                </Stack>
              </TableCell>
            ))}
          </TableRow>
        </TableHead>
        <TableBody>
          {shown.map((cells, i) => (
            <TableRow key={i}>
              <TableCell sx={{ minWidth: 200, whiteSpace: 'normal' }}>{r.Queries[i]}</TableCell>
              {cells.map((c) => (
                <TableCell key={c.Engine} align="center" sx={tabular}>
                  {c.Missing ? (
                    <Box component="span" sx={{ color: 'text.disabled' }}>–</Box>
                  ) : c.Mentioned ? (
                    <Box component="span" sx={{ color: 'success.main', display: 'inline-flex', alignItems: 'center', gap: 0.25 }}>
                      <CheckRoundedIcon sx={{ fontSize: 14 }} />#{c.Position}
                    </Box>
                  ) : (
                    <CloseRoundedIcon sx={{ fontSize: 14, color: 'error.main', verticalAlign: 'middle' }} />
                  )}
                </TableCell>
              ))}
            </TableRow>
          ))}
        </TableBody>
      </Table>
      {limit && rows.length > limit && (
        <Typography variant="body2" color="text.secondary" sx={{ mt: 1.5 }}>and {rows.length - limit} more queries</Typography>
      )}
    </Box>
  )
}

export function ResultStats({ r }: { r: Rating }) {
  const b = band(r.Overall.Score)
  const totalGain = (r.Fixes ?? []).reduce((a, f) => a + (f.EstGain || 0), 0)
  const ahead = (r.Competitors ?? []).filter((c) => c.Mentions > r.Overall.Mentioned).length
  const claims = r.Claims?.length ?? 0
  return (
    <StatRow>
      <Stat label="answers name you" value={`${r.Overall.Mentioned}/${r.Overall.Attempted}`} tone={`${b.color}.main`} />
      <Stat label={ahead === 1 ? 'competitor named more' : 'competitors named more'} value={String(ahead)} tone={ahead ? 'error.main' : 'success.main'} />
      <Stat label="points available from fixes" value={`+${totalGain}`} />
      <Stat label={claims === 1 ? 'wrong claim about you' : 'wrong claims about you'} value={String(claims)} tone={claims ? 'warning.main' : 'success.main'} />
    </StatRow>
  )
}

export default function ResultView({ r, compact = false, fullHref, opportunitiesTotal = 0 }: {
  r: Rating; compact?: boolean; fullHref?: string; opportunitiesTotal?: number
}) {
  return (
    <Stack sx={{ gap: compact ? 3 : 5 }}>
      <ScoreHeader r={r} compact={compact} />

      {r.Overall.Unreliable && !compact && (
        <Alert severity="warning">Fewer than half the engine calls succeeded, so treat this score as indicative.</Alert>
      )}

      {!compact && <Box sx={{ pt: 1, borderTop: 1, borderColor: 'divider' }}><ResultStats r={r} /></Box>}

      <Card sx={{ p: 0, overflow: 'hidden' }}><EngineStrip r={r} /></Card>

      {!compact && (
        <Box>
          <Typography variant="h3" component="h2" sx={{ mb: 1.5 }}>What buyers ask, and who gets named</Typography>
          <Card sx={{ p: 0, overflow: 'hidden' }}><QueryGrid r={r} /></Card>
        </Box>
      )}

      <Box>
        <Typography variant={compact ? 'h4' : 'h3'} component="h2" sx={{ mb: 1.5 }}>
          {compact ? 'Top fixes' : 'Top fixes, ranked by expected score gain'}
        </Typography>
        {r.Fixes?.length ? (
          <Stack sx={{ gap: 1 }}>
            {r.Fixes.slice(0, 3).map((f) => (
              <Card key={f.ID} sx={{ p: compact ? 1.5 : 2, display: 'flex', gap: 2, alignItems: 'flex-start' }}>
                <Box sx={{ minWidth: 0, flex: 1 }}>
                  <Typography sx={{ fontWeight: 500, fontSize: compact ? 14 : 15, lineHeight: 1.35 }}>{f.Title}</Typography>
                  {!compact && (
                    <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>
                      {f.Queries?.length ? `Affects ${f.Queries.length} ${f.Queries.length === 1 ? 'query' : 'queries'}. ` : ''}
                      Full detail, affected queries and paste-ready code are in the full report.
                    </Typography>
                  )}
                </Box>
                <Gain points={f.EstGain} size={compact ? 'sm' : 'md'} />
              </Card>
            ))}
          </Stack>
        ) : (
          <Typography color="text.secondary">Nothing obvious to fix. Track it daily to keep it that way.</Typography>
        )}
        {!compact && (
          <Button component={RouterLink} to={fullHref ?? '/#pricing'} variant="contained" size="large" sx={{ mt: 2.5 }}>
            Get full access
          </Button>
        )}
        {!compact && <EarnTeaser list={r.Opportunities ?? []} total={opportunitiesTotal} />}
      </Box>

      {!compact && (
        <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', md: '1fr 1fr' }, gap: 1.5 }}>
          <Card>
            <Typography variant="h4" component="h2" sx={{ mb: 1.5 }}>Who gets recommended instead</Typography>
            {r.Competitors?.length ? (
              <Stack sx={{ gap: 0 }}>
                {r.Competitors.slice(0, 5).map((c, i) => (
                  <Stack key={c.Name} direction="row" sx={{
                    alignItems: 'center', justifyContent: 'space-between', gap: 2, py: 1,
                    borderBottom: i < Math.min(r.Competitors!.length, 5) - 1 ? 1 : 0, borderColor: 'divider',
                  }}>
                    <Typography noWrap>{c.Name}</Typography>
                    <Typography variant="body2" color="text.secondary" sx={tabular}>{c.Mentions} answers</Typography>
                  </Stack>
                ))}
              </Stack>
            ) : (
              <Typography color="text.secondary">No competitors were named in these answers.</Typography>
            )}
          </Card>
          <Card>
            <Typography variant="h4" component="h2" sx={{ mb: 1.5 }}>Where engines get their answers</Typography>
            {r.Sources?.length ? (
              <Stack sx={{ gap: 0 }}>
                {r.Sources.slice(0, 5).map((s, i) => (
                  <Stack key={s.Host} direction="row" sx={{
                    alignItems: 'center', justifyContent: 'space-between', gap: 2, py: 1,
                    borderBottom: i < Math.min(r.Sources!.length, 5) - 1 ? 1 : 0, borderColor: 'divider',
                  }}>
                    <Stack direction="row" sx={{ alignItems: 'center', gap: 1, minWidth: 0 }}>
                      <Typography noWrap>{s.Host}</Typography>
                      {s.Own && <Tag tone="you">yours</Tag>}
                    </Stack>
                    <Typography variant="body2" color="text.secondary" sx={tabular}>{s.Count}</Typography>
                  </Stack>
                ))}
              </Stack>
            ) : (
              <Typography color="text.secondary">No sources were cited.</Typography>
            )}
          </Card>
        </Box>
      )}
    </Stack>
  )
}

import { useEffect } from 'react'
import { Box, Button, Stack, Typography, Table, TableBody, TableCell, TableHead, TableRow, Divider, Alert } from '@mui/material'
import CheckRoundedIcon from '@mui/icons-material/CheckRounded'
import CloseRoundedIcon from '@mui/icons-material/CloseRounded'
import { motion, useMotionValue, useTransform, animate, useReducedMotion } from 'motion/react'
import { Link as RouterLink } from 'react-router-dom'
import { band, engineShort, type Rating, type Result } from '../api'
import { mono } from '../theme'

const ease = [0.16, 1, 0.3, 1] as const

// The score ring fills once on load: the page's single state transition.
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
    const c = animate(mv, value, { duration: 1.2, ease })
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
        <motion.span style={{ fontFamily: mono, fontSize: size * 0.34, fontWeight: 600, letterSpacing: '-0.04em', lineHeight: 1 }}>{text}</motion.span>
      </Box>
    </Box>
  )
}

export function ScoreHeader({ r, compact = false }: { r: Rating; compact?: boolean }) {
  const b = band(r.Overall.Score)
  return (
    <Stack direction="row" spacing={compact ? 2 : 3} sx={{ alignItems: 'center' }}>
      <ScoreRing value={r.Overall.Score} size={compact ? 88 : 128} />
      <Box sx={{ minWidth: 0 }}>
        <Typography variant={compact ? 'h3' : 'h2'} component={compact ? 'p' : 'h1'} noWrap>{r.Domain}</Typography>
        <Typography variant="body2" sx={{ color: `${b.color}.main`, fontWeight: 600 }}>{b.label}</Typography>
        <Typography color="text.secondary" variant="body2">
          Named in {r.Overall.Mentioned} of {r.Overall.Attempted} AI answers.
        </Typography>
      </Box>
    </Stack>
  )
}

export function EngineStrip({ r }: { r: Rating }) {
  return (
    <Stack direction="row" divider={<Divider orientation="vertical" flexItem />} sx={{ overflowX: 'auto' }}>
      {r.PerEngine.map((e) => (
        <Box key={e.Engine} sx={{ flex: 1, minWidth: 120, px: 2, '&:first-of-type': { pl: 0 } }}>
          <Typography variant="body2" color="text.secondary" noWrap>{engineShort[e.Engine] ?? e.Engine}</Typography>
          {e.Attempted === 0 ? (
            <Typography sx={{ fontFamily: mono, fontSize: 24, color: 'text.disabled' }}>n/a</Typography>
          ) : (
            <>
              <Typography sx={{ fontFamily: mono, fontSize: 24, fontWeight: 600, color: `${band(e.Score).color}.main` }}>{e.Score}</Typography>
              <Typography variant="body2" color="text.secondary">visible in {e.Mentioned}/{e.Attempted}</Typography>
            </>
          )}
        </Box>
      ))}
    </Stack>
  )
}

export function Gain({ points, size = 'md' }: { points: number; size?: 'sm' | 'md' }) {
  return (
    <Box component="span" sx={{
      fontFamily: mono, fontWeight: 600, fontSize: size === 'sm' ? 12 : 14, whiteSpace: 'nowrap',
      px: 1, py: 0.25, borderRadius: 1.5, color: points >= 8 ? 'success.main' : 'text.primary',
      bgcolor: 'action.hover', border: 1, borderColor: 'divider',
    }}>
      +{points} pts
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
      <Table size="small" sx={{ '& td, & th': { borderColor: 'divider', px: limit ? 1 : 1.5 } }}>
        <TableHead>
          <TableRow>
            <TableCell sx={{ color: 'text.secondary', fontWeight: 500 }}>Query</TableCell>
            {engines.map((e) => (
              <TableCell key={e} align="center" sx={{ color: 'text.secondary', fontWeight: 500, whiteSpace: 'nowrap' }}>{engineShort[e] ?? e}</TableCell>
            ))}
          </TableRow>
        </TableHead>
        <TableBody>
          {shown.map((cells, i) => (
            <TableRow key={i}>
              <TableCell sx={{ minWidth: 180 }}>{r.Queries[i]}</TableCell>
              {cells.map((c) => (
                <TableCell key={c.Engine} align="center" sx={{ fontFamily: mono, fontSize: 13 }}>
                  {c.Missing ? (
                    <Typography component="span" color="text.disabled">-</Typography>
                  ) : c.Mentioned ? (
                    <Box component="span" sx={{ color: 'success.main', display: 'inline-flex', alignItems: 'center', gap: 0.25 }}>
                      <CheckRoundedIcon fontSize="inherit" />#{c.Position}
                    </Box>
                  ) : (
                    <CloseRoundedIcon fontSize="inherit" sx={{ color: 'error.main', verticalAlign: 'middle' }} />
                  )}
                </TableCell>
              ))}
            </TableRow>
          ))}
        </TableBody>
      </Table>
      {limit && rows.length > limit && (
        <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>and {rows.length - limit} more queries</Typography>
      )}
    </Box>
  )
}

export default function ResultView({ r, compact = false, fullHref }: { r: Rating; compact?: boolean; fullHref?: string }) {
  return (
    <Stack spacing={compact ? 3 : 6}>
      <ScoreHeader r={r} compact={compact} />
      {r.Headline && (
        <Typography sx={{ fontSize: compact ? 15 : 20, lineHeight: 1.45, maxWidth: '70ch', fontWeight: 500 }}>{r.Headline}</Typography>
      )}
      {r.Overall.Unreliable && !compact && (
        <Alert severity="warning" variant="outlined">Fewer than half the engine calls succeeded, so treat this score as indicative.</Alert>
      )}
      <EngineStrip r={r} />

      {!compact && (
        <Box>
          <Typography variant="h3" sx={{ mb: 1.5 }}>What buyers ask, and who gets named</Typography>
          <QueryGrid r={r} />
        </Box>
      )}

      <Box>
        <Typography variant="h3" sx={{ mb: 1.5 }}>{compact ? 'Top fixes' : 'Top fixes, ranked by expected score gain'}</Typography>
        {r.Fixes?.length ? (
          <Stack divider={<Divider />} sx={{ border: 1, borderColor: 'divider', borderRadius: 2.5, bgcolor: 'background.paper' }}>
            {r.Fixes.slice(0, 3).map((f) => (
              <Box key={f.ID} sx={{ p: compact ? 1.5 : 2, display: 'flex', gap: 2, alignItems: 'flex-start' }}>
                <Gain points={f.EstGain} size={compact ? 'sm' : 'md'} />
                <Box sx={{ minWidth: 0 }}>
                  <Typography sx={{ fontWeight: 600, fontSize: compact ? 14 : 16 }}>{f.Title}</Typography>
                  {!compact && (
                    <Typography variant="body2" color="text.secondary">
                      {f.Queries?.length ? `Affects ${f.Queries.length} ${f.Queries.length === 1 ? 'query' : 'queries'}. ` : ''}
                      Full detail, affected queries and paste-ready code are in the full report.
                    </Typography>
                  )}
                </Box>
              </Box>
            ))}
          </Stack>
        ) : (
          <Typography color="text.secondary">Nothing obvious to fix. Track weekly to keep it that way.</Typography>
        )}
        {!compact && (
          <Button component={RouterLink} to={fullHref ?? '/#pricing'} variant="contained" size="large" sx={{ mt: 3 }}>
            Get full access
          </Button>
        )}
      </Box>

      {!compact && (
        <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', md: '1fr 1fr' }, gap: 4 }}>
          <Box>
            <Typography variant="h3" sx={{ mb: 1 }}>Who gets recommended instead</Typography>
            {r.Competitors?.length ? (
              <Stack component="ol" spacing={0.5} sx={{ pl: 2.5, m: 0 }}>
                {r.Competitors.slice(0, 3).map((c) => (
                  <Typography component="li" key={c.Name}>
                    {c.Name} <Typography component="span" color="text.secondary" sx={{ fontFamily: mono, fontSize: 13 }}>{c.Mentions}</Typography>
                  </Typography>
                ))}
              </Stack>
            ) : (
              <Typography color="text.secondary">No competitors were named in these answers.</Typography>
            )}
          </Box>
          <Box>
            <Typography variant="h3" sx={{ mb: 1 }}>Where engines get their answers</Typography>
            {r.Sources?.length ? (
              <Stack component="ol" spacing={0.5} sx={{ pl: 2.5, m: 0 }}>
                {r.Sources.slice(0, 5).map((s) => (
                  <Typography component="li" key={s.Host}>
                    {s.Host} <Typography component="span" color="text.secondary" sx={{ fontFamily: mono, fontSize: 13 }}>{s.Count}</Typography>
                    {s.Own && <Typography component="span" variant="body2" color="success.main"> you</Typography>}
                  </Typography>
                ))}
              </Stack>
            ) : (
              <Typography color="text.secondary">No sources were cited.</Typography>
            )}
          </Box>
        </Box>
      )}
    </Stack>
  )
}

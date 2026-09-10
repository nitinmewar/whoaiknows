import { useEffect, useId, useMemo, useRef, useState } from 'react'
import { Box, Stack, Typography } from '@mui/material'
import { useReducedMotion } from 'motion/react'
import { easeCss, seriesColor, shadow, useTokens } from '../theme'
import { BrandMark, tabular } from './ui'

export type Line = { name: string; index: number; own?: boolean; values: (number | null)[] }

const W = 640
const H = 240
const PAD = { l: 30, r: 12, t: 12, b: 28 }

// One scale, four gridlines, no area fill, an endpoint dot on the customer's
// own line only. Everything else is recessive so the lines read first.
export default function Chart({ lines, labels, max = 100, suffix = '', height = 240 }: {
  lines: Line[]
  labels: string[]
  max?: number
  suffix?: string
  height?: number
}) {
  const t = useTokens()
  const reduce = useReducedMotion()
  const clipId = useId()
  const svgRef = useRef<SVGSVGElement>(null)
  const [hover, setHover] = useState<number | null>(null)
  const [drawn, setDrawn] = useState(false)

  useEffect(() => {
    const id = requestAnimationFrame(() => setDrawn(true))
    return () => cancelAnimationFrame(id)
  }, [])

  const n = Math.max(labels.length, 2)
  const x = (i: number) => PAD.l + (i * (W - PAD.l - PAD.r)) / (n - 1)
  const y = (v: number) => PAD.t + ((max - v) * (H - PAD.t - PAD.b)) / max
  const ticks = [max * 0.25, max * 0.5, max * 0.75, max]
  // A month of daily runs is thirty labels in 600px, which collide into a
  // grey smear. Draw at most eight, evenly spaced, first and last always.
  const shown = useMemo(() => {
    const keep = new Set<number>()
    const step = Math.max(1, Math.ceil((labels.length - 1) / 7))
    for (let i = 0; i < labels.length; i += step) keep.add(i)
    keep.add(labels.length - 1)
    return keep
  }, [labels.length])

  const own = lines.find((l) => l.own)

  const path = (values: (number | null)[]) =>
    values.map((v, i) => (v == null ? '' : `${i === 0 || values[i - 1] == null ? 'M' : 'L'}${x(i).toFixed(1)},${y(v).toFixed(1)}`)).join(' ')

  function onMove(e: React.MouseEvent) {
    const el = svgRef.current
    if (!el) return
    const r = el.getBoundingClientRect()
    const px = ((e.clientX - r.left) * W) / r.width
    const i = Math.round((px - PAD.l) / ((W - PAD.l - PAD.r) / (n - 1)))
    setHover(Math.max(0, Math.min(n - 1, i)))
  }

  const rows = hover == null ? [] : [...lines]
    .filter((l) => l.values[hover] != null)
    .sort((a, b) => (b.values[hover] as number) - (a.values[hover] as number))

  return (
    <Box sx={{ position: 'relative', mt: 1 }}>
      <Box
        component="svg"
        ref={svgRef}
        viewBox={`0 0 ${W} ${H}`}
        role="img"
        aria-label={`${lines.map((l) => l.name).join(', ')} over ${labels.length} runs`}
        onMouseMove={onMove}
        onMouseLeave={() => setHover(null)}
        sx={{ width: '100%', height, display: 'block', overflow: 'visible' }}
      >
        {ticks.map((v) => (
          <g key={v}>
            <line x1={PAD.l} x2={W - PAD.r} y1={y(v)} y2={y(v)} stroke={t.border} strokeWidth="1" />
            <text x={PAD.l - 6} y={y(v) + 4} textAnchor="end" fontSize="11" fill={t.faint}>{Math.round(v)}</text>
          </g>
        ))}
        {labels.map((l, i) => (
          shown.has(i) && <text key={l + i} x={x(i)} y={H - 8} textAnchor="middle" fontSize="11" fill={t.faint}>{l}</text>
        ))}
        {hover != null && <line x1={x(hover)} x2={x(hover)} y1={PAD.t} y2={H - PAD.b} stroke={t.borderStrong} strokeWidth="1" />}
        <defs>
          <clipPath id={clipId}>
            <rect
              x="0" y="0" height={H}
              width={reduce || drawn ? W : 0}
              style={reduce ? undefined : { transition: `width 700ms ${easeCss}` }}
            />
          </clipPath>
        </defs>
        <g clipPath={`url(#${clipId})`}>
          {lines.map((l) => (
            <path
              key={l.name}
              d={path(l.values)}
              fill="none"
              stroke={seriesColor(t.dark, l.index)}
              strokeWidth={l.own ? 3 : 2}
              strokeLinejoin="round"
              strokeLinecap="round"
            />
          ))}
        </g>
        {own && own.values[n - 1] != null && (
          <circle cx={x(n - 1)} cy={y(own.values[n - 1] as number)} r="4" fill={seriesColor(t.dark, own.index)} stroke={t.card} strokeWidth="2" />
        )}
        {hover != null && lines.map((l) => l.values[hover] == null ? null : (
          <circle key={l.name} cx={x(hover)} cy={y(l.values[hover] as number)} r="3.5" fill={seriesColor(t.dark, l.index)} stroke={t.card} strokeWidth="2" />
        ))}
      </Box>

      {hover != null && rows.length > 0 && (
        <Box sx={{
          position: 'absolute', top: 8, pointerEvents: 'none', zIndex: 3,
          left: hover / (n - 1) > 0.6 ? undefined : `calc(${(x(hover) / W) * 100}% + 14px)`,
          right: hover / (n - 1) > 0.6 ? `calc(${100 - (x(hover) / W) * 100}% + 14px)` : undefined,
          bgcolor: t.tip, color: t.tipText, borderRadius: '10px', p: 1.5, boxShadow: shadow(t.dark), minWidth: 210,
        }}>
          <Typography sx={{ fontSize: 12, color: t.tipFaint, mb: 0.75 }}>{labels[hover]}</Typography>
          {rows.map((l) => (
            <Stack key={l.name} direction="row" sx={{ alignItems: 'center', gap: 1, height: 22 }}>
              <Box sx={{ width: 8, height: 8, borderRadius: 0.5, bgcolor: seriesColor(t.dark, l.index), flex: 'none' }} />
              <Typography sx={{ flex: 1, fontSize: 13, color: 'inherit' }} noWrap>{l.name}</Typography>
              <Typography sx={{ fontSize: 13, fontWeight: 600, color: 'inherit', ...tabular }}>{l.values[hover]}{suffix}</Typography>
            </Stack>
          ))}
        </Box>
      )}
    </Box>
  )
}

export function Legend({ lines }: { lines: Line[] }) {
  const { dark } = useTokens()
  return (
    <Stack direction="row" sx={{ gap: 2, flexWrap: 'wrap', mt: 1.25 }}>
      {lines.map((l) => (
        <Stack key={l.name} direction="row" sx={{ alignItems: 'center', gap: 0.75 }}>
          <Box sx={{ width: 10, height: l.own ? 3 : 2, borderRadius: 1, bgcolor: seriesColor(dark, l.index) }} />
          <Typography variant="caption" color="text.secondary">{l.name}</Typography>
        </Stack>
      ))}
    </Stack>
  )
}

// A donut needs no library either: five arcs on one circle with a 2px surface
// gap between segments.
export function Donut({ parts, centre, note, size = 150 }: {
  parts: { label: string; value: number; color: string }[]
  centre: string
  note: string
  size?: number
}) {
  const r = 44
  const circ = 2 * Math.PI * r
  const total = parts.reduce((a, p) => a + p.value, 0) || 1
  const arcs = parts.reduce<{ label: string; color: string; len: number; off: number }[]>((acc, p) => {
    const prev = acc[acc.length - 1]
    const off = prev ? prev.off + (circ * parts[acc.length - 1].value) / total : 0
    return [...acc, { label: p.label, color: p.color, len: Math.max((circ * p.value) / total - 2, 0), off }]
  }, [])
  return (
    <Box component="svg" viewBox="0 0 120 120" sx={{ width: size, height: size, flex: 'none' }} role="img" aria-label={note}>
      {arcs.map((a) => (
        <circle
          key={a.label} cx="60" cy="60" r={r} fill="none" stroke={a.color} strokeWidth="14"
          strokeDasharray={`${a.len} ${circ - a.len}`}
          strokeDashoffset={-a.off}
          transform="rotate(-90 60 60)"
        />
      ))}
      <text x="60" y="57" textAnchor="middle" fontSize="20" fontWeight="600" letterSpacing="-0.02em" fill="currentColor">{centre}</text>
      <text x="60" y="72" textAnchor="middle" fontSize="10" fill="currentColor" opacity="0.6">{note}</text>
    </Box>
  )
}

export function BrandLegendRow({ name, index, value }: { name: string; index: number; value: string }) {
  return (
    <Stack direction="row" sx={{ alignItems: 'center', gap: 1, justifyContent: 'space-between' }}>
      <Stack direction="row" sx={{ alignItems: 'center', gap: 1, minWidth: 0 }}>
        <BrandMark name={name} index={index} size={16} />
        <Typography variant="body2" noWrap>{name}</Typography>
      </Stack>
      <Typography variant="body2" sx={{ fontWeight: 600, ...tabular }}>{value}</Typography>
    </Stack>
  )
}

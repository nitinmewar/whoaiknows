import { useEffect, useId, useMemo, useRef, useState } from 'react'
import { Box, Stack, Typography } from '@mui/material'
import { useReducedMotion } from 'motion/react'
import { easeCss, series, shadow, useTokens } from '../theme'
import { BrandMark, tabular } from './ui'
import { EngineLogo } from './EngineLogo'

// `index` is the series' place in the legend, not a hue. Nothing here picks a
// colour from it any more: see theme.ts for why the rainbow went.
// `engine` is the engine KEY when a series is an engine, so the legend and the
// tooltip can show the vendor's own mark instead of naming it in plain text
// with a line swatch. A brand series (the competitors board) has none.
// `slot` is a rival's place in `series().rivals`, in board order. A chart with
// slotted series is drawn editorially: each rival in its muted hue, the hero
// over a soft area, and every line named at its right end instead of in a
// legend the reader has to match (spec/35 §3).
export type Line = { name: string; index: number; own?: boolean; values: (number | null)[]; engine?: string; slot?: number }

// The viewBox width tracks the element's real width, so the plot fills its
// panel instead of being letterboxed inside it. The SVG is `width: 100%` over
// a fixed viewBox, and the default `preserveAspectRatio` is `xMidYMid meet` —
// so at 640×240 in a 1088px panel the whole chart drew at 640px, centred, with
// 220px of dead paper either side. It was doing that on every screen that
// holds a chart, and it is why a full-width trend never looked full width.
const H = 240
const PAD = { l: 30, r: 12, t: 12, b: 28 }

// One scale, four gridlines, no area fill. Seven saturated lines crossing each
// other is not a chart, it is a plaid: with Overall plus six engines on one
// axis the line that matters was the one you could not find.
//
// So there is a hero and there is a field. The customer's own series is drawn
// in the teal that means "you" everywhere else, at 2.5px, with the endpoint
// dot; every other series is one neutral at 1.25px. Identification is on
// demand — hover the chart for the crosshair's full readout, or focus a
// legend entry to promote that one series to ink and drop the rest back.
// This is Dub's analytics panel (the legend IS the switch) crossed with
// Fingerprint's period comparison (2px accent against 1px grey, no second
// hue anywhere).
export default function Chart({ lines, labels, max = 100, suffix = '', height = 240, focus = null, onFocus }: {
  lines: Line[]
  labels: string[]
  max?: number
  suffix?: string
  height?: number
  // The legend's selection, owned by the caller so the legend can live
  // outside the plot.
  focus?: string | null
  // On a chart with end labels the labels are the switch (spec/35 §3).
  onFocus?: (name: string | null) => void
}) {
  const t = useTokens()
  const reduce = useReducedMotion()
  const clipId = useId()
  const svgRef = useRef<SVGSVGElement>(null)
  const [hover, setHover] = useState<number | null>(null)
  const [drawn, setDrawn] = useState(false)
  // 640 is the server-render and first-paint width; the observer corrects it
  // on the first frame. Changing the viewBox cannot change the element's CSS
  // width, so there is no feedback loop to guard against.
  const [W, setW] = useState(640)

  useEffect(() => {
    const el = svgRef.current
    if (!el) return
    const read = () => {
      const w = Math.round(el.getBoundingClientRect().width)
      if (w > 0) setW(Math.max(320, w))
    }
    read()
    const ro = new ResizeObserver(read)
    ro.observe(el)
    return () => ro.disconnect()
  }, [])

  useEffect(() => {
    const id = requestAnimationFrame(() => setDrawn(true))
    return () => cancelAnimationFrame(id)
  }, [])

  // `ends` is non-null only on the chart that assigns rival slots: the
  // editorial treatment (hues, area, end labels, hairlines) is that chart's
  // alone, so the engine trends keep their look.
  const ends = useEndLabels(lines, W, svgRef, suffix)
  const padR = ends ? ends.width + LABEL_GAP + 6 : PAD.r
  const { ticks, top } = niceTicks(max)
  const n = Math.max(labels.length, 2)
  const x = (i: number) => PAD.l + (i * (W - PAD.l - padR)) / (n - 1)
  const y = (v: number) => PAD.t + ((top - v) * (H - PAD.t - PAD.b)) / top
  // A month of daily runs is thirty labels in 600px, which collide into a
  // grey smear. Draw at most eight, evenly spaced, first and last always.
  const shown = useMemo(() => {
    const keep = new Set<number>()
    // How many labels FIT, not a fixed eight. The viewBox is real pixels now,
    // so 11px text no longer shrinks with the plot the way it did while the
    // chart was letterboxed — eight dates in a 290px phone chart printed on
    // top of each other.
    const span = W - PAD.l - padR
    const fit = Math.max(2, Math.floor(span / 58))
    const last = labels.length - 1
    const step = Math.max(1, Math.ceil(last / (fit - 1)))
    for (let i = 0; i < labels.length; i += step) keep.add(i)
    // The last date is always drawn, so drop whatever the even spacing left
    // sitting right beside it — with 11 runs the step lands on 9 and then 10
    // goes in next to it, which is the one pair that still collided.
    const gap = span / Math.max(1, last)
    const prev = Math.max(...keep)
    if (prev !== last && (last - prev) * gap < 58) keep.delete(prev)
    keep.add(last)
    return keep
  }, [labels.length, W, padR])

  const own = lines.find((l) => l.own)
  const c = series(t.dark)
  // Three states and no more: the hero, the one the reader asked for, and the
  // field. A focused series wins ink; while one is focused the rest step back
  // to `dim` so the answer is unmistakable.
  // At rest the engines are a spread, not six more lines to read: they sit at
  // `dim` and 1px, so what the eye gets is the band the hero line moves
  // inside. Ask for one and it comes forward in ink. Six neutral lines at
  // reading weight was still a cage, just a monochrome one.
  // A slotted series keeps its own hue whatever is focused: picking one
  // thickens it and fades the other rivals, never the hero.
  const hue = (l: Line) => (l.slot == null ? undefined : c.rivals[l.slot])
  const stroke = (l: Line) => (l.own ? c.hero : hue(l) ?? (l.name === focus ? c.focus : c.dim))
  const faded = (l: Line) => !l.own && focus != null && l.name !== focus && l.slot != null
  const weight = (l: Line) => ends
    ? (l.own || l.name === focus ? 2.25 : 1.5)
    : (l.own ? 2.5 : l.name === focus ? 2 : 1)
  // The tooltip is the inverse surface (ink on paper, paper on ink), so its
  // swatches take the other mode's steps of the same hues.
  const tipHue = (l: Line) => (l.slot == null ? undefined : series(!t.dark).rivals[l.slot])
  const areaId = `${clipId}-area`
  const plotId = `${clipId}-plot`

  function onMove(e: React.MouseEvent) {
    const el = svgRef.current
    if (!el) return
    const r = el.getBoundingClientRect()
    const px = ((e.clientX - r.left) * W) / r.width
    const i = Math.round((px - PAD.l) / ((W - PAD.l - padR) / (n - 1)))
    setHover(Math.max(0, Math.min(n - 1, i)))
  }

  const rows = hover == null ? [] : [...lines]
    .filter((l) => l.values[hover] != null)
    .sort((a, b) => (b.values[hover] as number) - (a.values[hover] as number))
  const pts = (l: Line) => l.values.map((v, i) => (v == null ? null : ([x(i), y(v)] as const)))
  const lastAt = (l: Line) => { for (let i = l.values.length - 1; i >= 0; i--) if (l.values[i] != null) return i; return -1 }
  // No reveal on the editorial chart: content at rest, motion adds nothing.
  const open = reduce || drawn || !!ends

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
            <line
              x1={PAD.l} x2={W - padR} y1={y(v)} y2={y(v)} strokeWidth="1"
              stroke={t.border} strokeOpacity={ends ? 0.6 : 1}
            />
            <text
              x={PAD.l - 6} y={y(v) + 4} textAnchor="end" fontSize="11" fill={t.faint}
              fontFamily={ends ? tabular.fontFamily : undefined}
            >
              {tickText(v, top)}
            </text>
          </g>
        ))}
        {/* The first and last labels anchor to their own end of the plot.
            Centred on x(0) and x(n-1) they hang half their width outside the
            viewBox, which nothing showed while the chart was letterboxed and
            everything clipped the moment it filled its panel. */}
        {labels.map((l, i) => (
          shown.has(i) && (
            <text
              key={l + i}
              x={x(i)}
              y={H - 8}
              textAnchor={i === 0 ? 'start' : i === labels.length - 1 ? 'end' : 'middle'}
              fontSize="11"
              fill={t.faint}
            >
              {l}
            </text>
          )
        ))}
        {hover != null && <line x1={x(hover)} x2={x(hover)} y1={PAD.t} y2={H - PAD.b} stroke={ends ? t.border : t.borderStrong} strokeWidth="1" />}
        <defs>
          <clipPath id={clipId}>
            <rect
              x="0" y="0" height={H}
              width={open ? W : 0}
              style={open ? undefined : { transition: `width 700ms ${easeCss}` }}
            />
          </clipPath>
          <clipPath id={plotId}>
            <rect x={PAD.l} y={PAD.t} width={W - PAD.l - padR} height={H - PAD.t - PAD.b} />
          </clipPath>
          <linearGradient id={areaId} x1="0" y1="0" x2="0" y2="1">
            <stop offset="0" stopColor={c.hero} stopOpacity="0.16" />
            <stop offset="1" stopColor={c.hero} stopOpacity="0" />
          </linearGradient>
        </defs>
        {ends && own && (
          <path d={monotone(pts(own), y(0))} fill={`url(#${areaId})`} clipPath={`url(#${plotId})`} />
        )}
        <g clipPath={`url(#${clipId})`}>
          {[...lines].sort((a, b) => Number(!!a.own || a.name === focus) - Number(!!b.own || b.name === focus)).map((l) => (
            <path
              key={l.name}
              d={monotone(pts(l))}
              fill="none"
              stroke={stroke(l)}
              strokeOpacity={faded(l) ? 0.28 : 1}
              strokeWidth={weight(l)}
              strokeLinejoin="round"
              strokeLinecap="round"
            />
          ))}
        </g>
        {ends && lines.filter((l) => l.slot != null && lastAt(l) >= 0).map((l) => (
          <circle key={l.name} cx={x(lastAt(l))} cy={y(l.values[lastAt(l)] as number)} r="2.5" fill={stroke(l)} fillOpacity={faded(l) ? 0.28 : 1} />
        ))}
        {own && own.values[n - 1] != null && (
          <circle cx={x(n - 1)} cy={y(own.values[n - 1] as number)} r="4" fill={c.hero} stroke={t.card} strokeWidth={ends ? 1.5 : 2} />
        )}
        {ends && ends.place(y, H - PAD.b).map(({ l, text, at }) => (
          <text
            key={l.name} x={W - padR + LABEL_GAP} y={at} dominantBaseline="middle" fontSize={LABEL_PX}
            fontWeight={l.own ? 600 : 400} fill={stroke(l)} fillOpacity={faded(l) ? 0.28 : 1}
            // Mouse only: the hidden legend beside the chart is the keyboard
            // and screen-reader switch, so these stay out of the tab order.
            onClick={onFocus && !l.own ? () => onFocus(l.name === focus ? null : l.name) : undefined}
            style={{ cursor: onFocus && !l.own ? 'pointer' : undefined }}
          >
            {text}
          </text>
        ))}
        {hover != null && lines.map((l) => l.values[hover] == null ? null : (
          <circle
            key={l.name} cx={x(hover)} cy={y(l.values[hover] as number)} r={ends ? 3 : 3.5}
            fill={stroke(l)} fillOpacity={faded(l) ? 0.28 : 1} stroke={t.card} strokeWidth={ends ? 1.5 : 2}
          />
        ))}
      </Box>

      {hover != null && rows.length > 0 && (
        <Box sx={{
          position: 'absolute', top: 8, pointerEvents: 'none', zIndex: 3,
          left: hover / (n - 1) > 0.6 ? undefined : `calc(${(x(hover) / W) * 100}% + 14px)`,
          right: hover / (n - 1) > 0.6 ? `calc(${100 - (x(hover) / W) * 100}% + 14px)` : undefined,
          bgcolor: t.tip, color: t.tipText, borderRadius: '6px', p: 1.5, boxShadow: ends ? 'none' : shadow(t.dark), minWidth: 210,
        }}>
          <Typography sx={{ fontSize: 12, color: t.tipFaint, mb: 0.75 }}>{labels[hover]}</Typography>
          {rows.map((l) => (
            <Stack key={l.name} direction="row" sx={{ alignItems: 'center', gap: 1, height: 22 }}>
              {l.engine
                ? <EngineLogo engine={l.engine} size={13} onDark />
                : <Box sx={{ width: 10, height: l.own ? 3 : 2, borderRadius: '1px', bgcolor: l.own ? c.hero : tipHue(l) ?? t.tipFaint, flex: 'none' }} />}
              <Typography sx={{ flex: 1, fontSize: 13, color: 'inherit' }} noWrap>{l.name}</Typography>
              <Typography sx={{ fontSize: 13, fontWeight: 500, color: 'inherit', ...tabular }}>{l.values[hover]}{suffix}</Typography>
            </Stack>
          ))}
        </Box>
      )}
    </Box>
  )
}

// Gridlines at round numbers: the smallest step of 1, 2, 2.5 or 5 times a
// power of ten that covers `max` in four steps or fewer. The top tick is the
// scale's ceiling, so no line runs off the plot.
function niceTicks(max: number) {
  const safe = max > 0 ? max : 1
  const base = 10 ** Math.floor(Math.log10(safe / 4))
  const step = [1, 2, 2.5, 5, 10].map((m) => m * base).find((s) => Math.ceil(safe / s - 1e-9) <= 4) ?? 10 * base
  const count = Math.max(1, Math.ceil(safe / step - 1e-9))
  const ticks = Array.from({ length: count }, (_, i) => +((i + 1) * step).toFixed(6))
  return { ticks, top: ticks[ticks.length - 1] }
}

const tickText = (v: number, top: number) => (top < 4 ? String(+v.toFixed(2)) : String(Math.round(v)))

// Monotone cubic (Fritsch–Carlson, the monotone-x of d3): smooth, and never
// overshoots a data point, so a curve cannot invent a peak the runs did not
// have. A gap (null) breaks the line. Given `base`, each run is closed down to
// that y as an area.
function monotone(points: (readonly [number, number] | null)[], base?: number) {
  const runs: (readonly [number, number])[][] = [[]]
  for (const p of points) {
    if (p) runs[runs.length - 1].push(p)
    else if (runs[runs.length - 1].length) runs.push([])
  }
  return runs.filter((r) => r.length).map((r) => {
    const k = r.length
    const d = r.slice(1).map((p, i) => (p[1] - r[i][1]) / (p[0] - r[i][0]))
    const m = r.map((_, i) => (i === 0 ? d[0] ?? 0 : i === k - 1 ? d[k - 2] : d[i - 1] * d[i] <= 0 ? 0 : (d[i - 1] + d[i]) / 2))
    for (let i = 0; i < k - 1; i++) {
      if (d[i] === 0) { m[i] = 0; m[i + 1] = 0; continue }
      const a = m[i] / d[i], b = m[i + 1] / d[i], s = a * a + b * b
      if (s > 9) { const tau = 3 / Math.sqrt(s); m[i] = tau * a * d[i]; m[i + 1] = tau * b * d[i] }
    }
    let path = `M${r[0][0].toFixed(1)},${r[0][1].toFixed(1)}`
    for (let i = 0; i < k - 1; i++) {
      const h = (r[i + 1][0] - r[i][0]) / 3
      path += `C${(r[i][0] + h).toFixed(1)},${(r[i][1] + m[i] * h).toFixed(1)} ${(r[i + 1][0] - h).toFixed(1)},${(r[i + 1][1] - m[i + 1] * h).toFixed(1)} ${r[i + 1][0].toFixed(1)},${r[i + 1][1].toFixed(1)}`
    }
    if (base != null) path += `L${r[k - 1][0].toFixed(1)},${base.toFixed(1)}L${r[0][0].toFixed(1)},${base.toFixed(1)}Z`
    return path
  }).join(' ')
}

const LABEL_PX = 11
const LABEL_GAP = 6

// End labels for a chart of slotted series: the width they need, measured in
// the chart's own font, and where each sits. Names longer than a third of the
// chart are cut with an ellipsis so a phone keeps most of its plot.
function useEndLabels(lines: Line[], W: number, svgRef: React.RefObject<SVGSVGElement | null>, suffix: string) {
  // The webfont can land after first paint; measure again when it does.
  const [fonts, setFonts] = useState(0)
  useEffect(() => { document.fonts?.ready.then(() => setFonts((n) => n + 1)) }, [])
  return useMemo(() => {
    const labelled = lines.filter((l) => l.own || l.slot != null)
    if (!lines.some((l) => l.slot != null) || !svgRef.current) return null
    const ctx = document.createElement('canvas').getContext('2d')
    if (!ctx) return null
    const family = getComputedStyle(svgRef.current).fontFamily
    const cap = W / 3
    const last = (l: Line) => [...l.values].reverse().find((v) => v != null)
    // "Name 29%": the name gives way to the ellipsis, the value never does.
    // The hero's label is semibold, so it is measured semibold.
    const fit = (l: Line) => {
      ctx.font = `${l.own ? 600 : 400} ${LABEL_PX}px ${family}`
      const v = last(l)
      const tail = v == null ? '' : ` ${Math.round(v)}${suffix}`
      let s = l.name
      while (s.length > 1 && ctx.measureText(s + tail).width > cap) s = s.slice(0, -2) + '…'
      return { text: s + tail, width: ctx.measureText(s + tail).width }
    }
    const fitted = new Map(labelled.map((l) => [l.name, fit(l)]))
    const texts = new Map([...fitted].map(([k, v]) => [k, v.text]))
    const width = Math.ceil(Math.max(...[...fitted.values()].map((f) => f.width)))
    // Each label at its line's last value, then pushed apart top to bottom by
    // one label height and lifted back inside the plot if the push overran.
    const place = (y: (v: number) => number, bottom: number) => {
      const out = labelled.flatMap((l) => {
        const last = [...l.values].reverse().find((v) => v != null)
        return last == null ? [] : [{ l, text: texts.get(l.name) as string, at: y(last) }]
      }).sort((a, b) => a.at - b.at)
      const lh = LABEL_PX + 2
      out.forEach((p, i) => { if (i && p.at - out[i - 1].at < lh) p.at = out[i - 1].at + lh })
      const over = out.length ? out[out.length - 1].at - bottom : 0
      if (over > 0) out.forEach((p) => { p.at -= over })
      return out
    }
    return { width, place }
  }, [lines, W, fonts, suffix])
}

// The legend is the control, not a key: Dub's analytics panel makes the metric
// strip itself the switch, so only the series you asked for is ever drawn
// loud. Clicking an entry focuses that line and clicking it again lets go.
// Real buttons, so it works from the keyboard and announces its state.
export function Legend({ lines, focus, onFocus }: {
  lines: Line[]
  focus?: string | null
  onFocus?: (name: string | null) => void
}) {
  const t = useTokens()
  const c = series(t.dark)
  return (
    <Stack direction="row" component="ul" sx={{ gap: 0.5, flexWrap: 'wrap', mt: 1.25, p: 0, listStyle: 'none' }}>
      {lines.map((l) => {
        const on = l.name === focus
        const swatch = l.own ? c.hero : l.slot != null ? c.rivals[l.slot] : on ? c.focus : c.context
        return (
          <Box component="li" key={l.name} sx={{ display: 'flex' }}>
            <Box
              component={onFocus && !l.own ? 'button' : 'div'}
              type={onFocus && !l.own ? 'button' : undefined}
              aria-pressed={onFocus && !l.own ? on : undefined}
              onClick={onFocus && !l.own ? () => onFocus(on ? null : l.name) : undefined}
              sx={{
                display: 'inline-flex', alignItems: 'center', gap: 0.75, height: 26, px: 1, borderRadius: '4px',
                // Picked is the fill, not a rule that appears out of nothing:
                // this used to grow a 1px divider the unpicked legend rows did
                // not have. The transparent border stays as geometry so
                // picking a series does not reflow the legend.
                border: 1, borderColor: 'transparent',
                bgcolor: on ? t.sunken : 'transparent',
                color: on || l.own ? 'text.primary' : 'text.secondary',
                font: 'inherit', fontSize: 12, cursor: onFocus && !l.own ? 'pointer' : 'default',
                whiteSpace: 'nowrap', transition: 'background 150ms, color 150ms',
                '&:hover': onFocus && !l.own ? { color: 'text.primary', bgcolor: t.sunken } : undefined,
              }}
            >
              {/* The mark is the identity; the swatch only stands in when
                  there is no mark (Overall, and the brand series). */}
              {l.engine
                ? <EngineLogo engine={l.engine} size={13} />
                : <Box component="span" sx={{ width: 10, height: l.own ? 3 : 2, borderRadius: '1px', bgcolor: swatch, flex: 'none' }} />}
              {l.name}
            </Box>
          </Box>
        )
      })}
    </Stack>
  )
}

// A donut needs no library either: five arcs on one circle with a 2px surface
// gap between segments. The slices are ordered by share, so their colour is
// the sand ramp stepped by that rank — one hue, and position in it is itself
// the datum. Yours takes the teal, wherever it lands.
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
      <text x="60" y="57" textAnchor="middle" fontSize="20" fontWeight="500" letterSpacing="-0.02em" fill="currentColor">{centre}</text>
      <text x="60" y="72" textAnchor="middle" fontSize="10" fill="currentColor" opacity="0.6">{note}</text>
    </Box>
  )
}

export function BrandLegendRow({ name, own, value }: { name: string; own?: boolean; value: string }) {
  return (
    <Stack direction="row" sx={{ alignItems: 'center', gap: 1, justifyContent: 'space-between' }}>
      <Stack direction="row" sx={{ alignItems: 'center', gap: 1, minWidth: 0 }}>
        <BrandMark name={name} own={own} size={16} />
        <Typography variant="body2" noWrap>{name}</Typography>
      </Stack>
      <Typography variant="body2" sx={{ fontWeight: 500, ...tabular }}>{value}</Typography>
    </Stack>
  )
}

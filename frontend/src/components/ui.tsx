import { useState, type ReactNode } from 'react'
import { Box, Button, Link, Paper, Stack, Typography } from '@mui/material'
import ContentCopyRoundedIcon from '@mui/icons-material/ContentCopyRounded'
import ArrowUpwardRoundedIcon from '@mui/icons-material/ArrowUpwardRounded'
import ArrowDownwardRoundedIcon from '@mui/icons-material/ArrowDownwardRounded'
import KeyboardArrowUpRoundedIcon from '@mui/icons-material/KeyboardArrowUpRounded'
import KeyboardArrowDownRoundedIcon from '@mui/icons-material/KeyboardArrowDownRounded'
import NorthEastRoundedIcon from '@mui/icons-material/NorthEastRounded'
import { mono, seriesColor, useTokens, type Tone } from '../theme'
import { pagePath, safeURL } from '../api'

// General Sans has no `tnum` feature, so `tabular-nums` alone does nothing on
// it and every column of numbers came out ragged. Numbers that line up with
// other numbers are set in the mono face, which is monospaced by design.
export const tabular = { fontFamily: mono, fontVariantNumeric: 'tabular-nums' } as const

// How long ago, in the coarsest unit that still reads: nothing here is worth a
// second's precision.
export const ago = (s: string | null | undefined) => {
  if (!s) return ''
  const m = Math.round((Date.now() - new Date(s).getTime()) / 60000)
  return m < 60 ? `${m} min` : m < 1440 ? `${Math.round(m / 60)} h` : `${Math.round(m / 1440)} d`
}

// The one way anything paste-ready leaves the app: the clipboard, never a
// download and never a push to the customer's site.
export function CopyButton({ text, label = 'Copy' }: { text: string; label?: string }) {
  const [ok, setOk] = useState(false)
  return (
    <Button size="small" variant="outlined" startIcon={<ContentCopyRoundedIcon />} onClick={() => {
      navigator.clipboard.writeText(text).then(() => {
        setOk(true)
        setTimeout(() => setOk(false), 1500)
      })
    }}>
      {ok ? 'Copied' : label}
    </Button>
  )
}

// The host is what a customer recognises, the path is where the work happens.
// A cited URL comes out of an engine answer, so it is only ever linked when it
// is a well-formed http(s) URL, and never followed.
export function PageLink({ url, host }: { url: string; host: string }) {
  const href = safeURL(url)
  const path = pagePath(url)
  const inner = (
    <>
      <Box component="span" sx={{ fontWeight: 600 }}>{host}</Box>
      {path !== 'home page' && <Box component="span" sx={{ color: 'text.secondary' }}>{path}</Box>}
    </>
  )
  return href
    ? <Link href={href} target="_blank" rel="noopener noreferrer nofollow" sx={{ minWidth: 0, wordBreak: 'break-all' }}>{inner}</Link>
    : <Typography component="span" sx={{ minWidth: 0, wordBreak: 'break-all' }}>{inner}</Typography>
}

export function Card({ children, sx, ...rest }: React.ComponentProps<typeof Paper>) {
  return <Paper {...rest} sx={{ p: 2, minWidth: 0, ...sx }}>{children}</Paper>
}

export function CardHead({ title, sub, action, tabs }: { title?: ReactNode; sub?: string; action?: ReactNode; tabs?: ReactNode }) {
  return (
    <Stack direction="row" sx={{ alignItems: 'flex-start', justifyContent: 'space-between', gap: 1.5, mb: 1.5, flexWrap: 'wrap' }}>
      {tabs ?? (
        <Box sx={{ minWidth: 0 }}>
          <Typography variant="h4" component="h2" sx={{ minWidth: 0 }}>{title}</Typography>
          {sub && <Typography variant="body2" color="text.secondary" sx={{ mt: 0.25 }}>{sub}</Typography>}
        </Box>
      )}
      {action}
    </Stack>
  )
}

export function SectionHeader({ title, lead, action }: { title: string; lead?: string; action?: ReactNode }) {
  return (
    <Stack direction="row" sx={{ alignItems: 'flex-start', justifyContent: 'space-between', gap: 2, mb: lead ? 2.5 : 2 }}>
      <Box sx={{ minWidth: 0 }}>
        <Typography variant="h2" component="h2">{title}</Typography>
        {lead && <Typography color="text.secondary" sx={{ mt: 0.75, maxWidth: '70ch' }}>{lead}</Typography>}
      </Box>
      {action}
    </Stack>
  )
}

export function Eyebrow({ children }: { children: ReactNode }) {
  return <Typography variant="overline" component="p" color="text.secondary">{children}</Typography>
}

// Tag is the only coloured fill in the interface: source type, fix category,
// verdict band, state. Never a border, never a call to action.
export function Tag({ tone = 'grey', children }: { tone?: Tone; children: ReactNode }) {
  const t = useTokens()
  const [bg, fg] = t.tag[tone]
  return (
    <Box component="span" sx={{
      display: 'inline-flex', alignItems: 'center', height: 22, px: 1, borderRadius: '2px',
      bgcolor: bg, color: fg, fontSize: 12, fontWeight: 500, lineHeight: 1, whiteSpace: 'nowrap',
    }}>
      {children}
    </Box>
  )
}

// Delta and the pass/fail states are the only places green and red appear.
export function Delta({ value, suffix = '', size = 12 }: { value: number | null | undefined; suffix?: string; size?: number }) {
  if (value == null || value === 0) {
    return <Box component="span" sx={{ fontSize: size, color: 'text.disabled', ...tabular }}>–</Box>
  }
  const up = value > 0
  const Icon = up ? ArrowUpwardRoundedIcon : ArrowDownwardRoundedIcon
  return (
    <Box component="span" sx={{
      fontSize: size, fontWeight: 500, color: up ? 'success.main' : 'error.main',
      display: 'inline-flex', alignItems: 'center', gap: 0.25, whiteSpace: 'nowrap', ...tabular,
    }}>
      <Icon sx={{ fontSize: size - 1 }} />{Math.abs(value)}{suffix}
    </Box>
  )
}

// MetricCell is the one way a number appears in a table. `kind` picks the
// affordance: a series dot for a score, a hash for a position, a colour bar for
// sentiment, nothing for a plain count.
export function MetricCell({ value, delta, deltaSuffix, kind = 'plain', color, tone }: {
  value: ReactNode
  delta?: number | null
  deltaSuffix?: string
  kind?: 'plain' | 'dot' | 'position' | 'bar'
  color?: string
  tone?: string
}) {
  return (
    <Stack direction="row" component="span" sx={{ alignItems: 'center', gap: 1, whiteSpace: 'nowrap', ...tabular }}>
      {kind === 'dot' && color && <Box component="span" sx={{ width: 6, height: 6, borderRadius: '50%', bgcolor: color, flex: 'none' }} />}
      {kind === 'bar' && color && <Box component="span" sx={{ width: 2, height: 12, borderRadius: 0.5, bgcolor: color, flex: 'none' }} />}
      <Box component="span" sx={{ color: tone }}>
        {kind === 'position' && <Box component="span" sx={{ color: 'text.disabled', mr: 0.25 }}>#</Box>}
        {value}
      </Box>
      {delta !== undefined && <Delta value={delta} suffix={deltaSuffix} />}
    </Stack>
  )
}

// Rank within the tracked set says more than a raw score: "3rd of 6" is the
// thing a customer repeats to their boss.
export function RankBadge({ label, rank, of, up }: { label: string; rank: number; of: number; up?: boolean | null }) {
  const Icon = up ? KeyboardArrowUpRoundedIcon : KeyboardArrowDownRoundedIcon
  return (
    <Stack direction="row" component="span" sx={{ alignItems: 'center', gap: 0.75, fontSize: 13, whiteSpace: 'nowrap' }}>
      <Box component="span" sx={{ color: 'text.secondary' }}>{label}</Box>
      <Box component="span" sx={{ fontWeight: 600, ...tabular }}>{rank}/{of}</Box>
      {up != null && <Icon sx={{ fontSize: 14, color: up ? 'success.main' : 'error.main' }} />}
    </Stack>
  )
}

export function Stat({ label, value, delta, deltaSuffix, tone }: {
  label: string; value: ReactNode; delta?: number | null; deltaSuffix?: string; tone?: string
}) {
  return (
    <Box sx={{ minWidth: 0 }}>
      <Typography variant="body2" color="text.secondary" noWrap>{label}</Typography>
      <Stack direction="row" sx={{ alignItems: 'baseline', gap: 1, mt: 0.25 }}>
        <Typography sx={{ fontSize: 24, fontWeight: 600, letterSpacing: '-0.02em', lineHeight: 1.1, color: tone ?? 'text.primary', ...tabular }}>
          {value}
        </Typography>
        {delta !== undefined && <Delta value={delta} suffix={deltaSuffix} />}
      </Stack>
    </Box>
  )
}

// Stats sit in a row divided by hairlines, not in boxes: they are one reading,
// not four cards.
export function StatRow({ children }: { children: ReactNode }) {
  return (
    <Box sx={{
      display: 'grid', gridTemplateColumns: { xs: '1fr 1fr', md: 'repeat(4, minmax(0, 1fr))' }, rowGap: 2.5,
      '& > *': { px: { xs: 0, md: 2.5 }, borderLeft: { md: 1 }, borderColor: { md: 'divider' } },
      '& > *:first-of-type': { pl: 0, borderLeft: 0 },
      '& > *:nth-of-type(3)': { pl: { xs: 0, md: 2.5 }, borderLeft: { xs: 0, md: 1 } },
    }}>
      {children}
    </Box>
  )
}

// BrandMark is a monogram, not a favicon. Real logos would mean sending every
// competitor domain a customer tracks to a third-party icon service on page
// load; a monogram leaks nothing and needs no CSP exception.
export function BrandMark({ name, size = 20, index }: { name: string; size?: number; index?: number }) {
  const { dark } = useTokens()
  const slot = index ?? hash(name)
  const letters = initials(name)
  return (
    <Box aria-hidden sx={{
      width: size, height: size, flex: 'none', borderRadius: '6px',
      display: 'grid', placeItems: 'center',
      bgcolor: seriesColor(dark, slot), color: '#fff',
      fontSize: size * 0.46, fontWeight: 600, letterSpacing: '-0.02em', lineHeight: 1,
    }}>
      {letters}
    </Box>
  )
}

function initials(name: string): string {
  const clean = name.trim().replace(/^www\./, '')
  const host = clean.split('.')[0] ?? clean
  const words = clean.includes('.') ? [host] : clean.split(/\s+/).slice(0, 2)
  const out = words.map((w) => w[0]).join('').toUpperCase()
  return out || '?'
}

function hash(s: string): number {
  let h = 0
  for (let i = 0; i < s.length; i++) h = (h * 31 + s.charCodeAt(i)) | 0
  return Math.abs(h)
}

export function BrandRow({ name, index, bold, size, suffix }: { name: string; index?: number; bold?: boolean; size?: number; suffix?: ReactNode }) {
  return (
    <Stack direction="row" sx={{ alignItems: 'center', gap: 1, minWidth: 0 }}>
      <BrandMark name={name} index={index} size={size} />
      <Typography noWrap sx={{ fontWeight: bold ? 600 : 'inherit', fontSize: 'inherit' }}>{name}</Typography>
      {suffix}
    </Stack>
  )
}

export function FilterChip({ icon, children, selected, onClick }: {
  icon?: ReactNode; children: ReactNode; selected?: boolean; onClick?: () => void
}) {
  const t = useTokens()
  return (
    <Box
      component={onClick ? 'button' : 'div'}
      type={onClick ? 'button' : undefined}
      onClick={onClick}
      sx={{
        display: 'inline-flex', alignItems: 'center', gap: 0.75, height: 32, px: 1.25, borderRadius: '6px',
        border: 1, borderColor: selected ? t.borderStrong : 'divider',
        bgcolor: selected ? t.sunken : 'background.paper',
        color: 'text.primary', font: 'inherit', fontSize: 13, fontWeight: 500, whiteSpace: 'nowrap',
        cursor: onClick ? 'pointer' : 'default',
        '&:hover': onClick ? { borderColor: t.borderStrong } : undefined,
      }}
    >
      {icon}
      {children}
    </Box>
  )
}

// A segmented control, not MUI Tabs: the selected option is the field colour
// on a wash track, which is what keeps the chart panel quiet.
export function MetricTabs<T extends string>({ value, onChange, options, size = 'md' }: {
  value: T
  onChange: (v: T) => void
  options: { value: T; label?: string; icon?: ReactNode; title?: string }[]
  size?: 'sm' | 'md'
}) {
  const t = useTokens()
  return (
    <Box sx={{ display: 'inline-flex', bgcolor: t.sunken, borderRadius: '6px', p: '3px', gap: '2px', maxWidth: '100%', overflowX: 'auto' }}>
      {options.map((o) => {
        const on = o.value === value
        return (
          <Box
            key={o.value}
            component="button"
            type="button"
            title={o.title}
            aria-label={o.title ?? o.label}
            aria-pressed={on}
            onClick={() => onChange(o.value)}
            sx={{
              display: 'inline-flex', alignItems: 'center', gap: 0.75,
              height: size === 'sm' ? 24 : 28, px: o.label ? 1.5 : 1, borderRadius: '4px',
              border: 1, borderColor: on ? 'divider' : 'transparent',
              bgcolor: on ? 'background.paper' : 'transparent',
              color: on ? 'text.primary' : 'text.secondary',
              font: 'inherit', fontSize: 13, fontWeight: 500, cursor: 'pointer', whiteSpace: 'nowrap',
              transition: 'background 200ms, color 200ms, border-color 200ms',
              '&:hover': { color: 'text.primary' },
            }}
          >
            {o.icon}
            {o.label}
          </Box>
        )
      })}
    </Box>
  )
}

export function IconButtonSquare({ children, onClick, label, href }: {
  children: ReactNode; onClick?: () => void; label: string; href?: string
}) {
  const t = useTokens()
  return (
    <Box
      component={href ? 'a' : 'button'}
      href={href}
      type={href ? undefined : 'button'}
      onClick={onClick}
      aria-label={label}
      title={label}
      sx={{
        width: 28, height: 28, flex: 'none', display: 'inline-grid', placeItems: 'center', borderRadius: '6px',
        border: 1, borderColor: 'divider', bgcolor: 'background.paper', color: 'text.secondary', cursor: 'pointer',
        '&:hover': { color: 'text.primary', borderColor: t.borderStrong },
        '& svg': { fontSize: 15 },
      }}
    >
      {children}
    </Box>
  )
}

export function OpenIcon() {
  return <NorthEastRoundedIcon />
}

// One sentence of plain language above the grid, and the three ranks that
// sentence is about.
export function VerdictLine({ prefix, children, ranks }: { prefix: string; children: ReactNode; ranks?: ReactNode }) {
  return (
    <Stack direction={{ xs: 'column', lg: 'row' }} sx={{
      alignItems: { lg: 'center' }, justifyContent: 'space-between', gap: 1.5, py: 1.5,
    }}>
      <Typography sx={{ minWidth: 0 }}>
        <Box component="span" sx={{ color: 'text.secondary' }}>{prefix} · </Box>
        {children}
      </Typography>
      {ranks && <Stack direction="row" sx={{ gap: 2, flexWrap: 'wrap' }}>{ranks}</Stack>}
    </Stack>
  )
}

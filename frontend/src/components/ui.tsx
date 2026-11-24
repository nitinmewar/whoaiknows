import { useEffect, useRef, useState, type ReactNode } from 'react'
import { Box, Button, Link, Paper, Stack, Typography } from '@mui/material'
import ContentCopyRoundedIcon from '@mui/icons-material/ContentCopyRounded'
import ArrowUpwardRoundedIcon from '@mui/icons-material/ArrowUpwardRounded'
import ArrowDownwardRoundedIcon from '@mui/icons-material/ArrowDownwardRounded'
import KeyboardArrowUpRoundedIcon from '@mui/icons-material/KeyboardArrowUpRounded'
import KeyboardArrowDownRoundedIcon from '@mui/icons-material/KeyboardArrowDownRounded'
import NorthEastRoundedIcon from '@mui/icons-material/NorthEastRounded'
import { mono, useTokens, type Tone } from '../theme'

// The five Tone fills, reading the same `--wk-tag-*` properties theme.ts
// writes from the object the shadcn Badge reads. Spelled out because Tailwind
// scans source text and never emits a class built at runtime.
const tagClass: Record<Tone, string> = {
  neutral: 'bg-[var(--wk-tag-neutral)] text-[var(--wk-tag-neutral-ink)]',
  you: 'bg-[var(--wk-tag-you)] text-[var(--wk-tag-you-ink)]',
  good: 'bg-[var(--wk-tag-good)] text-[var(--wk-tag-good-ink)]',
  warn: 'bg-[var(--wk-tag-warn)] text-[var(--wk-tag-warn-ink)]',
  bad: 'bg-[var(--wk-tag-bad)] text-[var(--wk-tag-bad-ink)]',
}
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
      <Box component="span" sx={{ fontWeight: 500 }}>{host}</Box>
      {path !== 'home page' && <Box component="span" sx={{ color: 'text.secondary' }}>{path}</Box>}
    </>
  )
  return href
    ? <Link href={href} target="_blank" rel="noopener noreferrer nofollow" sx={{ minWidth: 0, overflowWrap: 'anywhere' }}>{inner}</Link>
    : <Typography component="span" sx={{ minWidth: 0, overflowWrap: 'anywhere' }}>{inner}</Typography>
}

export function Card({ children, sx, ...rest }: React.ComponentProps<typeof Paper>) {
  return <Paper {...rest} sx={{ p: 2, minWidth: 0, ...sx }}>{children}</Paper>
}

// A widget head is a band with a rule under it, not a title floating above the
// content. openpanel's WidgetHead is `border-b border-border p-4` over a
// `p-4` body, so the head occupies its own padded block and the rule runs the
// full width of the card. `pad` is the padding of whatever the head sits in —
// the head bleeds back out through it, so the rule reaches both edges.
export function CardHead({ title, sub, action, tabs, pad = 2 }: { title?: ReactNode; sub?: string; action?: ReactNode; tabs?: ReactNode; pad?: number }) {
  return (
    <Stack direction="row" sx={{
      alignItems: 'flex-start', justifyContent: 'space-between', gap: 1.5, flexWrap: 'wrap',
      mx: -pad, mt: -pad, px: pad, pt: pad, pb: 1.75, mb: pad,
      borderBottom: 1, borderColor: 'divider',
    }}>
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

// Tag is the landing's name mark (`.nm`) as a component: a wash behind ink,
// 2px, never a border and never a call to action. The tone changes the ink
// only, and there are five of them — `you` and the three band steps mean
// something; everything else is `neutral`. A label is not a measurement, so
// a source type and a fix category no longer get a hue each.
export function Tag({ tone = 'neutral', children }: { tone?: Tone; children: ReactNode }) {
  // A tone that is not one of the five would read `undefined` and take the
  // page down, and a `?? 'grey'` fallback is invisible to the typechecker
  // (TS discards the right operand when the left is non-nullable), so three of
  // them survived the palette change. The component refuses to crash instead.
  const t: Tone = tone in tagClass ? tone : 'neutral'
  return (
    <span className={`inline-flex h-[22px] items-center whitespace-nowrap rounded-sm px-2 text-xs font-medium leading-none ${tagClass[t]}`}>
      {children}
    </span>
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

// MetricCell is the one way a number appears in a table: the value, and the
// move against the run before if there is one. It used to carry a `dot` in
// that brand's series colour, which was the legend key back to the chart —
// with the rainbow gone there is nothing for a dot to say, and the row
// already opens with the brand's own mark.
export function MetricCell({ value, delta, deltaSuffix, tone }: {
  value: ReactNode
  delta?: number | null
  deltaSuffix?: string
  tone?: string
}) {
  return (
    <Stack direction="row" component="span" sx={{ alignItems: 'center', gap: 1, whiteSpace: 'nowrap', justifyContent: 'flex-end', ...tabular }}>
      <Box component="span" sx={{ color: tone }}>{value}</Box>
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
      <Box component="span" sx={{ fontWeight: 500, ...tabular }}>{rank}/{of}</Box>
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
        <Typography sx={{ fontSize: 24, fontWeight: 500, letterSpacing: '-0.02em', lineHeight: 1.1, color: tone ?? 'text.primary', ...tabular }}>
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

// A page is a band at the top of the content column carrying the page's name
// and the one control that scopes it, and it stays put while the page scrolls
// under it — openpanel's `sticky-header` with the title and the range picker.
// Ours used to be three chips of identical weight, one of which repeated the
// domain that is now in the rail.
//
// The lead is NOT in the sticky part: a two-line sentence pinned to the top of
// the viewport eats the page. The band is one row; the lead scrolls away with
// the content it introduces. Both are returned as siblings so the band's
// sticky containing block is the page's own stack, not a wrapper the height of
// the header.
// The page's own header band: the page's name and the one control that scopes
// it, staying put while the page scrolls under it. On a phone it sticks under
// the 52px top bar (plus its rule); on a desktop the rail is beside it and the
// band sits at the top of the viewport. No caller has ever passed `top`.
export function PageHead({ title, lead, action }: {
  title: ReactNode; lead?: ReactNode; action?: ReactNode
}) {
  return (
    <>
      <header
        data-pagehead="1"
        // The band and its rule run the full width of the column, from the
        // rail to the window's edge, whatever the content's max width is: both
        // are drawn by pseudo-elements a window wide, clipped by the column
        // (AppLayout sets overflow-x: clip on it).
        className="sticky top-[53px] isolate z-[3] flex min-h-14 min-w-0 flex-wrap items-center justify-between gap-3 py-2 before:absolute before:inset-y-0 before:left-1/2 before:-z-10 before:w-screen before:-translate-x-1/2 before:bg-background after:absolute after:bottom-0 after:left-1/2 after:w-screen after:-translate-x-1/2 after:border-b after:border-rule md:top-0"
      >
        <h1 className="min-w-0 text-xl font-medium leading-snug tracking-[-0.005em]">{title}</h1>
        {action && <div className="flex flex-wrap items-center gap-2">{action}</div>}
      </header>
      {lead && <p className="-mt-2 max-w-[64ch] text-sm text-muted-foreground">{lead}</p>}
    </>
  )
}

// Bar-in-row: the row's background IS the proportion. No bar column, no
// borders, no zebra — the strongest shared pattern in the cross-product pass
// (Dub tints per card, visitors.now in grey), and denser than a label, a track
// and a number in three separate columns, which is what these lists were.
//
// The fill is a hard-stopped gradient rather than a child element, so it sits
// BEHIND the label instead of beside it. Your own row takes the you-wash, so
// the row that matters still reads first without a second hue anywhere.
// A ranked list is an ordered list, so that is the element it is made of.
export function BarRows({ rows, label }: {
  rows: { key: string; pct: number; own?: boolean; label: ReactNode; value: ReactNode }[]
  label: string
}) {
  const t = useTokens()
  return (
    <Box component="ol" aria-label={label} sx={{ listStyle: 'none', m: 0, p: 0, minWidth: 0 }}>
      {rows.map((r) => {
        const pct = Math.max(0, Math.min(100, Math.round(r.pct)))
        const fill = r.own ? t.youWash : t.sunken
        return (
          <Box
            key={r.key}
            component="li"
            data-barrow="1"
            sx={{
              display: 'flex', alignItems: 'center', gap: 1.5, minWidth: 0,
              minHeight: 36, px: 1, borderRadius: '2px', fontSize: 14,
              background: `linear-gradient(to right, ${fill} ${pct}%, transparent ${pct}%)`,
            }}
          >
            <Box sx={{ flex: 1, minWidth: 0 }}>{r.label}</Box>
            <Box sx={{ flex: 'none', fontWeight: 500, ...tabular }}>{r.value}</Box>
          </Box>
        )
      })}
    </Box>
  )
}

// A stat row inside a card is ONE group bled to the card's edges with
// hairlines between the cells — never a card per stat. The hairline is a
// 0.5px spread shadow rather than a border per cell, which is what keeps a
// shared edge one pixel instead of two (openpanel's billing usage grid:
// `-m-4 mb-4 grid [&>div]:shadow-[0_0_0_0.5px]`). The card it sits in needs
// `overflow: hidden`, or the bleed squares off its bottom corners.
export function InsetStats({ children, pad = 2, cols = 3, bleed = true }: {
  children: ReactNode; pad?: number; cols?: number
  // A card that already has `p: 0` puts this at its edge with no margin to
  // undo — and a negative margin there makes the grid wider than its parent,
  // which reports as inner overflow on every measurement pass even though the
  // card clips it. `pad` stays the cell padding either way.
  bleed?: boolean
}) {
  const t = useTokens()
  return (
    <Box sx={{
      display: 'grid',
      gridTemplateColumns: { xs: 'repeat(2, minmax(0, 1fr))', sm: `repeat(${cols}, minmax(0, 1fr))` },
      ...(bleed ? { mx: -pad, mb: -pad, mt: pad } : null),
      '& > *': { px: pad, py: 1.75, minWidth: 0, boxShadow: `0 0 0 0.5px ${t.border}` },
    }}>
      {children}
    </Box>
  )
}

// A real favicon, in two places and no others. In the app it is the ONE site
// the account tracks — its own, typed in by the customer. On the public
// rating it is every host and brand the page already prints, because that page
// is public: anyone with the link reads the same names, so the icon request
// announces nothing the URL did not. `BrandMark` below stays a monogram for
// every other brand INSIDE the app, where a competitors table would mean
// announcing a customer's private tracked set to an icon service on page
// load. The icon comes through /api/icon on our own origin (internal/api
// icon.go), which answers a bodiless 404 for a host with no icon. That status
// is the point: the icon service itself answers a miss with a grey placeholder
// PNG, which an <img> draws happily, so asked directly `onError` never fired
// and the lettermark never drew. Now a row is never an empty square and never
// a stranger's placeholder.
export function SiteMark({ domain, size = 22, own = true }: { domain: string; size?: number; own?: boolean }) {
  const [failed, setFailed] = useState(false)
  if (failed) return <BrandMark name={domain} own={own} size={size} />
  return (
    <img
      src={`/api/icon/${encodeURIComponent(domain.toLowerCase())}`}
      alt=""
      onError={() => setFailed(true)}
      className="flex-none rounded-sm object-contain"
      style={{ width: size, height: size }}
    />
  )
}

// BrandMark is a monogram, not a favicon. Real logos would mean sending every
// competitor domain a customer tracks to a third-party icon service on page
// load; a monogram leaks nothing and needs no CSP exception.
//
// It is the landing's `.mg` exactly: the wash behind ink for every brand, and
// `.mg.you` — teal behind paper — for yours. It used to take a hue per brand
// off a categorical ramp, which put eight unrelated colours in a table whose
// own design system has one accent.
export function BrandMark({ name, size = 20, own }: { name: string; size?: number; own?: boolean }) {
  return (
    <span
      aria-hidden
      className={`grid flex-none place-items-center rounded-sm font-medium leading-none ${own ? 'bg-you text-background' : 'bg-sunken text-ink'}`}
      style={{ width: size, height: size, fontSize: Math.round(size * 0.5) }}
    >
      {initials(name)}
    </span>
  )
}

export function initials(name: string): string {
  const clean = name.trim().replace(/^www\./, '')
  const host = clean.split('.')[0] ?? clean
  const words = clean.includes('.') ? [host] : clean.split(/\s+/).slice(0, 2)
  const out = words.map((w) => w[0]).join('').toUpperCase()
  return out || '?'
}

// `wrap` is for the one column that must never be abbreviated: the row's own
// identifier. Truncating the brand name in the brand table is the table
// failing at its only job, so the board passes `wrap` and the name breaks
// over two lines instead of becoming "Sellwo…".
//
// `mark` replaces the monogram with a real one where the page is allowed to
// show it (the public rating; see SiteMark).
export function BrandRow({ name, own, bold, size, suffix, wrap, mark }: {
  name: string; own?: boolean; bold?: boolean; size?: number; suffix?: ReactNode; wrap?: boolean; mark?: ReactNode
}) {
  return (
    <span className="flex min-w-0 items-center gap-2">
      {mark ?? <BrandMark name={name} own={own} size={size} />}
      <span className={`min-w-0 text-[length:inherit] ${bold ? 'font-medium' : ''} ${wrap ? 'whitespace-normal' : 'truncate'}`}>
        {name}
      </span>
      {suffix}
    </span>
  )
}

export function FilterChip({ icon, children, selected, onClick, title }: {
  icon?: ReactNode; children: ReactNode; selected?: boolean; onClick?: () => void; title?: string
}) {
  const cls = `inline-flex h-8 items-center gap-1.5 whitespace-nowrap rounded-md border px-2.5 text-[13px] font-medium text-ink ${
    selected ? 'border-rule-strong bg-sunken' : 'border-rule bg-card'
  } ${onClick ? 'cursor-pointer hover:border-rule-strong' : ''}`
  if (!onClick) return <div className={cls} title={title}>{icon}{children}</div>
  return <button type="button" onClick={onClick} className={cls} title={title}>{icon}{children}</button>
}

// A segmented control, not MUI Tabs: the selected option is the field colour
// on a wash track, which is what keeps the chart panel quiet.
export function MetricTabs<T extends string>({ value, onChange, options, size = 'md' }: {
  value: T
  onChange: (v: T) => void
  options: { value: T; label?: string; icon?: ReactNode; title?: string }[]
  size?: 'sm' | 'md'
}) {
  return (
    <div className="inline-flex max-w-full gap-[2px] overflow-x-auto rounded-md bg-sunken p-[3px]">
      {options.map((o) => {
        const on = o.value === value
        return (
          <button
            key={o.value}
            type="button"
            title={o.title}
            aria-label={o.title ?? o.label}
            aria-pressed={on}
            onClick={() => onChange(o.value)}
            // Selection is the fill, the way the rail marks its current link.
            // It used to also grow a 1px rule the unselected segments did not
            // have, so a border appeared out of nothing on click — which is
            // exactly what the author asked about. The transparent border
            // stays as geometry so selecting does not reflow the row by 2px;
            // it must never be given a colour.
            className={`inline-flex cursor-pointer items-center gap-1.5 whitespace-nowrap rounded-[4px] border border-transparent text-[13px] font-medium transition-colors duration-200 ${
              size === 'sm' ? 'h-6' : 'h-7'
            } ${o.label ? 'px-3' : 'px-2'} ${
              on ? 'bg-card text-ink' : 'text-muted-foreground hover:text-ink'
            }`}
          >
            {o.icon}
            {o.label}
          </button>
        )
      })}
    </div>
  )
}

export function IconButtonSquare({ children, onClick, label, href }: {
  children: ReactNode; onClick?: () => void; label: string; href?: string
}) {
  // `!` is load-bearing, not decoration. MUI's `.MuiSvgIcon-root` sets
  // `font-size: 1.5rem; width: 1em` and is UNLAYERED, and an unlayered rule
  // outranks a layered one whatever its specificity — the very property that
  // keeps Tailwind off the landing. So a plain `[&_svg]:size-*` utility loses,
  // and on the real account an MUI icon rendered 24px inside this 28px button
  // and spilled out of it. The old `sx` version won because emotion is also
  // unlayered. An important declaration beats a normal one across layers,
  // which is the only lever a utility has here.
  const cls = 'inline-grid size-7 flex-none cursor-pointer place-items-center rounded-md border border-rule bg-card text-muted-foreground hover:border-rule-strong hover:text-ink [&_svg]:size-[15px]!'
  if (href) return <a href={href} aria-label={label} title={label} className={cls}>{children}</a>
  return <button type="button" onClick={onClick} aria-label={label} title={label} className={cls}>{children}</button>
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

// ---------------------------------------------------------------------------
// The three shapes every screen is built from.
// ---------------------------------------------------------------------------

// Group is the product's ONE list shape: a section title outside the
// container, and inside it one bordered sheet whose rows are separated by
// hairlines. Never a card per row. This is Netflix's "Manage profile and
// preferences" and Polar's billing settings — the section label sits above
// the container, and a group of one row still gets a container.
//
// The rule lives on the container (`& > * + *`), so a caller adds and removes
// rows without maintaining `borderBottom: i < n - 1` by hand, which is what
// every list here was doing separately.
export function Group({ title, lead, action, children, inset = false }: {
  title?: ReactNode
  lead?: ReactNode
  action?: ReactNode
  children: ReactNode
  // Inset dividers start at the text, not the container edge, for a list
  // whose rows open with a mark. Full-bleed is the default.
  inset?: boolean
}) {
  return (
    <Box component="section" sx={{ minWidth: 0 }}>
      {(title || action) && (
        <Stack direction={{ xs: 'column', sm: 'row' }} sx={{ alignItems: { sm: 'flex-start' }, justifyContent: 'space-between', gap: { xs: 0.75, sm: 2 }, mb: 1.25 }}>
          <Box sx={{ minWidth: 0 }}>
            {title && <Typography variant="h4" component="h2">{title}</Typography>}
            {lead && <Typography variant="body2" color="text.secondary" sx={{ mt: 0.25, maxWidth: '72ch' }}>{lead}</Typography>}
          </Box>
          {action}
        </Stack>
      )}
      <Paper sx={{
        minWidth: 0, overflow: 'hidden',
        '& > * + *': { borderTop: 1, borderColor: 'divider', ...(inset && { marginLeft: '44px', paddingLeft: 0 }) },
      }}>
        {children}
      </Paper>
    </Box>
  )
}

// A row inside a Group. Height is content-driven; the trailing slot is what a
// settings row puts its value or its control in.
export function Row({ children, trailing, sx }: { children: ReactNode; trailing?: ReactNode; sx?: object }) {
  return (
    <Stack direction="row" sx={{ alignItems: 'center', gap: 1.5, px: 2, minHeight: 52, py: 1.25, minWidth: 0, ...sx }}>
      <Box sx={{ flex: 1, minWidth: 0 }}>{children}</Box>
      {trailing}
    </Stack>
  )
}

// Figure is the number a screen exists to show. Size carries the hierarchy and
// the weight does not: Mercury's Insights sets its headline at ~40px in a
// regular weight over a 13px muted label, and the ratio between the two is the
// whole design. General Sans ships 400 and 500 only, so that is the only way
// this can work anyway.
export function Figure({ label, value, unit, note, size = 56, tone }: {
  label: ReactNode; value: ReactNode; unit?: ReactNode; note?: ReactNode; size?: number; tone?: string
}) {
  return (
    <Box sx={{ minWidth: 0 }}>
      <Typography variant="overline" component="p" color="text.secondary">{label}</Typography>
      {/* the figure and its unit never break apart, and the unit never breaks
          inside itself ("of 18" is one token, not "of" over "18") */}
      <Stack direction="row" sx={{ alignItems: 'baseline', gap: 0.75, mt: 0.5, whiteSpace: 'nowrap' }}>
        <Box component="span" sx={{
          fontSize: size, fontWeight: 400, letterSpacing: '-0.035em', lineHeight: 1,
          color: tone ?? 'text.primary', ...tabular,
        }}>
          {value}
        </Box>
        {unit && <Box component="span" sx={{ fontSize: Math.max(12, Math.round(size * 0.3)), color: 'text.secondary', ...tabular }}>{unit}</Box>}
      </Stack>
      {note && <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>{note}</Typography>}
    </Box>
  )
}

// A table too wide for its column scrolls inside this, and says so. A
// scroller with no affordance is the bug: TAKES and TOGETHER were simply cut
// off the competitors board with nothing on screen admitting it.
//
// Two signals, both driven by the real scroll position: the edge the content
// continues past carries a fade, and a mono note under the table names the
// hidden columns until the reader reaches them. Mercury's transactions table
// does the first (the right-hand columns are deliberately clipped mid-word so
// the cut edge is the signpost); the note is ours, because our hidden columns
// are the point of the table rather than metadata.
export function Scroller({ children, note }: { children: ReactNode; note?: string }) {
  const t = useTokens()
  const ref = useRef<HTMLDivElement>(null)
  const [edge, setEdge] = useState({ left: false, right: false })
  useEffect(() => {
    const el = ref.current
    if (!el) return
    const read = () => setEdge({
      left: el.scrollLeft > 1,
      right: el.scrollLeft + el.clientWidth < el.scrollWidth - 1,
    })
    read()
    el.addEventListener('scroll', read, { passive: true })
    const ro = new ResizeObserver(read)
    ro.observe(el)
    return () => { el.removeEventListener('scroll', read); ro.disconnect() }
  }, [children])
  const fade = (side: 'left' | 'right') => ({
    content: '""', position: 'absolute' as const, top: 0, bottom: 0, [side]: 0, width: 32, pointerEvents: 'none' as const,
    zIndex: 2, opacity: edge[side] ? 1 : 0, transition: 'opacity 150ms',
    background: `linear-gradient(to ${side === 'left' ? 'right' : 'left'}, ${t.card}, ${t.card}00)`,
  })
  return (
    <Box sx={{ minWidth: 0 }}>
      <Box sx={{ position: 'relative', minWidth: 0, '&::before': fade('left'), '&::after': fade('right') }}>
        {/* tabIndex makes a scroll region reachable from the keyboard, which is
            the other half of the affordance (WCAG 2.1.1). */}
        <Box ref={ref} tabIndex={0} role="group" aria-label={note ?? 'Scrollable table'} sx={{ overflowX: 'auto', minWidth: 0 }}>
          {children}
        </Box>
      </Box>
      {note && edge.right && (
        <Typography variant="caption" color="text.secondary" component="p" sx={{ px: 2, py: 1, fontFamily: mono }}>
          {note}
        </Typography>
      )}
    </Box>
  )
}

// The cells that stay put while the rest of a wide table scrolls under them.
// The identifier is never the thing that scrolls away.
export const frozen = (t: { card: string; border: string }, left = 0) => ({
  position: 'sticky' as const, left, zIndex: 1, backgroundColor: t.card,
  '&::after': {
    content: '""', position: 'absolute', top: 0, bottom: 0, right: 0, width: '1px', backgroundColor: t.border,
  },
})

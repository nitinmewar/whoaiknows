import type { ReactNode } from 'react'
import { cn } from '@/lib/utils'

// The Overview's four blocks (spec/26 §4). A block is a titled question the
// page answers, in order, and the title is the question — not a noun. The rule
// above it is what separates one answer from the next; the first block has
// none because the page head already drew one.
export function Block({ title, lead, action, link, children, first }: {
  title: string
  lead?: ReactNode
  action?: ReactNode
  link?: ReactNode
  children: ReactNode
  first?: boolean
}) {
  return (
    <section className={cn('min-w-0', !first && 'border-t border-rule pt-7')}>
      <div className="mb-3 flex min-w-0 flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
        <div className="min-w-0">
          <h2 className="min-w-0 text-xl font-normal leading-tight tracking-[-0.018em]">{title}</h2>
          {lead && <p className="mt-1 max-w-[72ch] text-sm text-muted-foreground">{lead}</p>}
        </div>
        {action}
      </div>
      {children}
      {link && <div className="mt-3">{link}</div>}
    </section>
  )
}

// Everything the Overview carried that is not one of the four questions lives
// under this: kept, not deleted, and plainly labelled as the older material
// (spec/26 §4, last paragraph).
export function ArchiveDivider({ children }: { children?: ReactNode }) {
  return (
    <div className="flex min-w-0 items-center gap-3 pt-2">
      <h2 className="flex-none font-mono text-[11px] uppercase tracking-[0.06em] text-muted-foreground">
        The archive
      </h2>
      <span className="h-px min-w-0 flex-1 bg-rule" />
      {children}
    </div>
  )
}

// A panel: the system's sheet with a head band and a rule under it. Same
// anatomy as the MUI `Card` + `CardHead` the other pages use, so the two read
// as one product while the migration is half done.
export function Panel({ title, sub, action, children, className, bodyClassName, titleAs: Title = 'h3' }: {
  title?: ReactNode
  sub?: ReactNode
  action?: ReactNode
  children: ReactNode
  className?: string
  bodyClassName?: string
  // A panel inside a Block sits under that block's h2, so h3 is the level.
  // A panel that IS the section — the free result page, which has no block
  // titles above it — takes h2, or the document skips a level and a screen
  // reader's outline lies about the page.
  titleAs?: 'h2' | 'h3'
}) {
  return (
    <section className={cn('flex min-w-0 flex-col overflow-hidden rounded-md border border-rule bg-card', className)}>
      {(title || action) && (
        <header className="flex min-w-0 flex-wrap items-start justify-between gap-3 border-b border-rule px-4 py-3">
          <div className="min-w-0">
            {title && <Title className="min-w-0 text-[17px] font-medium leading-snug tracking-[-0.005em]">{title}</Title>}
            {sub && <p className="mt-0.5 text-sm text-muted-foreground">{sub}</p>}
          </div>
          {action && <div className="flex flex-none items-center gap-2">{action}</div>}
        </header>
      )}
      <div className={cn('min-w-0 flex-1', bodyClassName ?? 'p-4')}>{children}</div>
    </section>
  )
}

// Bar-in-row: the row's background IS the proportion (the strongest shared
// pattern in the cross-product pass — openpanel, Dub, visitors.now). No bar
// column, no borders, no zebra. The fill is a hard-stopped gradient rather
// than a child element, so it sits BEHIND the label instead of beside it, and
// your own row takes the you-wash so it reads first without a second hue.
// A ranked list is an ordered list, so that is the element.
//
// The 4px between rows is what makes them rows. Flush, two neighbouring fills
// of similar length fused into one grey slab and the chart read as a single
// block with a ragged right edge, not as five bars.
export function BarRows({ rows, label, className }: {
  rows: { key: string; pct: number; own?: boolean; label: ReactNode; value: ReactNode }[]
  label: string
  className?: string
}) {
  return (
    <ol aria-label={label} className={cn('flex min-w-0 flex-col gap-1', className)}>
      {rows.map((r) => {
        const pct = Math.max(0, Math.min(100, Math.round(r.pct)))
        return (
          <li
            key={r.key}
            className="flex min-h-9 min-w-0 items-center gap-3 rounded-sm px-2 text-sm"
            style={{
              background: `linear-gradient(to right, var(${r.own ? '--wk-you-wash' : '--wk-sunken'}) ${pct}%, transparent ${pct}%)`,
            }}
          >
            <div className="min-w-0 flex-1">{r.label}</div>
            <div className="flex-none font-mono tabular-nums font-medium">{r.value}</div>
          </li>
        )
      })}
    </ol>
  )
}

// The number a screen exists to show. Size carries the hierarchy, weight does
// not: General Sans ships 400 and 500, so that is the only way this can work.
export function Figure({ label, value, unit, note, size = 56, className }: {
  label: ReactNode; value: ReactNode; unit?: ReactNode; note?: ReactNode; size?: number; className?: string
}) {
  return (
    <div className={cn('min-w-0', className)}>
      <p className="font-mono text-[11px] uppercase tracking-[0.06em] text-muted-foreground">{label}</p>
      {/* the figure and its unit never break apart */}
      <div className="mt-1 flex items-baseline gap-1.5 whitespace-nowrap">
        <span
          className="font-mono tabular-nums leading-none tracking-[-0.035em]"
          style={{ fontSize: size }}
        >
          {value}
        </span>
        {unit && (
          <span className="font-mono tabular-nums text-muted-foreground" style={{ fontSize: Math.max(12, Math.round(size * 0.3)) }}>
            {unit}
          </span>
        )}
      </div>
      {note && <p className="mt-1.5 text-sm text-muted-foreground">{note}</p>}
    </div>
  )
}

// A stat group inside a panel is ONE group bled to the panel's edges with
// hairlines between the cells — never a card per stat. The hairline is a
// 0.5px spread shadow rather than a border per cell, which is what keeps a
// shared edge one pixel instead of two (openpanel's billing usage grid).
export function InsetGroup({ children, min = 200, className }: {
  children: ReactNode; min?: number; className?: string
}) {
  // auto-fit rather than a breakpoint: three cells in a two-column phone grid
  // leave a hanging empty half-cell with a hairline down one side of it, which
  // reads as a missing thing. This fits as many whole tracks as the container
  // can hold and collapses the rest, so three cells are three-up on a desktop
  // panel and stacked on a phone with nothing left over — at any cell count,
  // which is why the `cols` prop is gone.
  return (
    <div
      className={cn(
        'grid min-w-0 [&>*]:min-w-0 [&>*]:px-4 [&>*]:py-3.5 [&>*]:shadow-[0_0_0_0.5px_var(--wk-border)]',
        className
      )}
      style={{ gridTemplateColumns: `repeat(auto-fit, minmax(min(100%, ${min}px), 1fr))` }}
    >
      {children}
    </div>
  )
}

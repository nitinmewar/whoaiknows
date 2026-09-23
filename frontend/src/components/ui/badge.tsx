import * as React from "react"
import { cva, type VariantProps } from "class-variance-authority"
import { cn } from "@/lib/utils"
import { Slot } from "radix-ui"

// The landing's name mark (`.nm`) as a shadcn Badge, and the same five Tones
// the MUI `Tag` carries — the fills come from `--wk-tag-*`, which theme.ts
// writes from the identical object `Tag` reads, so the two cannot drift.
//
// Not a pill. A badge is a mark and marks take the 2px radius (DESIGN.md →
// Shapes); shadcn ships `rounded-full`, which is the one shape this system
// does not have. The tone changes the ink, never the meaning of the fill.
const badgeVariants = cva(
  "inline-flex h-[22px] w-fit shrink-0 items-center justify-center gap-1 overflow-hidden rounded-sm border border-transparent px-2 text-xs font-medium leading-none whitespace-nowrap [&>svg]:pointer-events-none [&>svg]:size-3!",
  {
    variants: {
      tone: {
        neutral: "bg-[var(--wk-tag-neutral)] text-[var(--wk-tag-neutral-ink)]",
        you: "bg-[var(--wk-tag-you)] text-[var(--wk-tag-you-ink)]",
        good: "bg-[var(--wk-tag-good)] text-[var(--wk-tag-good-ink)]",
        warn: "bg-[var(--wk-tag-warn)] text-[var(--wk-tag-warn-ink)]",
        bad: "bg-[var(--wk-tag-bad)] text-[var(--wk-tag-bad-ink)]",
        // The one bordered variant: a chip that is a control, not a label.
        outline: "border-rule bg-card text-ink",
      },
    },
    defaultVariants: { tone: "neutral" },
  }
)

function Badge({
  className,
  tone = "neutral",
  asChild = false,
  ...props
}: React.ComponentProps<"span"> & VariantProps<typeof badgeVariants> & { asChild?: boolean }) {
  const Comp = asChild ? Slot.Root : "span"
  return <Comp data-slot="badge" className={cn(badgeVariants({ tone }), className)} {...props} />
}

export { Badge, badgeVariants }

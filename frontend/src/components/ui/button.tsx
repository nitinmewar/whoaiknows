import * as React from "react"
import { cva, type VariantProps } from "class-variance-authority"
import { cn } from "@/lib/utils"
import { Slot } from "radix-ui"

// shadcn's Button, retuned to the system this product already shipped
// (theme.ts → MuiButton, DESIGN.md → Shapes). What changed and why:
//   · heights are 40 / 32 / 52, the system's own control heights, not 36/32/40
//   · radius 6px everywhere a hand touches; `rounded-md` is 6px here
//   · no shadow, in either mode: depth is a rule and an ink step
//   · `outline` is the line button — paper ground, ink border, wash on hover.
//     The border does NOT change colour on hover; the ground does.
//   · the focus ring is gone. CssBaseline already draws one `:focus-visible`
//     treatment for the whole product (2px ink, offset 3) and it is unlayered,
//     so it wins anyway — keeping shadcn's would have drawn two rings.
//   · font-medium is the ceiling: General Sans ships 400 and 500 only.
const buttonVariants = cva(
  "inline-flex shrink-0 items-center justify-center gap-2 rounded-md text-sm font-medium whitespace-nowrap outline-none transition-[background-color,border-color,transform] duration-150 ease-wk active:scale-[0.97] disabled:pointer-events-none disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4!",
  {
    variants: {
      variant: {
        default: "bg-primary text-primary-foreground hover:bg-primary/90",
        destructive: "bg-destructive text-primary-foreground hover:bg-destructive/90",
        outline:
          "border border-ink bg-transparent text-ink hover:bg-sunken disabled:border-rule disabled:text-faint",
        secondary: "bg-secondary text-secondary-foreground hover:bg-secondary/80",
        ghost: "text-muted-foreground hover:bg-sunken hover:text-ink",
        link: "text-ink underline underline-offset-[0.2em] decoration-rule hover:decoration-current",
      },
      size: {
        default: "h-10 px-4",
        sm: "h-8 px-3 text-[13px]",
        lg: "h-[52px] px-6 text-base",
        icon: "size-8",
        "icon-sm": "size-7",
      },
    },
    defaultVariants: { variant: "default", size: "default" },
  }
)

function Button({
  className,
  variant = "default",
  size = "default",
  asChild = false,
  ...props
}: React.ComponentProps<"button"> & VariantProps<typeof buttonVariants> & { asChild?: boolean }) {
  const Comp = asChild ? Slot.Root : "button"
  return (
    <Comp
      data-slot="button"
      className={cn(buttonVariants({ variant, size, className }))}
      {...props}
    />
  )
}

export { Button, buttonVariants }

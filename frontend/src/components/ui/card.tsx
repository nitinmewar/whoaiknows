import * as React from "react"
import { cn } from "@/lib/utils"

// The system's sheet: the field colour one step off the paper, a 1px hairline,
// 6px, and NO shadow in either mode (DESIGN.md → Elevation & Depth — depth is
// a rule and an ink step). shadcn ships `rounded-xl shadow-sm py-6 gap-6`;
// all four are wrong here, and the padding rhythm is 16px, not 24.
function Card({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="card"
      className={cn(
        "flex min-w-0 flex-col rounded-md border border-rule bg-card text-card-foreground",
        className
      )}
      {...props}
    />
  )
}

// A head is a band with a rule under it, not a title floating above the
// content — openpanel's WidgetHead is `border-b border-border p-4` over a
// `p-4` body, so the rule runs the card's full width. That is what this is.
function CardHeader({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="card-header"
      className={cn(
        "flex min-w-0 flex-wrap items-start justify-between gap-3 border-b border-rule px-4 py-3",
        className
      )}
      {...props}
    />
  )
}

function CardTitle({ className, ...props }: React.ComponentProps<"h2">) {
  return (
    <h2
      data-slot="card-title"
      className={cn("min-w-0 text-[17px] font-medium leading-snug tracking-[-0.005em]", className)}
      {...props}
    />
  )
}

function CardDescription({ className, ...props }: React.ComponentProps<"p">) {
  return (
    <p
      data-slot="card-description"
      className={cn("mt-0.5 text-sm text-muted-foreground", className)}
      {...props}
    />
  )
}

function CardAction({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="card-action"
      className={cn("flex flex-none items-center gap-2", className)}
      {...props}
    />
  )
}

function CardContent({ className, ...props }: React.ComponentProps<"div">) {
  return <div data-slot="card-content" className={cn("min-w-0 p-4", className)} {...props} />
}

function CardFooter({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="card-footer"
      className={cn("flex min-w-0 items-center gap-2 border-t border-rule px-4 py-3", className)}
      {...props}
    />
  )
}

export { Card, CardHeader, CardFooter, CardTitle, CardAction, CardDescription, CardContent }

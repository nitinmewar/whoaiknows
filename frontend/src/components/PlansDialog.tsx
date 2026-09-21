import { Link as RouterLink } from 'react-router-dom'
import { Button } from '@/components/ui/button'
import { Dialog, DialogClose, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { PLANS, amount, period } from '../plan'

// The public page's paywall. It is a dialog over the rating, not a page after
// it: the CTA used to navigate to /r/:slug/full, which answered 402 and drew a
// card offering one plan at its highest price, with the rating a Back button
// away. Here the reader keeps their place, sees that three plans are sold, and
// the one action goes to the landing's pricing table — the only surface that
// explains what each tier carries and the one whose buttons already carry the
// pick through sign-up (`/signup?plan=`, plan.ts `rememberPlan`). Nothing is
// sold from inside the dialog, so closing it costs nothing.
export function PlansDialog({ open, onOpenChange, domain }: {
  open: boolean; onOpenChange: (open: boolean) => void; domain: string
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Tracking {domain} needs a plan</DialogTitle>
          <DialogDescription>
            This rating stays free and public. A plan asks your buyers&rsquo; questions again every
            Monday and opens the full report: every answer, every fix with the text to paste.
          </DialogDescription>
        </DialogHeader>
        <ul className="min-w-0 divide-y divide-rule rounded-md border border-rule text-sm">
          {PLANS.map((p) => (
            <li key={p.key} className="flex min-w-0 items-baseline justify-between gap-3 px-3 py-2.5">
              <span className="min-w-0">
                <span className="font-medium">{p.name}</span>
                <span className="text-muted-foreground"> · {p.queries} questions, {p.rivals} rivals</span>
              </span>
              <span className="flex-none whitespace-nowrap">
                <span className="font-mono tabular-nums">{amount(p.price)}</span>
                <span className="text-muted-foreground"> {period(p)}</span>
              </span>
            </li>
          ))}
        </ul>
        <DialogFooter>
          <DialogClose asChild><Button variant="outline">Not now</Button></DialogClose>
          <Button asChild><RouterLink to="/#pricing">Compare plans</RouterLink></Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

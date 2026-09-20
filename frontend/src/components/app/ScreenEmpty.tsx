import { LockIcon } from 'lucide-react'
import { Link as RouterLink } from 'react-router-dom'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import { PageHead } from '../ui'
import { CHOOSE_PLAN, lockedScreen, type LockedScreen } from '../../plan'

// The screen an account that has never paid sees, on the screen it asked
// for. It replaced a single billing card that stood in front of fourteen
// routes alike; the author's note was that a new signup meets the same wall
// everywhere and never sees what it bought.
//
// The shape of it is openpanel's route-level empty state and its paywall
// rule, in one: the screen's own title and chrome, one sentence about what
// belongs here, one action that performs the unblocking thing — and a
// schematic where the content goes.
//
// The schematic is bars and blocks. It is never real data at reduced
// fidelity and it is never blurred: a blur reads as a dark pattern, invites
// the inspector, and there is nothing behind this one to find — every read
// these screens make is 402 on the server, for an account with no runs and
// so no data of its own. It is not a zeroed layout either. A dashboard full
// of 0% is a lie about a measurement that never ran.
const shapes: Record<LockedScreen['shape'], string[]> = {
  // Widths in percent, per bar. Uneven on purpose: an even stack reads as a
  // loading skeleton that is about to resolve, and this one never will.
  rows: ['72%', '54%', '81%', '46%', '63%'],
  bars: ['88%', '61%', '47%', '33%', '22%'],
  board: ['64%', '52%', '38%'],
  page: ['76%', '58%'],
}

export default function ScreenEmpty({ path }: { path: string }) {
  const screen = lockedScreen(path)
  const bars = shapes[screen.shape]
  return (
    <>
      <PageHead title={screen.title} />
      {/* Labelled by the lock line rather than by a heading of its own: the
          screen's name is already the h1 above, and printing it twice was
          the first thing the 390px capture showed. */}
      <section className="mt-4 overflow-hidden rounded-xl border border-rule bg-card" aria-labelledby="locked-lede">
        {/* The schematic. aria-hidden and presentational: it carries no
            information, and a screen reader reading five empty bars is
            noise in front of the sentence that matters. */}
        <div
          aria-hidden="true"
          className={cn(
            'flex flex-col gap-3 border-b border-rule bg-sunken p-5 md:p-6',
            screen.shape === 'board' && 'md:flex-row md:items-end md:gap-4',
          )}
        >
          {bars.map((w, i) => (
            <div
              key={i}
              className={cn(
                'rounded-md bg-rule/70',
                screen.shape === 'board' ? 'h-16 w-full md:h-24' : 'h-3.5',
                screen.shape === 'page' && i === 0 && 'h-16',
              )}
              style={screen.shape === 'board' ? undefined : { width: w }}
            />
          ))}
        </div>
        <div className="p-5 md:p-6">
          <p id="locked-lede" className="m-0 flex items-center gap-1.5 text-sm font-medium text-ink">
            <LockIcon className="size-3.5" aria-hidden="true" />
            Starts with a plan
          </p>
          <p className="mb-0 mt-2 max-w-[60ch] text-sm text-muted-foreground">{screen.line}</p>
          <Button asChild className="mt-5 w-fit">
            <RouterLink to={CHOOSE_PLAN.to}>{CHOOSE_PLAN.label}</RouterLink>
          </Button>
        </div>
      </section>
    </>
  )
}

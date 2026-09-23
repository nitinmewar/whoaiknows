import type { ReactNode } from 'react'

// One busy affordance for every control in the app that waits on the network.
//
// There were eleven of them and every one rolled its own: most swapped the
// label for a verb ("Saving", "Opening", "Starting"), two of those also set
// `disabled`, exactly one set `aria-busy`, and none showed a spinner. A
// control that is working and says nothing to a screen reader is the thing
// this fixes.
//
// It is a props helper rather than a component or a Button prop because the
// app ships two button libraries by decision (CLAUDE.md): MUI on the settings
// and billing pages, shadcn in the layout and the fix cards. Both take
// `disabled`, `aria-busy` and children, so one spread works on both, and
// there is nothing to remember beyond calling it.
//
//   <Button {...busyAction(busy, 'Saving', 'Save changes')} onClick={submit} />
//
// A control with its own reason to be disabled overrides it after the spread,
// which reads as what it is:
//
//   <Button {...busyAction(busy, 'Saving', 'Save')} disabled={!dirty || busy} />
//
// The verb stays. A spinner replacing the word is a control that has stopped
// saying what it is doing, and the standing rule here is plain English on
// actions — so the spinner goes beside "Saving", never instead of it.
//
// This is for ACTIONS only. Content that is loading gets a skeleton after
// 300ms and never a spinner (references/ux.md), which is why the locked
// screens draw bars and this draws a ring.
export function busyAction(busy: boolean, verb: string, label: ReactNode) {
  return {
    disabled: busy,
    'aria-busy': busy,
    children: busy ? (
      <>
        <BusyRing />
        {verb}
      </>
    ) : (
      label
    ),
  }
}

// The ring. `border-current` so it takes the button's own text colour and
// works on a filled button and an outlined one without either knowing.
//
// Under prefers-reduced-motion it stops turning and stays a ring: the state
// is carried by the verb, `disabled` and `aria-busy`, so a frame that never
// lands costs nothing. Nothing here is ever the only thing saying "busy" —
// the same rule as the rest of the product, where content is readable at rest
// and motion is additive.
// Exported so a status line that is not a button (Billing's post-checkout
// wait) can carry the same ring rather than growing its own.
export function BusyRing() {
  return (
    <span
      aria-hidden="true"
      className="mr-2 inline-block size-3.5 shrink-0 animate-spin rounded-full border-2 border-current border-t-transparent align-[-2px] motion-reduce:animate-none"
    />
  )
}

import { useEffect } from 'react'
import type { ReactNode } from 'react'

// A route with nothing on it: the shape openpanel's full-page empty state
// uses, and the one the atelier reference asks every screen to design.
//
// A thin icon in a soft circle, a headline naming what is missing, one line,
// and ONE action that performs the unblocking thing. Never a wall of links,
// and never a real layout rendered with zeros — the study names both as
// anti-patterns, and a page of 0% is a lie about a measurement that never ran.
//
// Shared by the two not-found screens and by the account-load failure. What
// it does NOT share is a word of copy or a destination: a stranger who
// mistyped a public URL and a signed-in customer inside the rail want
// different things, and each caller says its own. This is the layout they
// agree on, not a claim that they are the same reader.
//
// The icon is 1px-stroked against the UI's default 2, which is what keeps an
// empty state recessive rather than shouty.
// `as` exists because this shape is used in two places that differ in one
// way. A not-found screen replaces the whole page, so its headline IS the
// page's heading. A route-level empty state inside the app keeps its screen's
// chrome — the reference is explicit that the h1 and the page head stay
// intact at zero data — so there its headline is a second-level heading under
// the screen's own h1, and two h1s never land on one route.
export function RouteEmpty({ icon, title, line, as: Heading = 'h1', children }: {
  icon: ReactNode
  title: string
  line: string
  as?: 'h1' | 'h2'
  children?: ReactNode
}) {
  return (
    <section className="mx-auto flex max-w-xl flex-col items-center px-4 py-12 text-center md:py-20">
      <span
        aria-hidden="true"
        className="mb-6 grid size-24 place-items-center rounded-full bg-card text-muted-foreground shadow-sm [&_svg]:size-[60px] [&_svg]:stroke-1"
      >
        {icon}
      </span>
      <Heading className="m-0 text-xl font-medium leading-snug tracking-[-0.005em]">{title}</Heading>
      <p className="mb-0 mt-3 text-muted-foreground">{line}</p>
      {children && <div className="mt-6 flex flex-wrap justify-center gap-2">{children}</div>}
    </section>
  )
}

// A page that does not exist must not be indexed as one.
//
// spa() answers index.html for every unmatched path, so /nope is HTTP 200
// with a full page behind it — a soft 404. Making the server answer 404
// means teaching Go the router's paths, a duplicate of App.tsx that drifts
// the first time a route is added. This is the cheap half that fixes the
// consequence rather than the status: a crawler that renders the page (which
// is how this product's own subject matter reads the web) is told not to
// index it. The status code is the author's call; see the PR.
export function useNoIndex() {
  useEffect(() => {
    const tag = document.createElement('meta')
    tag.name = 'robots'
    tag.content = 'noindex'
    document.head.appendChild(tag)
    return () => { tag.remove() }
  }, [])
}

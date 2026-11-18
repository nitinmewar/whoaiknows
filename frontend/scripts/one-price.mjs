// A price lives in one file.
//
// plan.ts says so in a comment — "a price change is one edit and cannot
// half-land" — and it was already false when it was written: the Billing
// page's lead typed "$129 a month" out beside the constant, and Landing.tsx
// carries a whole second pricing table. So the rule is checked, not stated.
//
// The landing is exempt and listed, not skipped by accident. Its pricing
// section is hand-set marketing HTML and is deliberately not edited from the
// app's table; that exemption is the one thing this check makes visible,
// because it is the seam where the two can disagree — and today they do (the
// landing sells a $79 Starter, the table sells Indie at $29). Removing a
// name from EXEMPT is how that seam gets closed.
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { join } from 'node:path'

const root = process.argv[2] ?? 'src'
const SOURCE = 'plan.ts' // the one file allowed to name a price
const EXEMPT = new Set([
  // The landing came off this list on 2026-09-20. Its pricing section now
  // reads name, price, caps, perDomain and yearPrice from PLANS like every
  // other surface, so the seam this check was written to make visible — the
  // page selling a $79 Starter while the table sold Indie at $29 — is closed
  // and stays closed: a price that moves in plan.ts moves on the landing, and
  // one typed back into the page fails the build.
  'pages/landing.css', 'components/PublicChrome.tsx', 'fonts.css',
  // Dev-only sample data: a made-up bike shop's own prices inside a fake page
  // body, which is a customer's content and not ours.
  'pages/Fixture.tsx',
  // Other tools' published prices in the landing's comparison table: theirs,
  // not ours. Nothing we charge may be written in that file.
  'pages/landing-rivals.ts',
])

// "$79", "$1,290", "$129/mo" — a currency amount written into the source. Two
// digits at least, so a regex backreference ($1, $2) is not a price; nothing
// here is sold for less than $10 and the day something is, this line changes.
const PRICE = /\$\s?\d\d[\d,]*/g

// A comment can name a price — several of them explain the bug where the
// wrong one was charged — so only code counts. Block comments go first,
// because a JSX comment's second line starts with neither // nor *.
const code = (src) =>
  src.replace(/\/\*[\s\S]*?\*\//g, '').split('\n').filter((l) => !/^\s*\/\//.test(l)).join('\n')

const walk = (dir) => readdirSync(dir).flatMap((name) => {
  const p = join(dir, name)
  return statSync(p).isDirectory() ? walk(p) : [p]
})

let bad = 0
let exempted = 0
for (const file of walk(root)) {
  if (!/\.(ts|tsx|css)$/.test(file)) continue
  const rel = file.slice(root.length + 1)
  if (rel === SOURCE) continue
  const src = readFileSync(file, 'utf8')
  const hits = code(src).match(PRICE) ?? []
  if (!hits.length) continue
  if (EXEMPT.has(rel)) {
    exempted += hits.length
    continue
  }
  bad += hits.length
  console.error(`one-price: ${rel} names a price (${[...new Set(hits)].join(', ')}) — read it from PLANS in plan.ts`)
}

if (bad) {
  console.error(`one-price: ${bad} price literal(s) outside ${SOURCE}`)
  process.exit(1)
}
console.log(`one-price: clean — every price outside the landing comes from ${SOURCE} (${exempted} exempt on the landing)`)

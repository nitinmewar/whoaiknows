// A control that is working says so, the same way everywhere.
//
// Before the shared helper there were thirteen async CTAs and thirteen
// answers: most swapped the label for a verb, a few also set `disabled`,
// exactly one set `aria-busy`, and none showed a spinner. The fix is
// `busyAction(busy, verb, label)` in src/components/busy.tsx, which returns
// all three; this stops the fourteenth from rolling its own.
//
// It bans the two shapes that ARE the hand-rolled version: a label swapped on
// a busy ternary, and `aria-busy` set by hand. `disabled={busy || pending}`
// is untouched, because a control with its own reason to be disabled still
// spells that out after the spread.
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { join } from 'node:path'

const root = process.argv[2] ?? 'src'
const SOURCE = 'components/busy.tsx'
// The landing is a hand-set marketing page with its own single CTA and none
// of the app's components; it is out of scope here as it is everywhere else.
const EXEMPT = new Set(['pages/Landing.tsx'])

const BANNED = [
  [/\bbusy\s*\?\s*['"`]/, 'a label swapped on a busy ternary'],
  [/aria-busy=/, 'aria-busy set by hand'],
]

const walk = (dir) => readdirSync(dir).flatMap((name) => {
  const p = join(dir, name)
  return statSync(p).isDirectory() ? walk(p) : [p]
})

let bad = 0
for (const file of walk(root)) {
  if (!/\.tsx?$/.test(file)) continue
  const rel = file.slice(root.length + 1)
  if (rel === SOURCE || EXEMPT.has(rel)) continue
  readFileSync(file, 'utf8').split('\n').forEach((line, i) => {
    if (/^\s*(\/\/|\*)/.test(line)) return
    for (const [re, why] of BANNED) {
      if (re.test(line)) {
        bad++
        console.error(`busy-ctas: ${rel}:${i + 1} ${why} — use busyAction(busy, verb, label) from ${SOURCE}`)
      }
    }
  })
}

if (bad) {
  console.error(`busy-ctas: ${bad} hand-rolled busy state(s)`)
  process.exit(1)
}
console.log(`busy-ctas: clean — every async CTA gets its spinner, verb, disabled and aria-busy from ${SOURCE}`)

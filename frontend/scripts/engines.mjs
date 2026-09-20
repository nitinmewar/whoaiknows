// The engine count is written as a word, so check the word.
//
// The mirror test in internal/engine pins the LIST: the app cannot name an
// engine no run asks. It cannot pin the sentence. For months the landing said
// "six AI assistants", drew six marks and offered "All six" on every pricing
// card while `engine.Default` ran five — spec/21 recorded it as an open item
// and it stayed open, because a number typed into prose is not connected to
// anything that fails.
//
// This connects it. The count comes from engineLabel in api.ts — the same
// literal the Go mirror test reads — and every "six assistants", "All six",
// "all five assistants" in the source has to agree with it.
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { join } from 'node:path'

const root = process.argv[2] ?? 'src'
const WORDS = ['zero', 'one', 'two', 'three', 'four', 'five', 'six', 'seven', 'eight', 'nine', 'ten']

const labels = readFileSync(join(root, 'api.ts'), 'utf8')
const block = labels.match(/export const engineLabel: Record<string, string> = \{([\s\S]*?)\n\}/)
if (!block) {
  console.error('engines: api.ts has no engineLabel literal')
  process.exit(1)
}
const keys = [...block[1].matchAll(/(\w+)\s*:/g)].map((m) => m[1])
const want = WORDS[keys.length]
if (!want) {
  console.error(`engines: ${keys.length} engines is past the words this check knows`)
  process.exit(1)
}

// "six AI assistants", "all six assistants", "of six assistants" — a count
// word standing directly in front of the thing being counted. PLURAL only:
// "you would get one answer, from one assistant" is the FAQ making the
// opposite point on purpose, and it is right. Not every number near the word
// either: "4 of 10 questions" is data, not a claim about how many exist.
//
// A bare "All six" is NOT matched here, because "all three" and "all four"
// turn up in comments about unrelated things. The two places that said it are
// the pricing ladders, and they read `allEngines` from api.ts now, so the
// word is counted rather than typed and there is nothing left to police.
const CLAIM = new RegExp(`\\b(${WORDS.join('|')})\\b((?:\\s+(?:AI|of))*\\s+assistants)\\b`, 'gi')

const walk = (dir) => readdirSync(dir).flatMap((name) => {
  const p = join(dir, name)
  return statSync(p).isDirectory() ? walk(p) : [p]
})

const files = [...walk(root), 'index.html'].filter((f) => /\.(ts|tsx|css|html)$/.test(f))
let bad = 0
let checked = 0
for (const file of files) {
  const src = readFileSync(file, 'utf8')
  for (const re of [CLAIM]) {
    for (const m of src.matchAll(re)) {
      checked++
      if (m[1].toLowerCase() === want) continue
      bad++
      const line = src.slice(0, m.index).split('\n').length
      console.error(`engines: ${file}:${line} says "${m[0].trim()}" — ${keys.length} engines are named in api.ts, so the word is "${want}"`)
    }
  }
}

if (bad) {
  console.error(`engines: ${bad} count word(s) disagree with the engine list`)
  process.exit(1)
}
console.log(`engines: clean — ${checked} count word(s), all "${want}" for ${keys.length} engines (${keys.join(', ')})`)

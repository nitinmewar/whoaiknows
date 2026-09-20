// The dev fixture must never reach a customer. It carries a fake account and a
// worked example, and a STATIC import of it shipped "Bike Gallery" in the
// production bundle once — `import.meta.env.DEV` folding to false is not on its
// own enough when the module has a load-time side effect.
//
// Only the assets index.html actually serves are checked, reached transitively
// from it. `build.emptyOutDir` is false, so internal/api/dist accumulates every
// past build (64 JS files for one live entry as of this commit) and a guard
// that read the whole directory would fail on history instead of on the build
// it was handed.
import { readFileSync, existsSync } from 'node:fs'
import { join, dirname, basename } from 'node:path'

const dist = process.argv[2] ?? '../internal/api/dist'
const marks = ['owner@haldenbikes.com', 'Bike Gallery', '__fixture']

const seen = new Set()
const queue = []
const add = (p) => { if (p && !seen.has(p)) { seen.add(p); queue.push(p) } }

const html = readFileSync(join(dist, 'index.html'), 'utf8')
for (const m of html.matchAll(/(?:src|href)="\/?(assets\/[^"]+)"/g)) add(m[1])

let bad = 0
while (queue.length) {
  const rel = queue.shift()
  const file = join(dist, rel)
  if (!existsSync(file)) continue
  const src = readFileSync(file, 'utf8')
  for (const m of marks) {
    if (src.includes(m)) {
      console.error(`no-fixture: ${rel} contains ${JSON.stringify(m)}`)
      bad++
    }
  }
  // Follow whatever this chunk pulls in, static or dynamic.
  for (const m of src.matchAll(/["'](\.\/[\w.-]+\.(?:js|css))["']/g)) {
    add(join(dirname(rel), basename(m[1])))
  }
}

if (bad) process.exit(1)
console.log(`no-fixture: clean — ${seen.size} served assets, ${marks.length} markers`)

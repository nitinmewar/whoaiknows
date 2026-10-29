// Two things that can only be wrong together, checked where they can be seen.
//
// 1. Every surface has a catch-all. There was none on either, so /nope and
//    /app/nope answered 200 with an empty body — a blank white page, which is
//    worse than a bad 404 because nothing tells the reader anything happened.
//
// 2. Every route App.tsx declares is a path title.ts knows. The tab title is
//    derived from the path, and an unknown path is now titled "Page not
//    found" — so a route added here and not there would give a real screen a
//    tab that says it does not exist. That is the lie in the other direction,
//    and it is the one nobody would notice.
import { readFileSync } from 'node:fs'

const src = (p) => readFileSync(p, 'utf8')
const app = src(process.argv[2] ?? 'src/App.tsx')
const title = src(process.argv[3] ?? 'src/title.ts')

let bad = 0
const fail = (m) => { bad++; console.error('routes: ' + m) }

// Both catch-alls, each inside the right shell. The public one must be inside
// PublicShell or it renders without the landing's header and footer; the app
// one must be inside the /app route or it renders without the rail.
const publicGroup = app.slice(app.indexOf('<PublicShell />'), app.indexOf('path="/app"'))
const appGroup = app.slice(app.indexOf('path="/app"'))
if (!/path="\*"/.test(publicGroup)) fail('no catch-all route inside PublicShell — /nope renders nothing')
if (!/path="\*"/.test(appGroup)) fail('no catch-all route under /app — /app/nope renders nothing')

// What title.ts claims to know.
const section = (name) => {
  const at = title.indexOf(`const ${name}: Record<string, string> = {`)
  return at < 0 ? '' : title.slice(at, title.indexOf('}', at))
}
const keysOf = (block) => [...block.matchAll(/^\s*'?([\w/.-]*)'?\s*:/gm)].map((m) => m[1])
const known = new Set([
  ...keysOf(section('APP')).map((k) => (k ? `/app/${k}` : '/app')),
  ...keysOf(section('PUBLIC')),
  '/',
])
const withID = [...title.matchAll(/'(\/app\/[\w-]+\/)'/g)].map((m) => m[1])

// Every declared route, both groups.
for (const [, raw] of app.matchAll(/<Route path="([^"]+)"/g)) {
  if (raw === '*') continue
  const path = raw.startsWith('/') ? raw : `/app/${raw}`
  // A parameter segment is a family, not a path: /r/:slug and /app/runs/:id.
  if (path.includes(':')) {
    const stem = path.slice(0, path.indexOf(':'))
    if (stem.startsWith('/r/')) continue // titled by the page once it loads
    if (stem === '/blog/') continue // titled from blog.gen.ts by postAt
    if (!withID.some((at) => stem === at)) {
      fail(`${path} takes an id and title.ts does not list "${stem}" — its tab would say "Page not found"`)
    }
    continue
  }
  if (path === '/app/__fixture') continue // dev only, handled in knownPath
  if (!known.has(path)) fail(`${path} is a route and title.ts has no title for it`)
}

if (bad) process.exit(1)
console.log('routes: clean — both surfaces have a not-found screen, and every route has a title')

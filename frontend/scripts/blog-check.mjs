// scripts/blog.mjs must refuse a bad article, one fixture per rule (spec/39).
// Each bad fixture is the good one with one thing broken, written to a temp
// dir; the good one must pass, so a check that refuses everything fails too.
import { execFileSync } from 'node:child_process'
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'

const good = readFileSync('scripts/testdata/blog/fixture-article.md', 'utf8')
const future = new Date(Date.now() + 3 * 86400e3).toISOString().slice(0, 10)
const cases = [
  ['good', 'fixture-article.md', good, null],
  ['bad slug', 'Bad_Slug.md', good, 'slug'],
  ['missing title', 'fixture-article.md', good.replace(/^title:.*\n/m, ''), 'missing title'],
  ['future date', 'fixture-article.md', good.replace(/^date:.*$/m, `date: ${future}`), 'in the future'],
  ['raw HTML', 'fixture-article.md', good.replace('## Code', '<script>alert(1)</script>\n\n## Code'), 'raw HTML'],
  ['inline HTML', 'fixture-article.md', good.replace('Code is set', 'Code <b onclick="x()">is</b> set'), 'raw HTML'],
  ['under 300 words', 'fixture-article.md', good.slice(0, good.indexOf('## What')), 'words'],
  ['image without alt', 'fixture-article.md', good.replace(/!\[[^\]]*\]/, '![]'), 'no alt'],
  ['javascript link', 'fixture-article.md', good.replace('(/about)', '(javascript:alert(1))'), 'link'],
  ['second h1', 'fixture-article.md', good.replace('## Code', '# Code'), 'h1'],
]

let bad = 0
for (const [name, file, src, want] of cases) {
  const dir = mkdtempSync(join(tmpdir(), 'blog-'))
  writeFileSync(join(dir, file), src)
  let err = ''
  try {
    execFileSync('node', ['scripts/blog.mjs'], {
      env: { ...process.env, BLOG_DIR: dir, BLOG_PUBLIC: resolve('scripts/testdata/public'), BLOG_OUT: join(dir, 'out.ts') },
      stdio: 'pipe',
    })
  } catch (e) {
    err = String(e.stderr) || 'failed'
  }
  rmSync(dir, { recursive: true, force: true })
  const ok = want === null ? err === '' : err.includes(want)
  if (!ok) { bad++; console.error(`blog-check: ${name}: ${want === null ? 'refused: ' + err : `not refused for "${want}"` + (err ? ': ' + err : '')}`) }
}
if (bad) process.exit(1)
console.log(`blog-check: clean — ${cases.length - 1} bad fixtures refused, the good one built`)

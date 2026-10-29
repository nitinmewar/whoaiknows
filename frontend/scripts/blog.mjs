// The blog's build step (spec/39): content/blog/*.md → src/blog.gen.ts.
//
// Runs before tsc, so the app imports the articles as data and the shipped
// bundle carries no Markdown parser. Anything wrong with an article fails the
// build here, before it can become a page. BLOG_DIR and BLOG_PUBLIC point it
// at the fixtures (scripts/blog-check.mjs).
import { existsSync, openSync, readFileSync, readSync, readdirSync, writeFileSync, closeSync } from 'node:fs'
import { join } from 'node:path'
import { Marked, Renderer } from 'marked'

const DIR = process.env.BLOG_DIR ?? 'content/blog'
const PUBLIC = process.env.BLOG_PUBLIC ?? 'public'
const OUT = process.env.BLOG_OUT ?? 'src/blog.gen.ts'
const FIELDS = ['title', 'dek', 'date', 'author', 'updated']

const esc = (s) => s.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
const wordsIn = (html) => html.replace(/<[^>]+>/g, ' ').split(/\s+/).filter(Boolean).length

// "Not in the future" in the latest timezone (UTC+14), so an article dated
// today where its author is still counts as today on a UTC build machine.
const today = new Date(Date.now() + 14 * 3600e3).toISOString().slice(0, 10)
const isDate = (d) => /^\d{4}-\d{2}-\d{2}$/.test(d) && new Date(d + 'T00:00:00Z').toISOString().startsWith(d)

function frontMatter(src, fail) {
  const m = src.match(/^---\n([\s\S]*?)\n---\n/)
  if (!m) fail('no front matter')
  const meta = {}
  for (const line of m[1].split('\n')) {
    if (!line.trim()) continue
    const [, key, value] = line.match(/^(\w+):\s*(.*)$/) ?? fail(`bad front matter line "${line}"`)
    if (!FIELDS.includes(key)) fail(`unknown field "${key}"`)
    meta[key] = value.trim()
  }
  for (const k of ['title', 'dek', 'date']) if (!meta[k]) fail(`missing ${k}`)
  if (meta.dek.length > 160) fail(`dek is ${meta.dek.length} characters; the description caps at 160`)
  for (const k of ['date', 'updated']) {
    if (meta[k] === undefined) continue
    if (!isDate(meta[k])) fail(`${k} "${meta[k]}" is not YYYY-MM-DD`)
    if (meta[k] > today) fail(`${k} ${meta[k]} is in the future`)
  }
  if (meta.updated && meta.updated < meta.date) fail('updated is before date')
  return { meta, body: src.slice(m[0].length) }
}

// Width and height from the PNG's IHDR, so the page reserves the space and
// does not shift; 24 bytes of header, no image library.
function pngSize(file, fail) {
  if (!existsSync(file)) fail(`image ${file} does not exist`)
  const b = Buffer.alloc(24)
  const fd = openSync(file, 'r')
  readSync(fd, b, 0, 24, 0)
  closeSync(fd)
  if (b.toString('latin1', 1, 4) !== 'PNG' || b.toString('latin1', 12, 16) !== 'IHDR') fail(`image ${file} is not a PNG`)
  return { width: b.readUInt32BE(16), height: b.readUInt32BE(20) }
}

function renderer(sizes) {
  const r = new Renderer()
  const img = ({ href, text }) => {
    const { width, height } = sizes[href]
    return `<img src="${esc(href)}" alt="${esc(text)}" width="${width}" height="${height}" loading="lazy" />`
  }
  r.image = img
  // A paragraph that is only an image is a figure, and its title is the caption.
  r.paragraph = function ({ tokens }) {
    if (tokens.length === 1 && tokens[0].type === 'image') {
      const t = tokens[0]
      return `<figure>${img(t)}${t.title ? `<figcaption>${esc(t.title)}</figcaption>` : ''}</figure>\n`
    }
    return `<p>${this.parser.parseInline(tokens)}</p>\n`
  }
  // A wide table scrolls in its own box; the page never scrolls sideways.
  r.table = function (token) {
    return `<div class="scroll" tabindex="0">${Renderer.prototype.table.call(this, token)}</div>\n`
  }
  return r
}

function article(file) {
  const fail = (why) => { throw new Error(`blog: ${file}: ${why}`) }
  const slug = file.replace(/\.md$/, '')
  if (!/^[a-z0-9-]{3,80}$/.test(slug)) fail(`slug "${slug}" must match ^[a-z0-9-]{3,80}$`)
  const { meta, body } = frontMatter(readFileSync(join(DIR, file), 'utf8'), fail)

  const md = new Marked({ gfm: true })
  const tokens = md.lexer(body)
  const sizes = {}
  let image = null
  md.walkTokens(tokens, (t) => {
    // Raw HTML would reach the page as markup; the build refuses it outright.
    if (t.type === 'html') fail(`raw HTML is not allowed: ${t.raw.trim().slice(0, 60)}`)
    if (t.type === 'heading' && t.depth === 1) fail('the title is the only h1; sections are ## headings')
    if (t.type === 'link' && !/^(https?:\/\/|\/|#|mailto:)/.test(t.href)) fail(`link "${t.href}" is not http(s), a path or mailto`)
    if (t.type === 'image') {
      if (!t.text.trim()) fail(`image ${t.href} has no alt text`)
      if (!new RegExp(`^/blog/${slug}/[\\w.-]+\\.png$`).test(t.href)) fail(`image ${t.href} must be a PNG under /blog/${slug}/`)
      sizes[t.href] = pngSize(join(PUBLIC, t.href), fail)
      image ??= { src: t.href, alt: t.text, ...sizes[t.href] }
    }
  })
  const html = md.parser(tokens, { renderer: renderer(sizes) })
  const words = wordsIn(html)
  if (words < 300) fail(`${words} words; an article is at least 300`)
  return { slug, ...meta, minutes: Math.ceil(words / 230), image, html }
}

const files = existsSync(DIR) ? readdirSync(DIR).filter((f) => f.endsWith('.md')) : []
let posts
try {
  posts = files.map(article).sort((a, b) => b.date.localeCompare(a.date) || a.slug.localeCompare(b.slug))
} catch (e) {
  console.error(e.message)
  process.exit(1)
}

writeFileSync(OUT, `// Generated by scripts/blog.mjs from ${DIR}. Do not edit; gitignored.
export type Post = {
  slug: string; title: string; dek: string; date: string; updated?: string; author?: string
  minutes: number; image: { src: string; alt: string; width: number; height: number } | null; html: string
}
export const POSTS: Post[] = ${JSON.stringify(posts, null, 2)}
`)
console.log(`blog: ${posts.length} article${posts.length === 1 ? '' : 's'} → ${OUT}`)

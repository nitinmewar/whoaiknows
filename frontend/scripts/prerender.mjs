// Prerender the marketing pages (spec/28).
//
// A crawler that runs no JavaScript — GPTBot, ClaudeBot, PerplexityBot — read
// `<div id="root"></div>` and stopped, on a product whose whole subject is
// whether AI can read a website. So `/`, `/privacy` and `/terms` are rendered
// here once, after `vite build`, into dist/pre/*.html: the shell with #root
// filled, the page's own title and canonical, and the schema the page's own
// data produces. Go serves those files for those paths (api/pages.go). The
// client keeps createRoot and replaces #root on mount; nothing hydrates.
import { execFileSync } from 'node:child_process'
import { mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { pathToFileURL } from 'node:url'

const DIST = resolve('../internal/api/dist')
// Inside node_modules so the bundle's bare imports resolve; gitignored.
const OUT = resolve('node_modules/.prerender')
const PAGES = { '/': 'index', '/about': 'about', '/privacy': 'privacy', '/terms': 'terms', '/blog': 'blog' }
// One description per page; the homepage keeps index.html's. Without these,
// every page shipped the homepage's description and og tags, so a shared
// /privacy unfurled as the homepage and Google was told they were duplicates.
const DESC = {
  '/about': 'Who runs Who AI Knows and how a rating is made: five AI assistants, your buyers’ questions, every answer read the same three ways.',
  '/privacy': 'The privacy policy for Who AI Knows: what we store when you open an account or pay, who we share it with, and how to have it deleted.',
  '/terms': 'The terms of service for Who AI Knows: what a paid plan includes, how billing works, and how to cancel.',
  '/blog': 'Long notes from building Who AI Knows: what AI assistants name, read and skip, with the numbers and how we measured them.',
}

execFileSync('npx', ['vite', 'build', '--ssr', 'src/prerender.tsx', '--outDir', OUT, '--logLevel', 'warn'], { stdio: 'inherit' })
const { render, titleFor, FEATURES, PLANS, POSTS, amount } = await import(pathToFileURL(join(OUT, 'prerender.js')))
for (const f of FEATURES) {
  PAGES[f.path] = f.path.slice(1)
  DESC[f.path] = f.desc
}
for (const p of POSTS) {
  PAGES[`/blog/${p.slug}`] = `blog/${p.slug}`
  DESC[`/blog/${p.slug}`] = p.dek
}

const shell = readFileSync(join(DIST, 'index.html'), 'utf8')
const origin = shell.match(/<link rel="canonical" href="(https:\/\/[^/"]+)\/" \/>/)?.[1]
if (!origin) throw new Error('prerender: index.html has no canonical to take the origin from')
const brand = shell.match(/<title>([^—<]+) —/)?.[1].trim() ?? 'Who AI Knows'

const esc = (s) => s.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;')
const text = (html) => html.replace(/<[^>]+>/g, ' ').replace(/&nbsp;/g, ' ').replace(/\s+/g, ' ').trim()
const ld = (o) => `<script type="application/ld+json">${JSON.stringify(o).replace(/</g, '\\u003c')}</script>`

// FAQPage from the rendered questions (each a <details> with its <summary>), so it matches the visible text
// by construction; SoftwareApplication with offers from the one price source.
function landingSchema(body) {
  const faq = [...body.matchAll(/<summary>(.*?)<\/summary><p>(.*?)<\/p><\/details>/gs)].map(([, q, a]) => ({
    '@type': 'Question', name: text(q), acceptedAnswer: { '@type': 'Answer', text: text(a) },
  }))
  if (faq.length < 3) throw new Error(`prerender: the FAQ rendered ${faq.length} questions`)
  const app = {
    '@context': 'https://schema.org', '@type': 'SoftwareApplication', name: brand, url: origin + '/',
    applicationCategory: 'BusinessApplication', operatingSystem: 'Web',
    description: shell.match(/<meta name="description" content="([^"]*)"/)[1],
    offers: [
      ...PLANS.map((p) => ({ '@type': 'Offer', name: p.name, price: amount(p.price).replace(/[$,]/g, ''), priceCurrency: 'USD' })),
    ],
  }
  return ld(app) + ld({ '@context': 'https://schema.org', '@type': 'FAQPage', mainEntity: faq })
}

// The blog's schema (spec/39). The publisher is the homepage's Organization,
// so the article and the site are one entity to a search engine.
const publisher = { '@type': 'Organization', name: brand, url: origin, logo: `${origin}/favicon-180.png` }
const crumb = (i, name, path) => ({ '@type': 'ListItem', position: i, name, item: origin + path })

function postSchema(p) {
  const url = `${origin}/blog/${p.slug}`
  return ld({
    '@context': 'https://schema.org', '@type': 'BlogPosting', headline: p.title, description: p.dek,
    datePublished: p.date, dateModified: p.updated ?? p.date, author: p.author ? { '@type': 'Person', name: p.author } : publisher,
    publisher, ...(p.image && { image: origin + p.image.src }), mainEntityOfPage: url, url,
  }) + ld({
    '@context': 'https://schema.org', '@type': 'BreadcrumbList',
    itemListElement: [crumb(1, 'Home', '/'), crumb(2, 'Blog', '/blog'), crumb(3, p.title, `/blog/${p.slug}`)],
  })
}

const blogSchema = () => ld({
  '@context': 'https://schema.org', '@type': 'Blog', name: `${brand} blog`, url: `${origin}/blog`, publisher,
  blogPost: POSTS.map((p) => ({ '@type': 'BlogPosting', headline: p.title, url: `${origin}/blog/${p.slug}`, datePublished: p.date })),
})

// og:type, the bare headline for the unfurl (og:site_name carries the brand),
// the article's own image, and its dates. Without an image the site's og.png
// stays, so summary_large_image is still true.
function articleHead(page, p) {
  const title = esc(p.title)
  page = page
    .replace('<meta property="og:type" content="website" />', '<meta property="og:type" content="article" />')
    .replace(/(<meta property="og:title" content=")[^"]*/, (_, p1) => p1 + title)
    .replace(/(<meta name="twitter:title" content=")[^"]*/, (_, p1) => p1 + title)
  if (p.image) {
    const src = esc(origin + p.image.src)
    page = page
      .replace(/(<meta property="og:image" content=")[^"]*/, (_, p1) => p1 + src)
      .replace(/(<meta name="twitter:image" content=")[^"]*/, (_, p1) => p1 + src)
      .replace(/(<meta property="og:image:width" content=")[^"]*/, (_, p1) => p1 + p.image.width)
      .replace(/(<meta property="og:image:height" content=")[^"]*/, (_, p1) => p1 + p.image.height)
      .replace(/(<meta property="og:image:alt" content=")[^"]*/, (_, p1) => p1 + esc(p.image.alt))
  }
  const dates = `<meta property="article:published_time" content="${p.date}" />` +
    (p.updated ? `<meta property="article:modified_time" content="${p.updated}" />` : '')
  return page.replace('</head>', dates + postSchema(p) + '\n  </head>')
}

// Cleared first: an article removed from content/blog must not stay servable.
rmSync(join(DIST, 'pre', 'blog'), { recursive: true, force: true })
mkdirSync(join(DIST, 'pre', 'blog'), { recursive: true })
rmSync(join(DIST, 'pre', 'features'), { recursive: true, force: true })
mkdirSync(join(DIST, 'pre', 'features'), { recursive: true })
for (const [path, name] of Object.entries(PAGES)) {
  const body = render(path)
  const words = text(body).split(' ').length
  if (!body.includes('<h1')) throw new Error(`prerender: ${path} has no <h1> — the shell must never ship as a page`)
  if (path === '/blog') {
    // The index is a list, so it is short by nature: with no articles yet it
    // is a heading and a sentence, and with one it is about a hundred words.
    // Its gate is that it links every article, not a word count.
    const missing = POSTS.find((p) => !body.includes(`href="/blog/${p.slug}"`))
    if (missing) throw new Error(`prerender: /blog does not link ${missing.slug}`)
  } else if (words < 300) throw new Error(`prerender: ${path} rendered ${words} words — the shell must never ship as a page`)
  let page = shell
    .replace(`<link rel="canonical" href="${origin}/" />`, `<link rel="canonical" href="${origin}${path === '/' ? '/' : path}" />`)
    .replace('<div id="root"></div>', `<div id="root">${body}</div>`)
  if (path !== '/') {
    if (!DESC[path]) throw new Error(`prerender: ${path} has no description`)
    const title = esc(titleFor(path))
    const desc = esc(DESC[path])
    // Replacement via function so a $ in the text can never be a backreference.
    page = page
      .replace(/<title>[^<]*<\/title>/, () => `<title>${title}</title>`)
      .replace(/(<meta name="description" content=")[^"]*/, (_, p1) => p1 + desc)
      .replace(/(<meta property="og:title" content=")[^"]*/, (_, p1) => p1 + title)
      .replace(/(<meta property="og:description" content=")[^"]*/, (_, p1) => p1 + desc)
      .replace(/(<meta name="twitter:title" content=")[^"]*/, (_, p1) => p1 + title)
      .replace(/(<meta name="twitter:description" content=")[^"]*/, (_, p1) => p1 + desc)
      .replace(`<meta property="og:url" content="${origin}/" />`, `<meta property="og:url" content="${origin}${path}" />`)
  }
  if (path === '/') page = page.replace('</head>', landingSchema(body) + '\n  </head>')
  if (path === '/blog') page = page.replace('</head>', blogSchema() + '\n  </head>')
  const post = POSTS.find((p) => path === `/blog/${p.slug}`)
  if (post) page = articleHead(page, post)
  writeFileSync(join(DIST, 'pre', name + '.html'), page)
  console.log(`prerender: ${path} → pre/${name}.html, ${words} words`)
}
// Go's list of articles, for serving, the sitemap and llms.txt (api/blog.go).
writeFileSync(join(DIST, 'pre', 'blog.json'), JSON.stringify(POSTS.map((p) => ({ slug: p.slug, title: p.title, dek: p.dek, date: p.date, updated: p.updated, author: p.author, image: p.image }))))
rmSync(OUT, { recursive: true, force: true })

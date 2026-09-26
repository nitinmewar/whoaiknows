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
const PAGES = { '/': 'index', '/about': 'about', '/privacy': 'privacy', '/terms': 'terms' }
// Profiles the Organization is the same entity as. Empty until they exist;
// fill in, never invent.
const SAME_AS = []
// One description per page; the homepage keeps index.html's. Without these,
// every page shipped the homepage's description and og tags, so a shared
// /privacy unfurled as the homepage and Google was told they were duplicates.
const DESC = {
  '/about': 'Who runs Who AI Knows and how a rating is made: five AI assistants, your buyers’ questions, every answer read the same three ways.',
  '/privacy': 'The privacy policy for Who AI Knows: what we store when you rate a site or open an account, who we share it with, and how to have it deleted.',
  '/terms': 'The terms of service for Who AI Knows: what a free rating and a paid plan include, how billing works, and how to cancel.',
}

execFileSync('npx', ['vite', 'build', '--ssr', 'src/prerender.tsx', '--outDir', OUT, '--logLevel', 'warn'], { stdio: 'inherit' })
const { render, titleFor, PLANS, amount } = await import(pathToFileURL(join(OUT, 'prerender.js')))

const shell = readFileSync(join(DIST, 'index.html'), 'utf8')
const origin = shell.match(/<link rel="canonical" href="(https:\/\/[^/"]+)\/" \/>/)?.[1]
if (!origin) throw new Error('prerender: index.html has no canonical to take the origin from')
const brand = shell.match(/<title>([^—<]+) —/)?.[1].trim() ?? 'Who AI Knows'

const esc = (s) => s.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;')
const text = (html) => html.replace(/<[^>]+>/g, ' ').replace(/&nbsp;/g, ' ').replace(/\s+/g, ' ').trim()
const ld = (o) => `<script type="application/ld+json">${JSON.stringify(o).replace(/</g, '\\u003c')}</script>`

// FAQPage from the rendered <dl class="faq">, so it matches the visible text
// by construction; SoftwareApplication with offers from the one price source.
function landingSchema(body) {
  const faq = [...body.matchAll(/<dt>(.*?)<\/dt><dd>(.*?)<\/dd>/gs)].map(([, q, a]) => ({
    '@type': 'Question', name: text(q), acceptedAnswer: { '@type': 'Answer', text: text(a) },
  }))
  if (faq.length < 3) throw new Error(`prerender: the FAQ rendered ${faq.length} questions`)
  const app = {
    '@context': 'https://schema.org', '@type': 'SoftwareApplication', name: brand, url: origin + '/',
    applicationCategory: 'BusinessApplication', operatingSystem: 'Web',
    description: shell.match(/<meta name="description" content="([^"]*)"/)[1],
    offers: [
      { '@type': 'Offer', name: 'First rating', price: '0', priceCurrency: 'USD' },
      ...PLANS.map((p) => ({ '@type': 'Offer', name: p.name, price: amount(p.price).replace(/[$,]/g, ''), priceCurrency: 'USD' })),
    ],
  }
  return ld(app) + ld({ '@context': 'https://schema.org', '@type': 'FAQPage', mainEntity: faq })
}

mkdirSync(join(DIST, 'pre'), { recursive: true })
for (const [path, name] of Object.entries(PAGES)) {
  const body = render(path)
  const words = text(body).split(' ').length
  if (words < 300 || !body.includes('<h1')) throw new Error(`prerender: ${path} rendered ${words} words — the shell must never ship as a page`)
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
  if (SAME_AS.length) page = page.replace('"url": "https://whoaiknows.com",', `"url": "https://whoaiknows.com",\n      "sameAs": ${JSON.stringify(SAME_AS)},`)
  if (path === '/') page = page.replace('</head>', landingSchema(body) + '\n  </head>')
  writeFileSync(join(DIST, 'pre', name + '.html'), page)
  console.log(`prerender: ${path} → pre/${name}.html, ${words} words`)
}
rmSync(OUT, { recursive: true, force: true })

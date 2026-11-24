import { useEffect } from 'react'
import { useLocation } from 'react-router-dom'
import { POSTS } from './blog.gen'
import { FEATURES } from './features'

// The tab said "Who AI Knows — AI Search Visibility & GEO Tool" on every screen
// of the signed-in app, because index.html's title was the only one most routes
// ever had. Three pages set their own and none of them put it back, so reading
// a rating and then opening the dashboard left the tab claiming to be a rating.
//
// A title is per screen, so it is owned here and applied on every navigation:
// one map, restored on the way out, and no page has to remember.
const BRAND = 'Who AI Knows'

// Inside the app the brand is redundant — you know whose dashboard you are on,
// and the section is the only thing a row of tabs can tell apart. Public pages
// keep it: a rating page or a sign-up form can be someone's only sight of the
// product, and a bare "Log in" says nothing from a bookmark bar.
const inApp = (pathname: string) => pathname === '/app' || pathname.startsWith('/app/')

// Static titles by path under /app. A page whose title carries a name it has to
// load (a draft, a run's report) calls usePageTitle itself once it has it.
const APP: Record<string, string> = {
  '': 'Overview',
  queries: 'Questions',
  competitors: 'Competitors',
  sources: 'Sources',
  perception: 'Perception',
  fixes: 'Fixes',
  drafts: 'Drafts',
  runs: 'Runs',
  // Was missing, so the four steps between paying and the first report were
  // the one screen whose tab said the brand and nothing else. scripts/
  // routes.mjs found it the moment an unknown path started meaning
  // "not found" rather than falling through to the brand.
  onboarding: 'Set up tracking',
  profile: 'Profile',
  settings: 'Settings',
  billing: 'Billing',
  admin: 'Admin',
}

const PUBLIC: Record<string, string> = {
  '/login': 'Log in',
  '/signup': 'Start a plan',
  '/auth/magic': 'Signing you in',
  '/privacy': 'Privacy',
  '/terms': 'Terms',
  '/about': 'About',
  '/blog': 'Blog',
  ...Object.fromEntries(FEATURES.map((f) => [f.path, f.name])),
}

// The landing is the brand itself: it keeps index.html's full title, which is
// the one the search engines and the link unfurls have.
export const LANDING_TITLE = typeof document === 'undefined' ? '' : document.title

// Every path the router has a screen for. A path that matches none of them
// is the not-found screen, and the tab says so: "Overview" over a page that
// says the screen does not exist is the page's own small lie, and it is the
// version of it a bookmark keeps.
const APP_PATHS = new Set(Object.keys(APP).map((k) => (k ? `/app/${k}` : '/app')))
const PUBLIC_PATHS = new Set(['/', ...Object.keys(PUBLIC)])

// A path under a section that takes an id (/app/runs/12, /app/drafts/7) is a
// real screen; anything else under /app is not. The public side has exactly
// the paths above plus /r/{slug}, which names itself once it loads.
const withID = ['/app/runs/', '/app/drafts/', '/app/competitors/']

// An article is a known path only if the build wrote it; any other
// /blog/<slug> is the not-found screen, as Go's 404 says.
export const postAt = (pathname: string) => POSTS.find((p) => pathname === `/blog/${p.slug}`)

export function knownPath(pathname: string): boolean {
  if (PUBLIC_PATHS.has(pathname) || APP_PATHS.has(pathname)) return true
  if (pathname.startsWith('/r/')) return true
  if (postAt(pathname)) return true
  // The dev fixture is deliberately absent. Naming its path here put the
  // string in the production bundle and scripts/no-fixture.mjs failed the
  // build for it, which is exactly its job — that guard exists because the
  // fixture's own data shipped to customers once. The fixture sets its own
  // title from its own module, which never reaches a production build.
  return withID.some((at) => pathname.startsWith(at) && pathname.length > at.length)
}

export function titleFor(pathname: string): string {
  if (!knownPath(pathname)) return inApp(pathname) ? 'Page not found' : `Page not found · ${BRAND}`
  if (pathname === '/') return LANDING_TITLE
  if (PUBLIC[pathname]) return `${PUBLIC[pathname]} · ${BRAND}`
  // The spec's form for an article, which is also what prerender.mjs writes.
  const post = postAt(pathname)
  if (post) return `${post.title} — ${BRAND}`
  if (pathname === '/app' || pathname.startsWith('/app/')) {
    const rest = pathname.replace(/^\/app\/?/, '')
    // Deepest-first, so /app/runs/12/report is the report and not Runs. A page
    // that loads a name refines this with usePageTitle; until then the section
    // is a truer answer than the brand alone.
    for (const key of Object.keys(APP).sort((a, b) => b.length - a.length)) {
      if (rest === key || (key && rest.startsWith(key + '/'))) return APP[key]
    }
    return BRAND
  }
  // A public rating page names itself once it has loaded; before that, say what
  // kind of page is coming rather than the marketing line.
  if (pathname.startsWith('/r/')) return `Rating · ${BRAND}`
  return LANDING_TITLE
}

// Applied once, at the router, so every route is covered including the ones
// nobody thought about — and the next route added inherits it for free.
export function useRouteTitle() {
  const { pathname } = useLocation()
  useEffect(() => {
    document.title = titleFor(pathname)
  }, [pathname])
}

// For a page whose title carries something it had to fetch. It runs after the
// route effect above, and the route effect re-fires on navigation, so the
// specific title never outlives its screen — which is the bug the three
// hand-rolled ones had.
export function usePageTitle(title: string | null) {
  const { pathname } = useLocation()
  useEffect(() => {
    if (title) document.title = inApp(pathname) ? title : `${title} · ${BRAND}`
  }, [title, pathname])
}

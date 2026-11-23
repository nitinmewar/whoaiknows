import { Suspense, lazy, useCallback, useEffect, useMemo, useState } from 'react'
import { Outlet, Route, Routes, useLocation } from 'react-router-dom'
import { ThemeProvider, CssBaseline, Box } from '@mui/material'
import { ThemeModeCtx, boxSx, makeTheme, readStoredMode, storeMode } from './theme'
import { me as fetchMe, type Me } from './api'
import { SessionCtx } from './session'
import { useRouteTitle } from './title'
import { SiteFooter, SiteHeader } from './components/PublicChrome'
import Landing from './pages/Landing'
import AuthPage from './pages/Auth'
import MagicVerifyPage from './pages/MagicVerify'
import { AppNotFound, PublicNotFound } from './pages/NotFound'
import { PrivacyPage, TermsPage } from './pages/Legal'
import AboutPage from './pages/About'
import FeaturePage from './pages/Feature'
import { FEATURES } from './features'
import { BlogIndex, BlogPost } from './pages/Blog'
import { ConsentBanner } from './components/Consent'

// The signed-in app and the rating reports are two thirds of the bundle and
// none of the landing, so they load on first visit to their route. The
// prerendered pages (src/prerender.tsx) never reach one of these: a lazy route
// renders its null fallback under renderToString and would ship an empty page.
const ResultPage = lazy(() => import('./pages/Result'))
const FullReportPage = lazy(() => import('./pages/FullReport'))
const RunReportPage = lazy(() => import('./pages/FullReport').then((m) => ({ default: m.RunReportPage })))
const AppLayout = lazy(() => import('./AppLayout'))
const Overview = lazy(() => import('./pages/Overview'))
const QueriesPage = lazy(() => import('./pages/Lists').then((m) => ({ default: m.QueriesPage })))
const CompetitorsPage = lazy(() => import('./pages/Competitors'))
const RivalPage = lazy(() => import('./pages/Competitors').then((m) => ({ default: m.RivalPage })))
const FixesPage = lazy(() => import('./pages/RatingPages').then((m) => ({ default: m.FixesPage })))
const SourcesPage = lazy(() => import('./pages/RatingPages').then((m) => ({ default: m.SourcesPage })))
const RunsPage = lazy(() => import('./pages/Runs'))
const RunLivePage = lazy(() => import('./pages/Runs').then((m) => ({ default: m.RunLivePage })))
const DraftPage = lazy(() => import('./pages/Drafts').then((m) => ({ default: m.DraftPage })))
const DraftsPage = lazy(() => import('./pages/Drafts').then((m) => ({ default: m.DraftsPage })))
const BillingPage = lazy(() => import('./pages/Billing'))
const OnboardingPage = lazy(() => import('./pages/Onboarding'))
const AdminPage = lazy(() => import('./pages/Admin'))
const PerceptionPage = lazy(() => import('./pages/Perception'))
const ProfilePage = lazy(() => import('./pages/Account').then((m) => ({ default: m.ProfilePage })))
const SettingsPage = lazy(() => import('./pages/Account').then((m) => ({ default: m.SettingsPage })))
// Dev only, and LAZY on purpose. A static import did not shake out: the module
// installs a fetch stub at load, so the bundler kept it and the fixture's own
// data ("Bike Gallery") shipped to customers in the production bundle. Behind a
// dynamic import in a branch that folds to `false`, the call never exists in a
// production build and neither does the chunk — asserted in the bundle by
// scripts/no-fixture.mjs, not assumed.
const FixturePage = import.meta.env.DEV ? lazy(() => import('./pages/Fixture')) : null

// The public shell knows whether you are signed in, so a customer who lands
// on the marketing page sees their dashboard, not a login button.
function PublicShell() {
  const [session, setSession] = useState<Me | null>(null)
  useEffect(() => {
    let cancelled = false
    fetchMe().then((m) => { if (!cancelled) setSession(m) }).catch(() => {})
    return () => { cancelled = true }
  }, [])
  // Every public route wears the landing's header and footer. The landing
  // renders its own inside its single `.wk-landing` element; the others get
  // the same components in a wrapper of their own, because the design's CSS is
  // scoped under that class. Only the chrome goes inside it — the page between
  // is MUI and must not inherit the landing's element rules.
  const own = useLocation().pathname === '/'
  if (own) return <SessionCtx.Provider value={session}><Outlet /></SessionCtx.Provider>

  return (
    <SessionCtx.Provider value={session}>
      <Box className="wk-landing"><SiteHeader session={session} /></Box>
      <Box component="main" sx={{ ...boxSx, pt: 'clamp(2.5rem, 5vw, 4.5rem)', pb: 'clamp(4rem, 8vw, 7rem)' }}>
        <Outlet />
      </Box>
      <Box className="wk-landing"><SiteFooter /></Box>
    </SessionCtx.Provider>
  )
}

// React Router pushes the URL without the browser's native anchor jump, so a
// link to /#pricing changed the address and scrolled nowhere. This scrolls on
// every navigation: to the named element when there is a hash, retrying for
// a moment so a page that renders after a fetch still lands, else to the top.
// The tab's title is a per-screen fact, set at the router so no page has to
// remember and the next route added inherits it. See title.ts.
function RouteTitle() {
  useRouteTitle()
  return null
}

function ScrollOnNavigate() {
  const { pathname, hash, key } = useLocation()
  useEffect(() => {
    if (!hash) {
      window.scrollTo({ top: 0 })
      return
    }
    const id = decodeURIComponent(hash.slice(1))
    const behavior = matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth'
    let tries = 0
    const timer = setInterval(() => {
      const el = document.getElementById(id)
      if (el) el.scrollIntoView({ behavior, block: 'start' })
      if (el || ++tries > 20) clearInterval(timer)
    }, 50)
    return () => clearInterval(timer)
  }, [pathname, hash, key])
  return null
}

export default function App() {
  const isApp = useLocation().pathname.startsWith('/app')
  const [stored, setStored] = useState(readStoredMode)
  const toggle = useCallback(() => setStored((d) => {
    storeMode(!d)
    return !d
  }), [])

  // Only the signed-in app follows the stored preference; everything public is
  // light, so a buyer never lands on a black sales page.
  const dark = isApp && stored
  const theme = useMemo(() => makeTheme(dark), [dark])

  return (
    <ThemeModeCtx.Provider value={{ dark: stored, toggle }}>
      <ThemeProvider theme={theme}>
        <CssBaseline />
        <RouteTitle />
        <ScrollOnNavigate />
        {/* Before the routes, so a keyboard reaches the question first rather
            than after a whole page of links. It draws itself at the foot of
            the screen and disappears the moment it is answered either way. */}
        <ConsentBanner />
        <Routes>
          <Route element={<PublicShell />}>
            <Route path="/" element={<Landing />} />
            <Route path="/r/:slug" element={<Suspense fallback={null}><ResultPage /></Suspense>} />
            <Route path="/r/:slug/full" element={<Suspense fallback={null}><FullReportPage /></Suspense>} />
            <Route path="/login" element={<AuthPage mode="login" />} />
            <Route path="/signup" element={<AuthPage mode="signup" />} />
            <Route path="/auth/magic" element={<MagicVerifyPage />} />
            {/* The footer has linked to both of these since the chrome came
                out of Landing.tsx, and neither had a route: spa() answered
                index.html for them, so /privacy and /terms were the marketing
                page under a 200. They sit inside PublicShell so they wear the
                landing's header and footer like the auth pages do. */}
            <Route path="/privacy" element={<PrivacyPage />} />
            <Route path="/terms" element={<TermsPage />} />
            <Route path="/about" element={<AboutPage />} />
            {FEATURES.map((f) => <Route key={f.path} path={f.path} element={<FeaturePage />} />)}
            <Route path="/blog" element={<BlogIndex />} />
            <Route path="/blog/:slug" element={<BlogPost />} />
            {/* Every public path that matches nothing. Inside PublicShell, so
                it wears the landing's header and footer like the auth pages
                do — without the landing's own files being touched. */}
            <Route path="*" element={<PublicNotFound />} />
          </Route>
          <Route path="/app" element={<Suspense fallback={null}><AppLayout /></Suspense>}>
            <Route index element={<Overview />} />
            {FixturePage && (
              <Route path="__fixture" element={<Suspense fallback={null}><FixturePage /></Suspense>} />
            )}
            <Route path="queries" element={<QueriesPage />} />
            <Route path="competitors" element={<CompetitorsPage />} />
            <Route path="competitors/:name" element={<RivalPage />} />
            <Route path="sources" element={<SourcesPage />} />
            <Route path="perception" element={<PerceptionPage />} />
            <Route path="fixes" element={<FixesPage />} />
            <Route path="drafts" element={<DraftsPage />} />
            <Route path="drafts/:id" element={<DraftPage />} />
            <Route path="runs" element={<RunsPage />} />
            {/* The live run, and the page a finished onboarding lands on. */}
            <Route path="runs/:id" element={<RunLivePage />} />
            <Route path="runs/:id/report" element={<RunReportPage />} />
            <Route path="onboarding" element={<OnboardingPage />} />
            <Route path="profile" element={<ProfilePage />} />
            <Route path="settings" element={<SettingsPage />} />
            <Route path="billing" element={<BillingPage />} />
            <Route path="admin" element={<AdminPage />} />
            {/* Unmatched under /app. Inside AppLayout, so the rail and the
                account stay put: this reader is signed in and one click from
                their own screens. */}
            <Route path="*" element={<AppNotFound />} />
          </Route>
        </Routes>
      </ThemeProvider>
    </ThemeModeCtx.Provider>
  )
}

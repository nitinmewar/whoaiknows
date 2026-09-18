import { useCallback, useEffect, useMemo, useState } from 'react'
import { Outlet, Route, Routes, Link as RouterLink, useLocation } from 'react-router-dom'
import { ThemeProvider, CssBaseline, Box, Button, Container, Link, Stack, Typography } from '@mui/material'
import { ThemeModeCtx, makeTheme, readStoredMode, storeMode } from './theme'
import { me as fetchMe, type Me } from './api'
import { SessionCtx } from './session'
import { EngineName, engineOrder } from './components/EngineLogo'
import Landing from './pages/Landing'
import ResultPage from './pages/Result'
import FullReportPage, { RunReportPage } from './pages/FullReport'
import AuthPage from './pages/Auth'
import MagicVerifyPage from './pages/MagicVerify'
import AppLayout from './AppLayout'
import Overview from './pages/Overview'
import { QueriesPage } from './pages/Lists'
import CompetitorsPage from './pages/Competitors'
import { FixesPage, SourcesPage } from './pages/RatingPages'
import RunsPage from './pages/Runs'
import { DraftPage, DraftsPage } from './pages/Drafts'
import BillingPage from './pages/Billing'
import AdminPage from './pages/Admin'
import PerceptionPage from './pages/Perception'

const MAX = 1120

function Wordmark({ size = 15 }: { size?: number }) {
  return (
    <Link component={RouterLink} to="/" underline="none" color="text.primary" sx={{ fontWeight: 600, fontSize: size, letterSpacing: '-0.01em' }}>
      Who AI Knows
    </Link>
  )
}

// The public shell knows whether you are signed in, so a customer who lands
// on the marketing page sees their dashboard, not a login button.
function PublicShell() {
  const [session, setSession] = useState<Me | null>(null)
  useEffect(() => {
    let cancelled = false
    fetchMe().then((m) => { if (!cancelled) setSession(m) }).catch(() => {})
    return () => { cancelled = true }
  }, [])
  // The landing carries its own header, footer and container, and is the page's
  // only <main>; every other public route gets the app's chrome, unchanged.
  const own = useLocation().pathname === '/'
  if (own) return <SessionCtx.Provider value={session}><Outlet /></SessionCtx.Provider>

  return (
    <SessionCtx.Provider value={session}>
      <Container maxWidth={false} sx={{ maxWidth: MAX }}>
        <Stack direction="row" component="header" sx={{ alignItems: 'center', justifyContent: 'space-between', height: 64, gap: 3 }}>
          <Wordmark />
          <Stack direction="row" sx={{ gap: 3, display: { xs: 'none', md: 'flex' } }}>
            <Link component={RouterLink} to="/#how" color="text.secondary" variant="body1">How it works</Link>
            <Link component={RouterLink} to="/#score" color="text.secondary" variant="body1">The score</Link>
            <Link component={RouterLink} to="/#questions" color="text.secondary" variant="body1">FAQ</Link>
            <Link component={RouterLink} to="/#pricing" color="text.secondary" variant="body1">Pricing</Link>
            <Link component={RouterLink} to="/#answers" color="text.secondary" variant="body1">Sample report</Link>
          </Stack>
          <Stack direction="row" sx={{ gap: 1 }}>
            {session ? (
              <Button component={RouterLink} to="/app" variant="contained" size="small">Dashboard</Button>
            ) : (
              <>
                <Button component={RouterLink} to="/login" variant="outlined" size="small">Log in</Button>
                <Button component={RouterLink} to="/" variant="contained" size="small">Rate my site</Button>
              </>
            )}
          </Stack>
        </Stack>
      </Container>
      <Container component="main" maxWidth={false} sx={{ maxWidth: MAX, py: { xs: 5, md: 7 } }}>
        <Outlet />
      </Container>
      <PublicFooter />
    </SessionCtx.Provider>
  )
}

const footerCols = [
  { label: 'Product', links: [['Free rating', '/'], ['How it works', '/#how'], ['The score', '/#score'], ['Pricing', '/#pricing'], ['Sample report', '/#answers'], ['FAQ', '/#questions']] },
  { label: 'Account', links: [['Log in', '/login'], ['Create an account', '/signup'], ['Dashboard', '/app']] },
]

function PublicFooter() {
  return (
    <Box component="footer" sx={{ borderTop: 1, borderColor: 'divider', mt: { xs: 6, md: 10 }, overflow: 'hidden' }}>
      <Container maxWidth={false} sx={{ maxWidth: MAX, pt: 6 }}>
        <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr 1fr', md: '2fr 1fr 1fr 1.2fr' }, gap: 4 }}>
          <Box sx={{ gridColumn: { xs: '1 / -1', md: 'auto' } }}>
            <Wordmark />
            <Typography variant="body2" color="text.secondary" sx={{ mt: 1, maxWidth: '34ch' }}>
              Measures how AI engines answer your buyers. Public result pages show the domain and the score, never your email.
            </Typography>
          </Box>
          {footerCols.map((c) => (
            <Box key={c.label}>
              <Typography variant="overline" component="p" color="text.secondary">{c.label}</Typography>
              <Stack sx={{ gap: 1, mt: 1.25 }}>
                {c.links.map(([label, to]) => (
                  <Link key={label} component={RouterLink} to={to} color="text.primary" variant="body1">{label}</Link>
                ))}
              </Stack>
            </Box>
          ))}
          <Box>
            <Typography variant="overline" component="p" color="text.secondary">Engines we ask</Typography>
            <Stack sx={{ gap: 1, mt: 1.25 }}>
              {engineOrder.map((e) => (
                <Box key={e} sx={{ fontSize: 14 }}><EngineName engine={e} size={16} /></Box>
              ))}
            </Stack>
          </Box>
        </Box>
        <Typography
          aria-hidden
          sx={{
            fontSize: 'clamp(48px, 13vw, 168px)', fontWeight: 600, letterSpacing: '-0.05em', lineHeight: 0.8,
            opacity: 0.06, mt: 6, whiteSpace: 'nowrap', userSelect: 'none',
            textAlign: 'center', transform: 'translateY(20%)',
          }}
        >
          WHO AI KNOWS
        </Typography>
      </Container>
    </Box>
  )
}

// React Router pushes the URL without the browser's native anchor jump, so a
// link to /#pricing changed the address and scrolled nowhere. This scrolls on
// every navigation: to the named element when there is a hash, retrying for
// a moment so a page that renders after a fetch still lands, else to the top.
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
        <ScrollOnNavigate />
        <Routes>
          <Route element={<PublicShell />}>
            <Route path="/" element={<Landing />} />
            <Route path="/r/:slug" element={<ResultPage />} />
            <Route path="/r/:slug/full" element={<FullReportPage />} />
            <Route path="/login" element={<AuthPage mode="login" />} />
            <Route path="/signup" element={<AuthPage mode="signup" />} />
            <Route path="/auth/magic" element={<MagicVerifyPage />} />
          </Route>
          <Route path="/app" element={<AppLayout />}>
            <Route index element={<Overview />} />
            <Route path="queries" element={<QueriesPage />} />
            <Route path="competitors" element={<CompetitorsPage />} />
            <Route path="sources" element={<SourcesPage />} />
            <Route path="perception" element={<PerceptionPage />} />
            <Route path="fixes" element={<FixesPage />} />
            <Route path="drafts" element={<DraftsPage />} />
            <Route path="drafts/:id" element={<DraftPage />} />
            <Route path="runs" element={<RunsPage />} />
            <Route path="runs/:id/report" element={<RunReportPage />} />
            <Route path="billing" element={<BillingPage />} />
            <Route path="admin" element={<AdminPage />} />
          </Route>
        </Routes>
      </ThemeProvider>
    </ThemeModeCtx.Provider>
  )
}

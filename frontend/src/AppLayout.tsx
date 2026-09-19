import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from 'react'
import { Link as RouterLink, NavLink, Outlet, useNavigate } from 'react-router-dom'
import { Alert, Box, Button, CircularProgress, Container, Stack, Typography } from '@mui/material'
import GridViewRoundedIcon from '@mui/icons-material/GridViewRounded'
import FormatListBulletedRoundedIcon from '@mui/icons-material/FormatListBulletedRounded'
import GroupsRoundedIcon from '@mui/icons-material/GroupsRounded'
import MonitorHeartRoundedIcon from '@mui/icons-material/MonitorHeartRounded'
import PublicRoundedIcon from '@mui/icons-material/PublicRounded'
import SentimentSatisfiedRoundedIcon from '@mui/icons-material/SentimentSatisfiedRounded'
import BoltRoundedIcon from '@mui/icons-material/BoltRounded'
import HistoryRoundedIcon from '@mui/icons-material/HistoryRounded'
import CreditCardRoundedIcon from '@mui/icons-material/CreditCardRounded'
import DarkModeOutlinedIcon from '@mui/icons-material/DarkModeOutlined'
import LightModeOutlinedIcon from '@mui/icons-material/LightModeOutlined'
import { ApiError, fullHref, getLatest, me as fetchMe, type Latest, type Me } from './api'
import { BrandMark, Tag } from './components/ui'
import { boxSx, useThemeMode, useTokens } from './theme'

type Ctx = { me: Me; reload: () => Promise<void> }
const AppCtx = createContext<Ctx | null>(null)

// useApp is the signed-in account, loaded once by the layout. Pages read it
// from context instead of refetching on every route change.
export function useApp(): Ctx {
  const ctx = useContext(AppCtx)
  if (!ctx) throw new Error('useApp must be used inside AppLayout')
  return ctx
}

// useSiteRating loads what every detail page renders: the newest finished
// tracked run, or the free rating the site was claimed from. `missing` means
// the site has neither yet, `row` is null while loading, and `full` is where
// this rating's full report lives.
export function useSiteRating(): { row: Latest | null; full: string; missing: boolean; err: string | null } {
  const { me } = useApp()
  const siteID = me.site?.id ?? 0
  const [row, setRow] = useState<Latest | null>(null)
  const [missing, setMissing] = useState(false)
  const [err, setErr] = useState<string | null>(null)
  useEffect(() => {
    if (!siteID) return
    let cancelled = false
    getLatest()
      .then((r) => { if (!cancelled) { setRow(r); setMissing(false) } })
      .catch((x) => {
        if (cancelled) return
        if (x instanceof ApiError && x.status === 404) setMissing(true)
        else setErr('Could not load your rating. Try again in a moment.')
      })
    return () => { cancelled = true }
  }, [siteID])
  return { row, full: row ? fullHref(row) : '', missing, err }
}

// Items without a route are shown so the shape of the product is visible, but
// they are not links: a nav item that lands on a blank page is worse than one
// that says it is not ready.
const groups: { label: string; items: { label: string; to?: string; icon: ReactNode; end?: boolean }[] }[] = [
  {
    label: 'General',
    items: [
      { label: 'Overview', to: '/app', end: true, icon: <GridViewRoundedIcon /> },
      { label: 'Queries', to: '/app/queries', icon: <FormatListBulletedRoundedIcon /> },
      { label: 'Competitors', to: '/app/competitors', icon: <GroupsRoundedIcon /> },
      { label: 'Sources', to: '/app/sources', icon: <PublicRoundedIcon /> },
      { label: 'Perception', to: '/app/perception', icon: <SentimentSatisfiedRoundedIcon /> },
    ],
  },
  { label: 'Optimize', items: [{ label: 'Fixes', to: '/app/fixes', icon: <BoltRoundedIcon /> }, { label: 'Runs', to: '/app/runs', icon: <HistoryRoundedIcon /> }] },
  { label: 'Account', items: [{ label: 'Billing', to: '/app/billing', icon: <CreditCardRoundedIcon /> }] },
]

function PlanBanner({ me }: { me: Me }) {
  const { plan_status, period_end, cancel_at_period_end } = me.user
  const on = period_end ? new Date(period_end).toLocaleDateString(undefined, { day: 'numeric', month: 'long', year: 'numeric' }) : ''
  if (plan_status === 'canceled') {
    return <Alert severity="info" sx={{ mb: 2 }}>Your plan has ended{on && ` on ${on}`}. Your reports stay available; weekly tracking is paused until you subscribe again.</Alert>
  }
  if (plan_status === 'past_due') {
    return <Alert severity="warning" sx={{ mb: 2 }} action={<Button component={RouterLink} to="/app/billing" size="small" variant="contained" sx={{ flex: 'none' }}>Update card</Button>}>Your last payment did not go through. Update your card to keep weekly tracking running.</Alert>
  }
  if (cancel_at_period_end && on) {
    return <Alert severity="info" sx={{ mb: 2 }}>Your plan ends on {on}. Tracking continues until then.</Alert>
  }
  return null
}

const itemSx = {
  display: 'flex', alignItems: 'center', gap: 1.25, minHeight: 34, px: 1, borderRadius: '6px',
  border: 1, borderColor: 'transparent', color: 'text.secondary', fontSize: 14, whiteSpace: 'nowrap',
  '& svg': { fontSize: 16 },
}

// The account foot: who is signed in, and the one preference the app keeps.
// "Dark" used to sit in the nav list between Billing and Admin as though it
// were a page you could open, and the only sign of a user anywhere was the
// monogram at the top — which is the site's, not theirs.
function Account({ me }: { me: Me }) {
  const t = useTokens()
  const { dark, toggle } = useThemeMode()
  return (
    <Box sx={{
      mt: { md: 2 }, pt: { md: 1.5 }, borderTop: { md: 1 }, borderColor: { md: 'divider' },
      display: 'flex', alignItems: 'center', gap: 1, minWidth: 0,
    }}>
      <Box sx={{ minWidth: 0, flex: 1, display: { xs: 'none', md: 'block' } }}>
        <Typography variant="caption" color="text.secondary" component="p" sx={{ lineHeight: 1.3 }}>Signed in</Typography>
        <Typography noWrap sx={{ fontSize: 13, lineHeight: 1.3 }} title={me.user.email}>{me.user.email}</Typography>
      </Box>
      <Box
        component="button"
        type="button"
        onClick={toggle}
        aria-pressed={dark}
        aria-label={dark ? 'Switch to the light theme' : 'Switch to the dark theme'}
        title={dark ? 'Light theme' : 'Dark theme'}
        sx={{
          width: 32, height: 32, flex: 'none', display: 'inline-grid', placeItems: 'center', borderRadius: '6px',
          border: 1, borderColor: 'divider', bgcolor: 'background.paper', color: 'text.secondary',
          cursor: 'pointer', '&:hover': { color: 'text.primary', borderColor: t.borderStrong },
          '& svg': { fontSize: 16 },
        }}
      >
        {dark ? <LightModeOutlinedIcon /> : <DarkModeOutlinedIcon />}
      </Box>
    </Box>
  )
}

function Sidebar({ me }: { me: Me }) {
  const t = useTokens()
  // The admin item exists only for accounts on the server's list; the API
  // answers 404 to everyone else, so the item is a courtesy, not the gate.
  const nav: typeof groups = me.user.admin
    ? groups.map((g) => g.label === 'Account' ? { ...g, items: [...g.items, { label: 'Admin', to: '/app/admin', icon: <MonitorHeartRoundedIcon /> }] } : g)
    : groups
  return (
    <Box component="nav" aria-label="Sections" sx={{
      display: 'flex', flexDirection: { xs: 'row', md: 'column' }, gap: { xs: 0.5, md: 0.25 },
      alignItems: { xs: 'center', md: 'stretch' },
      // The phone nav is a scroller, but a grid item keeps `min-width: auto`
      // and refuses to shrink below its content, so the row pushed the whole
      // document wider than the viewport instead of scrolling inside it.
      overflowX: { xs: 'auto', md: 'visible' }, whiteSpace: 'nowrap', minWidth: 0,
      borderBottom: { xs: 1, md: 0 }, borderColor: 'divider',
      pb: { xs: 1, md: 0 }, pr: { md: 2 },
      position: { md: 'sticky' }, top: { md: 12 }, alignSelf: { md: 'flex-start' },
    }}>
      {me.site && (
        <Stack direction="row" sx={{ alignItems: 'center', gap: 1.25, px: 1, py: 0.75, mb: { xs: 0, md: 1 }, mr: { xs: 1.5, md: 0 }, minWidth: 0 }}>
          <BrandMark name={me.site.domain} own size={22} />
          <Typography noWrap sx={{ fontWeight: 500, display: { xs: 'none', md: 'block' } }}>{me.site.domain}</Typography>
        </Stack>
      )}
      {nav.map((g) => (
        <Box key={g.label} sx={{ display: 'contents' }}>
          <Typography variant="overline" component="p" sx={{ px: 1, pt: 1.5, pb: 0.5, display: { xs: 'none', md: 'block' } }}>{g.label}</Typography>
          {g.items.map((item) => item.to ? (
            <NavLink key={item.label} to={item.to} end={item.end} style={{ textDecoration: 'none' }}>
              {({ isActive }) => (
                <Box sx={{
                  ...itemSx,
                  bgcolor: isActive ? t.sunken : 'transparent',
                  borderColor: 'transparent',
                  color: isActive ? 'text.primary' : 'text.secondary',
                  fontWeight: isActive ? 500 : 400,
                  '&:hover': { color: 'text.primary', bgcolor: t.sunken },
                }}>
                  {item.icon}{item.label}
                </Box>
              )}
            </NavLink>
          ) : (
            <Box key={item.label} sx={{ ...itemSx, color: 'text.disabled', justifyContent: 'space-between', display: { xs: 'none', md: 'flex' } }}>
              <Stack direction="row" sx={{ alignItems: 'center', gap: 1.25 }}>{item.icon}{item.label}</Stack>
              <Tag>soon</Tag>
            </Box>
          ))}
        </Box>
      ))}
      <Account me={me} />
    </Box>
  )
}

export default function AppLayout({ children }: { children?: ReactNode }) {
  const t = useTokens()
  const navigate = useNavigate()
  const [me, setMe] = useState<Me | null>(null)
  const [failed, setFailed] = useState(false)

  const load = useCallback(async () => {
    try {
      setMe(await fetchMe())
    } catch (x) {
      if (x instanceof ApiError && x.status === 401) {
        navigate(`/login?next=${encodeURIComponent(location.pathname + location.search)}`, { replace: true })
        return
      }
      setFailed(true)
    }
  }, [navigate])

  useEffect(() => {
    load()
  }, [load])

  if (failed) {
    return (
      <Container maxWidth={false} disableGutters sx={{ ...boxSx, py: 6 }}>
        <Stack spacing={2} sx={{ alignItems: 'flex-start' }}>
          <Typography variant="h3" component="h1">We could not load your account</Typography>
          <Button variant="contained" onClick={() => { setFailed(false); load() }}>Try again</Button>
        </Stack>
      </Container>
    )
  }
  if (!me) {
    return <Stack sx={{ alignItems: 'center', py: 10 }}><CircularProgress size={22} /></Stack>
  }

  return (
    <AppCtx.Provider value={{ me, reload: load }}>
      <Container maxWidth={false} disableGutters sx={{ ...boxSx, py: { xs: 2, md: 2.5 } }}>
        <Box sx={{ display: 'grid', gridTemplateColumns: { xs: 'minmax(0, 1fr)', md: '224px minmax(0, 1fr)' }, gap: { xs: 2, md: 4 } }}>
          {/* On a phone the nav is a horizontal scroller, and a scroller with
              nothing admitting it scrolls is the same bug the competitors
              board had. The fade is the affordance, and it is the one the
              Scroller uses so the two read as one idea. */}
          <Box sx={{
            minWidth: 0, position: { xs: 'relative', md: 'static' },
            '&::after': {
              content: { xs: '""', md: 'none' }, position: 'absolute', top: 0, bottom: 8, right: 0, width: 28,
              pointerEvents: 'none', background: `linear-gradient(to left, ${t.page}, ${t.page}00)`,
            },
          }}>
            <Sidebar me={me} />
          </Box>
          <Box sx={{ minWidth: 0 }}>
            <PlanBanner me={me} />
            {children ?? <Outlet />}
          </Box>
        </Box>
      </Container>
    </AppCtx.Provider>
  )
}

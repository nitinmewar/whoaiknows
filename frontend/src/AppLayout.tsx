import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from 'react'
import { NavLink, Outlet, useNavigate } from 'react-router-dom'
import { Alert, Box, Button, CircularProgress, Stack, Typography } from '@mui/material'
import { ApiError, me as fetchMe, type Me } from './api'
import { BrandMark } from './components/ui'

type Ctx = { me: Me; reload: () => Promise<void> }
const AppCtx = createContext<Ctx | null>(null)

// useApp is the signed-in account, loaded once by the layout. Pages read it
// from context instead of refetching on every route change.
export function useApp(): Ctx {
  const ctx = useContext(AppCtx)
  if (!ctx) throw new Error('useApp must be used inside AppLayout')
  return ctx
}

const sections = [
  { to: '/app', label: 'Overview', end: true },
  { to: '/app/queries', label: 'Queries' },
  { to: '/app/competitors', label: 'Competitors' },
  { to: '/app/runs', label: 'Runs' },
  { to: '/app/billing', label: 'Billing' },
]

function PlanBanner({ me }: { me: Me }) {
  const { plan_status, period_end, cancel_at_period_end } = me.user
  const on = period_end ? new Date(period_end).toLocaleDateString(undefined, { day: 'numeric', month: 'long', year: 'numeric' }) : ''
  if (plan_status === 'canceled') {
    return <Alert severity="info" variant="outlined" sx={{ mb: 3 }}>Your plan has ended{on && ` on ${on}`}. Your reports stay available; weekly tracking is paused until you subscribe again.</Alert>
  }
  if (plan_status === 'past_due') {
    return <Alert severity="warning" variant="outlined" sx={{ mb: 3 }}>Your last payment did not go through. Update your card in Billing to keep weekly tracking running.</Alert>
  }
  if (cancel_at_period_end && on) {
    return <Alert severity="info" variant="outlined" sx={{ mb: 3 }}>Your plan ends on {on}. Tracking continues until then.</Alert>
  }
  return null
}

function Sidebar({ me }: { me: Me }) {
  const site = me.site
  return (
    <Box component="nav" sx={{
      display: 'flex', flexDirection: { xs: 'row', md: 'column' }, gap: { xs: 0.5, md: 0.25 },
      alignItems: { xs: 'center', md: 'stretch' },
      overflowX: 'auto', whiteSpace: 'nowrap',
      borderBottom: { xs: 1, md: 0 }, borderRight: { md: 1 }, borderColor: { xs: 'divider', md: 'divider' },
      px: { xs: 0, md: 0 }, pr: { md: 3 }, pb: { xs: 1, md: 0 },
      position: { md: 'sticky' }, top: { md: 24 }, alignSelf: { md: 'flex-start' },
    }}>
      {site && (
        <Stack direction="row" sx={{ alignItems: 'center', gap: 1.25, mb: { xs: 0, md: 2.5 }, mr: { xs: 2, md: 0 }, minWidth: 0 }}>
          <BrandMark name={site.domain} index={0} size={24} />
          <Typography noWrap sx={{ fontWeight: 600, display: { xs: 'none', md: 'block' } }}>{site.domain}</Typography>
        </Stack>
      )}
      {sections.map((s) => (
        <NavLink key={s.to} to={s.to} end={s.end} style={{ textDecoration: 'none' }}>
          {({ isActive }) => (
            <Box sx={{
              px: { xs: 1.25, md: 1.5 }, py: 0.75, borderRadius: 2,
              bgcolor: isActive ? 'action.selected' : 'transparent',
              '&:hover': { bgcolor: 'action.hover' },
            }}>
              <Typography variant="body2" sx={{ fontWeight: isActive ? 600 : 400, color: isActive ? 'text.primary' : 'text.secondary' }}>
                {s.label}
              </Typography>
            </Box>
          )}
        </NavLink>
      ))}
    </Box>
  )
}

export default function AppLayout({ children }: { children?: ReactNode }) {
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
      <Stack spacing={2} sx={{ alignItems: 'flex-start' }}>
        <Typography variant="h2" component="h1">We could not load your account</Typography>
        <Button variant="contained" onClick={() => { setFailed(false); load() }}>Try again</Button>
      </Stack>
    )
  }
  if (!me) return <Stack sx={{ alignItems: 'center', py: 8 }}><CircularProgress /></Stack>

  return (
    <AppCtx.Provider value={{ me, reload: load }}>
      <Box sx={{ display: 'grid', gridTemplateColumns: { xs: 'minmax(0, 1fr)', md: '200px minmax(0, 1fr)' }, gap: { xs: 3, md: 5 } }}>
        <Sidebar me={me} />
        <Box sx={{ minWidth: 0 }}>
          <PlanBanner me={me} />
          {children ?? <Outlet />}
        </Box>
      </Box>
    </AppCtx.Provider>
  )
}

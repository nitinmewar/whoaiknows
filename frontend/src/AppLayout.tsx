import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from 'react'
import { NavLink, Outlet, useNavigate } from 'react-router-dom'
import { Alert, Box, Button, CircularProgress, Stack, Typography } from '@mui/material'
import { ApiError, me as fetchMe, type Me } from './api'

type Ctx = { me: Me; reload: () => Promise<void> }
const AppCtx = createContext<Ctx | null>(null)

// useApp is the signed-in user, loaded once by the layout. Pages call it
// instead of fetching /api/me again on every route change.
export function useApp(): Ctx {
  const ctx = useContext(AppCtx)
  if (!ctx) throw new Error('useApp must be used inside AppLayout')
  return ctx
}

const nav = [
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
    return <Alert severity="info" variant="outlined" sx={{ mb: 3 }}>Your plan has ended{on && ` (${on})`}. Your reports stay available; weekly tracking is paused until you subscribe again.</Alert>
  }
  if (plan_status === 'past_due') {
    return <Alert severity="warning" variant="outlined" sx={{ mb: 3 }}>Your last payment did not go through. Update your card in Billing to keep weekly tracking running.</Alert>
  }
  if (cancel_at_period_end && on) {
    return <Alert severity="info" variant="outlined" sx={{ mb: 3 }}>Your plan ends on {on}. Tracking continues until then.</Alert>
  }
  return null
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
        <Button variant="outlined" onClick={() => { setFailed(false); load() }}>Try again</Button>
      </Stack>
    )
  }
  if (!me) {
    return (
      <Stack sx={{ alignItems: 'center', py: 8 }}><CircularProgress /></Stack>
    )
  }

  return (
    <AppCtx.Provider value={{ me, reload: load }}>
      <Box sx={{ display: 'grid', gridTemplateColumns: { xs: 'minmax(0, 1fr)', md: '180px minmax(0, 1fr)' }, gap: { xs: 3, md: 6 } }}>
        <Box component="nav" sx={{
          display: 'flex', flexDirection: { xs: 'row', md: 'column' }, gap: { xs: 2.5, md: 1 },
          overflowX: 'auto', whiteSpace: 'nowrap',
          borderBottom: { xs: 1, md: 0 }, borderColor: 'divider', pb: { xs: 1.5, md: 0 },
        }}>
          {nav.map((n) => (
            <NavLink key={n.to} to={n.to} end={n.end} style={{ textDecoration: 'none' }}>
              {({ isActive }) => (
                <Typography variant="body2" sx={{ fontWeight: isActive ? 600 : 400, color: isActive ? 'text.primary' : 'text.secondary' }}>
                  {n.label}
                </Typography>
              )}
            </NavLink>
          ))}
        </Box>
        <Box sx={{ minWidth: 0 }}>
          <PlanBanner me={me} />
          {children ?? <Outlet />}
        </Box>
      </Box>
    </AppCtx.Provider>
  )
}

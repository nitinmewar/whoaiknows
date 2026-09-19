import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from 'react'
import { Link as RouterLink, NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom'
import { Alert, Box, Button, CircularProgress, Divider, Drawer, ListItemIcon, Menu, MenuItem, Stack, Typography } from '@mui/material'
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
import PersonOutlineRoundedIcon from '@mui/icons-material/PersonOutlineRounded'
import MenuRoundedIcon from '@mui/icons-material/MenuRounded'
import LogoutRoundedIcon from '@mui/icons-material/LogoutRounded'
import SettingsOutlinedIcon from '@mui/icons-material/SettingsOutlined'
import UnfoldMoreRoundedIcon from '@mui/icons-material/UnfoldMoreRounded'
import { ApiError, fullHref, getLatest, logout, me as fetchMe, type Latest, type Me } from './api'
import { SiteMark } from './components/ui'
import { useThemeMode, useTokens } from './theme'

type Ctx = { me: Me; reload: () => Promise<void> }
const AppCtx = createContext<Ctx | null>(null)

// The rail is a real one: a fixed, full-height surface of its own beside the
// page, not a short list of links floating on the same paper. 264px — openpanel
// runs 288 for fifteen destinations, we have seven plus a footer.
const RAIL = 264
// The phone's top bar, and the offset the sticky page header sits at under it.
const BAR = 52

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

// Two groups, broad → narrow: what the engines think of you, then what you do
// about it. Billing and Admin are not analytics surfaces and no longer sit in
// this list — they are account utilities and they live in the footer, which is
// where openpanel keeps its equivalents and where the org level keeps billing.
//
// Labels are sentence case on purpose: uppercase is worth about one appearance
// per page before it stops being a signal, and on these screens that one
// appearance is already spent on the record labels inside the panels.
const groups: { label: string; items: { label: string; to: string; icon: ReactNode; end?: boolean }[] }[] = [
  {
    label: 'Visibility',
    items: [
      { label: 'Overview', to: '/app', end: true, icon: <GridViewRoundedIcon /> },
      { label: 'Queries', to: '/app/queries', icon: <FormatListBulletedRoundedIcon /> },
      { label: 'Competitors', to: '/app/competitors', icon: <GroupsRoundedIcon /> },
      { label: 'Sources', to: '/app/sources', icon: <PublicRoundedIcon /> },
      { label: 'Perception', to: '/app/perception', icon: <SentimentSatisfiedRoundedIcon /> },
    ],
  },
  {
    label: 'Act',
    items: [
      { label: 'Fixes', to: '/app/fixes', icon: <BoltRoundedIcon /> },
      { label: 'Runs', to: '/app/runs', icon: <HistoryRoundedIcon /> },
    ],
  },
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

// `logout` had existed in api.ts since the endpoint was written and was called
// from nowhere, so a signed-in customer had no way to end their session.
//
// Leaving is a full page load rather than a client navigation: it is the one
// step that drops every cached account object at once — the layout's `me` and
// the public shell's session — so nothing can go on rendering as signed-in
// against a cookie the server has already cleared. Exported because the
// account menu and the Profile page both end the session, and two copies of
// this would drift.
export async function signOut() {
  try {
    await logout()
  } catch {
    // An expired or already-dead cookie is not a failure to sign out; the
    // user asked to leave and leaving is what happens either way.
  }
  window.location.assign('/')
}

const itemSx = {
  display: 'flex', alignItems: 'center', gap: 1.25, minHeight: 36, px: 1.25, borderRadius: '6px',
  color: 'text.secondary', fontSize: 14, whiteSpace: 'nowrap', textDecoration: 'none',
  '& svg': { fontSize: 18 },
}

// The footer's utility cells: equal widths, one rule between them, the whole
// row sitting on a rule of its own. openpanel's footer is exactly this — a
// border-t row of equal 48px cells, each border-r — and it is what stops a
// theme toggle from sitting in the nav list as though it were a page you could
// open.
function Cell({ children, label, to, onClick, active }: {
  children: ReactNode; label: string; to?: string; onClick?: () => void; active?: boolean
}) {
  const t = useTokens()
  const sx = {
    flex: 1, minWidth: 0, height: 48, display: 'flex', alignItems: 'center', justifyContent: 'center',
    gap: 0.75, border: 0, borderRight: 1, borderColor: 'divider', borderStyle: 'solid',
    bgcolor: active ? t.sunken : 'transparent', color: active ? 'text.primary' : 'text.secondary',
    font: 'inherit', fontSize: 12, cursor: 'pointer', textDecoration: 'none',
    '&:last-of-type': { borderRight: 0 },
    '&:hover': { color: 'text.primary', bgcolor: t.sunken },
    '& svg': { fontSize: 16 },
  }
  if (to) return <Box component={RouterLink} to={to} aria-label={label} sx={sx}>{children}</Box>
  return <Box component="button" type="button" onClick={onClick} aria-label={label} sx={sx}>{children}</Box>
}

// The three bands: identity, the nav, the account. Shared by the fixed desktop
// rail and the phone's drawer, so the two cannot drift.
function RailBands({ me, onNavigate }: { me: Me; onNavigate?: () => void }) {
  const t = useTokens()
  const { dark, toggle } = useThemeMode()
  const billing = useLocation().pathname === '/app/billing'
  const admin = useLocation().pathname === '/app/admin'
  const [menu, setMenu] = useState<HTMLElement | null>(null)

  return (
    <>
      {/* Identity. One site per account, so this is static identity and not a
          dropdown with a single row in it — but it is the slot a switcher goes
          in the day a second site exists. */}
      <Box sx={{
        height: 56, flex: 'none', display: 'flex', alignItems: 'center', gap: 1.25, px: 2,
        borderBottom: 1, borderColor: 'divider', minWidth: 0,
      }}>
        {me.site ? (
          <>
            <SiteMark domain={me.site.domain} size={22} />
            <Typography noWrap sx={{ fontWeight: 500, minWidth: 0 }} title={me.site.domain}>{me.site.domain}</Typography>
          </>
        ) : (
          <Typography noWrap sx={{ fontWeight: 500, color: 'text.secondary' }}>Who AI Knows</Typography>
        )}
      </Box>

      {/* Nav. The band that scrolls when the list outgrows the viewport. */}
      <Box component="nav" aria-label="Sections" sx={{ flex: 1, overflowY: 'auto', p: 1.5, minWidth: 0 }}>
        {groups.map((g) => (
          <Box key={g.label} sx={{ '& + &': { mt: 2 } }}>
            <Typography component="p" sx={{ px: 1.25, mb: 0.5, fontSize: 13, fontWeight: 500, color: 'text.secondary' }}>
              {g.label}
            </Typography>
            {g.items.map((item) => (
              <NavLink key={item.label} to={item.to} end={item.end} onClick={onNavigate} style={{ textDecoration: 'none' }}>
                {({ isActive }) => (
                  <Box sx={{
                    ...itemSx,
                    bgcolor: isActive ? t.sunken : 'transparent',
                    color: isActive ? 'text.primary' : 'text.secondary',
                    fontWeight: isActive ? 500 : 400,
                    '&:hover': { color: 'text.primary', bgcolor: t.sunken },
                  }}>
                    {item.icon}{item.label}
                  </Box>
                )}
              </NavLink>
            ))}
          </Box>
        ))}
      </Box>

      {/* The account foot. The fade admits the nav above it scrolls. */}
      <Box sx={{ flex: 'none', position: 'relative', minWidth: 0 }}>
        <Box aria-hidden sx={{
          position: 'absolute', left: 0, right: 0, top: -32, height: 32, pointerEvents: 'none',
          background: `linear-gradient(to top, ${t.card}, ${t.card}00)`,
        }} />
        {/* The account, on the row that names it. Sign out used to sit here
            bare beside the address, which put the one irreversible control on
            the rail at all times and left nowhere for the settings that had no
            home. The row is the trigger; the double chevron is the affordance
            every switcher in the cross-product pass uses. */}
        <Box
          component="button"
          type="button"
          onClick={(e) => setMenu(e.currentTarget)}
          aria-haspopup="menu"
          aria-expanded={!!menu}
          aria-label={`Account: ${me.user.email}`}
          sx={{
            display: 'flex', alignItems: 'center', gap: 1, px: 1.5, height: 44, width: '100%',
            border: 0, borderTop: 1, borderStyle: 'solid', borderColor: 'divider',
            bgcolor: menu ? t.sunken : 'transparent', color: 'text.secondary',
            font: 'inherit', fontSize: 13, cursor: 'pointer', textAlign: 'left', minWidth: 0,
            '&:hover': { color: 'text.primary', bgcolor: t.sunken },
          }}
        >
          <PersonOutlineRoundedIcon sx={{ fontSize: 16, flex: 'none' }} />
          <Box component="span" sx={{ flex: 1, minWidth: 0, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
            {me.user.email}
          </Box>
          <UnfoldMoreRoundedIcon sx={{ fontSize: 15, flex: 'none', opacity: 0.6 }} />
        </Box>
        <Menu
          anchorEl={menu}
          open={!!menu}
          onClose={() => setMenu(null)}
          // It sits at the bottom of the rail, so it opens upward over the nav
          // rather than off the bottom of the screen.
          anchorOrigin={{ vertical: 'top', horizontal: 'left' }}
          transformOrigin={{ vertical: 'bottom', horizontal: 'left' }}
          slotProps={{ paper: { sx: { width: RAIL - 24, borderRadius: '6px', border: 1, borderColor: 'divider', backgroundImage: 'none' } } }}
        >
          <MenuItem component={RouterLink} to="/app/profile" onClick={() => { setMenu(null); onNavigate?.() }}>
            <ListItemIcon><PersonOutlineRoundedIcon sx={{ fontSize: 17 }} /></ListItemIcon>
            Profile
          </MenuItem>
          <MenuItem component={RouterLink} to="/app/settings" onClick={() => { setMenu(null); onNavigate?.() }}>
            <ListItemIcon><SettingsOutlinedIcon sx={{ fontSize: 17 }} /></ListItemIcon>
            Settings
          </MenuItem>
          <Divider />
          <MenuItem onClick={signOut}>
            <ListItemIcon><LogoutRoundedIcon sx={{ fontSize: 17 }} /></ListItemIcon>
            Sign out
          </MenuItem>
        </Menu>
        <Box sx={{ display: 'flex', borderTop: 1, borderColor: 'divider' }}>
          <Cell label="Billing" to="/app/billing" active={billing}><CreditCardRoundedIcon />Billing</Cell>
          {/* The API answers 404 to everyone not on the server's list, so the
              cell is a courtesy and not the gate. */}
          {me.user.admin && <Cell label="Admin" to="/app/admin" active={admin}><MonitorHeartRoundedIcon />Admin</Cell>}
          <Cell label={dark ? 'Switch to the light theme' : 'Switch to the dark theme'} onClick={toggle}>
            {dark ? <LightModeOutlinedIcon /> : <DarkModeOutlinedIcon />}{dark ? 'Light' : 'Dark'}
          </Cell>
        </Box>
      </Box>
    </>
  )
}

export default function AppLayout({ children }: { children?: ReactNode }) {
  const t = useTokens()
  const navigate = useNavigate()
  const [me, setMe] = useState<Me | null>(null)
  const [failed, setFailed] = useState(false)
  const [open, setOpen] = useState(false)

  const load = useCallback(async () => {
    try {
      setMe(await fetchMe())
    } catch (x) {
      if (x instanceof ApiError && x.status === 401) {
        // Never fold /login back into its own `next`. The loader can fire
        // twice (StrictMode double-invokes the effect in dev), and the second
        // 401 reads the location the first one already replaced — which
        // produced /login?next=/login?next=/app and sent a signed-out
        // customer back to the login screen after logging in.
        // Already sitting on /login means the first pass has been here and
        // has already captured where we came from — so re-use that URL whole
        // rather than wrapping it again. Wrapping produced
        // /login?next=/login?next=/app; replacing it with a bare /login threw
        // the destination away instead.
        const here = location.pathname + location.search
        navigate(here.startsWith('/login') ? here : `/login?next=${encodeURIComponent(here)}`, { replace: true })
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
      <Stack spacing={2} sx={{ alignItems: 'flex-start', p: 4 }}>
        <Typography variant="h3" component="h1">We could not load your account</Typography>
        <Button variant="contained" onClick={() => { setFailed(false); load() }}>Try again</Button>
      </Stack>
    )
  }
  if (!me) {
    return <Stack sx={{ alignItems: 'center', py: 10 }}><CircularProgress size={22} /></Stack>
  }

  return (
    <AppCtx.Provider value={{ me, reload: load }}>
      {/* The rail. Fixed, the full height of the viewport, its own surface a
          step off the page, and a rule down its right edge. It used to be a
          494px list on transparent paper in a 1607px document. */}
      <Box
        data-rail="1"
        sx={{
          display: { xs: 'none', md: 'flex' }, flexDirection: 'column',
          position: 'fixed', top: 0, left: 0, zIndex: 20, width: RAIL, height: '100vh',
          bgcolor: 'background.paper', borderRight: 1, borderColor: 'divider',
        }}
      >
        <RailBands me={me} />
      </Box>

      {/* On a phone the same three bands slide over the page behind a scrim.
          MUI's Drawer carries the scrim, the focus trap and Escape; a
          hand-rolled panel carries none of them. */}
      <Drawer
        open={open}
        onClose={() => setOpen(false)}
        aria-label="Sections"
        sx={{ display: { xs: 'block', md: 'none' } }}
        slotProps={{ paper: { sx: { width: RAIL, bgcolor: 'background.paper', backgroundImage: 'none', display: 'flex', flexDirection: 'column' } } }}
      >
        <RailBands me={me} onNavigate={() => setOpen(false)} />
      </Drawer>

      <Box sx={{ pl: { md: `${RAIL}px` }, minWidth: 0 }}>
        <Box sx={{ px: { xs: 2, md: 3 }, pb: { xs: 4, md: 5 }, maxWidth: 1280, mx: 'auto', minWidth: 0 }}>
          {/* The phone's top bar: the drawer's handle, and the identity the
              rail carries everywhere else. Sticky, so the page header below
              lands under it rather than behind it. */}
          <Box sx={{
            display: { xs: 'flex', md: 'none' }, position: 'sticky', top: 0, zIndex: 4,
            alignItems: 'center', gap: 1.25, height: BAR, mx: -2, px: 1,
            borderBottom: 1, borderColor: 'divider', bgcolor: t.page, minWidth: 0,
          }}>
            <Box
              component="button"
              type="button"
              onClick={() => setOpen(true)}
              aria-label="Open the sections menu"
              sx={{
                width: 36, height: 36, flex: 'none', display: 'inline-grid', placeItems: 'center',
                border: 0, bgcolor: 'transparent', color: 'text.primary', cursor: 'pointer', borderRadius: '6px',
                '&:hover': { bgcolor: t.sunken },
              }}
            >
              <MenuRoundedIcon sx={{ fontSize: 20 }} />
            </Box>
            {me.site && <SiteMark domain={me.site.domain} size={20} />}
            <Typography noWrap sx={{ fontWeight: 500, minWidth: 0 }}>{me.site?.domain ?? 'Who AI Knows'}</Typography>
          </Box>
          <Box sx={{ pt: { xs: 0, md: 0 }, minWidth: 0 }}>
            <PlanBanner me={me} />
            {children ?? <Outlet />}
          </Box>
        </Box>
      </Box>
    </AppCtx.Provider>
  )
}

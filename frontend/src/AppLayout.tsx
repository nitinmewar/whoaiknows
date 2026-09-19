import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from 'react'
import { Link as RouterLink, NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom'
import {
  BoltIcon, ChevronsUpDownIcon, CreditCardIcon, HistoryIcon, LayoutGridIcon, ListIcon, LogOutIcon,
  MenuIcon, MoonIcon, SettingsIcon, SmileIcon, SunIcon, UserIcon, UsersIcon, ActivityIcon, GlobeIcon,
} from 'lucide-react'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Sheet, SheetContent, SheetTitle } from '@/components/ui/sheet'
import { cn } from '@/lib/utils'
import { ApiError, fullHref, getLatest, logout, me as fetchMe, type Latest, type Me } from './api'
import { SiteMark } from './components/ui'
import { useThemeMode } from './theme'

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
      { label: 'Overview', to: '/app', end: true, icon: <LayoutGridIcon /> },
      { label: 'Queries', to: '/app/queries', icon: <ListIcon /> },
      { label: 'Competitors', to: '/app/competitors', icon: <UsersIcon /> },
      { label: 'Sources', to: '/app/sources', icon: <GlobeIcon /> },
      { label: 'Perception', to: '/app/perception', icon: <SmileIcon /> },
    ],
  },
  {
    label: 'Act',
    items: [
      { label: 'Fixes', to: '/app/fixes', icon: <BoltIcon /> },
      { label: 'Runs', to: '/app/runs', icon: <HistoryIcon /> },
    ],
  },
]

function PlanBanner({ me }: { me: Me }) {
  const { plan_status, period_end, cancel_at_period_end } = me.user
  const on = period_end ? new Date(period_end).toLocaleDateString(undefined, { day: 'numeric', month: 'long', year: 'numeric' }) : ''
  if (plan_status === 'canceled') {
    return (
      <Alert className="mb-4">
        <AlertDescription>
          Your plan has ended{on && ` on ${on}`}. Your reports stay available; weekly tracking is paused until you subscribe again.
        </AlertDescription>
      </Alert>
    )
  }
  if (plan_status === 'past_due') {
    return (
      <Alert className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <AlertDescription>
          Your last payment did not go through. Update your card to keep weekly tracking running.
        </AlertDescription>
        <Button asChild size="sm"><RouterLink to="/app/billing">Update card</RouterLink></Button>
      </Alert>
    )
  }
  if (cancel_at_period_end && on) {
    return <Alert className="mb-4"><AlertDescription>Your plan ends on {on}. Tracking continues until then.</AlertDescription></Alert>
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

// The footer's utility cells: equal widths, one rule between them, the whole
// row sitting on a rule of its own. openpanel's footer is exactly this — a
// border-t row of equal 48px cells, each border-r — and it is what stops a
// theme toggle from sitting in the nav list as though it were a page you could
// open.
function Cell({ children, label, to, onClick, active }: {
  children: ReactNode; label: string; to?: string; onClick?: () => void; active?: boolean
}) {
  const cls = cn(
    'flex h-12 min-w-0 flex-1 cursor-pointer items-center justify-center gap-1.5 border-0 border-r border-solid border-rule text-xs last-of-type:border-r-0',
    // See IconButtonSquare in components/ui.tsx for why the `!` is here.
    'hover:bg-sunken hover:text-ink [&_svg]:size-4!',
    active ? 'bg-sunken text-ink' : 'text-muted-foreground'
  )
  if (to) return <RouterLink to={to} aria-label={label} className={cls}>{children}</RouterLink>
  return <button type="button" onClick={onClick} aria-label={label} className={cls}>{children}</button>
}

// The three bands: identity, the nav, the account. Shared by the fixed desktop
// rail and the phone's sheet, so the two cannot drift.
function RailBands({ me, onNavigate }: { me: Me; onNavigate?: () => void }) {
  const { dark, toggle } = useThemeMode()
  const path = useLocation().pathname

  return (
    <>
      {/* Identity. One site per account, so this is static identity and not a
          dropdown with a single row in it — but it is the slot a switcher goes
          in the day a second site exists. */}
      <div className="flex h-14 min-w-0 flex-none items-center gap-2.5 border-b border-rule px-4">
        {me.site ? (
          <>
            <SiteMark domain={me.site.domain} size={22} />
            <span className="min-w-0 truncate font-medium" title={me.site.domain}>{me.site.domain}</span>
          </>
        ) : (
          <span className="min-w-0 truncate font-medium text-muted-foreground">Who AI Knows</span>
        )}
      </div>

      {/* Nav. The band that scrolls when the list outgrows the viewport. */}
      <nav aria-label="Sections" className="min-w-0 flex-1 overflow-y-auto p-3">
        {groups.map((g, i) => (
          <div key={g.label} className={cn('min-w-0', i && 'mt-4')}>
            <p className="mb-1 px-2.5 text-[13px] font-medium text-muted-foreground">{g.label}</p>
            {g.items.map((item) => (
              <NavLink
                key={item.label}
                to={item.to}
                end={item.end}
                onClick={onNavigate}
                className={({ isActive }) => cn(
                  'flex min-h-9 items-center gap-2.5 whitespace-nowrap rounded-md px-2.5 text-sm no-underline',
                  'hover:bg-sunken hover:text-ink [&_svg]:size-[18px]! [&_svg]:flex-none',
                  isActive ? 'bg-sunken font-medium text-ink' : 'text-muted-foreground'
                )}
              >
                {item.icon}{item.label}
              </NavLink>
            ))}
          </div>
        ))}
      </nav>

      {/* The account foot. The fade admits the nav above it scrolls. */}
      <div className="relative min-w-0 flex-none">
        <div
          aria-hidden
          className="pointer-events-none absolute inset-x-0 -top-8 h-8"
          style={{ background: 'linear-gradient(to top, var(--wk-card), transparent)' }}
        />
        {/* The account, on the row that names it. Radix owns the menu now:
            focus moves into it on open and back to the trigger on close,
            Escape and type-ahead work, and the trigger carries aria-haspopup
            and aria-expanded without our writing them. */}
        <DropdownMenu>
          <DropdownMenuTrigger
            aria-label={`Account: ${me.user.email}`}
            className={cn(
              'flex h-11 w-full min-w-0 cursor-pointer items-center gap-2 border-0 border-t border-solid border-rule px-3',
              'text-left text-[13px] text-muted-foreground hover:bg-sunken hover:text-ink data-[state=open]:bg-sunken data-[state=open]:text-ink'
            )}
          >
            <UserIcon className="size-4 flex-none" />
            <span className="min-w-0 flex-1 truncate">{me.user.email}</span>
            <ChevronsUpDownIcon className="size-[15px] flex-none opacity-60" />
          </DropdownMenuTrigger>
          {/* It sits at the bottom of the rail, so it opens upward over the
              nav rather than off the bottom of the screen. */}
          <DropdownMenuContent side="top" align="start" style={{ width: RAIL - 24 }}>
            <DropdownMenuItem asChild onSelect={() => onNavigate?.()}>
              <RouterLink to="/app/profile"><UserIcon />Profile</RouterLink>
            </DropdownMenuItem>
            <DropdownMenuItem asChild onSelect={() => onNavigate?.()}>
              <RouterLink to="/app/settings"><SettingsIcon />Settings</RouterLink>
            </DropdownMenuItem>
            <DropdownMenuSeparator />
            <DropdownMenuItem onSelect={signOut}><LogOutIcon />Sign out</DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
        <div className="flex border-t border-rule">
          <Cell label="Billing" to="/app/billing" active={path === '/app/billing'}><CreditCardIcon />Billing</Cell>
          {/* The API answers 404 to everyone not on the server's list, so the
              cell is a courtesy and not the gate. */}
          {me.user.admin && <Cell label="Admin" to="/app/admin" active={path === '/app/admin'}><ActivityIcon />Admin</Cell>}
          <Cell label={dark ? 'Switch to the light theme' : 'Switch to the dark theme'} onClick={toggle}>
            {dark ? <SunIcon /> : <MoonIcon />}{dark ? 'Light' : 'Dark'}
          </Cell>
        </div>
      </div>
    </>
  )
}

export default function AppLayout({ children }: { children?: ReactNode }) {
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
        // rather than wrapping it again.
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
      <div className="flex flex-col items-start gap-4 p-8">
        <h1 className="text-xl font-medium">We could not load your account</h1>
        <Button onClick={() => { setFailed(false); load() }}>Try again</Button>
      </div>
    )
  }
  if (!me) {
    return (
      <div className="flex items-center justify-center py-20" role="status" aria-label="Loading your account">
        <span className="size-6 animate-spin rounded-full border-2 border-rule border-t-ink" />
      </div>
    )
  }

  return (
    <AppCtx.Provider value={{ me, reload: load }}>
      {/* The rail. Fixed, the full height of the viewport, its own surface a
          step off the page, and a rule down its right edge. It used to be a
          494px list on transparent paper in a 1607px document. */}
      <div
        data-rail="1"
        className="fixed left-0 top-0 z-20 hidden h-screen flex-col border-r border-rule bg-card md:flex"
        style={{ width: RAIL }}
      >
        <RailBands me={me} />
      </div>

      {/* On a phone the same three bands slide over the page behind a scrim.
          Radix's Dialog (shadcn's Sheet) carries the scrim, the focus trap and
          Escape, exactly as MUI's Drawer did; a hand-rolled panel carries none
          of them. */}
      <Sheet open={open} onOpenChange={setOpen}>
        <SheetContent side="left" className="flex flex-col gap-0 p-0 md:hidden" style={{ width: RAIL }}>
          <SheetTitle className="sr-only">Sections</SheetTitle>
          <RailBands me={me} onNavigate={() => setOpen(false)} />
        </SheetContent>
      </Sheet>

      <div className="min-w-0" style={{ paddingLeft: 'var(--wk-rail-pad, 0)' }}>
        <div className="mx-auto min-w-0 max-w-[1280px] px-4 pb-8 md:px-6 md:pb-10">
          {/* The phone's top bar: the sheet's handle, and the identity the
              rail carries everywhere else. Sticky, so the page header below
              lands under it rather than behind it. */}
          <div
            className="sticky top-0 z-[4] -mx-4 flex min-w-0 items-center gap-2.5 border-b border-rule bg-background px-2 md:hidden"
            style={{ height: BAR }}
          >
            <button
              type="button"
              onClick={() => setOpen(true)}
              aria-label="Open the sections menu"
              className="grid size-9 flex-none cursor-pointer place-items-center rounded-md text-ink hover:bg-sunken"
            >
              <MenuIcon className="size-5" />
            </button>
            {me.site && <SiteMark domain={me.site.domain} size={20} />}
            <span className="min-w-0 truncate font-medium">{me.site?.domain ?? 'Who AI Knows'}</span>
          </div>
          <div className="min-w-0">
            <PlanBanner me={me} />
            {children ?? <Outlet />}
          </div>
        </div>
      </div>
    </AppCtx.Provider>
  )
}

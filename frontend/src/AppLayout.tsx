import { Suspense, createContext, useCallback, useContext, useEffect, useRef, useState, type ReactNode } from 'react'
import { Link as RouterLink, NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom'
import {
  ActivityIcon, BoltIcon, CheckIcon, ChevronsUpDownIcon, CreditCardIcon, GlobeIcon, HistoryIcon,
  LayoutGridIcon, ListIcon, LogOutIcon, MenuIcon, MoonIcon, PlugZapIcon, PlusIcon, SettingsIcon, SmileIcon,
  SunIcon, UserIcon, UsersIcon,
} from 'lucide-react'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { busyAction } from './components/busy'
import { RouteEmpty } from './components/RouteEmpty'
import {
  Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle,
} from '@/components/ui/dialog'
import {
  DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Sheet, SheetContent, SheetTitle } from '@/components/ui/sheet'
import { cn } from '@/lib/utils'
import { ApiError, fullHref, getLatest, logout, me as fetchMe, type Latest, type Me } from './api'
import { lockedScreen, planMeta, type LockedScreen } from './plan'
import { SiteMark } from './components/ui'
import { Logo } from './components/Logo'
import ScreenEmpty from './components/app/ScreenEmpty'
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
      { label: 'Questions', to: '/app/queries', icon: <ListIcon /> },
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

// The banner is one of four surfaces that speak for a plan state; it reads
// the table rather than keeping its own opinion. It used to hand-roll copy
// for `canceled` and `past_due`, and that copy had already drifted away from
// what the server does.
function PlanBanner({ me }: { me: Me }) {
  const { banner } = planMeta(me.user)
  if (!banner) return null
  return (
    <Alert className={banner.cta ? 'mb-4 flex flex-wrap items-center justify-between gap-3' : 'mb-4'}>
      <AlertDescription>{banner.text}</AlertDescription>
      {banner.cta && (
        <Button asChild size="sm"><RouterLink to={banner.cta.to}>{banner.cta.label}</RouterLink></Button>
      )}
    </Alert>
  )
}

// The routes the empty screens do not cover. Everything else under /app
// gets `ScreenEmpty` for an account that has never paid: a page added
// without a thought about the plan lands on a locked screen, which is a
// complaint, where the other default is the product given away — which is
// what ten `authed` dashboard reads had been doing while the browser drew a
// lock over them.
//
// Each of these three is here because locking it would break the thing the
// paywall exists to produce. Billing is where every locked screen sends you.
// Profile is the password and the way out of the session, which is account
// security and was never sold. Admin is an operator screen the server
// answers 404 for anyway, and an operator with no plan still has to open it.
//
// Settings is not in this list and does not need to be: it dropped out of
// `lockedScreens` instead, because it is not an empty screen. It renders the
// account's own domain and the link to its public rating, both of which come
// from the open /api/me and both of which exist the moment a site is claimed.
// Drawing "there is nothing here" over a screen that has something on it is
// the lie this whole change is about. The one thing on it that needs a plan
// is saving a market (PUT /api/site/market is `everPaid`), so that control
// carries the paywall and the rest of the screen is simply the screen.
const openWithoutAPlan = ['/app/billing', '/app/profile', '/app/admin']

// Whether this route is drawn as its own empty state rather than run.
//
// The one exception is the Overview of an account with no site yet. That
// screen is the claim flow — ClaimCard for a free rating waiting to be
// attached, StartCard to rate a domain — and `POST /api/site` is deliberately
// open, so it is the one thing here a never-paid account can actually do.
// The wall this replaces covered it, which meant a new signup could not
// claim the rating it had signed up to keep: it met the offer instead, on
// the screen built to hand it over. Overview makes no gated call while
// `me.site` is null (useSiteRating returns early on a zero id), so it is
// safe to run and it is the honest first-run empty state.
// It returns the screen to draw, or null to run the route.
//
// A path that is no screen at all (/app/nope) is null however the plan
// stands: it is a not-found, and the catch-all route says so. A paywall
// answering for a typo would tell the reader the wrong thing about both.
function locked(me: Me, path: string): LockedScreen | null {
  if (!planMeta(me.user).neverPaid) return null
  if (openWithoutAPlan.includes(path)) return null
  if (path === '/app' && !me.site) return null
  return lockedScreen(path)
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

// Every floating menu in the rail is bound to the box of the control that
// opened it: same width, same left edge. The account popover used a fixed
// 240px against a 263px trigger anchored at x=0, so it sat flush against the
// viewport with no gutter on one side and an arbitrary 23px gap on the other.
// Radix publishes the trigger's width, so the menu can simply BE the trigger's
// box — which makes the relationship a number (leftDelta 0, rightDelta 0)
// instead of a look, and inherits the control's own 12px inset from the rail
// edge. `collisionPadding` is the floor: no edge of a floating surface touches
// the screen even if the rail is ever narrower than the menu.
const MENU = {
  align: 'start' as const,
  alignOffset: 0,
  sideOffset: 6,
  collisionPadding: 12,
  className: 'min-w-0',
  style: { width: 'var(--radix-dropdown-menu-trigger-width)' },
}

// Both rail controls wear the same shape: the system's 6px touch radius, the
// wash on hover and while open. The account row used to be a full-bleed square
// band flush to x=0, so opening it tinted a square block to the screen edge
// under a 6px floating card — two different objects claiming to be one. The
// rail's grammar is now: controls are inset and rounded (the switcher, the nav
// items, the account row); only the utility strip at the very bottom is
// full-bleed, because it is a strip and not a control.
const railControl =
  'flex w-full min-w-0 cursor-pointer items-center gap-2 rounded-md px-2 text-left ' +
  'hover:bg-sunken hover:text-ink data-[state=open]:bg-sunken data-[state=open]:text-ink'

// The footer's utility cells: equal widths, one rule between them, the whole
// row sitting on a rule of its own. openpanel's footer is exactly this — a
// border-t row of equal 48px cells, each border-r — and it is what stops a
// theme toggle from sitting in the nav list as though it were a page you could
// open.
function Cell({ children, label, to, onClick, active }: {
  children: ReactNode; label: string; to?: string; onClick?: () => void; active?: boolean
}) {
  const cls = cn(
    'flex h-12 min-w-0 flex-1 cursor-pointer items-center justify-center gap-1.5 border-0 border-r border-solid border-rule text-[13px] last-of-type:border-r-0',
    // See IconButtonSquare in components/ui.tsx for why the `!` is here.
    'hover:bg-sunken hover:text-ink [&_svg]:size-4!',
    active ? 'bg-sunken text-ink' : 'text-muted-foreground'
  )
  if (to) return <RouterLink to={to} aria-label={label} className={cls}>{children}</RouterLink>
  return <button type="button" onClick={onClick} aria-label={label} className={cls}>{children}</button>
}

// The three bands: identity, the nav, the account. Shared by the fixed desktop
// rail and the phone's sheet, so the two cannot drift.
function RailBands({ me, onNavigate, inSheet }: { me: Me; onNavigate?: () => void; inSheet?: boolean }) {
  const { dark, toggle } = useThemeMode()
  const path = useLocation().pathname
  const [addSite, setAddSite] = useState(false)
  // The dialog is opened from a menu item, so it has no DialogTrigger of its
  // own to hand focus back to and Radix left it on <body> — a keyboard user
  // closing it lost their place in the rail entirely.
  const switcher = useRef<HTMLButtonElement>(null)

  return (
    <>
      {/* The site switcher, in the band openpanel puts its project combobox in.
          The mark is the site's own favicon with a lettermark fallback, never a
          generic building glyph — openpanel uses `Building2Icon` there and the
          study calls that out as the thing not to copy, because the one piece
          of identity a customer recognises is their own.

          An account with no site has nothing to switch between and nothing to
          add from here — the Overview's own card is that flow — so it stays a
          plain brand row rather than a control that opens an empty menu. */}
      {/* In the sheet, Radix's own close button is absolutely placed at
          top-4 right-4 and sat on top of the switcher's chevron. The band
          gives it room rather than the switcher losing its affordance. */}
      {/* The product's own logo, in the rail's top band on every /app screen.
          The app had no brand of its own once a site was attached: the band
          held the customer's site and nothing said whose product this is. It
          takes the 56px band so its bottom border stays the seam the page head
          lines up with, and the switcher moves to a band of its own below.
          It links to the Overview, the app's home. */}
      <div className={cn('flex h-14 min-w-0 flex-none items-center border-b border-rule px-3', inSheet && 'pr-12')}>
        <RouterLink to="/app" onClick={onNavigate} aria-label="Who AI Knows, overview" className="flex min-w-0 items-center rounded-md px-2 py-1 text-foreground hover:bg-sunken">
          <Logo className="h-[18px] w-auto flex-none" title="" />
        </RouterLink>
      </div>
      {me.site && (
      <div className="flex h-14 min-w-0 flex-none items-center border-b border-rule px-3">
        {/* The switcher's menu is non-modal — see the note on the account
            menu below, which is the same problem and the same reason. */}
        {me.site ? (
          <DropdownMenu modal={false}>
            <DropdownMenuTrigger
              ref={switcher}
              aria-label={`Site: ${me.site.domain}. Switch site`}
              className={cn(railControl, 'h-10 font-medium')}
              title={me.site.domain}
            >
              <SiteMark domain={me.site.domain} size={20} />
              <span className="min-w-0 flex-1 truncate">{me.site.domain}</span>
              <ChevronsUpDownIcon className="size-[15px] flex-none opacity-60" />
            </DropdownMenuTrigger>
            <DropdownMenuContent side="bottom" {...MENU}>
              <DropdownMenuLabel>Site</DropdownMenuLabel>
              {/* The current site carries the check, the way every switcher in
                  the cross-product pass marks the one you are on. It is not a
                  link: selecting the site you are already on should do
                  nothing, not navigate you somewhere unrelated. */}
              <DropdownMenuItem onSelect={(e) => e.preventDefault()}>
                <SiteMark domain={me.site.domain} size={16} />
                <span className="min-w-0 flex-1 truncate">{me.site.domain}</span>
                <CheckIcon className="ml-auto size-4 flex-none" />
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              {/* Opens an explanation, never a request. `POST /api/site`
                  answers 409 "You are already tracking a site." whenever one
                  exists (internal/api/site.go), because `sites.user_id` is
                  UNIQUE NOT NULL and `ClaimSite` uses it as its ON CONFLICT
                  target. A button whose only possible outcome is an error is
                  not a call to action. */}
              <DropdownMenuItem onSelect={() => setAddSite(true)}>
                <PlusIcon />Add a site
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        ) : null}
      </div>
      )}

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
        <div className="border-t border-rule p-3">
          {/* Not modal. Radix's modal dropdown sets aria-hidden="true" on
              #root while it is open, and #root still holds focusable elements
              (the trigger among them), which axe reports as a SERIOUS
              aria-hidden-focus violation. Non-modal keeps arrow-key roving,
              Escape and outside-click close — all re-checked — without
              claiming the rest of the page is hidden when it is not.
              Caught only by auditing the OPEN state: every page-load sweep on
              all twelve routes reported zero. */}
          <DropdownMenu modal={false}>
            <DropdownMenuTrigger
              aria-label={`Account: ${me.user.email}`}
              className={cn(railControl, 'h-10 text-[13px] text-muted-foreground')}
              title={me.user.email}
            >
              <UserIcon className="size-4 flex-none" />
              <span className="min-w-0 flex-1 truncate">{me.user.email}</span>
              <ChevronsUpDownIcon className="size-[15px] flex-none opacity-60" />
            </DropdownMenuTrigger>
            {/* It sits at the bottom of the rail, so it opens upward over the
                nav rather than off the bottom of the screen. */}
            <DropdownMenuContent side="top" {...MENU}>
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
        </div>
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

      {/* What "Add a site" opens. The server cannot take a second site today —
          `sites.user_id` is UNIQUE NOT NULL and `POST /api/site` answers 409
          "You are already tracking a site." — so the honest thing is to say so
          in the product's own voice and offer the one step that does lead
          somewhere, rather than fire a request whose only outcome is an error
          banner the customer has to decode. */}
      <Dialog open={addSite} onOpenChange={setAddSite}>
        <DialogContent
          className="sm:max-w-[26rem]"
          onCloseAutoFocus={(e) => {
            e.preventDefault()
            switcher.current?.focus()
          }}
        >
          <DialogHeader>
            <DialogTitle>One site per account, for now</DialogTitle>
            <DialogDescription>
              This account tracks {me.site?.domain ?? 'one site'}, and a plan covers one. Tracking a
              second site is not something we can switch on yet. If you need it, tell us and we will
              let you know when it is ready.
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button variant="outline" onClick={() => setAddSite(false)}>Close</Button>
            <Button asChild>
              <a href="mailto:hello@whoaiknows.com?subject=Tracking%20a%20second%20site">Email us</a>
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  )
}

export default function AppLayout({ children }: { children?: ReactNode }) {
  const navigate = useNavigate()
  const path = useLocation().pathname
  const [me, setMe] = useState<Me | null>(null)
  const [failed, setFailed] = useState(false)
  const [retrying, setRetrying] = useState(false)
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
    // Same family as the not-found screens and the locked ones, so it gets
    // the same shape: an icon, what happened, and one action. It was a
    // left-aligned heading and a bare button in the top corner of an
    // otherwise blank page — which reads as the app having half-loaded
    // rather than as a screen. The reader here is signed in and the rail
    // has not rendered, so there is nowhere else to send them: the action
    // is to try again, and it says what it is retrying.
    return (
      <RouteEmpty
        icon={<PlugZapIcon />}
        title="We could not load your account"
        line="The server did not answer. It is usually a moment's connection trouble rather than anything wrong with your account."
      >
        <Button {...busyAction(retrying, 'Trying again', 'Try again')} onClick={async () => {
          setRetrying(true)
          setFailed(false)
          await load()
          setRetrying(false)
        }} />
      </RouteEmpty>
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
      {/* An <aside>, so the whole rail is one landmark. As a div, everything
          in it that is not inside the nav — the site switcher, the account
          menu, the Billing and theme strip — sat outside every landmark, and
          axe reported `region` on all of it on every route. */}
      <aside
        aria-label="Account and site"
        data-rail="1"
        className="fixed left-0 top-0 z-20 hidden h-screen flex-col border-r border-rule bg-card md:flex"
        style={{ width: RAIL }}
      >
        <RailBands me={me} />
      </aside>

      {/* On a phone the same three bands slide over the page behind a scrim.
          Radix's Dialog (shadcn's Sheet) carries the scrim, the focus trap and
          Escape, exactly as MUI's Drawer did; a hand-rolled panel carries none
          of them. */}
      <Sheet open={open} onOpenChange={setOpen}>
        <SheetContent side="left" className="flex flex-col gap-0 p-0 md:hidden" style={{ width: RAIL }}>
          <SheetTitle className="sr-only">Sections</SheetTitle>
          <RailBands me={me} onNavigate={() => setOpen(false)} inSheet />
        </SheetContent>
      </Sheet>

      <div className="min-w-0 overflow-x-clip" style={{ paddingLeft: 'var(--wk-rail-pad, 0)' }}>
        <div className="mx-auto min-w-0 max-w-[1280px] px-4 pb-8 md:px-6 md:pb-10">
          {/* The phone's top bar: the sheet's handle, and the identity the
              rail carries everywhere else. Sticky, so the page header below
              lands under it rather than behind it. */}
          {/* A <header>, not a div: on a phone this bar is the only thing
              above the page and its contents would otherwise sit outside
              every landmark, which axe reports as `region`. */}
          <header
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
            {me.site
              ? <><SiteMark domain={me.site.domain} size={20} /><span className="min-w-0 truncate font-medium">{me.site.domain}</span></>
              : <Logo className="h-[18px] w-auto flex-none" />}
          </header>
          {/* The page itself. It was a plain div, so no /app route had a main
              landmark at all: axe read every route as `landmark-one-main` plus
              one `region` per block of content. */}
          {/* The page's own top inset. It lives here, on the page, and not as a
              margin on whichever block happens to render first: the banner
              had `mb-4` and no `mt`, so it sat flush against y=0 — and when
              the banner went away the claim card underneath it inherited the
              same bug at the same pixel. One inset on the page fixes it for
              everything that can ever be first.

              The page head is the one exception, and it opts out rather than
              the inset being weakened for everyone. It is chrome, not
              content: its bottom border is the same 56px line as the rail's
              own top band, and the two make one bar across the app. Pushing
              it down by the inset would break that seam on every route to
              give a banner air on three of them. */}
          <main className="min-w-0 pt-6 [&>[data-pagehead]:first-child]:-mt-6 [&>*:first-child>[data-pagehead]:first-child]:-mt-6 [&>*:first-child>*:first-child>[data-pagehead]:first-child]:-mt-6 [&>*:first-child>*:first-child>*:first-child>[data-pagehead]:first-child]:-mt-6">
            {/* Two nags for the same fact never appear together. A locked
                screen already says "starts with a plan" and carries the
                button, and the Billing page is the thing the banner points
                at, so the banner steps aside on both. openpanel suppresses
                its own banner the same two ways, with the same reason in a
                comment: don't stack the banner on the prompt. */}
            {!locked(me, path) && path !== '/app/billing' && <PlanBanner me={me} />}
            {/* Each screen is its own chunk (App.tsx). The boundary sits here,
                not above the layout, so the rail stays put while one loads. */}
            {locked(me, path)
              ? <ScreenEmpty screen={locked(me, path)!} hasSite={!!me.site} />
              : children ?? <Suspense fallback={null}><Outlet /></Suspense>}
          </main>
        </div>
      </div>
    </AppCtx.Provider>
  )
}

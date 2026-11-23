import { useEffect, useRef, useState } from 'react'
import { Link as RouterLink } from 'react-router-dom'
import type { Me } from '../api'
import { FEATURES } from '../features'
import { Logo } from './Logo'

// The landing's header and footer, shared by every public route. The markup
// and class names are the v8 design's (atelier-workspace/whoaiknows/v8); the
// only difference off the landing is where a section link points: an in-page
// `#how` has no target on /login, so it becomes `/#how` and App.tsx's
// ScrollOnNavigate lands it on the right section.
//
// Both pieces are rendered inside their own `.wk-landing` element, because the
// landing's CSS is scoped under that class. Off the landing that wrapper holds
// only the chrome: the page between them is MUI and must not inherit the
// landing's element rules.

// One label per target, everywhere it is linked: the header's menus, the phone
// menu and the footer all read these lists.
type Item = { to: string; label: string; note: string }
const REPORT = '/r/usersnap-com-9ff6426c'
const PRODUCT: Item[] = [
  { to: '#how', label: 'How it works', note: 'Your website in, every AI answer out' },
  { to: '#answers', label: 'The answers', note: 'Every answer, with your name marked in it' },
  { to: '#score', label: 'Your score', note: 'One number, built from four checks' },
  { to: '#rivals', label: 'Your rivals', note: 'Who is named instead of you' },
  { to: '#fixes', label: 'One-click fixes', note: 'We write the fix; you paste it' },
  { to: '#plan', label: 'Weekly tracking', note: 'Every Monday, with what moved' },
]
// One page per feature (features.ts), each on the phrase a buyer searches.
const FEATURE: Item[] = FEATURES.map((f) => ({ to: f.path, label: f.label, note: f.note }))
const RESOURCES: Item[] = [
  { to: REPORT, label: 'A real report', note: 'A full report from a real run' },
  { to: '#questions', label: 'FAQ', note: 'The short answers before you pay' },
  { to: '/blog', label: 'Blog', note: 'What we measured, written up in full' },
  { to: '/about', label: 'About', note: 'Who runs it and how a rating is made' },
]
const TOP: Item[] = [
  { to: '#compare', label: 'Compare tools', note: '' },
  { to: '#pricing', label: 'Pricing', note: '' },
]

// On the landing a section link is a native anchor doing the browser's own
// in-page jump. Off it, it is a router link to the landing plus the hash. A
// route is a router link on every page.
function Go({ onLanding, to, children, ...rest }: {
  onLanding: boolean; to: string; children: React.ReactNode; className?: string; onClick?: () => void
}) {
  if (to.startsWith('#')) {
    return onLanding
      ? <a href={to} {...rest}>{children}</a>
      : <RouterLink to={`/${to}`} {...rest}>{children}</RouterLink>
  }
  return <RouterLink to={to} {...rest}>{children}</RouterLink>
}

const Chevron = () => (
  <svg viewBox="0 0 10 10" aria-hidden="true"><path d="M2 3.5 5 6.5 8 3.5" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" /></svg>
)

export function SiteHeader({ session, onLanding = false }: {
  session: Me | null; onLanding?: boolean
}) {
  // Which menu is pressed open, if any. Hover opens a menu in CSS alone; this
  // is the keyboard's and the finger's way in, and what aria-expanded reports.
  const [open, setOpen] = useState<string | null>(null)
  const [scrolled, setScrolled] = useState(false)
  const nav = useRef<HTMLElement>(null)
  const menu = useRef<HTMLDetailsElement>(null)

  // The line under the header appears once the page has scrolled, never at the top.
  useEffect(() => {
    const f = () => setScrolled(window.scrollY > 4)
    f()
    window.addEventListener('scroll', f, { passive: true })
    return () => window.removeEventListener('scroll', f)
  }, [])

  // Escape closes the open menu and keeps focus on its button; a press
  // anywhere outside the menus closes it too.
  useEffect(() => {
    if (!open) return
    const key = (e: KeyboardEvent) => {
      if (e.key !== 'Escape') return
      nav.current?.querySelector<HTMLButtonElement>(`[aria-controls="dd-${open}"]`)?.focus()
      setOpen(null)
    }
    const away = (e: MouseEvent) => {
      if (!(e.target as Element).closest('.dd')) setOpen(null)
    }
    document.addEventListener('keydown', key)
    document.addEventListener('click', away)
    return () => { document.removeEventListener('keydown', key); document.removeEventListener('click', away) }
  }, [open])

  const shut = () => { setOpen(null); (document.activeElement as HTMLElement | null)?.blur() }
  const dropdown = (id: string, label: string, items: Item[], wide: boolean) => (
    <div
      className={`dd${open === id ? ' open' : ''}`}
      onBlur={(e) => { if (!e.currentTarget.contains(e.relatedTarget as Node | null)) setOpen((o) => (o === id ? null : o)) }}
    >
      <button type="button" className="dd-b" aria-expanded={open === id} aria-controls={`dd-${id}`} onClick={() => setOpen(open === id ? null : id)}>
        {label}<Chevron />
      </button>
      <div className="dd-p" id={`dd-${id}`}>
        <div className={`dd-in${wide ? ' dd-two' : ''}`}>
          {items.map((it) => (
            <Go key={it.to} onLanding={onLanding} to={it.to} onClick={shut}><b>{it.label}</b><span>{it.note}</span></Go>
          ))}
        </div>
      </div>
    </div>
  )
  const closeMenu = () => menu.current?.removeAttribute('open')

  return (
    <header className={`nav${scrolled ? ' scrolled' : ''}`}>
      <div className="nav-in">
        {onLanding
          ? <a className="brand" href="#top"><Logo className="logo" /></a>
          : <RouterLink className="brand" to="/"><Logo className="logo" /></RouterLink>}
        <nav aria-label="Main" ref={nav}>
          {dropdown('product', 'Product', PRODUCT, true)}
          {dropdown('features', 'Features', FEATURE, false)}
          {TOP.map((it) => <Go key={it.to} onLanding={onLanding} to={it.to}>{it.label}</Go>)}
          {dropdown('resources', 'Resources', RESOURCES, false)}
        </nav>
        <div className="nav-act">
          {/* A signed-in customer is offered their dashboard. Anyone else sees
              the two doors by name: get started is the filled primary, log in the
              same button in line beside it. */}
          {session
            ? <RouterLink className="btn btn-ink btn-sm" to="/app" data-nav-cta="">Dashboard</RouterLink>
            : <>
                <RouterLink className="btn btn-line btn-sm nav-login" to="/login">Log in</RouterLink>
                <RouterLink className="btn btn-ink btn-sm" to="/signup" data-nav-cta="">Get started</RouterLink>
              </>}
          <details className="menu" ref={menu}>
            <summary aria-label="Menu"><span></span></summary>
            <div className="menu-p">
              <p className="menu-h">Product</p>
              {PRODUCT.map((it) => <Go key={it.to} onLanding={onLanding} to={it.to} onClick={closeMenu}>{it.label}</Go>)}
              {TOP.map((it) => <Go key={it.to} onLanding={onLanding} to={it.to} onClick={closeMenu}>{it.label}</Go>)}
              <p className="menu-h">Features</p>
              {FEATURE.map((it) => <Go key={it.to} onLanding={onLanding} to={it.to} onClick={closeMenu}>{it.label}</Go>)}
              <p className="menu-h">Resources</p>
              {RESOURCES.map((it) => <Go key={it.to} onLanding={onLanding} to={it.to} onClick={closeMenu}>{it.label}</Go>)}
              {session
                ? <RouterLink className="menu-login" to="/app" onClick={closeMenu}>Dashboard</RouterLink>
                : <RouterLink className="menu-login" to="/login" onClick={closeMenu}>Log in</RouterLink>}
            </div>
          </details>
        </div>
      </div>
    </header>
  )
}

export function SiteFooter({ onLanding = false }: { onLanding?: boolean }) {
  return (
    <footer className="foot">
      <div className="wrap foot-grid">
        <div className="foot-brand">
          {onLanding
            ? <a className="brand" href="#top"><Logo className="logo" /></a>
            : <RouterLink className="brand" to="/"><Logo className="logo" /></RouterLink>}
          <p>Whether AI assistants name your business, and what to change when they don’t.</p>
        </div>
        <nav aria-label="Product">
          <h2>Product</h2>
          {PRODUCT.map((it) => <Go key={it.to} onLanding={onLanding} to={it.to}>{it.label}</Go>)}
        </nav>
        <nav aria-label="Features">
          <h2>Features</h2>
          {FEATURE.map((it) => <Go key={it.to} onLanding={onLanding} to={it.to}>{it.label}</Go>)}
        </nav>
        <nav aria-label="Resources">
          <h2>Resources</h2>
          {TOP.map((it) => <Go key={it.to} onLanding={onLanding} to={it.to}>{it.label}</Go>)}
          {RESOURCES.slice(0, 3).map((it) => <Go key={it.to} onLanding={onLanding} to={it.to}>{it.label}</Go>)}
        </nav>
        <nav aria-label="Company">
          <h2>Company</h2>
          <RouterLink to="/about">About</RouterLink>
          <a href="mailto:hello@whoaiknows.com">Contact us</a>
          {/* Router links, not full page loads: a full load out of
              /r/<their-domain> hands document.referrer, that customer's
              domain, to the analytics service. */}
          <RouterLink to="/privacy">Privacy</RouterLink>
          <RouterLink to="/terms">Terms</RouterLink>
        </nav>
        <nav aria-label="Social">
          <h2>Social</h2>
          <a href="https://x.com/whoaiknows" rel="noopener">X (Twitter)</a>
        </nav>
      </div>
      <div className="wrap copy">
        <p>Who AI Knows is a product of Nolabs Tech Private Limited, a deep-tech company in India that builds AI products.</p>
        <p>© 2026 Nolabs Tech Pvt Ltd. All rights reserved.</p>
      </div>
    </footer>
  )
}

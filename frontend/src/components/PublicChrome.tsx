import { Link as RouterLink } from 'react-router-dom'
import type { Me } from '../api'
import { Logo } from './Logo'

// The landing's header and footer, lifted out of Landing.tsx so every public
// route wears the same chrome. The markup and every class name are the
// design's, unchanged; the only difference off the landing is where a link
// points — an in-page `#how` has no target on /login, so it becomes `/#how`
// and App.tsx's ScrollOnNavigate lands it on the right section.
//
// Both pieces are rendered inside their own `.wk-landing` element, because the
// landing's CSS is scoped under that class. Off the landing that wrapper holds
// only the chrome: the page between them is MUI and must not inherit the
// landing's element rules.

// On the landing these are native anchors doing the browser's own in-page jump,
// exactly as before. Off it they are router links to the landing plus a hash.
function Anchor({ onLanding, to, children, className, ...rest }: {
  onLanding: boolean; to: string; children: React.ReactNode; className?: string
} & Record<string, unknown>) {
  return onLanding
    ? <a className={className} href={`#${to}`} {...rest}>{children}</a>
    : <RouterLink className={className} to={`/#${to}`} {...rest}>{children}</RouterLink>
}

const navLinks: [string, string][] = [
  ['how', 'How a rating works'],
  ['plan', 'What the plan adds'],
  ['pricing', 'Pricing'],
]

export function SiteHeader({ session, onLanding = false }: {
  session: Me | null; onLanding?: boolean
}) {
  // The header's one action is the filled primary, on every public page and
  // for both readers ("Get started" signed out, "Dashboard" signed in). It was
  // a line button that filled with ink only once the hero's own rate action
  // had scrolled off; the author asked for it to be primary throughout.
  const cta = 'btn btn-line is-solid'
  return (
    <header className="site box">
      {onLanding
        ? <a className="wordmark" href="#top"><Logo /></a>
        : <RouterLink className="wordmark" to="/"><Logo /></RouterLink>}
      <nav aria-label="Main">
        <ul>
          {navLinks.map(([id, label]) => (
            <li key={id}><Anchor onLanding={onLanding} to={id}>{label}</Anchor></li>
          ))}
          <li><RouterLink to="/blog">Blog</RouterLink></li>
        </ul>
      </nav>
      {/* A signed-in customer is offered their dashboard. Anyone else sees the
          two doors by name, log in and get started (author's ask, 2026-09-24):
          the button used to read "Rate my site" and open /signup, so a
          returning customer had no visible way in. The free rating is still
          reached by the hero form and the footer. */}
      {session
        ? <RouterLink className={cta} to="/app" data-nav-cta="">Dashboard</RouterLink>
        : <div className="site-actions">
            {/* the secondary: the same button in line, beside the filled primary (author's ask) */}
            <RouterLink className="btn btn-line" to="/login">Log in</RouterLink>
            <RouterLink className={cta} to="/signup" data-nav-cta="">Get started</RouterLink>
          </div>}
    </header>
  )
}

export function SiteFooter({ onLanding = false }: { onLanding?: boolean }) {
  return (
    <footer className="foot box">
      <div className="foot-grid">
        <div className="foot-brand">
          {onLanding
            ? <a className="wordmark" href="#top"><Logo /></a>
            : <RouterLink className="wordmark" to="/"><Logo /></RouterLink>}
        </div>
        <nav className="foot-links" aria-label="Footer">
          <ul>
            <li><Anchor onLanding={onLanding} to="how">How a rating works</Anchor></li>
            <li><Anchor onLanding={onLanding} to="plan">What the plan adds</Anchor></li>
            <li><Anchor onLanding={onLanding} to="pricing">Pricing</Anchor></li>
            <li><Anchor onLanding={onLanding} to="questions">Questions</Anchor></li>
          </ul>
          <ul><li><Anchor onLanding={onLanding} to="rate">Rate my site</Anchor></li><li><RouterLink to="/login">Log in</RouterLink></li><li><RouterLink to="/signup">Start a plan</RouterLink></li></ul>
          {/* mailto is the design's, unchanged. Privacy and Terms are router
              links now that both have routes: as plain anchors they were the
              only full page loads left in the app, and a full load out of
              /r/<their-domain> hands document.referrer — that customer's
              domain — to the analytics service. The redaction is fixed at its
              root in analytics.ts; this stops making the navigation as well. */}
          <ul><li><a href="mailto:hello@whoaiknows.com">hello@whoaiknows.com</a></li><li><RouterLink to="/privacy">Privacy</RouterLink></li><li><RouterLink to="/terms">Terms</RouterLink></li><li><RouterLink to="/blog">Blog</RouterLink></li></ul>
        </nav>
      </div>
      <div className="legal">
        <p>© 2026 Who AI Knows</p>
        <ul className="social">
          <li><a href="https://x.com/whoaiknows" rel="noopener" aria-label="Who AI Knows on X"><svg viewBox="0 0 24 24" aria-hidden="true"><path fill="currentColor" d="M14.234 10.162L22.977 0h-2.072l-7.591 8.824L7.251 0H.258l9.168 13.343L.258 24H2.33l8.016-9.318L16.749 24h6.993zm-2.837 3.299l-.929-1.329L3.076 1.56h3.182l5.965 8.532l.929 1.329l7.754 11.09h-3.182z" /></svg></a></li>
        </ul>
      </div>
    </footer>
  )
}

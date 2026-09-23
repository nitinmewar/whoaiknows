import { Link as RouterLink } from 'react-router-dom'
import type { Me } from '../api'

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

export function SiteHeader({ session, onLanding = false, solid = false }: {
  session: Me | null; onLanding?: boolean; solid?: boolean
}) {
  // The line button fills with ink once no rate action is on screen. Off the
  // landing there is no rate action to watch and the page has a primary of its
  // own (sign in, create the account), so the header keeps the line button and
  // does not compete with it.
  const cta = `btn btn-line${onLanding && solid ? ' is-solid' : ''}`
  return (
    <header className="site box">
      {onLanding
        ? <a className="wordmark" href="#top">Who AI Knows</a>
        : <RouterLink className="wordmark" to="/">Who AI Knows</RouterLink>}
      <nav aria-label="Main">
        <ul>
          {navLinks.map(([id, label]) => (
            <li key={id}><Anchor onLanding={onLanding} to={id}>{label}</Anchor></li>
          ))}
        </ul>
      </nav>
      {/* the shell's rule, kept: a signed-in customer is offered their dashboard,
          anyone else the way in. Signed out this used to scroll to the hero's
          free-rating form; the author asked for it to open the account instead,
          and kept the wording (their call — /signup's own headline is "Start a
          plan", so the button and the screen it opens do not say the same thing).
          The free rating is still reached by the hero form and the footer. */}
      {session
        ? <RouterLink className={cta} to="/app" data-nav-cta="">Dashboard</RouterLink>
        : <RouterLink className={cta} to="/signup" data-nav-cta="">Rate my site</RouterLink>}
    </header>
  )
}

export function SiteFooter({ onLanding = false }: { onLanding?: boolean }) {
  return (
    <footer className="foot box">
      <div className="foot-grid">
        <div className="foot-brand">
          {onLanding
            ? <a className="wordmark" href="#top">Who AI Knows</a>
            : <RouterLink className="wordmark" to="/">Who AI Knows</RouterLink>}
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
          <ul><li><a href="mailto:hello@whoaiknows.com">hello@whoaiknows.com</a></li><li><RouterLink to="/privacy">Privacy</RouterLink></li><li><RouterLink to="/terms">Terms</RouterLink></li></ul>
        </nav>
      </div>
      <div className="legal">
        <p>© 2026 Who AI Knows</p>
        <ul className="social">
          <li><a href="https://x.com/whoaiknows" rel="noopener" aria-label="Who AI Knows on X"><svg viewBox="0 0 24 24" aria-hidden="true"><path fill="currentColor" d="M14.234 10.162L22.977 0h-2.072l-7.591 8.824L7.251 0H.258l9.168 13.343L.258 24H2.33l8.016-9.318L16.749 24h6.993zm-2.837 3.299l-.929-1.329L3.076 1.56h3.182l5.965 8.532l.929 1.329l7.754 11.09h-3.182z" /></svg></a></li>
          <li><a href="https://www.linkedin.com/company/whoaiknows" rel="noopener" aria-label="Who AI Knows on LinkedIn"><svg viewBox="0 0 24 24" aria-hidden="true"><path fill="currentColor" d="M20.447 20.452h-3.554v-5.569c0-1.328-.027-3.037-1.852-3.037c-1.853 0-2.136 1.445-2.136 2.939v5.667H9.351V9h3.414v1.561h.046c.477-.9 1.637-1.85 3.37-1.85c3.601 0 4.267 2.37 4.267 5.455v6.286zM5.337 7.433a2.06 2.06 0 0 1-2.063-2.065a2.064 2.064 0 1 1 2.063 2.065m1.782 13.019H3.555V9h3.564zM22.225 0H1.771C.792 0 0 .774 0 1.729v20.542C0 23.227.792 24 1.771 24h20.451C23.2 24 24 23.227 24 22.271V1.729C24 .774 23.2 0 22.222 0z" /></svg></a></li>
        </ul>
      </div>
    </footer>
  )
}

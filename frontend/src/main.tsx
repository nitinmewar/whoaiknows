import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import './analytics'
// The app's two faces are the landing's two faces, self-hosted: a CDN
// stylesheet or font file is blocked by `style-src 'self'; font-src 'self'`
// (production bug, Sep 2026). Loaded here so every screen has them, not only
// the landing; Landing.tsx keeps its own imports and Vite emits each once.
import '@fontsource/ibm-plex-mono/latin-400.css'
import './pages/fonts.css'
// Tailwind, for the dashboard. No preflight — see the header of tw.css.
import './tw.css'
import App from './App'

// The dev fixture's API stub, installed before React mounts because AppLayout
// asks for /api/me as soon as it renders. Inert on every path but the
// fixture's, and `import.meta.env.DEV` is a literal false in a production
// build, so neither this block nor the module it reaches for survives one.
if (import.meta.env.DEV) {
  const real = window.fetch
  window.fetch = async (input: RequestInfo | URL, init?: RequestInit) => {
    if (!location.pathname.startsWith('/app/__fixture')) return real(input, init)
    const url = String(typeof input === 'string' ? input : input instanceof URL ? input.href : input.url)
    const { fixtureAnswer } = await import('./pages/Fixture')
    return fixtureAnswer(url) ?? real(input, init)
  }
}

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <BrowserRouter>
      <App />
    </BrowserRouter>
  </StrictMode>,
)

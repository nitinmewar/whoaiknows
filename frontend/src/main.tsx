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

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <BrowserRouter>
      <App />
    </BrowserRouter>
  </StrictMode>,
)

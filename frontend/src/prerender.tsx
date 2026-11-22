// The build-time entry scripts/prerender.mjs renders the marketing pages
// through (spec/28). Node has no window, so the few modules that touch one at
// load or in render guard for it; everything else is the app as shipped.
import { StrictMode } from 'react'
import { renderToString } from 'react-dom/server'
import { StaticRouter } from 'react-router'
import App from './App'
import { titleFor } from './title'
import { PLANS, amount } from './plan'
import { POSTS } from './blog.gen'
import { FEATURES } from './features'

export { FEATURES, PLANS, POSTS, amount, titleFor }

export function render(path: string) {
  return renderToString(
    <StrictMode>
      <StaticRouter location={path}>
        <App />
      </StaticRouter>
    </StrictMode>,
  )
}

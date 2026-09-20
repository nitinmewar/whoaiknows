import { OpenPanel } from '@openpanel/web'

// Product analytics. The client id is public by design: it ships in the bundle
// and only names the project. The client secret is for server-side events and
// is not used here — it must never enter this repo.
//
// The npm package is bundled with the app, so it is same-origin under
// `script-src 'self'`; the only thing the CSP has to allow is the POST to
// https://api.openpanel.dev (`connect-src`, internal/api/server.go).
//
// Nothing here runs until the visitor has answered. The SDK used to be
// constructed at module scope, and main.tsx imports this file, so the first
// screen view was posted before React mounted and before anyone was asked.
// The constructor now sits behind `start()`, `start()` sits behind a stored
// answer, and every event that reaches `send` is checked against the answer
// again on its way out — see `filter`.

// A screen view carries the URL as the visitor sees it, and ours say too much:
// /r/<their-domain>-1a2b is the website they asked us to rate, and
// /auth/magic?token=… is a live single-use sign-in token. Send the route, never
// the address.
const route = (href: string) =>
  new URL(href).pathname
    .replace(/^\/r\/[^/]+/, '/r/:slug')
    .replace(/^\/app\/(drafts|runs)\/[^/]+/, '/app/$1/:id')

// The same address, one navigation earlier — and the one the redaction missed.
//
// The SDK reads `document.referrer` once in its constructor and merges it into
// EVERY event as a global property (@openpanel/web 1.4.1: `setGlobalProperties
// ({__referrer: document.referrer})` in the constructor, spread into
// `properties` by `track`). So `__referrer` carries exactly what `__path` was
// redacted for, one page later, and nothing touched it: a full page load out
// of /r/<their-domain>-1a2b posted that customer's domain to the analytics
// service with every event on the page they landed on. `Referrer-Policy:
// strict-origin-when-cross-origin` does not help — it sends the FULL url on a
// same-origin navigation, which is precisely this case.
//
// Same origin keeps the redacted route, because "they came from a rating page"
// is the useful fact and the slug is not. Anything else keeps the origin only:
// a referring site picks its own Referrer-Policy and may hand us its whole
// URL, query string and all.
const referrer = (href: string) => {
  if (!href) return ''
  try {
    const u = new URL(href)
    return u.origin === location.origin ? route(href) : u.origin
  } catch {
    return ''
  }
}

// ---------------------------------------------------------------------------
// Consent

// 'on' and 'off' are both answers. `null` is "not asked yet", which is not
// consent and is never read as one.
export type Consent = 'on' | 'off' | null

const KEY = 'wk.analytics'

// Held in memory as well as in storage, for two reasons. A private window
// throws on `setItem`, and a visitor who said yes there means it for the tab
// they said it in; and `filter` below reads the answer on every event, which
// should not be a storage hit.
let answer: Consent = (() => {
  try {
    const v = localStorage.getItem(KEY)
    return v === 'on' || v === 'off' ? v : null
  } catch {
    return null
  }
})()

const subs = new Set<() => void>()

export const consent = (): Consent => answer

// For useSyncExternalStore, so the banner and the switch on /privacy are the
// same fact rather than two copies of it: answering in one place updates the
// other while it is on screen.
export const subscribeConsent = (fn: () => void) => {
  subs.add(fn)
  return () => { subs.delete(fn) }
}

let panel: OpenPanel | null = null

function start() {
  if (panel) return
  panel = new OpenPanel({
    clientId: '51666969-f2d0-45f7-a8d2-87f2d608fe40',
    trackScreenViews: true,
    // Every event — screen views and our own — passes through here on its way
    // out, and every one of them is given the full href, so this is the one
    // place the redaction has to happen. The title goes too: the result page
    // titles itself "acme.com scores 62/100 on AI visibility".
    //
    // It is also where consent is enforced a second time. Returning false
    // makes the SDK drop the event before the POST and before its own retry
    // queue, so a visitor who withdraws mid-session needs no teardown: the
    // history listeners the SDK installed keep firing and nothing they produce
    // ever leaves the browser.
    filter: (e) => {
      if (answer !== 'on') return false
      if (e.type === 'track') {
        const p = e.payload.properties
        if (p) {
          if (typeof p.__path === 'string') p.__path = route(p.__path)
          if (typeof p.__referrer === 'string') p.__referrer = referrer(p.__referrer)
          delete p.__title
        }
      }
      return true
    },
  })
}

// The visitor's answer, and the only thing that starts the SDK.
export function setConsent(v: 'on' | 'off') {
  answer = v
  try {
    localStorage.setItem(KEY, v)
  } catch {
    // Private window. The answer holds for this page; we ask again next time,
    // which is the safe direction to be wrong in.
  }
  if (v === 'on') start()
  subs.forEach((fn) => fn())
}

// Landing.tsx tracks the one product event through this. It is a plain object
// rather than the SDK so that importing this module constructs nothing, and so
// that a call before an answer is a no-op instead of a queued event.
export const op = {
  track: (...args: Parameters<OpenPanel['track']>) => { panel?.track(...args) },
}

// A returning visitor who already said yes is not asked again, and their first
// screen view is not lost to a React render.
if (answer === 'on') start()

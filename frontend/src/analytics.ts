import { OpenPanel } from '@openpanel/web'

// Product analytics. The client id is public by design: it ships in the bundle
// and only names the project. The client secret is for server-side events and
// is not used here — it must never enter this repo.
//
// The npm package is bundled with the app, so it is same-origin under
// `script-src 'self'`; the only thing the CSP has to allow is the POST to
// https://api.openpanel.dev (`connect-src`, internal/api/server.go).

// A screen view carries the URL as the visitor sees it, and ours say too much:
// /r/<their-domain>-1a2b is the website they asked us to rate, and
// /auth/magic?token=… is a live single-use sign-in token. Send the route, never
// the address.
const route = (href: string) =>
  new URL(href).pathname
    .replace(/^\/r\/[^/]+/, '/r/:slug')
    .replace(/^\/app\/(drafts|runs)\/[^/]+/, '/app/$1/:id')

export const op = new OpenPanel({
  clientId: '51666969-f2d0-45f7-a8d2-87f2d608fe40',
  trackScreenViews: true,
  // Every event — screen views and our own — passes through here on its way
  // out, and every one of them is given the full href, so this is the one
  // place the redaction has to happen. The title goes too: the result page
  // titles itself "acme.com scores 62/100 on AI visibility".
  filter: (e) => {
    if (e.type === 'track') {
      const p = e.payload.properties
      if (p) {
        if (typeof p.__path === 'string') p.__path = route(p.__path)
        delete p.__title
      }
    }
    return true
  },
})

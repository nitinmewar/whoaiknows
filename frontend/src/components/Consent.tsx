import { useSyncExternalStore } from 'react'
import { Link as RouterLink } from 'react-router-dom'
import { Box, Button, Link, Stack, Typography } from '@mui/material'
import { boxSx, useTokens } from '../theme'
import { consent, setConsent, subscribeConsent } from '../analytics'

// Asking before counting.
//
// The analytics SDK used to be constructed when analytics.ts was imported, and
// main.tsx imports it on line 4, so the first screen view was posted before
// React mounted and before anybody had been asked anything. Nothing starts it
// now but an answer given here.
//
// The shape is the quietest one that still counts as asking: a band on the
// page's own paper with one hairline above it, no backdrop, no card, no
// shadow, no animation and no icon. It sits at the bottom so the landing's
// fold — a composition the author took through 24 rounds — is untouched, and
// it is early in the DOM so a keyboard reaches it first instead of after the
// whole footer.
//
// Accept and Decline are the same button: same variant, same size, side by
// side, one click each. There is no "manage preferences" second layer to make
// no the longer road, and no pre-ticked anything. Declining and never
// answering do the same thing, which is nothing.

// One fact, two places. `useSyncExternalStore` over the store in analytics.ts
// so that answering on the banner updates the switch on /privacy while it is
// on screen, rather than leaving two components each holding a stale copy.
export const useConsent = () => useSyncExternalStore(subscribeConsent, consent, () => 'off')

export function ConsentBanner() {
  const t = useTokens()
  // An answer — either answer — ends the asking. `null` is "not asked yet".
  if (useConsent()) return null
  return (
    <Box
      component="section"
      aria-label="Analytics"
      sx={{
        position: 'fixed', insetInline: 0, bottom: 0, zIndex: 1200,
        backgroundColor: t.page, borderTop: 1, borderColor: t.borderStrong,
      }}
    >
      <Box sx={{
        ...boxSx,
        display: 'flex', flexWrap: 'wrap', alignItems: 'center',
        justifyContent: 'space-between', gap: 2, paddingBlock: 2,
      }}>
        <Typography sx={{ fontSize: 15, lineHeight: 1.5, color: t.text, maxWidth: '74ch', minWidth: 0 }}>
          We count page views with OpenPanel so we know which pages get read. It never
          receives your email address or the domain you asked us to rate.{' '}
          <Link component={RouterLink} to="/privacy">Read the privacy policy</Link>
        </Typography>
        <Stack direction="row" spacing={1.5} sx={{ flexShrink: 0 }}>
          <Button variant="outlined" onClick={() => setConsent('on')}>Accept</Button>
          <Button variant="outlined" onClick={() => setConsent('off')}>Decline</Button>
        </Stack>
      </Box>
    </Box>
  )
}

// The same decision, on the page that explains it. Withdrawing has to be as
// easy as agreeing was, so it is one button in both directions — and the
// sentence above it says which way round things currently are, because a
// control whose state you have to infer from its own label is a guess.
//
// "Not answered yet" reads as off here, which is what it is: nothing is
// counted until someone says yes.
export function AnalyticsChoice() {
  const t = useTokens()
  const on = useConsent() === 'on'
  return (
    <Box sx={{ mt: 3 }}>
      <Typography sx={{ fontSize: 17, lineHeight: 1.6, color: t.text }}>
        {on
          ? 'Page views from this browser are being counted.'
          : 'Page views from this browser are not being counted.'}
      </Typography>
      <Button variant="outlined" sx={{ mt: 2 }} onClick={() => setConsent(on ? 'off' : 'on')}>
        {on ? 'Stop counting page views' : 'Start counting page views'}
      </Button>
    </Box>
  )
}

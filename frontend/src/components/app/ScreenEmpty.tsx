import type { ReactNode } from 'react'
import {
  BoltIcon, FileTextIcon, GlobeIcon, HistoryIcon, LayoutGridIcon, ListChecksIcon, ListIcon, LockIcon,
  SmileIcon, UsersIcon,
} from 'lucide-react'
import { Link as RouterLink } from 'react-router-dom'
import { Button } from '@/components/ui/button'
import { PageHead } from '../ui'
import { RouteEmpty } from '../RouteEmpty'
import { NO_RUN, NO_SITE, type LockedScreen } from '../../plan'

// The screen an account that has never paid sees, on the screen it asked for.
//
// It used to be a schematic of bars under the words "Starts with a plan" and
// a "Choose a plan" button — the same offer, on every route, described as if
// the screen were a preview of something withheld. The author rejected that:
// an empty screen answers "why is there nothing here?", and for a new account
// the honest answer is that there is no site yet, or that nothing has been
// tracked yet. Neither of those is "you have not paid".
//
// So this is the reference's route-level empty state and nothing more: the
// page's own chrome above, one thin line-art icon that is the screen's own
// nav glyph, a headline naming what is missing, one line, and ONE button that
// performs the unblocking action. The bars went with the sell — a schematic
// of data that does not exist is still a picture of an offer, and the shape
// of a locked preview invites someone to look for what is behind it.
//
// Which action that button is, is the whole of the paywall on these screens:
// with no site it is the free rating, and it carries no lock and names no
// plan; with a site it is the thing that starts a tracked run, which does
// cost money, so it wears the lock. The paywall sits on the CTA that spends.
const icons: Record<LockedScreen['icon'], ReactNode> = {
  overview: <LayoutGridIcon />,
  queries: <ListIcon />,
  competitors: <UsersIcon />,
  sources: <GlobeIcon />,
  perception: <SmileIcon />,
  fixes: <BoltIcon />,
  drafts: <FileTextIcon />,
  runs: <HistoryIcon />,
  // Onboarding is the one screen here with no nav item to borrow a glyph
  // from: it is reached from the rail's footer and from the Billing page.
  // Four steps with a tick is what the screen is.
  onboarding: <ListChecksIcon />,
}

export default function ScreenEmpty({ screen, hasSite }: { screen: LockedScreen; hasSite: boolean }) {
  const state = hasSite
    ? { head: screen.noRun.head, line: screen.noRun.line, action: NO_RUN.action, spends: true }
    : { head: NO_SITE.head, line: screen.noSite, action: NO_SITE.action, spends: false }
  return (
    <>
      {/* The screen's own heading stays, the way the page head, the top-right
          action and the filter bar stay at zero data. The empty state is a
          section under it, so its headline is an h2 and the route still has
          exactly one h1. */}
      <PageHead title={screen.title} />
      <RouteEmpty as="h2" icon={icons[screen.icon]} title={state.head} line={state.line}>
        <Button asChild>
          <RouterLink to={state.action.to}>
            {/* The lock is on the button, not over the screen: it marks the
                one control here that needs a plan, and it is absent entirely
                on the free one. aria-hidden because the label already says
                what the button does and where it goes. */}
            {state.spends && <LockIcon aria-hidden="true" />}
            {state.action.label}
          </RouterLink>
        </Button>
      </RouteEmpty>
    </>
  )
}

import { Link as RouterLink } from 'react-router-dom'
import { CompassIcon, MapPinOffIcon } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { RouteEmpty, useNoIndex } from '../components/RouteEmpty'
import { usePageTitle } from '../title'

// Two readers, two screens.
//
// There was no catch-all route at all, on either surface: /nope and /app/nope
// both answered 200 with an empty body — a blank white page, which is worse
// than a bad 404 because nothing tells the reader anything happened.

// The public one. Whoever is here may never have seen the product — a
// mistyped URL, an old link, a rating slug that was never real — so it offers
// the way in rather than the way back, and the one action is the thing the
// whole public side exists to do.
export function PublicNotFound() {
  useNoIndex()
  usePageTitle('Page not found')
  return (
    <RouteEmpty
      icon={<CompassIcon />}
      title="That page does not exist"
      line="The link may be old, or the address may have a typo in it. If you were after a rating, you can run a new one in about a minute."
    >
      <Button asChild><RouterLink to="/#closing">Rate your site</RouterLink></Button>
    </RouteEmpty>
  )
}

// The signed-in one. This reader is inside the rail with their own screens a
// click away, so it keeps the shell and sends them back to their overview —
// naming it, rather than "go home", which is a place and not an object.
export function AppNotFound() {
  useNoIndex()
  usePageTitle('Page not found')
  return (
    <RouteEmpty
      icon={<MapPinOffIcon />}
      title="That screen does not exist"
      line="The address does not match any screen in the app. Your sections are all in the rail; the overview is the one that summarises them."
    >
      <Button asChild><RouterLink to="/app">Go to your overview</RouterLink></Button>
    </RouteEmpty>
  )
}

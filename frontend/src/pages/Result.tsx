import { useEffect, useRef, useState } from 'react'
import { Link as RouterLink, useLocation, useParams } from 'react-router-dom'
import { Button, Stack, Typography } from '@mui/material'
import { CopyButton } from '../components/ui'
import ResultView, { ResultSkeleton } from '../components/ResultView'
import LiveRun, { useRatingPoll } from '../components/LiveRun'
import { ApiError, confirmRating } from '../api'
import { useSession } from '../session'
import { usePageTitle } from '../title'

export default function ResultPage() {
  const { slug = '' } = useParams()
  // ?confirm= is the emailed link (spec/38): spend it once, drop it from the
  // URL, and only then poll, so the first poll already sees the run.
  const [token] = useState(() => new URLSearchParams(location.search).get('confirm'))
  const [confirming, setConfirming] = useState(!!token)
  const [refused, setRefused] = useState<string | null>(null)
  const sent = useRef(false)
  useEffect(() => {
    if (!token || sent.current) return
    sent.current = true
    history.replaceState(history.state, '', location.pathname)
    confirmRating(token)
      .catch((x) => setRefused(x instanceof ApiError && (x.status === 410 || x.status === 429) ? x.message : 'Something went wrong, please try again.'))
      .finally(() => setConfirming(false))
  }, [token])
  const { row, err } = useRatingPoll(confirming || refused ? '' : slug)
  const session = useSession()
  // The full report is linked only for an account that can open it. Anyone
  // else is shown the plans in a dialog on this page (PlansDialog), which is
  // also where the full report's own 402 sends a reader back to, with
  // `paywall` in the navigation state so the dialog is already open.
  const fullHref = session?.user.entitled ? `/r/${slug}/full` : undefined
  const state = useLocation().state as { paywall?: boolean; shared?: boolean } | null
  const paywall = state?.paywall === true
  const shared = state?.shared === true

  usePageTitle(row?.rating ? `${row.domain} scores ${row.rating.Overall.Score} of 100` : null)

  if (refused) {
    return (
      <Stack spacing={2}>
        <Typography variant="h2" component="h1">{refused}</Typography>
        <Button component={RouterLink} to="/" variant="outlined" sx={{ alignSelf: 'flex-start' }}>Go to the homepage</Button>
      </Stack>
    )
  }
  if (err && !row) {
    return (
      <Stack spacing={2}>
        <Typography variant="h2" component="h1">{err}</Typography>
        <Button component={RouterLink} to="/" variant="outlined" sx={{ alignSelf: 'flex-start' }}>Rate a site</Button>
      </Stack>
    )
  }
  if (!row) return <ResultSkeleton />
  if (row.status === 'pending') return <LiveRun row={row} />
  if (row.status === 'unconfirmed') {
    return <Typography variant="h2" component="h1">This rating starts when the email link is opened.</Typography>
  }
  if (row.status === 'failed' || !row.rating) {
    return (
      <Stack spacing={2}>
        <Typography variant="h2" component="h1">We could not rate {row.domain}</Typography>
        <Typography color="text.secondary">The crawl or the engines failed. Check the site is reachable and try again in a while.</Typography>
        <Button component={RouterLink} to="/" variant="outlined" sx={{ alignSelf: 'flex-start' }}>Try another domain</Button>
      </Stack>
    )
  }
  return (
    <Stack spacing={6}>
      <ResultView r={row.rating} lost={row.lost} fullHref={fullHref} paywall={paywall} opportunitiesTotal={row.opportunities_total ?? 0}
        created={row.created_at} shared={shared} />
      {/* spec/26 §2: what the page says about itself, and the way to send it. */}
      <Stack direction="row" sx={{ gap: 2, alignItems: 'center', flexWrap: 'wrap' }}>
        <Typography variant="body2" color="text.secondary">
          Public page. Shows the domain and the score, never your email.
        </Typography>
        <CopyButton text={window.location.href} label="Copy link" />
      </Stack>
    </Stack>
  )
}

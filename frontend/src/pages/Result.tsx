import { useEffect } from 'react'
import { Link as RouterLink, useParams } from 'react-router-dom'
import { Button, Skeleton, Stack, Typography } from '@mui/material'
import { CopyButton } from '../components/ui'
import ResultView from '../components/ResultView'
import LiveRun, { useRatingPoll } from '../components/LiveRun'
import { useSession } from '../session'

export default function ResultPage() {
  const { slug = '' } = useParams()
  const { row, err } = useRatingPoll(slug)
  const session = useSession()
  // The full report needs an account, so a visitor goes to sign-up first and
  // lands on the report after; an account goes straight there.
  const full = `/r/${slug}/full`
  const fullHref = session ? full : `/signup?next=${encodeURIComponent(full)}`

  useEffect(() => {
    if (row?.rating) document.title = `${row.domain} scores ${row.rating.Overall.Score}/100 on AI visibility`
  }, [row])

  if (err && !row) {
    return (
      <Stack spacing={2}>
        <Typography variant="h2" component="h1">{err}</Typography>
        <Button component={RouterLink} to="/" variant="outlined" sx={{ alignSelf: 'flex-start' }}>Rate a site</Button>
      </Stack>
    )
  }
  if (!row) return <Skeleton variant="rounded" height={320} />
  if (row.status === 'pending') return <LiveRun row={row} />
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
      <ResultView r={row.rating} lost={row.lost} fullHref={fullHref} opportunitiesTotal={row.opportunities_total ?? 0} />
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

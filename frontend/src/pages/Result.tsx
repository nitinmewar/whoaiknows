import { useEffect, useState } from 'react'
import { Link as RouterLink, useParams } from 'react-router-dom'
import { Box, Button, Skeleton, Stack, Typography } from '@mui/material'
import { ApiError, getRating, type RatingRow } from '../api'
import ResultView from '../components/ResultView'

// Skeleton mirrors the finished layout so the page does not jump when the rating lands.
function Pending({ domain }: { domain: string }) {
  return (
    <Stack spacing={6}>
      <Stack direction="row" spacing={3} sx={{ alignItems: 'flex-end' }}>
        <Skeleton variant="rounded" width={120} height={96} />
        <Box sx={{ flex: 1, pb: 1 }}>
          <Typography variant="h2" component="h1">{domain || ' '}</Typography>
          <Typography color="text.secondary">
            Crawling the site, asking four engines ten questions each, scoring the answers. Usually about two minutes.
          </Typography>
        </Box>
      </Stack>
      <Stack direction="row" spacing={2}>
        {[0, 1, 2, 3].map((i) => (
          <Skeleton key={i} variant="rounded" height={64} sx={{ flex: 1 }} />
        ))}
      </Stack>
      <Skeleton variant="rounded" height={280} />
    </Stack>
  )
}

export default function ResultPage() {
  const { slug = '' } = useParams()
  const [row, setRow] = useState<RatingRow | null>(null)
  const [err, setErr] = useState<string | null>(null)

  useEffect(() => {
    let timer: ReturnType<typeof setTimeout> | undefined
    let cancelled = false
    async function tick() {
      try {
        const r = await getRating(slug)
        if (cancelled) return
        setRow(r)
        if (r.status === 'pending') timer = setTimeout(tick, 3000)
      } catch (x) {
        if (cancelled) return
        const gone = x instanceof ApiError && x.status === 404
        setErr(gone ? 'There is no rating at this address.' : 'Could not load the rating. Retrying.')
        if (!gone) timer = setTimeout(tick, 5000)
      }
    }
    tick()
    return () => {
      cancelled = true
      clearTimeout(timer)
    }
  }, [slug])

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
  if (!row) return <Pending domain="" />
  if (row.status === 'pending') return <Pending domain={row.domain} />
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
      <ResultView r={row.rating} fullHref={`/r/${slug}/full`} />
      <Typography variant="body2" color="text.secondary">
        This page is public and safe to share. It shows only the domain and the score, never your email.
      </Typography>
    </Stack>
  )
}

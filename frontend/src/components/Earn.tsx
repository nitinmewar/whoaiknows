import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Box, Button, Skeleton, Stack, Typography } from '@mui/material'
import { Card, PageLink, SiteMark, Tag, tabular } from './ui'
import {
  citedIn, engineShort, externalShareLine, getOpportunities, kindLabel, oppActions, oppStatusLabel,
  requestOutreach, setOpportunityStatus, type Opportunity,
} from '../api'
import type { Tone } from '../theme'
import { busyAction } from './busy'

const kindTone: Record<string, Tone> = {
  community: 'neutral', video: 'neutral', review: 'neutral', listicle: 'neutral', other: 'neutral',
}

function OppRow({ o, onList }: { o: Opportunity; onList: (list: Opportunity[]) => void }) {
  const nav = useNavigate()
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const status = oppStatusLabel[o.Status ?? '']

  async function run(work: () => Promise<void>) {
    setBusy(true)
    setErr('')
    try {
      await work()
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Could not save that. Try again.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Card sx={{ display: 'grid', gap: 1, minWidth: 0 }}>
      <Stack direction="row" sx={{ alignItems: 'center', gap: 1, flexWrap: 'wrap', minWidth: 0 }}>
        <PageLink url={o.URL} host={o.Host} />
        <Tag tone={kindTone[o.Kind] ?? 'neutral'}>{kindLabel[o.Kind] ?? o.Kind}</Tag>
        {status && <Tag tone={o.Status === 'won' ? 'good' : 'neutral'}>{status}</Tag>}
      </Stack>
      <Typography variant="body2" color="text.secondary" sx={{ ...tabular, minWidth: 0 }}>
        {citedIn(o.Answers, o.Queries?.length ?? 0)}
        {o.Competitors?.length ? ` · names ${o.Competitors.join(', ')}` : ''}
        {o.Engines?.length ? ` · ${o.Engines.map((e) => engineShort[e] ?? e).join(', ')}` : ''}
      </Typography>
      <Stack direction="row" sx={{ gap: 1, flexWrap: 'wrap', minWidth: 0 }}>
        <Button size="small" variant="outlined"
          {...busyAction(busy, 'Drafting', 'Draft outreach')}
          onClick={() => run(async () => nav(`/app/drafts/${(await requestOutreach(o.URL)).id}`))} />
        {oppActions(o.Status).map((a) => (
          <Button key={a.to} size="small" variant="text"
            {...busyAction(busy, 'Saving', a.label)}
            onClick={() => run(async () => onList((await setOpportunityStatus(o.URL, a.to)).opportunities))} />
        ))}
      </Stack>
      {err && <Typography variant="body2" sx={{ color: 'error.main' }}>{err}</Typography>}
    </Card>
  )
}

// The pages engines cite for a rival and never for us, ranked as the API ranks
// them: by how many answers cite them, which is also the only reason a row
// gives (spec/22 4.1).
export function EarnSection({ share, anyCitations }: { share?: number; anyCitations: boolean }) {
  const [list, setList] = useState<Opportunity[] | null>(null)
  const [err, setErr] = useState('')
  useEffect(() => {
    let off = false
    getOpportunities()
      .then((r) => { if (!off) setList(r.opportunities) })
      .catch(() => { if (!off) setErr('Could not load the pages to earn a mention on.') })
    return () => { off = true }
  }, [])
  const line = externalShareLine(share, anyCitations)
  return (
    <Stack sx={{ gap: 1.5, minWidth: 0 }}>
      {line && <Typography color="text.secondary">{line}</Typography>}
      {err && <Typography variant="body2" sx={{ color: 'error.main' }}>{err}</Typography>}
      {!list && !err && <Skeleton variant="rounded" height={96} />}
      {list?.length === 0 && (
        <Typography color="text.secondary">No external pages are citing competitors on your questions yet.</Typography>
      )}
      {(list ?? []).map((o) => <OppRow key={o.URL} o={o} onList={setList} />)}
    </Stack>
  )
}

// The free rating shows the first three pages and says how many it is holding
// back (spec/22 0). No status and no drafts: those are the plan's.
export function EarnTeaser({ list, total }: { list: Opportunity[]; total: number }) {
  if (!list.length) return null
  const more = total - list.length
  return (
    <Box sx={{ mt: 4 }}>
      <Typography variant="h4" component="h2" sx={{ mb: 1.5 }}>Pages to earn a mention on</Typography>
      <Stack sx={{ gap: 1 }}>
        {list.map((o) => (
          <Card key={o.URL} sx={{ p: 1.5, display: 'flex', alignItems: 'center', gap: 1, flexWrap: 'wrap', minWidth: 0 }}>
            {/* Public page, so the host's own mark (see SiteMark). */}
            <SiteMark domain={o.Host} size={16} own={false} />
            <PageLink url={o.URL} host={o.Host} />
            <Tag tone={kindTone[o.Kind] ?? 'neutral'}>{kindLabel[o.Kind] ?? o.Kind}</Tag>
            <Typography variant="body2" color="text.secondary" sx={{ ...tabular, ml: 'auto' }}>{citedIn(o.Answers)}</Typography>
          </Card>
        ))}
      </Stack>
      {more > 0 && <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>and {more} more with the plan</Typography>}
    </Box>
  )
}

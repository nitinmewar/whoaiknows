import { useEffect, useState, type FormEvent } from 'react'
import { Link as RouterLink } from 'react-router-dom'
import { Alert, Box, Button, Skeleton, Stack, TextField, Typography } from '@mui/material'
import CloseRoundedIcon from '@mui/icons-material/CloseRounded'
import { useApp } from '../AppLayout'
import { Card, IconButtonSquare, Tag, tabular } from '../components/ui'
import {
  ApiError, MAX_COMPETITORS, MAX_QUERIES, getCompetitors, getQueries, setCompetitors, setQueries, type RetiredQuery,
} from '../api'

type Item = { text: string; source?: string }
type Lists = { items: Item[]; retired?: RetiredQuery[] }

const same = (a: Item[], b: Item[]) => a.length === b.length && a.every((x, i) => x.text === b[i].text)

// One editor for both lists. The whole list is sent on save and the stored
// list comes back, so what is on screen after saving is what the server has.
function ListEditor({ title, lead, max, maxLen, placeholder, noun, level = 'page', refresh, load, save }: {
  title: string
  lead: string
  max: number
  maxLen: number
  placeholder: string
  noun: string
  // A section heading when the editor sits inside another page: two h1s on
  // one page is wrong, and the type scale should say which is the subject.
  level?: 'page' | 'section'
  // Bumped by the page when it changes the list behind the editor's back.
  // ponytail: a reload discards an unsaved draft in the add field; make the
  // editor controlled if that ever bites.
  refresh?: number
  load: () => Promise<Lists>
  save: (texts: string[]) => Promise<Lists>
}) {
  const [items, setItems] = useState<Item[] | null>(null)
  const [saved, setSaved] = useState<Item[]>([])
  const [retired, setRetired] = useState<RetiredQuery[]>([])
  const [draft, setDraft] = useState('')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<string | null>(null)
  const [flash, setFlash] = useState(false)

  useEffect(() => {
    let cancelled = false
    load()
      .then((l) => { if (!cancelled) { setItems(l.items); setSaved(l.items); setRetired(l.retired ?? []) } })
      .catch(() => { if (!cancelled) setErr(`Could not load your ${noun}s.`) })
    return () => { cancelled = true }
  }, [load, noun, refresh])

  if (err && !items) return <Alert severity="error">{err}</Alert>
  if (!items) return <Skeleton variant="rounded" height={360} />

  const dirty = !same(items, saved)
  const full = items.length >= max
  // A restored query moves into the list at once; saving makes it stick.
  const waiting = retired.filter((r) => !items.some((x) => x.text.toLowerCase() === r.text.toLowerCase()))
  const text = draft.trim()
  const duplicate = items.some((x) => x.text.toLowerCase() === text.toLowerCase())
  const canAdd = text.length > 0 && text.length <= maxLen && !duplicate && !full

  function add(e: FormEvent) {
    e.preventDefault()
    if (!canAdd) return
    setItems([...items!, { text, source: 'user' }])
    setDraft('')
  }

  async function submit() {
    setBusy(true)
    setErr(null)
    try {
      const l = await save(items!.map((x) => x.text))
      setItems(l.items)
      setSaved(l.items)
      setRetired(l.retired ?? [])
      setFlash(true)
      setTimeout(() => setFlash(false), 1800)
    } catch (x) {
      setErr(x instanceof ApiError ? x.message : 'Could not save. Try again.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Stack sx={{ gap: 2, maxWidth: 760 }}>
      <Stack direction="row" sx={{ alignItems: 'flex-start', justifyContent: 'space-between', gap: 2 }}>
        <Box sx={{ minWidth: 0 }}>
          <Typography variant={level === 'page' ? 'h3' : 'h4'} component={level === 'page' ? 'h1' : 'h2'}>{title}</Typography>
          <Typography color="text.secondary" sx={{ mt: 0.5, maxWidth: '62ch' }}>{lead}</Typography>
        </Box>
        <Typography variant="body2" color="text.secondary" sx={{ whiteSpace: 'nowrap', pt: 0.75, ...tabular }}>
          {items.length} of {max}
        </Typography>
      </Stack>

      <Card sx={{ p: 0, overflow: 'hidden' }}>
        {items.length === 0 ? (
          <Typography color="text.secondary" sx={{ p: 2 }}>Nothing tracked yet. Add your first {noun} below.</Typography>
        ) : (
          items.map((x, i) => (
            <Stack key={`${x.text}-${i}`} direction="row" sx={{
              alignItems: 'center', gap: 1.5, px: 2, py: 1.25,
              borderBottom: i < items.length - 1 ? 1 : 0, borderColor: 'divider',
            }}>
              <Typography variant="body2" color="text.disabled" sx={{ width: 20, ...tabular }}>{i + 1}</Typography>
              <Typography sx={{ flex: 1, minWidth: 0, wordBreak: 'break-word' }}>{x.text}</Typography>
              {x.source === 'auto' && <Tag tone="grey">suggested</Tag>}
              <IconButtonSquare label={`Remove ${x.text}`} onClick={() => setItems(items.filter((_, j) => j !== i))}>
                <CloseRoundedIcon />
              </IconButtonSquare>
            </Stack>
          ))
        )}
      </Card>

      <Stack component="form" onSubmit={add} direction={{ xs: 'column', sm: 'row' }} sx={{ gap: 1 }}>
        <TextField
          value={draft}
          onChange={(e) => setDraft(e.target.value)}
          placeholder={full ? `You are at the limit of ${max}` : placeholder}
          disabled={full}
          slotProps={{ htmlInput: { maxLength: maxLen, 'aria-label': `New ${noun}` } }}
          helperText={duplicate ? 'Already in the list.' : ' '}
          error={duplicate}
        />
        <Button type="submit" variant="outlined" disabled={!canAdd} sx={{ flex: 'none', alignSelf: 'flex-start', height: 44 }}>Add</Button>
      </Stack>

      {err && <Alert severity="error">{err}</Alert>}
      <Stack direction="row" sx={{ alignItems: 'center', gap: 1.5 }}>
        <Button variant="contained" onClick={submit} disabled={!dirty || busy}>{busy ? 'Saving' : 'Save changes'}</Button>
        {dirty && <Typography variant="body2" color="text.secondary">Unsaved changes.</Typography>}
        {flash && !dirty && <Typography variant="body2" sx={{ color: 'success.main' }}>Saved.</Typography>}
      </Stack>

      {waiting.length > 0 && (
        <Box sx={{ mt: 2 }}>
          <Typography variant="h4" component="h2">Retired by the runs</Typography>
          <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5, mb: 1.5, maxWidth: '62ch' }}>
            No engine recommended anyone for these two runs in a row, so nothing can be won or lost on them. Each was replaced. Restore one and it is asked again from the next run.
          </Typography>
          <Card sx={{ p: 0, overflow: 'hidden' }}>
            {waiting.map((r, i) => (
              <Stack key={r.id} direction="row" sx={{
                alignItems: 'center', gap: 1.5, px: 2, py: 1.25,
                borderBottom: i < waiting.length - 1 ? 1 : 0, borderColor: 'divider',
              }}>
                <Box sx={{ flex: 1, minWidth: 0 }}>
                  <Typography sx={{ wordBreak: 'break-word', color: 'text.secondary' }}>{r.text}</Typography>
                  <Typography variant="caption" color="text.disabled">{r.reason}, {new Date(r.retired_at).toLocaleDateString(undefined, { day: 'numeric', month: 'short' })}</Typography>
                </Box>
                <Button size="small" variant="outlined" disabled={full} onClick={() => setItems([...items!, { text: r.text, source: 'user' }])}>Restore</Button>
              </Stack>
            ))}
          </Card>
        </Box>
      )}
    </Stack>
  )
}

export function NoSite() {
  return (
    <Card sx={{ p: 3, maxWidth: 560 }}>
      <Typography variant="h3" component="h1">No site yet</Typography>
      <Typography color="text.secondary" sx={{ mt: 1 }}>Attach a rating on the Overview first, then the lists it tracks appear here.</Typography>
      <Button component={RouterLink} to="/app" variant="contained" sx={{ mt: 2.5 }}>Go to Overview</Button>
    </Card>
  )
}

const queryLists = (r: { queries: { text: string; source: string }[]; retired: RetiredQuery[] }): Lists =>
  ({ items: r.queries.map((q) => ({ text: q.text, source: q.source })), retired: r.retired })
const loadQueries = () => getQueries().then(queryLists)
const saveQueries = (texts: string[]) => setQueries(texts).then(queryLists)
const loadCompetitors = () => getCompetitors().then((r): Lists => ({ items: r.competitors.map((text) => ({ text })) }))
const saveCompetitors = (texts: string[]) => setCompetitors(texts).then((r): Lists => ({ items: r.competitors.map((text) => ({ text })) }))

export function QueriesPage() {
  const { me } = useApp()
  if (!me.site) return <NoSite />
  return (
    <ListEditor
      title="Queries"
      lead="What a buyer types into an AI assistant, in their own words and with their situation. Every weekly run asks each of these on every engine. Suggested ones came from your rating or a run's top-up; edit freely."
      max={MAX_QUERIES}
      maxLen={200}
      placeholder="I'm a freelance designer with 20 clients. What should I use for invoicing?"
      noun="query"
      load={loadQueries}
      save={saveQueries}
    />
  )
}

// The tracked list, for the Competitors page to render below the board.
export function CompetitorList({ level, refresh }: { level?: 'page' | 'section'; refresh?: number }) {
  return (
    <ListEditor
      title="Tracked competitors"
      lead="The brands you want measured against you every run. A tracked rival stays on the board even in a week nobody named them."
      max={MAX_COMPETITORS}
      maxLen={80}
      placeholder="Competitor name"
      noun="competitor"
      level={level}
      refresh={refresh}
      load={loadCompetitors}
      save={saveCompetitors}
    />
  )
}

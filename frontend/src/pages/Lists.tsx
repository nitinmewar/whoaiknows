import { useEffect, useState, type FormEvent, type ReactNode } from 'react'
import { Link as RouterLink } from 'react-router-dom'
import { Alert, Box, Button, Skeleton, Stack, TextField, Typography } from '@mui/material'
import CloseRoundedIcon from '@mui/icons-material/CloseRounded'
import { GlobeIcon } from 'lucide-react'
import { NO_SITE, limitsFor, planFor } from '../plan'
import { RouteEmpty } from '../components/RouteEmpty'
import { useApp, useSiteRating } from '../AppLayout'
import { Group, IconButtonSquare, PageHead, Row, Tag, tabular } from '../components/ui'
import {
  ApiError, getCompetitors, getQueries, setCompetitors, setQueries,
  type RetiredQuery, type Scout,
} from '../api'
import { busyAction } from '../components/busy'

// One measure for every settings surface, so two sections stacked on a page
// share an edge instead of ending 150px apart.
export const SETTINGS_W = 900

type Item = { text: string; source?: string; note?: string }
type Lists = { items: Item[]; retired?: RetiredQuery[] }

const same = (a: Item[], b: Item[]) => a.length === b.length && a.every((x, i) => x.text === b[i].text)

// One editor for both lists. The whole list is sent on save and the stored
// list comes back, so what is on screen after saving is what the server has.
function ListEditor({ title, lead, max, maxLen, placeholder, noun, level = 'page', refresh, load, save, extra }: {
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
  // A section under the list that can put a row into it. The editor owns the
  // draft list, so anything that adds to it goes through here.
  extra?: (list: { add: (text: string) => void; has: (text: string) => boolean; full: boolean }) => ReactNode
}) {
  const plan = useApp().me.user.plan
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
    <Stack sx={level === 'page'
      // Same rule as Billing: the band spans the column, the body does not.
      ? { gap: 2, '& > *': { maxWidth: SETTINGS_W }, '& > header': { maxWidth: 'none' } }
      : { gap: 2, maxWidth: SETTINGS_W }}>
      {/* At page level this is the page's own header band; demoted into
          another page it stays an ordinary section heading. */}
      {level === 'page' ? (
        <PageHead
          title={title}
          lead={lead}
          action={<Typography variant="body2" color="text.secondary" sx={{ whiteSpace: 'nowrap', ...tabular }}>{items.length} of {max}</Typography>}
        />
      ) : (
        <Stack direction="row" sx={{ alignItems: 'flex-start', justifyContent: 'space-between', gap: 2 }}>
          <Box sx={{ minWidth: 0 }}>
            <Typography variant="h4" component="h2">{title}</Typography>
            <Typography color="text.secondary" sx={{ mt: 0.5, maxWidth: '62ch' }}>{lead}</Typography>
          </Box>
          <Typography variant="body2" color="text.secondary" sx={{ whiteSpace: 'nowrap', pt: 0.75, ...tabular }}>
            {items.length} of {max}
          </Typography>
        </Stack>
      )}

      {/* After a downgrade the saved list is longer than the plan buys. The
          rows are kept — a plan change never deletes what a customer wrote,
          and they come back whole on the way up — but the run asks the
          plan's worth, so the counter reading "25 of 10" has to say why it
          is not a bug. The cap is enforced on the server (planCap in the
          worker); this is the sentence that makes it visible. */}
      {items.length > max && (
        <Alert severity="info">
          {planFor(plan).name} asks the first {max} of these every Monday. The rest are kept, and come
          back in full if you move up a plan.
        </Alert>
      )}

      <Group>
        {items.length === 0 ? (
          <Typography color="text.secondary" sx={{ p: 2 }}>Nothing tracked yet. Add your first {noun} below.</Typography>
        ) : (
          items.map((x, i) => (
            <Row
              key={`${x.text}-${i}`}
              trailing={
                <Stack direction="row" sx={{ alignItems: 'center', gap: 1 }}>
                  {x.source === 'auto' && <Tag>suggested</Tag>}
                  <IconButtonSquare label={`Remove ${x.text}`} onClick={() => setItems(items.filter((_, j) => j !== i))}>
                    <CloseRoundedIcon />
                  </IconButtonSquare>
                </Stack>
              }
            >
              <Stack direction="row" sx={{ alignItems: 'baseline', gap: 1.5, minWidth: 0 }}>
                <Typography variant="body2" color="text.disabled" sx={{ width: 20, flex: 'none', ...tabular }}>{i + 1}</Typography>
                <Stack sx={{ minWidth: 0 }}>
                  <Typography sx={{ wordBreak: 'break-word' }}>{x.text}</Typography>
                  {x.note && <Typography variant="caption" color="text.disabled">{x.note}</Typography>}
                </Stack>
              </Stack>
            </Row>
          ))
        )}
      </Group>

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
        <Button variant="contained" onClick={submit} {...busyAction(busy, 'Saving', 'Save changes')} disabled={!dirty || busy} />
        {dirty && <Typography variant="body2" color="text.secondary">Unsaved changes.</Typography>}
        {flash && !dirty && <Typography variant="body2" sx={{ color: 'success.main' }}>Saved.</Typography>}
      </Stack>

      {waiting.length > 0 && (
        <Box sx={{ mt: 2 }}>
          {/* Title and lead through Group's own props, like every other
              section here. Hand-rolling them beside an untitled Group was a
              third idiom on a page that should have one. */}
          <Group
            title="Retired by the runs"
            lead="Taken out after two runs in a row said the same thing: no engine recommended anyone, or the question is off your market now. Each was replaced. Restore one and it is asked again from the next run."
          >
            {waiting.map((r) => (
              <Row key={r.id} trailing={
                <Button size="small" variant="outlined" disabled={full} onClick={() => setItems([...items!, { text: r.text, source: 'user' }])}>Restore</Button>
              }>
                <Typography sx={{ wordBreak: 'break-word', color: 'text.secondary' }}>{r.text}</Typography>
                <Typography variant="caption" color="text.disabled">{r.reason}, {new Date(r.retired_at).toLocaleDateString(undefined, { day: 'numeric', month: 'short' })}</Typography>
              </Row>
            ))}
          </Group>
        </Box>
      )}

      {extra?.({
        add: (text) => setItems((cur) => (cur!.some((x) => x.text.toLowerCase() === text.toLowerCase()) ? cur : [...cur!, { text, source: 'user' }])),
        has: (text) => items.some((x) => x.text.toLowerCase() === text.toLowerCase()),
        full,
      })}
    </Stack>
  )
}

// The same fact as a never-paid account's no-site screen, so it is the same
// shape and the same words: one glyph, the headline that names what is
// missing, one line, and the one free action that fixes it. This one is
// reached by an account that HAS paid and has no site yet, which is rarer but
// is the identical situation, and two different screens for it would be two
// different answers to one question.
export function NoSite() {
  return (
    <RouteEmpty
      icon={<GlobeIcon />}
      title={NO_SITE.head}
      line="Rate your site first and the lists every run tracks are drafted from it. It is free and takes about two minutes."
    >
      <Button component={RouterLink} to={NO_SITE.action.to} variant="contained">{NO_SITE.action.label}</Button>
    </RouteEmpty>
  )
}

const queryLists = (r: { queries: { text: string; source: string; note?: string }[]; retired: RetiredQuery[] }): Lists =>
  ({ items: r.queries.map((q) => ({ text: q.text, source: q.source, note: q.note })), retired: r.retired })
const loadQueries = () => getQueries().then(queryLists)
const saveQueries = (texts: string[]) => setQueries(texts).then(queryLists)
const loadCompetitors = () => getCompetitors().then((r): Lists => ({ items: r.competitors.map((text) => ({ text })) }))
const saveCompetitors = (texts: string[]) => setCompetitors(texts).then((r): Lists => ({ items: r.competitors.map((text) => ({ text })) }))


// One scout's evidence: how crowded the question is, who is on it, and
// whether we were there at all.
function scoutLine(s: Scout): string {
  const parts = [`Rivals named on ${s.Rivals} of ${s.Engines} engines`]
  const top = (s.Brands ?? []).slice(0, 2)
  if (top.length > 0) parts.push(top.join(', '))
  if (s.Named > 0) parts.push(`you were named on ${s.Named}`)
  return parts.join(' · ')
}

// Worth tracking: the questions the last run asked beside the list (spec/25
// §2). They never touch the score; tracking one is the customer's call, and
// the row joins the list above, where Save changes sends it.
function WorthTracking({ add, has, full }: { add: (text: string) => void; has: (text: string) => boolean; full: boolean }) {
  const { row } = useSiteRating()
  const scouts = row?.rating?.Scouts ?? []
  return (
    <Box sx={{ mt: 2 }}>
      {/* A page-level list section on a settings page, so it is a Group like
          the query list above it and the retired list between them: title
          outside, one container, hairline rows, and the empty state inside
          the container rather than loose under the heading. */}
      <Group
        title="Worth tracking"
        lead="Fresh questions the last run asked beside your list, to show you what the engines do with them. They are never in your score. Track one and it is measured from the next run."
      >
        {scouts.length === 0 ? (
          <Typography color="text.secondary" sx={{ p: 2 }}>No scouts yet; they arrive with the next weekly run.</Typography>
        ) : scouts.map((s) => (
          <Row
            key={s.Query}
            trailing={
              <Button size="small" variant="outlined" disabled={full || has(s.Query)} onClick={() => add(s.Query)}>
                {has(s.Query) ? 'Tracked' : 'Track'}
              </Button>
            }
          >
            <Typography sx={{ wordBreak: 'break-word' }}>{s.Query}</Typography>
            {/* The scout line is measured evidence — how crowded the question
                is and who holds it — not absent data, so it takes the muted
                ink step rather than the faint one reserved for nothing-here. */}
            <Typography variant="caption" color="text.secondary">{scoutLine(s)}</Typography>
          </Row>
        ))}
      </Group>
    </Box>
  )
}

export function QueriesPage() {
  const { me } = useApp()
  // The caps are the account's plan's, not the app's. plan.ts holds the table.
  const caps = limitsFor(me.user.plan)
  if (!me.site) return <NoSite />
  // Market used to sit under this list. It governs every run, not the query
  // list, so it lives on Settings now and the page is one thing again.
  return (
    <ListEditor
      title="Queries"
      lead="What a buyer types into an AI assistant, in their own words and with their situation. Every weekly run asks each of these on every engine. Suggested ones came from your rating or a run's top-up; edit freely."
      max={caps.queries}
      maxLen={200}
      placeholder="I'm a freelance designer with 20 clients. What should I use for invoicing?"
      noun="query"
      load={loadQueries}
      save={saveQueries}
      extra={(list) => <WorthTracking {...list} />}
    />
  )
}

// The tracked list, for the Competitors page to render below the board.
export function CompetitorList({ level, refresh }: { level?: 'page' | 'section'; refresh?: number }) {
  const caps = limitsFor(useApp().me.user.plan)
  return (
    <ListEditor
      title="Tracked competitors"
      lead="The brands you want measured against you every run. A tracked rival stays on the board even in a week nobody named them."
      max={caps.rivals}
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

import { useEffect, useState, type FormEvent, type ReactNode } from 'react'
import { Link as RouterLink } from 'react-router-dom'
import { Alert, Box, Button, MenuItem, Skeleton, Stack, TextField, Typography } from '@mui/material'
import CloseRoundedIcon from '@mui/icons-material/CloseRounded'
import { useApp, useSiteRating } from '../AppLayout'
import { Card, Group, IconButtonSquare, PageHead, Row, Tag, tabular } from '../components/ui'
import {
  ApiError, MAX_COMPETITORS, MAX_QUERIES, getCompetitors, getQueries, setCompetitors, setMarket, setQueries,
  type RetiredQuery, type Scout,
} from '../api'

// One measure for every settings surface, so two sections stacked on a page
// share an edge instead of ending 150px apart.
export const SETTINGS_W = 900

type Item = { text: string; source?: string }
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
                <Typography sx={{ minWidth: 0, wordBreak: 'break-word' }}>{x.text}</Typography>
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
        <Button variant="contained" onClick={submit} disabled={!dirty || busy}>{busy ? 'Saving' : 'Save changes'}</Button>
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
            lead="No engine recommended anyone for these two runs in a row, so nothing can be won or lost on them. Each was replaced. Restore one and it is asked again from the next run."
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

// The markets a customer can pick. Deliberately a short list of places people
// actually ask us about rather than every ISO code: a wrong code is a whole
// run asked in the wrong country.
const COUNTRIES: [string, string][] = [
  ['US', 'United States'], ['GB', 'United Kingdom'], ['IN', 'India'], ['CA', 'Canada'],
  ['AU', 'Australia'], ['DE', 'Germany'], ['FR', 'France'], ['ES', 'Spain'], ['IT', 'Italy'],
  ['NL', 'Netherlands'], ['SE', 'Sweden'], ['PL', 'Poland'], ['BR', 'Brazil'], ['MX', 'Mexico'],
  ['AR', 'Argentina'], ['JP', 'Japan'], ['KR', 'South Korea'], ['CN', 'China'], ['SG', 'Singapore'],
  ['ID', 'Indonesia'], ['AE', 'United Arab Emirates'], ['SA', 'Saudi Arabia'], ['ZA', 'South Africa'],
  ['NG', 'Nigeria'], ['IL', 'Israel'], ['TR', 'Turkey'],
]
const LANGUAGES: [string, string][] = [
  ['en', 'English'], ['hi', 'Hindi'], ['es', 'Spanish'], ['pt', 'Portuguese'], ['fr', 'French'],
  ['de', 'German'], ['it', 'Italian'], ['nl', 'Dutch'], ['sv', 'Swedish'], ['pl', 'Polish'],
  ['ja', 'Japanese'], ['ko', 'Korean'], ['zh', 'Chinese'], ['ar', 'Arabic'], ['id', 'Indonesian'],
  ['he', 'Hebrew'], ['tr', 'Turkish'],
]

// One market per site: where the buyer is, and what they ask in. Both empty
// is a United States buyer asking in English, which is what every run did
// before this existed and what the free rating still does.
function MarketCard() {
  const { me, reload } = useApp()
  const site = me.site!
  const [country, setCountry] = useState(site.country)
  const [language, setLanguage] = useState(site.language)
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<string | null>(null)
  const [saved, setSaved] = useState(false)

  const dirty = country !== site.country || language !== site.language

  async function save() {
    setBusy(true)
    setErr(null)
    try {
      // A language with no country has nowhere to be asked from, so clearing
      // the country clears both rather than sending a pair the server refuses.
      const lang = country ? language : ''
      await setMarket(country, lang)
      setLanguage(lang)
      setSaved(true)
      await reload()
    } catch (x) {
      setErr(x instanceof ApiError ? x.message : 'Could not save. Try again.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Group
      title="Market"
      lead="Where your buyers are, and what they ask in. Runs ask the engines as someone there, so the answers name what is actually available and priced locally."
    >
      {err && <Alert severity="error" sx={{ m: 2 }}>{err}</Alert>}
      <Stack direction="row" sx={{ gap: 1.5, p: 2, flexWrap: 'wrap', alignItems: 'flex-start' }}>
        <TextField
          select
          size="small"
          label="Country"
          value={country}
          onChange={(e) => { setCountry(e.target.value); setSaved(false) }}
          sx={{ width: 240, flex: 'none' }}
        >
          <MenuItem value="">Default (United States)</MenuItem>
          {COUNTRIES.map(([code, name]) => <MenuItem key={code} value={code}>{name}</MenuItem>)}
        </TextField>
        <TextField
          select
          size="small"
          label="Language"
          value={language}
          disabled={!country}
          onChange={(e) => { setLanguage(e.target.value); setSaved(false) }}
          helperText={country ? undefined : 'Pick a country first'}
          sx={{ width: 240, flex: 'none' }}
        >
          <MenuItem value="">Default (English)</MenuItem>
          {LANGUAGES.map(([code, name]) => <MenuItem key={code} value={code}>{name}</MenuItem>)}
        </TextField>
        <Button variant="contained" disabled={!dirty || busy} onClick={save} sx={{ mt: 0.25 }}>
          {busy ? 'Saving' : 'Save'}
        </Button>
      </Stack>
      <Typography variant="body2" color="text.secondary" sx={{ px: 2, py: 1.75 }}>
        {saved && !dirty
          ? 'Saved. It applies from the next run.'
          : 'Applies from the next run. Your queries stay as written; delete the ones you no longer want and the next top-up writes new ones for this market.'}
      </Typography>
    </Group>
  )
}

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
  if (!me.site) return <NoSite />
  return (
    <Stack sx={{ gap: 3 }}>
      <ListEditor
        title="Queries"
        lead="What a buyer types into an AI assistant, in their own words and with their situation. Every weekly run asks each of these on every engine. Suggested ones came from your rating or a run's top-up; edit freely."
        max={MAX_QUERIES}
        maxLen={200}
        placeholder="I'm a freelance designer with 20 clients. What should I use for invoicing?"
        noun="query"
        load={loadQueries}
        save={saveQueries}
        extra={(list) => <WorthTracking {...list} />}
      />
      {/* Below the list, so the page's h1 comes before this section's h2. */}
      <Box sx={{ maxWidth: SETTINGS_W }}><MarketCard /></Box>
    </Stack>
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

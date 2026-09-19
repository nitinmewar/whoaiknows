import { useEffect, useState, type FormEvent, type ReactNode } from 'react'
import { Link as RouterLink } from 'react-router-dom'
import { Alert, Box, Button, MenuItem, Skeleton, Stack, TextField, Typography } from '@mui/material'
import CloseRoundedIcon from '@mui/icons-material/CloseRounded'
import { useApp, useSiteRating } from '../AppLayout'
import { Card, IconButtonSquare, Tag, tabular } from '../components/ui'
import {
  ApiError, MAX_COMPETITORS, MAX_QUERIES, getCompetitors, getQueries, setCompetitors, setMarket, setQueries,
  type RetiredQuery, type Scout,
} from '../api'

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
    <Card sx={{ p: 3 }}>
      <Typography variant="h4" component="h2">Market</Typography>
      <Typography color="text.secondary" sx={{ mt: 1, maxWidth: '64ch' }}>
        Where your buyers are, and what they ask in. Runs ask the engines as someone there, so the
        answers name what is actually available and priced locally.
      </Typography>
      {err && <Alert severity="error" sx={{ mt: 2 }}>{err}</Alert>}
      <Stack direction="row" sx={{ gap: 1.5, mt: 2.5, flexWrap: 'wrap', alignItems: 'flex-start' }}>
        <TextField
          select
          size="small"
          label="Country"
          value={country}
          onChange={(e) => { setCountry(e.target.value); setSaved(false) }}
          sx={{ minWidth: 220 }}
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
          sx={{ minWidth: 220 }}
        >
          <MenuItem value="">Default (English)</MenuItem>
          {LANGUAGES.map(([code, name]) => <MenuItem key={code} value={code}>{name}</MenuItem>)}
        </TextField>
        <Button variant="contained" disabled={!dirty || busy} onClick={save} sx={{ mt: 0.25 }}>
          {busy ? 'Saving' : 'Save'}
        </Button>
      </Stack>
      <Typography variant="body2" color="text.secondary" sx={{ mt: 2 }}>
        {saved && !dirty
          ? 'Saved. It applies from the next run.'
          : 'Applies from the next run. Your queries stay as written; delete the ones you no longer want and the next top-up writes new ones for this market.'}
      </Typography>
    </Card>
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
      <Typography variant="h4" component="h2">Worth tracking</Typography>
      <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5, mb: 1.5, maxWidth: '62ch' }}>
        Fresh questions the last run asked beside your list, to show you what the engines do with them. They are never in your score. Track one and it is measured from the next run.
      </Typography>
      {scouts.length === 0 ? (
        <Typography color="text.secondary">No scouts yet; they arrive with the next weekly run.</Typography>
      ) : (
        <Card sx={{ p: 0, overflow: 'hidden' }}>
          {scouts.map((s, i) => (
            <Stack key={s.Query} direction="row" sx={{
              alignItems: 'center', gap: 1.5, px: 2, py: 1.25,
              borderBottom: i < scouts.length - 1 ? 1 : 0, borderColor: 'divider',
            }}>
              <Box sx={{ flex: 1, minWidth: 0 }}>
                <Typography sx={{ wordBreak: 'break-word' }}>{s.Query}</Typography>
                <Typography variant="caption" color="text.disabled">{scoutLine(s)}</Typography>
              </Box>
              <Button size="small" variant="outlined" disabled={full || has(s.Query)} onClick={() => add(s.Query)}>
                {has(s.Query) ? 'Tracked' : 'Track'}
              </Button>
            </Stack>
          ))}
        </Card>
      )}
    </Box>
  )
}

export function QueriesPage() {
  const { me } = useApp()
  if (!me.site) return <NoSite />
  return (
    <Stack sx={{ gap: 2 }}>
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
      <MarketCard />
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

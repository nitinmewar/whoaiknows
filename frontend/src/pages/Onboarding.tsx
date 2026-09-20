import { useEffect, useMemo, useState, type FormEvent, type ReactNode } from 'react'
import { useNavigate } from 'react-router-dom'
import {
  Alert, Box, Button, MenuItem, Skeleton, Stack, TextField, Typography,
} from '@mui/material'
import CheckRoundedIcon from '@mui/icons-material/CheckRounded'
import CloseRoundedIcon from '@mui/icons-material/CloseRounded'
import EditRoundedIcon from '@mui/icons-material/EditRounded'
import { limitsFor, planFor } from '../plan'
import { useApp } from '../AppLayout'
import { Card, Group, IconButtonSquare, PageHead, Row, Tag, tabular } from '../components/ui'
import { COUNTRIES, LANGUAGES } from './Account'
import { losses, wins } from '../overview'
import {
  ApiError, finishOnboarding, getCompetitors, getLatest, getQueries,
  setCompetitors, setMarket, setQueries, type Rating,
} from '../api'

// Moment 2 (spec/26 §3): the four steps between paying and the first report.
// The order is pay, onboard, run — checkout is the moment the customer
// commits, this is what they do next, and nothing is asked of an engine until
// step 4. They are four cards on one page with a rail beside them, because a
// wizard that hides the other three steps hides how short the whole thing is.
//
// Steps 1 to 3 save through the endpoints the Queries, Competitors and
// Settings pages already use, so nothing here is a second way to write the
// same row. Step 4 is the only new call.

const STEPS = ['This is what we read', "Your buyers' questions", 'Who you are up against', 'Start the first run']

// Where the questions came from, in the customer's terms. A question the free
// rating lost is the one that earns the first minute of attention, so it is
// labelled and sorted first.
type QTag = 'lose' | 'win' | 'new'
const TAG_LABEL: Record<QTag, string> = { lose: 'you lose this', win: 'you win this', new: 'new' }
const TAG_TONE: Record<QTag, 'bad' | 'good' | 'neutral'> = { lose: 'bad', win: 'good', new: 'neutral' }
// Without a rating of their own there is nothing lost or won yet, so the same
// list is labelled for what it actually is: a suggestion (spec/26 §3, last
// paragraph).
const SUGGESTED: Record<QTag, string> = { lose: 'we suggest', win: 'we suggest', new: 'yours' }

// A question that names a brand measures nothing: the answer names it back by
// construction. Go enforces this on the generated list (`llm.unbranded`); here
// it is the field saying so while the customer types.
//
// Whole words only, never substrings — a substring ban on "tutor" once failed
// a correct question containing "tutorials" (CLAUDE.md).
const escape = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
function brandIn(text: string, brands: string[]): string | null {
  for (const b of brands) {
    const term = b.trim()
    if (term.length < 3) continue
    if (new RegExp(`(^|[^\\p{L}\\p{N}])${escape(term)}($|[^\\p{L}\\p{N}])`, 'iu').test(text)) return term
  }
  return null
}

// The rail. A list, so a screen reader hears "step 2 of 4" rather than four
// loose words, and the current step is announced as current.
function Rail({ open, doneTo, go }: { open: number; doneTo: number; go: (n: number) => void }) {
  return (
    <Box component="nav" aria-label="Setup steps" sx={{ position: { md: 'sticky' }, top: { md: 88 }, minWidth: 0 }}>
      <Stack component="ol" sx={{ listStyle: 'none', m: 0, p: 0, gap: 0.25 }}>
        {STEPS.map((label, i) => {
          const n = i + 1
          const done = n <= doneTo
          const now = n === open
          return (
            <Box component="li" key={label} sx={{ minWidth: 0 }}>
              <Stack
                component="button"
                type="button"
                direction="row"
                onClick={() => go(n)}
                aria-current={now ? 'step' : undefined}
                sx={{
                  alignItems: 'center', gap: 1.25, width: '100%', textAlign: 'left', minWidth: 0,
                  border: 0, borderRadius: '6px', px: 1, py: 0.75, cursor: 'pointer',
                  bgcolor: now ? 'action.hover' : 'transparent',
                  '&:hover': { bgcolor: 'action.hover' },
                }}
              >
                <Box sx={{
                  width: 20, height: 20, borderRadius: '50%', display: 'grid', placeItems: 'center', flex: 'none',
                  bgcolor: done ? 'text.primary' : 'transparent',
                  border: done ? 0 : 1.5, borderColor: now ? 'text.primary' : 'divider',
                  color: 'background.paper', fontSize: 11, fontWeight: 600,
                  '& svg': { fontSize: 13 },
                }}>
                  {done ? <CheckRoundedIcon /> : <Box component="span" sx={{ color: now ? 'text.primary' : 'text.disabled', ...tabular }}>{n}</Box>}
                </Box>
                <Typography variant="body2" sx={{
                  minWidth: 0, color: done || now ? 'text.primary' : 'text.secondary',
                  fontWeight: now ? 600 : 400,
                }}>
                  {label}
                </Typography>
              </Stack>
            </Box>
          )
        })}
      </Stack>
    </Box>
  )
}

// One step. Done and closed, it is a summary line with a way back in; open, it
// is the card. Everything is rendered at rest — nothing here waits on an
// animation to become readable (CLAUDE.md).
function Step({ n, open, done, summary, onOpen, children }: {
  n: number; open: boolean; done: boolean; summary: string; onOpen: () => void; children: ReactNode
}) {
  const title = STEPS[n - 1]
  if (!open) {
    return (
      <Card sx={{ p: 0 }}>
        <Row trailing={
          <Button size="small" variant="text" onClick={onOpen} aria-label={`${done ? 'Change' : 'Open'} step ${n}, ${title}`}>
            {done ? 'Change' : 'Open'}
          </Button>
        }>
          <Stack direction="row" sx={{ alignItems: 'center', gap: 1, minWidth: 0 }}>
            {done && <CheckRoundedIcon sx={{ fontSize: 16, color: 'success.main', flex: 'none' }} />}
            <Typography variant="h4" component="h2" sx={{ minWidth: 0 }}>{title}</Typography>
          </Stack>
          <Typography variant="body2" color="text.secondary" sx={{ mt: 0.25, wordBreak: 'break-word' }}>{summary}</Typography>
        </Row>
      </Card>
    )
  }
  return (
    <Card sx={{ p: 2.5 }}>
      <Typography variant="h4" component="h2">{title}</Typography>
      <Box sx={{ mt: 1.5 }}>{children}</Box>
    </Card>
  )
}

// An editable list of short texts: the shape steps 2 and 3 share. The whole
// list is sent when the step is confirmed, exactly as the Queries and
// Competitors pages send theirs.
function ListStep({ items, setItems, max, maxLen, noun, placeholder, brands, tagOf, label }: {
  items: string[]
  setItems: (next: string[]) => void
  max: number
  maxLen: number
  noun: string
  placeholder: string
  brands: string[]
  tagOf?: (text: string) => QTag
  label: (t: QTag) => string
}) {
  const [draft, setDraft] = useState('')
  const [editing, setEditing] = useState<number | null>(null)
  const [edit, setEdit] = useState('')

  const text = draft.trim()
  const full = items.length >= max
  const duplicate = items.some((x) => x.toLowerCase() === text.toLowerCase())
  const branded = brandIn(text, brands)
  const canAdd = text.length > 0 && text.length <= maxLen && !duplicate && !full && !branded

  function add(e: FormEvent) {
    e.preventDefault()
    if (!canAdd) return
    setItems([...items, text])
    setDraft('')
  }
  function commit(i: number) {
    const next = edit.trim()
    if (next && !brandIn(next, brands)) setItems(items.map((x, j) => (j === i ? next : x)))
    setEditing(null)
  }

  return (
    <>
      <Group>
        {items.length === 0 ? (
          <Typography color="text.secondary" sx={{ p: 2 }}>
            Nothing here yet. Add the first {noun} below.
          </Typography>
        ) : items.map((x, i) => (
          <Row
            key={`${x}-${i}`}
            trailing={editing === i ? null : (
              <Stack direction="row" sx={{ alignItems: 'center', gap: 0.5 }}>
                {tagOf && <Tag tone={TAG_TONE[tagOf(x)]}>{label(tagOf(x))}</Tag>}
                <IconButtonSquare label={`Edit ${x}`} onClick={() => { setEditing(i); setEdit(x) }}>
                  <EditRoundedIcon />
                </IconButtonSquare>
                <IconButtonSquare label={`Remove ${x}`} onClick={() => setItems(items.filter((_, j) => j !== i))}>
                  <CloseRoundedIcon />
                </IconButtonSquare>
              </Stack>
            )}
          >
            {editing === i ? (
              <Stack direction="row" sx={{ gap: 1, alignItems: 'flex-start', py: 0.5 }}>
                <TextField
                  value={edit}
                  onChange={(e) => setEdit(e.target.value)}
                  onKeyDown={(e) => { if (e.key === 'Enter') commit(i) }}
                  autoFocus
                  size="small"
                  fullWidth
                  slotProps={{ htmlInput: { maxLength: maxLen, 'aria-label': `${noun} ${i + 1}` } }}
                  error={!!brandIn(edit, brands)}
                  helperText={brandIn(edit, brands) ? `Leave "${brandIn(edit, brands)}" out: a question that names a brand is answered by the name.` : ' '}
                />
                <Button size="small" variant="contained" onClick={() => commit(i)} sx={{ flex: 'none', mt: 0.25 }}>Save</Button>
                <Button size="small" variant="text" onClick={() => setEditing(null)} sx={{ flex: 'none', mt: 0.25 }}>Cancel</Button>
              </Stack>
            ) : (
              <Stack direction="row" sx={{ alignItems: 'baseline', gap: 1.5, minWidth: 0 }}>
                <Typography variant="body2" color="text.disabled" sx={{ width: 20, flex: 'none', ...tabular }}>{i + 1}</Typography>
                <Typography sx={{ minWidth: 0, wordBreak: 'break-word' }}>{x}</Typography>
              </Stack>
            )}
          </Row>
        ))}
      </Group>

      <Stack component="form" onSubmit={add} direction={{ xs: 'column', sm: 'row' }} sx={{ gap: 1, mt: 1.5 }}>
        <TextField
          value={draft}
          onChange={(e) => setDraft(e.target.value)}
          placeholder={full ? `You are at the limit of ${max}` : placeholder}
          disabled={full}
          fullWidth
          slotProps={{ htmlInput: { maxLength: maxLen, 'aria-label': `New ${noun}` } }}
          error={!!branded || duplicate}
          helperText={
            branded ? `Leave "${branded}" out: a question that names a brand is answered by the name, not by what you sell.`
              : duplicate ? 'Already in the list.'
                : ' '
          }
        />
        <Button type="submit" variant="outlined" disabled={!canAdd} sx={{ flex: 'none', alignSelf: 'flex-start', height: 44 }}>Add</Button>
      </Stack>
    </>
  )
}

// A fact we read off the site. Shown, not editable: the profile is extracted
// again on every run, so an edit here would be overwritten by Monday
// (spec/21 §5). What the customer can correct is the market and the questions.
function Fact({ label, value }: { label: string; value: string }) {
  return (
    <Row>
      <Stack direction={{ xs: 'column', sm: 'row' }} sx={{ gap: { xs: 0.25, sm: 2 }, minWidth: 0, alignItems: { sm: 'baseline' } }}>
        <Typography variant="body2" color="text.secondary" sx={{ width: { sm: 140 }, flex: 'none' }}>{label}</Typography>
        <Typography sx={{ minWidth: 0, wordBreak: 'break-word' }}>{value}</Typography>
      </Stack>
    </Row>
  )
}

const nameOf = (list: [string, string][], code: string, fallback: string) =>
  list.find(([c]) => c === code)?.[1] ?? fallback

export default function OnboardingPage() {
  const { me, reload } = useApp()
  const caps = limitsFor(me.user.plan)
  const navigate = useNavigate()
  const site = me.site
  const [open, setOpen] = useState(1)
  const [doneTo, setDoneTo] = useState(0)
  const [rating, setRating] = useState<Rating | null>(null)
  const [queries, setQs] = useState<string[] | null>(null)
  const [rivals, setRivals] = useState<string[] | null>(null)
  const [country, setCountry] = useState(site?.country ?? '')
  const [language, setLanguage] = useState(site?.language ?? '')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<string | null>(null)

  useEffect(() => {
    if (!site) return
    let cancelled = false
    Promise.all([
      // A bare signup has no rating of its own; the steps still work, with
      // suggestions instead of losses.
      getLatest().then((r) => r.rating ?? null).catch(() => null),
      getQueries().then((r) => r.queries.map((q) => q.text)),
      getCompetitors().then((r) => r.competitors),
    ])
      .then(([r, qs, cs]) => {
        if (cancelled) return
        setRating(r)
        setQs(qs)
        setRivals(cs)
      })
      .catch(() => { if (!cancelled) setErr('Could not load your setup. Reload and try again.') })
    return () => { cancelled = true }
  }, [site])

  // Which questions the rating lost, won, or never asked. Sorted losses first:
  // the question you lose is the one worth reading.
  const tags = useMemo(() => {
    const m = new Map<string, QTag>()
    if (rating) {
      for (const w of wins(rating.Results, 999)) m.set(w.query.toLowerCase(), 'win')
      for (const l of losses(rating.Results, 999)) m.set(l.query.toLowerCase(), 'lose')
    }
    return m
  }, [rating])
  const tagOf = (text: string): QTag => tags.get(text.trim().toLowerCase()) ?? 'new'

  // The names that may not appear in a question: the brand's own, its domain
  // label, and every rival on the list beside it.
  const brands = useMemo(() => {
    const own = [rating?.Profile?.name ?? '', (site?.domain ?? '').split('.')[0]]
    return [...own, ...(rivals ?? [])].filter(Boolean)
  }, [rating, rivals, site])

  if (!site) {
    return (
      <Card sx={{ p: 3, maxWidth: 560 }}>
        <Typography variant="h3" component="h1">No site yet</Typography>
        <Typography color="text.secondary" sx={{ mt: 1 }}>
          Rate a site first; setting up tracks the site the rating is for.
        </Typography>
        <Button href="/" variant="contained" sx={{ mt: 2.5 }}>Rate your site</Button>
      </Card>
    )
  }
  if (err && !queries) return <Alert severity="error">{err}</Alert>
  if (!queries || !rivals) return <Skeleton variant="rounded" height={520} />

  const p = rating?.Profile
  const fresh = !rating // a bare signup: nothing has been read yet
  const sorted = [...queries].sort((a, b) => {
    const rank = { lose: 0, win: 1, new: 2 }
    return rank[tagOf(a)] - rank[tagOf(b)]
  })
  const engines = rating?.PerEngine?.length ?? 0
  const countryName = nameOf(COUNTRIES, country, 'United States')
  const languageName = nameOf(LANGUAGES, language, 'English')

  async function step(n: number, save: () => Promise<unknown>) {
    setBusy(true)
    setErr(null)
    try {
      await save()
      setDoneTo((d) => Math.max(d, n))
      setOpen(n + 1)
    } catch (x) {
      setErr(x instanceof ApiError ? x.message : 'Could not save that. Try again.')
    } finally {
      setBusy(false)
    }
  }

  async function run() {
    setBusy(true)
    setErr(null)
    try {
      const started = await finishOnboarding()
      await reload()
      if (started.run) navigate(`/app/runs/${started.run.id}`)
      else navigate('/app')
    } catch (x) {
      setErr(x instanceof ApiError ? x.message : 'Could not start the run. Try again.')
      setBusy(false)
    }
  }

  return (
    <Stack sx={{ gap: 2.5 }}>
      <PageHead
        title={`Set up ${site.domain}`}
        lead={`Four steps, about three minutes. ${fresh ? 'We read your site on the first run.' : 'Everything is filled in from your rating; change what is wrong.'} Nothing is asked of an AI engine until you press Run it now.`}
      />
      {err && <Alert severity="error">{err}</Alert>}

      <Box sx={{
        display: 'grid', gap: 2.5, minWidth: 0,
        gridTemplateColumns: { xs: 'minmax(0, 1fr)', md: '220px minmax(0, 1fr)' },
      }}>
        <Rail open={open} doneTo={doneTo} go={setOpen} />

        <Stack sx={{ gap: 1.5, minWidth: 0 }}>
          <Step
            n={1} open={open === 1} done={doneTo >= 1} onOpen={() => setOpen(1)}
            summary={`${p?.name ?? site.domain} · ${countryName}, ${languageName}`}
          >
            <Group>
              {p ? (
                <>
                  <Fact label="Name" value={p.name} />
                  <Fact label="Category" value={p.category || 'Not stated on the site'} />
                  <Fact label="What you sell" value={p.offer || p.what} />
                  <Fact label="Who buys it" value={p.buyer || p.audience || 'Not stated on the site'} />
                </>
              ) : (
                <Typography color="text.secondary" sx={{ p: 2 }}>
                  We have not read {site.domain} yet. The first run reads it and fills this in, and every run
                  reads it again.
                </Typography>
              )}
            </Group>
            <Typography variant="body2" color="text.disabled" sx={{ mt: 1 }}>
              Read from your site, refreshed every run.
            </Typography>

            <Stack direction="row" sx={{ gap: 1.5, mt: 2.5, flexWrap: 'wrap' }}>
              <TextField
                select size="small" label="Country" value={country}
                onChange={(e) => setCountry(e.target.value)}
                sx={{ width: 240, flex: 'none' }}
              >
                <MenuItem value="">Default (United States)</MenuItem>
                {COUNTRIES.map(([code, name]) => <MenuItem key={code} value={code}>{name}</MenuItem>)}
              </TextField>
              <TextField
                select size="small" label="Language" value={language}
                disabled={!country}
                onChange={(e) => setLanguage(e.target.value)}
                helperText={country ? undefined : 'Pick a country first'}
                sx={{ width: 240, flex: 'none' }}
              >
                <MenuItem value="">Default (English)</MenuItem>
                {LANGUAGES.map(([code, name]) => <MenuItem key={code} value={code}>{name}</MenuItem>)}
              </TextField>
            </Stack>
            <Typography variant="body2" color="text.secondary" sx={{ mt: 1, maxWidth: '62ch' }}>
              We ask the engines as someone there, so the answers name what is actually available and priced
              where your buyers are.
            </Typography>

            <Button
              variant="contained" disabled={busy} sx={{ mt: 2.5 }}
              onClick={() => step(1, async () => {
                const lang = country ? language : ''
                if (country !== site!.country || lang !== site!.language) {
                  await setMarket(country, lang)
                  setLanguage(lang)
                  await reload()
                }
              })}
            >
              {busy ? 'Saving' : "That's us"}
            </Button>
          </Step>

          <Step
            n={2} open={open === 2} done={doneTo >= 2} onOpen={() => setOpen(2)}
            summary={`${queries.length} ${queries.length === 1 ? 'question' : 'questions'}`}
          >
            <Typography color="text.secondary" sx={{ maxWidth: '64ch' }}>
              What a buyer types into an AI assistant before they know who to choose. Every run asks each of
              these on every engine.{' '}
              {fresh
                ? 'These are suggestions; the ones you write from real sales calls are worth more than any we can generate.'
                : 'They come from your free rating, the ones you lose first.'}
            </Typography>
            <Typography variant="body2" color="text.secondary" sx={{ mt: 1, ...tabular }}>
              {queries.length} {queries.length === 1 ? 'question' : 'questions'}. the cap on {planFor(me.user.plan).name} is {caps.queries}.
            </Typography>
            <Box sx={{ mt: 1.5 }}>
              <ListStep
                items={sorted}
                setItems={setQs}
                max={caps.queries}
                maxLen={200}
                noun="question"
                placeholder="I'm a freelance designer with 20 clients. What should I use for invoicing?"
                brands={brands}
                tagOf={tagOf}
                label={(t) => (fresh ? SUGGESTED[t] : TAG_LABEL[t])}
              />
            </Box>
            <Button
              variant="contained" disabled={busy || queries.length === 0} sx={{ mt: 2.5 }}
              onClick={() => step(2, () => setQueries(queries))}
            >
              {busy ? 'Saving' : 'These are the questions'}
            </Button>
          </Step>

          <Step
            n={3} open={open === 3} done={doneTo >= 3} onOpen={() => setOpen(3)}
            summary={rivals.length ? rivals.join(', ') : 'No rivals tracked'}
          >
            <Typography color="text.secondary" sx={{ maxWidth: '64ch' }}>
              The brands you want measured against you every run. A tracked rival stays on the board even in a
              week nobody named them. Up to {caps.rivals}.
            </Typography>
            <Box sx={{ mt: 1.5 }}>
              <ListStep
                items={rivals}
                setItems={setRivals}
                max={caps.rivals}
                maxLen={80}
                noun="rival"
                placeholder="Competitor name"
                brands={[]}
                label={() => ''}
              />
            </Box>
            <Button
              variant="contained" disabled={busy} sx={{ mt: 2.5 }}
              onClick={() => step(3, () => setCompetitors(rivals))}
            >
              {busy ? 'Saving' : 'These are the rivals'}
            </Button>
          </Step>

          <Step
            n={4} open={open === 4} done={doneTo >= 4} onOpen={() => setOpen(4)}
            summary="Ready to run"
          >
            <Typography sx={{ fontSize: 16, maxWidth: '62ch' }}>
              {queries.length} {queries.length === 1 ? 'question' : 'questions'}
              {engines > 0 ? ` on ${engines} engines` : ' on every engine we support'},{' '}
              {rivals.length} {rivals.length === 1 ? 'rival' : 'rivals'}, {countryName}, {languageName}.
            </Typography>
            <Typography color="text.secondary" sx={{ mt: 1, maxWidth: '62ch' }}>
              About 10 minutes, and you can watch it happen. After this one, a run goes out every Monday, plus
              up to three a week you start yourself.
            </Typography>
            <Button variant="contained" size="large" disabled={busy} sx={{ mt: 2.5 }} onClick={run}>
              {busy ? 'Starting' : 'Run it now'}
            </Button>
          </Step>
        </Stack>
      </Box>
    </Stack>
  )
}

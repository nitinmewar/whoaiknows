import { useState, type FormEvent } from 'react'
import { Link as RouterLink } from 'react-router-dom'
import { Alert, Button, Link, MenuItem, Stack, TextField, Typography } from '@mui/material'
import { LockIcon } from 'lucide-react'
import { useApp, signOut } from '../AppLayout'
import { Group, PageHead, Row, SiteMark } from '../components/ui'
import { NoSite } from './Lists'
import { NO_RUN, planMeta } from '../plan'
import { ApiError, setMarket, setPassword } from '../api'
import { busyAction } from '../components/busy'

// The two screens the account menu opens. They exist because two client
// functions had no caller: `setPassword`, so nobody could change a password
// after signing up, and `setMarket`, which was reachable only from the bottom
// of the Queries page — a control that governs every run, filed under the
// query list.
//
// The split is by what the setting belongs to, which is also what the menu
// says: Profile is the account (how you sign in), Settings is the site (what
// the runs ask about, and where from).

// The markets a customer can pick. Deliberately a short list of places people
// actually ask us about rather than every ISO code: a wrong code is a whole
// run asked in the wrong country.
export const COUNTRIES: [string, string][] = [
  ['US', 'United States'], ['GB', 'United Kingdom'], ['IN', 'India'], ['CA', 'Canada'],
  ['AU', 'Australia'], ['DE', 'Germany'], ['FR', 'France'], ['ES', 'Spain'], ['IT', 'Italy'],
  ['NL', 'Netherlands'], ['SE', 'Sweden'], ['PL', 'Poland'], ['BR', 'Brazil'], ['MX', 'Mexico'],
  ['AR', 'Argentina'], ['JP', 'Japan'], ['KR', 'South Korea'], ['CN', 'China'], ['SG', 'Singapore'],
  ['ID', 'Indonesia'], ['AE', 'United Arab Emirates'], ['SA', 'Saudi Arabia'], ['ZA', 'South Africa'],
  ['NG', 'Nigeria'], ['IL', 'Israel'], ['TR', 'Turkey'],
]
export const LANGUAGES: [string, string][] = [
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
  // The paywall this page carries, and the only one on it.
  const locked = planMeta(me.user).neverPaid ? NO_RUN.action : null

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
        {/* Settings is not a locked screen — the domain and the public
            rating link on it are the account's own and come from the open
            /api/me. Saving a market is the one thing here that needs a plan
            (PUT /api/site/market is `everPaid`), so the paywall is on this
            button and nowhere else on the page. It is `neverPaid`, not
            `entitled`: an account whose plan ended may still change its
            market, because the server still lets it. */}
        {locked
          ? (
            <Button component={RouterLink} to={locked.to} variant="contained" sx={{ mt: 0.25 }} startIcon={<LockIcon size={15} />}>
              {locked.label}
            </Button>
          )
          : <Button variant="contained" onClick={save} sx={{ mt: 0.25 }} {...busyAction(busy, 'Saving', 'Save')} disabled={!dirty || busy} />}
      </Stack>
      <Typography variant="body2" color="text.secondary" sx={{ px: 2, py: 1.75 }}>
        {locked
          ? 'Pick your market now if you like — it is saved with your first run, and every run after that asks the engines from there.'
          : saved && !dirty
            ? 'Saved. It applies from the next run.'
            : 'Applies from the next run. Your queries stay as written; delete the ones you no longer want and the next top-up writes new ones for this market.'}
      </Typography>
    </Group>
  )
}

export function ProfilePage() {
  const { me, reload } = useApp()
  const has = me.user.has_password
  const [pw, setPw] = useState('')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<string | null>(null)
  const [saved, setSaved] = useState(false)

  async function save(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setErr(null)
    try {
      await setPassword(pw)
      setPw('')
      setSaved(true)
      // `has_password` decides whether this section says set or change, so
      // the account has to be re-read before the words are right.
      await reload()
    } catch (x) {
      setErr(x instanceof ApiError ? x.message : 'Could not save your password. Try again.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Stack sx={{ gap: 3, '& > *': { maxWidth: 720 }, '& > header': { maxWidth: 'none' } }}>
      <PageHead title="Profile" lead="Who you are on this account, and how you sign in." />

      <Group title="Account">
        {/* Read-only on purpose: the address is the login identity, and
            changing it is a re-verification flow, not a text field. */}
        <Row trailing={<Typography noWrap sx={{ minWidth: 0 }} title={me.user.email}>{me.user.email}</Typography>}>
          <Typography>Email</Typography>
          <Typography variant="body2" color="text.secondary">This is how you sign in</Typography>
        </Row>
      </Group>

      <Group
        title={has ? 'Change password' : 'Set a password'}
        lead={has
          ? 'Sign in with your email and this password, or keep using a one-time link — both keep working.'
          : 'You signed up with a one-time sign-in link. Add a password if you would rather type one.'}
      >
        {err && <Alert severity="error" sx={{ m: 2 }}>{err}</Alert>}
        <Stack component="form" onSubmit={save} direction="row" sx={{ gap: 1.5, p: 2, flexWrap: 'wrap', alignItems: 'flex-start' }}>
          <TextField
            type="password"
            size="small"
            label={has ? 'New password' : 'Password'}
            autoComplete="new-password"
            value={pw}
            onChange={(e) => { setPw(e.target.value); setSaved(false) }}
            helperText="At least 8 characters."
            sx={{ width: 280, flex: 'none' }}
          />
          <Button type="submit" variant="contained" sx={{ mt: 0.25 }} {...busyAction(busy, 'Saving', 'Save')} disabled={pw.length < 8 || busy} />
        </Stack>
        {saved && (
          <Typography variant="body2" color="text.secondary" sx={{ px: 2, py: 1.75 }}>
            Saved. Use it the next time you sign in.
          </Typography>
        )}
      </Group>

      {/* The last action on the page, and the only one that ends anything —
          so it says what it does not touch. */}
      <Group title="Sign out" lead="Ends this session on this device. Your site, your runs and your history are not affected.">
        <Row>
          <Button variant="outlined" onClick={signOut} sx={{ flex: 'none' }}>Sign out</Button>
        </Row>
      </Group>
    </Stack>
  )
}

export function SettingsPage() {
  const { me } = useApp()
  if (!me.site) return <NoSite />
  const site = me.site
  return (
    <Stack sx={{ gap: 3, '& > *': { maxWidth: 720 }, '& > header': { maxWidth: 'none' } }}>
      <PageHead title="Settings" lead="What every run is asked about, and where it is asked from." />

      <Group title="Site" lead="The domain every run reads, and the one every answer is checked against.">
        <Row trailing={
          <Stack direction="row" sx={{ alignItems: 'center', gap: 1, minWidth: 0 }}>
            <SiteMark domain={site.domain} size={18} />
            <Typography noWrap sx={{ minWidth: 0 }}>{site.domain}</Typography>
          </Stack>
        }>
          <Typography>Domain</Typography>
          <Typography variant="body2" color="text.secondary">One site per account</Typography>
        </Row>
        {site.slug && (
          <Row trailing={<Link component={RouterLink} to={`/r/${site.slug}`}>Open</Link>}>
            <Typography>Public rating page</Typography>
            <Typography variant="body2" color="text.secondary">The page your first rating is published on</Typography>
          </Row>
        )}
      </Group>

      <MarketCard />
    </Stack>
  )
}


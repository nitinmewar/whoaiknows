import { useEffect, useId, useState, type FormEvent, type ReactNode } from 'react'
import { Link as RouterLink, useNavigate, useSearchParams } from 'react-router-dom'
import { Box, Button, Link, Stack, Tab, Tabs, TextField, Typography } from '@mui/material'
import { rememberPlan } from '../plan'
import { useSession } from '../session'
import { ApiError, login, magic, signup } from '../api'
import { mono, useTokens } from '../theme'
import { busyAction } from '../components/busy'

// Signing in and signing up are the same page: the magic link cannot tell them
// apart, and asking people to remember which one they used is a lost customer.
//
// The visitor arrives here straight off the landing, so the page keeps the
// landing's hand: a mono label in the margin, a two-tone head set left, and one
// column of form under an ink rule. There is no card floating in the middle of
// the screen — the landing has no cards, and this is its doorstep.

// Mono, uppercase, 12px: the one label level the system has. Above its field,
// always visible, never a placeholder standing in for a label.
export function Label({ children, htmlFor }: { children: ReactNode; htmlFor?: string }) {
  return (
    <Typography component="label" htmlFor={htmlFor} variant="overline" sx={{ display: 'block', fontSize: 12, color: 'text.secondary' }}>
      {children}
    </Typography>
  )
}

// A plain sentence, never a box: the system has no badge and no alert card, and
// an error says the reason in words so the colour is never the only signal.
export function Note({ children, tone }: { children: ReactNode; tone?: 'error' }) {
  const t = useTokens()
  return (
    <Typography
      role={tone === 'error' ? 'alert' : undefined}
      sx={{ fontSize: 15, lineHeight: 1.45, color: tone === 'error' ? t.bad : 'text.secondary', maxWidth: '40ch' }}
    >
      {children}
    </Typography>
  )
}

// The page's head, in the landing's system (2026-11-24): the topic as a teal
// kicker, the headline at the landing's weight with its second clause in the
// accent, the body under it. Three shapes, by `layout`:
//   'card'  one centred column, for the sign-in forms
//   'wide'  a centred head over a wide body, for the blog index
//   'read'  a reading column, for an article
// A page with a `note` (the legal pages' section list) keeps its margin
// column, so the note has room to stick.
const WIDTH = { card: '30rem', wide: '64rem', read: '44rem' } as const
export function AuthHead({ label, head, lead, note, layout = 'card', children }: {
  label: string; head: string; lead?: string; note?: ReactNode; layout?: keyof typeof WIDTH; children?: ReactNode
}) {
  const t = useTokens()
  const centred = !note && layout !== 'read'
  const kicker = <Typography sx={{ fontSize: 14, fontWeight: 600, color: t.you, mb: 1.75 }}>{label}</Typography>
  const title = (
    <Typography
      variant="h1" component="h1"
      sx={{ fontSize: layout === 'card' && !note ? 'clamp(1.875rem, 1.3rem + 1.8vw, 2.75rem)' : 'clamp(2.125rem, 1.3rem + 2.6vw, 3.5rem)', fontWeight: 500, lineHeight: 1.06, letterSpacing: '-0.035em', textWrap: 'balance', maxWidth: centred ? '20ch' : '22ch', mx: centred ? 'auto' : 0 }}
    >
      {head}{lead && <Box component="span" sx={{ color: t.you }}> {lead}</Box>}
    </Typography>
  )
  if (!note) {
    return (
      <Box sx={{ maxWidth: layout === 'card' ? '44rem' : WIDTH[layout], mx: 'auto' }}>
        <Box sx={{ textAlign: centred ? 'center' : 'left' }}>{kicker}{title}</Box>
        <Box sx={{ maxWidth: WIDTH[layout], mx: 'auto' }}>{children}</Box>
      </Box>
    )
  }
  return (
    <Box sx={{
      display: 'grid', gap: { xs: 2.5, md: 0 },
      // the page's full container, as every other public page uses it
      gridTemplateColumns: { xs: '1fr', md: 'minmax(0, 3fr) minmax(0, 9fr)' },
      columnGap: { md: '24px' },
    }}>
      <Box>
        {kicker}
        {/* as tall as the column, so a note that sticks (the legal pages' section list) has room to travel */}
        <Box sx={{ mt: 2, display: { xs: 'none', md: 'block' }, height: 'calc(100% - 3rem)' }}>{note}</Box>
      </Box>
      <Box sx={{ minWidth: 0 }}>
        {title}
        <Box sx={{ mt: 2.5, display: { xs: 'block', md: 'none' } }}>{note}</Box>
        {children}
      </Box>
    </Box>
  )
}

// The form sits on a card, as every piece on the landing does.
const formSx = {
  mt: { xs: 4, md: 5 }, p: { xs: 3, md: 4 }, textAlign: 'left',
  borderRadius: '20px', backgroundColor: 'background.paper',
  boxShadow: '0 0 0 1px rgba(28,25,21,.08), 0 30px 60px -36px rgba(28,25,21,.35)',
} as const

// The landing's field: 52px tall (48 on a phone), the field colour a step off
// the paper, reading-size text, and a border that goes to ink on focus.
const fieldSx = {
  mt: 1,
  '& .MuiOutlinedInput-input': { height: { xs: 48, md: 52 }, fontSize: 17, paddingInline: '16px' },
} as const

export default function AuthPage({ mode }: { mode: 'login' | 'signup' }) {
  const nav = useNavigate()
  const [params] = useSearchParams()
  const claim = params.get('claim') ?? ''
  // The landing's pricing CTAs link here as /signup?plan=indie, ?plan=starter
  // and ?plan=company; ?plan=full is the live page's older word for $129.
  // Nothing used to read the parameter, so the choice was lost between the
  // pricing table and the till — and the till charged $129 either way.
  // Remembered on render rather than on submit: a magic link leaves this page
  // and comes back through /auth/magic, and the pick has to survive that.
  rememberPlan(params.get('plan'))
  const next = params.get('next') || (claim ? `/app?claim=${encodeURIComponent(claim)}` : '/app')

  // Already signed in: this form is not for them. The landing's plan buttons,
  // the footer's "Log in" and "Start a plan" and any old bookmark all end
  // here, and none of them used to check — a signed-in customer who clicked a
  // plan was shown the sign-in form as if they were a stranger. They go where
  // the link meant them to: Billing when it carried a plan, else `next`.
  // The session arrives after the first paint (PublicShell loads it once), so
  // this is an effect, and `replace` keeps Back from returning to the form.
  const session = useSession()
  const plan = params.get('plan')
  useEffect(() => {
    if (session) nav(plan ? '/app/billing' : next, { replace: true })
  }, [session, plan, next, nav])

  const [tab, setTab] = useState(0)
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [busy, setBusy] = useState(false)
  const [sent, setSent] = useState(false)
  const [err, setErr] = useState<{ msg: string; field?: string } | null>(null)
  const ids = useId()
  const emailID = `${ids}-email`
  const passwordID = `${ids}-password`

  async function submit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setErr(null)
    try {
      if (tab === 0) {
        await magic(email, next)
        setSent(true)
      } else {
        await (mode === 'signup' ? signup(email, password) : login(email, password))
        nav(next)
      }
    } catch (x) {
      setErr(x instanceof ApiError ? { msg: x.message, field: x.field } : { msg: 'Network error, please try again.' })
    } finally {
      setBusy(false)
    }
  }

  // The link is out. The address is the fact on this screen, so it is set in
  // mono, like every other piece of evidence in the product.
  if (sent) {
    return (
      <AuthHead label="Check your inbox" head="The link is on its way." lead="It works once, and expires in 15 minutes.">
        <Box sx={formSx}>
          <Label>Sent to</Label>
          <Typography sx={{ fontFamily: mono, fontSize: 17, mt: 1, wordBreak: 'break-all' }}>{email}</Typography>
          <Button onClick={() => setSent(false)} variant="outlined" sx={{ mt: 3 }}>Use a different address</Button>
        </Box>
      </AuthHead>
    )
  }

  const signingUp = mode === 'signup'
  // The one sentence under the button, and it changes with the way in. The
  // password tab on login is the only place a customer can be stuck, because
  // there is no reset — the email link is the reset, and it says so.
  const help = tab === 0
    ? 'The link works once, and expires in 15 minutes.'
    : signingUp
      ? 'No card to create an account; you pay when you pick a plan. You can sign in with an email link too.'
      : 'Forgotten it? Ask for an email link instead — it signs you in just the same.'

  return (
    <AuthHead
      label={signingUp ? 'New account' : 'Sign in'}
      head={signingUp ? 'Create your account.' : 'Welcome back.'}
      lead={signingUp ? 'One email address to start.' : 'Everything you have rated is still here.'}
      note={claim ? <Note>Your rating is waiting. Sign in with the address you used for it and we will attach it to your account.</Note> : null}
    >
      <Box sx={formSx}>
        <Tabs
          value={tab}
          onChange={(_, v) => { setTab(v); setErr(null) }}
          sx={{
            minHeight: 0, borderBottom: 1, borderColor: 'divider',
            '& .MuiTab-root': { minHeight: 0, py: 1.25, px: 0, mr: 4, fontSize: 15, color: 'text.secondary' },
            '& .MuiTab-root.Mui-selected': { color: 'text.primary' },
            '& .MuiTabs-indicator': { height: 2, backgroundColor: 'text.primary' },
          }}
        >
          <Tab label="Email me a link" />
          <Tab label="Use a password" />
        </Tabs>

        <Stack component="form" onSubmit={submit} sx={{ gap: 2.5, mt: 3 }}>
          <Box>
            <Label htmlFor={emailID}>Your email</Label>
            <TextField
              id={emailID} type="email" value={email} onChange={(e) => setEmail(e.target.value)}
              required autoFocus autoComplete="email" placeholder="you@yoursite.com"
              slotProps={{ htmlInput: { maxLength: 254 } }}
              error={err?.field === 'email'} helperText={err?.field === 'email' ? err.msg : undefined}
              sx={fieldSx}
            />
          </Box>
          {tab === 1 && (
            <Box>
              <Label htmlFor={passwordID}>{signingUp ? 'Choose a password' : 'Your password'}</Label>
              <TextField
                id={passwordID} type="password" value={password} onChange={(e) => setPassword(e.target.value)}
                required autoComplete={signingUp ? 'new-password' : 'current-password'}
                slotProps={{ htmlInput: { maxLength: 200, minLength: 8 } }}
                error={err?.field === 'password'}
                helperText={err?.field === 'password' ? err.msg : signingUp ? 'At least 8 characters.' : undefined}
                sx={fieldSx}
              />
            </Box>
          )}
          {err && !err.field && <Note tone="error">{err.msg}</Note>}
          <Button
            type="submit"
            variant="contained"
            size="large"
            fullWidth
            {...busyAction(
              busy,
              tab === 0 ? 'Sending' : signingUp ? 'Creating your account' : 'Signing you in',
              tab === 0 ? 'Email me a sign-in link' : signingUp ? 'Create account' : 'Sign in',
            )}
          />
          <Note>{help}</Note>
        </Stack>

        <Typography sx={{ mt: 4, fontSize: 15, color: 'text.secondary' }}>
          {signingUp ? 'Already have an account? ' : 'No account yet? '}
          <Link component={RouterLink} to={{ pathname: signingUp ? '/login' : '/signup', search: params.toString() }}>
            {signingUp ? 'Sign in' : 'Create one'}
          </Link>
        </Typography>
      </Box>
    </AuthHead>
  )
}

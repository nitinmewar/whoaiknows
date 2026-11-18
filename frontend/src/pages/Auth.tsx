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

// The page's head row: the topic named in the margin, the sentence beside it,
// the body under it. The head is two-tone — the fact in ink, what it means in
// grey — which is how every headline on the landing carries two clauses without
// a second weight. Below `md` the margin column folds on top.
export function AuthHead({ label, head, lead, note, children }: {
  label: string; head: string; lead?: string; note?: ReactNode; children?: ReactNode
}) {
  const t = useTokens()
  return (
    <Box sx={{
      display: 'grid', gap: { xs: 2.5, md: 0 },
      gridTemplateColumns: { xs: '1fr', md: 'minmax(0, 14rem) minmax(0, 1fr)' },
      columnGap: { md: 'clamp(3rem, 7vw, 7rem)' },
      maxWidth: '64rem',
    }}>
      <Box>
        <Label>{label}</Label>
        {/* as tall as the column, so a note that sticks (the legal pages' section list) has room to travel */}
        {note && <Box sx={{ mt: 2, display: { xs: 'none', md: 'block' }, height: 'calc(100% - 3rem)' }}>{note}</Box>}
      </Box>
      <Box sx={{ minWidth: 0 }}>
        <Typography
          variant="h1" component="h1"
          sx={{ fontSize: 'clamp(1.875rem, 1.2rem + 2.2vw, 2.875rem)', lineHeight: 1.1, letterSpacing: '-0.022em', textWrap: 'balance', maxWidth: '22ch' }}
        >
          {head}{lead && <Box component="span" sx={{ color: t.faint }}> {lead}</Box>}
        </Typography>
        {note && <Box sx={{ mt: 2.5, display: { xs: 'block', md: 'none' } }}>{note}</Box>}
        {children}
      </Box>
    </Box>
  )
}

// The rule that opens the form: ink, because it says "the thing itself starts
// here". The hairline is for separating rows.
const formSx = {
  mt: { xs: 4, md: 5 }, pt: { xs: 3, md: 3.5 }, maxWidth: '28rem',
  borderTop: 1, borderColor: 'text.primary',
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

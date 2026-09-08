import { useState, type FormEvent } from 'react'
import { Link as RouterLink, useNavigate, useSearchParams } from 'react-router-dom'
import { Alert, Box, Button, Link, Paper, Stack, Tab, Tabs, TextField, Typography } from '@mui/material'
import MarkEmailReadRoundedIcon from '@mui/icons-material/MarkEmailReadRounded'
import { ApiError, login, magic, signup } from '../api'

// Signing in and signing up are the same page: the magic link cannot tell them
// apart, and asking people to remember which one they used is a lost customer.
export default function AuthPage({ mode }: { mode: 'login' | 'signup' }) {
  const nav = useNavigate()
  const [params] = useSearchParams()
  const claim = params.get('claim') ?? ''
  const next = params.get('next') || (claim ? `/app?claim=${encodeURIComponent(claim)}` : '/app')

  const [tab, setTab] = useState(0)
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [busy, setBusy] = useState(false)
  const [sent, setSent] = useState(false)
  const [err, setErr] = useState<{ msg: string; field?: string } | null>(null)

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

  if (sent) {
    return (
      <Paper sx={{ maxWidth: 460, mx: 'auto', p: 4, borderRadius: 3, textAlign: 'center' }}>
        <MarkEmailReadRoundedIcon color="success" sx={{ fontSize: 40 }} />
        <Typography variant="h2" component="h1" sx={{ mt: 1.5 }}>Check your inbox</Typography>
        <Typography color="text.secondary" sx={{ mt: 1 }}>
          We sent a sign-in link to <strong>{email}</strong>. It works once and expires in 15 minutes.
        </Typography>
        <Button onClick={() => setSent(false)} sx={{ mt: 3 }}>Use a different address</Button>
      </Paper>
    )
  }

  return (
    <Paper sx={{ maxWidth: 460, mx: 'auto', p: { xs: 3, md: 4 }, borderRadius: 3 }}>
      <Typography variant="h2" component="h1">
        {mode === 'signup' ? 'Create your account' : 'Sign in'}
      </Typography>
      {claim && (
        <Typography color="text.secondary" sx={{ mt: 1 }}>
          Your rating is waiting. Sign in with the address you used for it and we will attach it to your account.
        </Typography>
      )}
      <Tabs value={tab} onChange={(_, v) => { setTab(v); setErr(null) }} sx={{ mt: 2, mb: 1 }}>
        <Tab label="Email me a link" />
        <Tab label="Use a password" />
      </Tabs>
      <Stack component="form" onSubmit={submit} spacing={2} sx={{ mt: 2 }}>
        <TextField
          label="Email" type="email" value={email} onChange={(e) => setEmail(e.target.value)}
          required autoFocus autoComplete="email" slotProps={{ htmlInput: { maxLength: 254 } }}
          error={err?.field === 'email'} helperText={err?.field === 'email' ? err.msg : ' '}
        />
        {tab === 1 && (
          <TextField
            label="Password" type="password" value={password} onChange={(e) => setPassword(e.target.value)}
            required autoComplete={mode === 'signup' ? 'new-password' : 'current-password'}
            slotProps={{ htmlInput: { maxLength: 200, minLength: 8 } }}
            error={err?.field === 'password'}
            helperText={err?.field === 'password' ? err.msg : mode === 'signup' ? 'At least 8 characters.' : ' '}
          />
        )}
        {err && !err.field && <Alert severity="error" variant="outlined">{err.msg}</Alert>}
        <Button type="submit" variant="contained" size="large" disabled={busy}>
          {busy ? 'One moment' : tab === 0 ? 'Email me a sign-in link' : mode === 'signup' ? 'Create account' : 'Sign in'}
        </Button>
      </Stack>
      <Box sx={{ mt: 3 }}>
        <Typography variant="body2" color="text.secondary">
          {mode === 'signup' ? 'Already have an account? ' : 'No account yet? '}
          <Link component={RouterLink} to={{ pathname: mode === 'signup' ? '/login' : '/signup', search: params.toString() }}>
            {mode === 'signup' ? 'Sign in' : 'Create one'}
          </Link>
        </Typography>
      </Box>
    </Paper>
  )
}

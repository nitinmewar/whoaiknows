import { useEffect, useRef, useState } from 'react'
import { Link as RouterLink, useNavigate, useSearchParams } from 'react-router-dom'
import { Button, CircularProgress, Stack, Typography } from '@mui/material'
import { magicVerify } from '../api'

export default function MagicVerifyPage() {
  const nav = useNavigate()
  const [params] = useSearchParams()
  const [err, setErr] = useState<string | null>(null)
  const done = useRef(false)

  useEffect(() => {
    const token = params.get('token') ?? ''
    if (!token) {
      setErr('That link is incomplete. Ask for a new one.')
      return
    }
    // A link works once, so React's development double-effect must not spend it.
    if (done.current) return
    done.current = true
    magicVerify(token)
      .then(({ next }) => nav(next, { replace: true }))
      .catch((x) => setErr(x?.message ?? 'That link did not work. Ask for a new one.'))
  }, [params, nav])

  if (err) {
    return (
      <Stack spacing={2} sx={{ alignItems: 'flex-start', maxWidth: 460, mx: 'auto' }}>
        <Typography variant="h2" component="h1">{err}</Typography>
        <Button component={RouterLink} to="/login" variant="contained">Get a new link</Button>
      </Stack>
    )
  }
  return (
    <Stack spacing={2} sx={{ alignItems: 'center', py: 6 }}>
      <CircularProgress />
      <Typography color="text.secondary">Signing you in</Typography>
    </Stack>
  )
}

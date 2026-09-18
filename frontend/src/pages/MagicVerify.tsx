import { useEffect, useRef, useState } from 'react'
import { Link as RouterLink, useNavigate, useSearchParams } from 'react-router-dom'
import { Box, Button, Stack } from '@mui/material'
import { AuthHead, Note } from './Auth'
import { magicVerify } from '../api'
import { easeCss } from '../theme'

// The waiting state, drawn in the system's own primitive: a 1px rule with an
// ink fill running along it. No spinner — the language has a thin measure and
// no circle. Under reduced motion the fill sits still and the sentence carries
// it, so the screen never depends on a frame landing.
function Progress() {
  return (
    <Box
      aria-hidden
      sx={{
        mt: 3, height: 2, maxWidth: '18rem', bgcolor: 'divider', overflow: 'hidden',
        '@keyframes wk-run': { '0%': { transform: 'translateX(-100%)' }, '100%': { transform: 'translateX(300%)' } },
        '& > span': {
          display: 'block', height: '100%', width: '33%', bgcolor: 'text.primary',
          animation: `wk-run 1200ms ${easeCss} infinite`,
        },
        '@media (prefers-reduced-motion: reduce)': { '& > span': { animation: 'none', width: '100%' } },
      }}
    >
      <span />
    </Box>
  )
}

export default function MagicVerifyPage() {
  const nav = useNavigate()
  const [params] = useSearchParams()
  // `head` is the state in three words; `lead` is the reason, and it is the
  // server's own sentence whenever the server gave one — it becomes the grey
  // half of the head rather than a second paragraph repeating it.
  const [err, setErr] = useState<{ head: string; lead: string } | null>(null)
  const done = useRef(false)

  useEffect(() => {
    const token = params.get('token') ?? ''
    if (!token) {
      setErr({ head: 'That link is incomplete.', lead: 'Copy the whole link out of the email, or ask for a new one.' })
      return
    }
    // A link works once, so React's development double-effect must not spend it.
    if (done.current) return
    done.current = true
    magicVerify(token)
      .then(({ next }) => nav(next, { replace: true }))
      .catch((x) => setErr({
        head: 'We could not sign you in.',
        lead: x?.message ?? 'It may have been used already, or it may have expired — a link works once and lasts 15 minutes.',
      }))
  }, [params, nav])

  if (err) {
    return (
      <AuthHead label="Sign in" head={err.head} lead={err.lead}>
        <Stack sx={{ gap: 2.5, mt: { xs: 4, md: 5 }, pt: { xs: 3, md: 3.5 }, maxWidth: '28rem', borderTop: 1, borderColor: 'text.primary', alignItems: 'flex-start' }}>
          <Button component={RouterLink} to="/login" variant="contained" size="large">Get a new link</Button>
          <Note>It lands in your inbox in a moment, and works for 15 minutes.</Note>
        </Stack>
      </AuthHead>
    )
  }

  return (
    <AuthHead label="Sign in" head="Signing you in." lead="One moment — we are checking your link.">
      <Progress />
    </AuthHead>
  )
}

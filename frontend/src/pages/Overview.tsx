import { Stack, Typography } from '@mui/material'
import { useApp } from '../AppLayout'

// Placeholder until the dashboard API lands; proves the layout and session work.
export default function Overview() {
  const { me } = useApp()
  return (
    <Stack spacing={1}>
      <Typography variant="h2" component="h1">Your dashboard</Typography>
      <Typography color="text.secondary">Signed in as {me.user.email}.</Typography>
    </Stack>
  )
}

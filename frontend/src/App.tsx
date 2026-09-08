import { useMemo } from 'react'
import { Route, Routes, Link as RouterLink } from 'react-router-dom'
import { ThemeProvider, CssBaseline, Container, Box, Link, Stack, Typography, useMediaQuery } from '@mui/material'
import { makeTheme } from './theme'
import Landing from './pages/Landing'
import ResultPage from './pages/Result'
import FullReportPage from './pages/FullReport'
import AuthPage from './pages/Auth'
import MagicVerifyPage from './pages/MagicVerify'
import AppLayout from './AppLayout'
import Overview from './pages/Overview'

export default function App() {
  const dark = useMediaQuery('(prefers-color-scheme: dark)')
  const theme = useMemo(() => makeTheme(dark), [dark])
  return (
    <ThemeProvider theme={theme}>
      <CssBaseline />
      <Box component="header" sx={{ borderBottom: 1, borderColor: 'divider', bgcolor: 'background.paper' }}>
        <Container maxWidth="lg" sx={{ height: 64, display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
          <Link component={RouterLink} to="/" underline="none" color="text.primary" sx={{ fontWeight: 600 }}>
            Who AI Knows
          </Link>
          <Stack direction="row" spacing={3}>
            <Link component={RouterLink} to="/#pricing" underline="hover" color="text.secondary" variant="body2">
              Pricing
            </Link>
            <Link component={RouterLink} to="/app" underline="hover" color="text.secondary" variant="body2">
              Dashboard
            </Link>
          </Stack>
        </Container>
      </Box>
      <Container component="main" maxWidth="lg" sx={{ py: { xs: 5, md: 8 } }}>
        <Routes>
          <Route path="/" element={<Landing />} />
          <Route path="/r/:slug" element={<ResultPage />} />
          <Route path="/r/:slug/full" element={<FullReportPage />} />
          <Route path="/login" element={<AuthPage mode="login" />} />
          <Route path="/signup" element={<AuthPage mode="signup" />} />
          <Route path="/auth/magic" element={<MagicVerifyPage />} />
          <Route path="/app" element={<AppLayout />}>
            <Route index element={<Overview />} />
          </Route>
        </Routes>
      </Container>
      <Box component="footer" sx={{ borderTop: 1, borderColor: 'divider', py: 3 }}>
        <Container maxWidth="lg">
          <Typography variant="body2" color="text.secondary">
            Who AI Knows measures how AI engines answer your buyers. Public result pages show only the domain and the score.
          </Typography>
        </Container>
      </Box>
    </ThemeProvider>
  )
}

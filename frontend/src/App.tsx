import { useMemo } from 'react'
import { Route, Routes, Link as RouterLink } from 'react-router-dom'
import { ThemeProvider, CssBaseline, Container, Box, Link, Typography, useMediaQuery } from '@mui/material'
import { makeTheme } from './theme'
import Landing from './pages/Landing'
import ResultPage from './pages/Result'
import FullReportPage from './pages/FullReport'

export default function App() {
  const dark = useMediaQuery('(prefers-color-scheme: dark)')
  const theme = useMemo(() => makeTheme(dark), [dark])
  return (
    <ThemeProvider theme={theme}>
      <CssBaseline />
      <Box component="header" sx={{ borderBottom: 1, borderColor: 'divider', bgcolor: 'background.paper' }}>
        <Container maxWidth="lg" sx={{ height: 64, display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
          <Link component={RouterLink} to="/" underline="none" color="text.primary" sx={{ fontWeight: 600 }}>
            GEO Rating
          </Link>
          <Link component={RouterLink} to="/#pricing" underline="hover" color="text.secondary" variant="body2">
            Pricing
          </Link>
        </Container>
      </Box>
      <Container component="main" maxWidth="lg" sx={{ py: { xs: 5, md: 8 } }}>
        <Routes>
          <Route path="/" element={<Landing />} />
          <Route path="/r/:slug" element={<ResultPage />} />
          <Route path="/r/:slug/full" element={<FullReportPage />} />
        </Routes>
      </Container>
      <Box component="footer" sx={{ borderTop: 1, borderColor: 'divider', py: 3 }}>
        <Container maxWidth="lg">
          <Typography variant="body2" color="text.secondary">
            GEO Rating measures AI-engine visibility. Public result pages show only the domain and the score.
          </Typography>
        </Container>
      </Box>
    </ThemeProvider>
  )
}

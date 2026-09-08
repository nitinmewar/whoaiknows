import { createTheme } from '@mui/material/styles'

export const mono = '"Geist Mono Variable", ui-monospace, SFMono-Regular, Menlo, monospace'

// One accent (blue) for actions. Green, amber and red are reserved for score
// semantics so the accent never competes with the data.
export function makeTheme(dark: boolean) {
  return createTheme({
    palette: {
      mode: dark ? 'dark' : 'light',
      primary: { main: dark ? '#60a5fa' : '#2563eb' },
      success: { main: dark ? '#4ade80' : '#15803d' },
      warning: { main: dark ? '#fbbf24' : '#b45309' },
      error: { main: dark ? '#f87171' : '#b91c1c' },
      background: { default: dark ? '#0c0c0e' : '#fafafa', paper: dark ? '#141416' : '#ffffff' },
      text: { primary: dark ? '#f4f4f5' : '#18181b', secondary: dark ? '#a1a1aa' : '#52525b' },
      divider: dark ? '#27272a' : '#e4e4e7',
    },
    shape: { borderRadius: 10 },
    typography: {
      fontFamily: '"Geist Variable", system-ui, -apple-system, sans-serif',
      h1: { fontSize: 'clamp(2.25rem, 5vw, 3.5rem)', fontWeight: 600, letterSpacing: '-0.03em', lineHeight: 1.05 },
      h2: { fontSize: '1.75rem', fontWeight: 600, letterSpacing: '-0.02em', lineHeight: 1.15 },
      h3: { fontSize: '1.125rem', fontWeight: 600, letterSpacing: '-0.01em' },
      body1: { fontSize: '1rem', lineHeight: 1.6 },
      body2: { fontSize: '0.875rem', lineHeight: 1.5 },
      button: { textTransform: 'none', fontWeight: 600 },
    },
    components: {
      MuiButton: { defaultProps: { disableElevation: true }, styleOverrides: { root: { paddingInline: 18, '&:active': { transform: 'scale(0.98)' } } } },
      MuiPaper: { defaultProps: { variant: 'outlined' } },
      MuiTextField: { defaultProps: { size: 'small', fullWidth: true } },
      MuiCssBaseline: { styleOverrides: { body: { WebkitFontSmoothing: 'antialiased' } } },
    },
  })
}

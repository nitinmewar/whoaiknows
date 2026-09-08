import { createTheme } from '@mui/material/styles'

export const mono = '"Geist Mono Variable", ui-monospace, SFMono-Regular, Menlo, monospace'

// The validated categorical palette from the dataviz reference instance, in its
// documented order. Assigned in order and never cycled; a ninth series folds
// into "Other" rather than inventing a hue. See spec/04-design.md.
export const seriesLight = ['#2a78d6', '#eb6834', '#1baf7a', '#eda100', '#e87ba4', '#008300', '#4a3aa7', '#e34948']
export const seriesDark = ['#3987e5', '#d95926', '#199e70', '#c98500', '#d55181', '#008300', '#9085e9', '#e66767']

export const series = (dark: boolean) => (dark ? seriesDark : seriesLight)

// Colour follows the brand, not its rank, so a filter that drops a series must
// not repaint the ones that remain.
export const seriesColor = (dark: boolean, index: number) => series(dark)[index % series(dark).length]

const light = {
  page: '#fafafa', card: '#ffffff', border: '#e6e6e6',
  text: '#18181b', muted: '#71717a', action: '#18181b',
  link: '#2a78d6', good: '#15803d', bad: '#b91c1c', warn: '#b45309',
}
const dark = {
  page: '#0d0d0e', card: '#161617', border: '#282829',
  text: '#f4f4f5', muted: '#a1a1aa', action: '#fafafa',
  link: '#3987e5', good: '#4ade80', bad: '#f87171', warn: '#fbbf24',
}

export function makeTheme(isDark: boolean) {
  const c = isDark ? dark : light
  return createTheme({
    palette: {
      mode: isDark ? 'dark' : 'light',
      // Actions are monochrome; colour is reserved for data, which is what
      // makes the data colours read as data.
      primary: { main: c.action, contrastText: isDark ? '#18181b' : '#ffffff' },
      info: { main: c.link },
      success: { main: c.good },
      error: { main: c.bad },
      warning: { main: c.warn },
      background: { default: c.page, paper: c.card },
      text: { primary: c.text, secondary: c.muted },
      divider: c.border,
    },
    shape: { borderRadius: 8 },
    typography: {
      fontFamily: '"Geist Variable", system-ui, -apple-system, sans-serif',
      h1: { fontSize: 'clamp(2rem, 4.5vw, 3.25rem)', fontWeight: 600, letterSpacing: '-0.03em', lineHeight: 1.05 },
      h2: { fontSize: '1.5rem', fontWeight: 600, letterSpacing: '-0.02em', lineHeight: 1.2 },
      h3: { fontSize: '1.0625rem', fontWeight: 600, letterSpacing: '-0.01em' },
      body1: { fontSize: '0.9375rem', lineHeight: 1.6 },
      body2: { fontSize: '0.8125rem', lineHeight: 1.5 },
      button: { textTransform: 'none', fontWeight: 500 },
    },
    components: {
      MuiButton: {
        defaultProps: { disableElevation: true },
        styleOverrides: {
          root: { borderRadius: 8, paddingInline: 16, '&:active': { transform: 'scale(0.99)' } },
          sizeLarge: { paddingInline: 22, paddingBlock: 10 },
        },
      },
      // Cards are defined by a hairline, not a shadow.
      MuiPaper: { defaultProps: { variant: 'outlined' }, styleOverrides: { outlined: { borderColor: c.border, backgroundImage: 'none' } } },
      MuiLink: { defaultProps: { color: c.link, underline: 'hover' } },
      MuiTextField: { defaultProps: { size: 'small', fullWidth: true } },
      MuiTableCell: { styleOverrides: { root: { borderColor: c.border } } },
      MuiChip: { styleOverrides: { root: { fontWeight: 500 } } },
      MuiTab: { styleOverrides: { root: { textTransform: 'none', fontWeight: 500, minHeight: 44 } } },
      MuiCssBaseline: { styleOverrides: { body: { WebkitFontSmoothing: 'antialiased' } } },
    },
  })
}

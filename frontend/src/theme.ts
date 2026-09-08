import { createContext, useContext } from 'react'
import { createTheme, useTheme } from '@mui/material/styles'

export const mono = '"Geist Mono Variable", ui-monospace, SFMono-Regular, Menlo, monospace'
export const ease = [0.16, 1, 0.3, 1] as const
export const easeCss = 'cubic-bezier(.16,1,.3,1)'

// The validated categorical palette from the dataviz reference instance, in its
// documented order. Assigned in order and never cycled; a ninth series folds
// into "Other" rather than inventing a hue. See spec/04-design.md.
export const seriesLight = ['#2a78d6', '#eb6834', '#1baf7a', '#eda100', '#e87ba4', '#008300', '#4a3aa7', '#e34948']
export const seriesDark = ['#3987e5', '#d95926', '#199e70', '#c98500', '#d55181', '#008300', '#9085e9', '#e66767']

export const series = (dark: boolean) => (dark ? seriesDark : seriesLight)

// Colour follows the brand, not its rank, so a filter that drops a series must
// not repaint the ones that remain.
export const seriesColor = (dark: boolean, index: number) => series(dark)[index % series(dark).length]

export type Tone = 'blue' | 'orange' | 'green' | 'violet' | 'red' | 'grey'

const light = {
  page: '#f5f5f6', card: '#ffffff', sunken: '#f0f0f1', border: '#e4e4e7', borderStrong: '#d4d4d8',
  text: '#111113', muted: '#6f6f78', faint: '#a1a1aa', action: '#111113', actionText: '#ffffff',
  link: '#2a78d6', good: '#15803d', bad: '#b91c1c', warn: '#b45309', tip: '#1a1a1c', tipText: '#f4f4f5', tipFaint: '#8e8e95',
  tag: {
    blue: ['#e8f1fc', '#1d5fb3'], orange: ['#fdeee6', '#b5471c'], green: ['#e6f6ee', '#137a4a'],
    violet: ['#efecfa', '#5a45b8'], red: ['#fdecec', '#b3261e'], grey: ['#efeff1', '#52525b'],
  } as Record<Tone, string[]>,
}

// Dark steps are chosen against the dark surface, never derived by flipping the
// light ones, so contrast and the series separation both survive.
const dark = {
  page: '#0f0f10', card: '#18181a', sunken: '#131315', border: '#2a2a2d', borderStrong: '#3f3f46',
  text: '#f4f4f5', muted: '#a1a1aa', faint: '#71717a', action: '#fafafa', actionText: '#111113',
  link: '#3987e5', good: '#4ade80', bad: '#f87171', warn: '#fbbf24', tip: '#f4f4f5', tipText: '#111113', tipFaint: '#6f6f78',
  tag: {
    blue: ['#14263d', '#7fb2f0'], orange: ['#3a2116', '#f0a07f'], green: ['#12291d', '#6fd3a0'],
    violet: ['#221c3b', '#b1a2ef'], red: ['#38191a', '#f0a0a0'], grey: ['#26262a', '#a1a1aa'],
  } as Record<Tone, string[]>,
}

export type Tokens = typeof light
export const tokens = (isDark: boolean): Tokens => (isDark ? dark : light)

// Components read the extra surfaces (sunken, faint, tag fills) that MUI has no
// slot for. One hook beats augmenting the Theme type for five values.
export function useTokens(): Tokens & { dark: boolean } {
  const t = useTheme()
  const isDark = t.palette.mode === 'dark'
  return { ...tokens(isDark), dark: isDark }
}

export const shadow = (isDark: boolean) =>
  isDark ? '0 8px 24px rgba(0,0,0,.5), 0 1px 2px rgba(0,0,0,.4)' : '0 8px 24px rgba(0,0,0,.12), 0 1px 2px rgba(0,0,0,.08)'

export function makeTheme(isDark: boolean) {
  const c = tokens(isDark)
  return createTheme({
    palette: {
      mode: isDark ? 'dark' : 'light',
      // Actions are monochrome; colour is reserved for data, which is what
      // makes the data colours read as data.
      primary: { main: c.action, contrastText: c.actionText },
      info: { main: c.link },
      success: { main: c.good },
      error: { main: c.bad },
      warning: { main: c.warn },
      background: { default: c.page, paper: c.card },
      text: { primary: c.text, secondary: c.muted, disabled: c.faint },
      divider: c.border,
      action: { hover: c.sunken, selected: c.sunken },
    },
    shape: { borderRadius: 8 },
    typography: {
      fontFamily: '"Geist Variable", system-ui, -apple-system, "Segoe UI", sans-serif',
      h1: { fontSize: 'clamp(2.5rem, 5.2vw, 4rem)', fontWeight: 600, letterSpacing: '-0.035em', lineHeight: 1.02 },
      h2: { fontSize: '1.75rem', fontWeight: 600, letterSpacing: '-0.025em', lineHeight: 1.15 },
      h3: { fontSize: '1.25rem', fontWeight: 600, letterSpacing: '-0.02em', lineHeight: 1.25 },
      h4: { fontSize: '0.9375rem', fontWeight: 600, letterSpacing: '-0.01em', lineHeight: 1.3 },
      subtitle1: { fontSize: '1rem', fontWeight: 400, lineHeight: 1.6 },
      body1: { fontSize: '0.875rem', lineHeight: 1.55 },
      body2: { fontSize: '0.8125rem', lineHeight: 1.45 },
      caption: { fontSize: '0.75rem', lineHeight: 1.4 },
      overline: { fontSize: '0.6875rem', fontWeight: 500, letterSpacing: '0.06em', textTransform: 'uppercase', lineHeight: 1.3 },
      button: { textTransform: 'none', fontWeight: 500 },
    },
    components: {
      MuiButton: {
        defaultProps: { disableElevation: true },
        styleOverrides: {
          root: {
            borderRadius: 8, height: 36, paddingInline: 14, fontSize: 14,
            transition: `background 120ms ${easeCss}, border-color 120ms ${easeCss}, transform 120ms ${easeCss}`,
            '&:active': { transform: 'scale(0.98)' },
          },
          sizeSmall: { height: 30, paddingInline: 10, fontSize: 13 },
          sizeLarge: { height: 44, paddingInline: 20, fontSize: 15 },
          outlined: { backgroundColor: c.card, borderColor: c.border, color: c.text, '&:hover': { borderColor: c.borderStrong, backgroundColor: c.card } },
          text: { color: c.muted, '&:hover': { color: c.text, backgroundColor: c.sunken } },
        },
      },
      // Cards are defined by a hairline, not a shadow.
      MuiPaper: {
        defaultProps: { variant: 'outlined' },
        styleOverrides: { outlined: { borderColor: c.border, backgroundImage: 'none', borderRadius: 12 } },
      },
      MuiLink: { defaultProps: { color: c.link, underline: 'hover' } },
      MuiTextField: { defaultProps: { fullWidth: true } },
      MuiOutlinedInput: {
        styleOverrides: {
          root: { borderRadius: 8, backgroundColor: c.card, fontSize: 15 },
          input: { height: 44, paddingBlock: 0, boxSizing: 'border-box' },
          notchedOutline: { borderColor: c.border },
        },
      },
      MuiFormHelperText: { styleOverrides: { root: { fontSize: 13, marginInline: 2 } } },
      MuiTableCell: {
        styleOverrides: {
          root: { borderColor: c.border, fontVariantNumeric: 'tabular-nums', paddingInline: 12, whiteSpace: 'nowrap' },
          head: { height: 36, padding: '0 12px', fontSize: 12, fontWeight: 500, color: c.muted, backgroundColor: c.sunken, border: 0 },
          body: { height: 44, padding: '0 12px', fontSize: 14 },
        },
      },
      MuiTableRow: { styleOverrides: { root: { '&:last-child td': { borderBottom: 0 } } } },
      MuiChip: {
        styleOverrides: {
          root: { height: 22, borderRadius: 999, fontSize: 12, fontWeight: 500 },
          label: { paddingInline: 8 },
        },
      },
      MuiTab: { styleOverrides: { root: { textTransform: 'none', fontWeight: 500, fontSize: 14, minHeight: 44 } } },
      MuiAlert: {
        defaultProps: { variant: 'outlined', icon: false },
        styleOverrides: {
          root: { borderRadius: 12, borderColor: c.border, backgroundColor: c.sunken, color: c.text, fontSize: 14, paddingBlock: 8 },
        },
      },
      MuiAccordion: {
        defaultProps: { disableGutters: true, variant: 'outlined' },
        styleOverrides: { root: { borderColor: c.border, '&:before': { display: 'none' } } },
      },
      MuiSkeleton: { styleOverrides: { root: { backgroundColor: c.sunken } } },
      MuiCssBaseline: {
        styleOverrides: {
          body: { WebkitFontSmoothing: 'antialiased' },
          ':focus-visible': { outline: `2px solid ${c.link}`, outlineOffset: 2 },
        },
      },
    },
  })
}

// Marketing pages are always light: a buyer on a dark OS should not land on a
// black sales page. Only the signed-in app honours the stored preference.
export const ThemeModeCtx = createContext<{ dark: boolean; toggle: () => void }>({ dark: false, toggle: () => {} })
export const useThemeMode = () => useContext(ThemeModeCtx)

export function readStoredMode(): boolean {
  try {
    return localStorage.getItem('theme') === 'dark'
  } catch {
    return false
  }
}

export function storeMode(dark: boolean) {
  try {
    localStorage.setItem('theme', dark ? 'dark' : 'light')
  } catch {
    // Private mode or blocked storage: the toggle still works for this session.
  }
}

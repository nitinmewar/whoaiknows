import { createContext, useContext } from 'react'
import { createTheme, useTheme } from '@mui/material/styles'

// The landing's two faces, self-hosted in pages/fonts.css and @fontsource, and
// loaded once in main.tsx. General Sans ships 400 and 500 only: the system says
// no bold, ever, and a heavier weight here would just render as 500 anyway.
export const sans = '"General Sans", ui-sans-serif, system-ui, -apple-system, sans-serif'
// General Sans has no `tnum` feature (checked in its GSUB table), so
// `tabular-nums` on it does nothing. Every number that must line up with
// another is set in the mono face instead — see `tabular` in components/ui.
export const mono = '"IBM Plex Mono", ui-monospace, SFMono-Regular, Menlo, monospace'
export const ease = [0.23, 1, 0.32, 1] as const
export const easeCss = 'cubic-bezier(.23,1,.32,1)'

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

// The landing's palette (DESIGN.md → Colors), by the role each step plays here.
// `page` is the paper, `card` the field the landing's sheets sit on, `sunken`
// the wash. Ink comes in three steps — text, muted, faint — so a row can carry
// a value and its label without a box. Teal is the one accent and it means
// "your business"; it is never an action, which is why the buttons are ink.
//
// `good`/`warn`/`bad` are the three steps of the score band (api.band:
// Recommended · Sometimes mentioned · Mostly invisible). The landing has no
// success or warning colour because it never shows a band, so these are
// generated the way the system generates every hue: the same locked lightness
// step the brand's own `you-10` and `error-10` sit on (L 46 light, L 71 dark),
// at the band's hue. The recipe reproduces #93342C and #DE867B exactly, which
// is how we know it is the system's and not an invention.
const light = {
  page: '#f7f3ec', card: '#fbf9f5', sunken: '#eae6df', border: '#d8d4cd', borderStrong: '#1c1915',
  text: '#1c1915', muted: '#5c5752', faint: '#6f6a64', action: '#1c1915', actionText: '#f7f3ec',
  link: '#00627a', good: '#006b2d', bad: '#93342c', warn: '#844700', tip: '#1c1915', tipText: '#f7f3ec', tipFaint: '#a5a19b',
  // Tag fills carry a category, so they keep their hue; every pair is generated
  // on the palette's own locked lightness steps (fill L 92.6, text L 33.5) so
  // they sit on warm paper instead of on white. All six read above 9:1.
  tag: {
    blue: ['#d4eafd', '#003a5f'], orange: ['#fae1d1', '#572800'], green: ['#d7eedb', '#09421d'],
    violet: ['#eae2fb', '#3e2b5b'], red: ['#fddeda', '#5b221c'], grey: ['#ebe6de', '#393632'],
  } as Record<Tone, string[]>,
}

// Dark steps are the system's own sand-dark and you-dark scales, chosen against
// the dark surface, never derived by flipping the light ones. Elevation is a
// lighter step, not a shadow: the field (card) sits one step over the ground.
const dark = {
  page: '#110f0b', card: '#1a1712', sunken: '#211e19', border: '#3b3732', borderStrong: '#ebe7e2',
  text: '#ebe7e2', muted: '#a5a19b', faint: '#8d8982', action: '#ebe7e2', actionText: '#110f0b',
  link: '#5baeca', good: '#6cb57d', bad: '#de867b', warn: '#cd954f', tip: '#ebe7e2', tipText: '#110f0b', tipFaint: '#6c6862',
  // Generated at L 28, one step above the sheet a tag sits on (L 20.6): at the
  // ground's own lightness every fill disappeared into the panel and the grey
  // tag read as bare text.
  tag: {
    blue: ['#1a2b39', '#95c3eb'], orange: ['#362418', '#e4b290'], green: ['#1c2e20', '#9ccca4'],
    violet: ['#2b2538', '#c5b3e8'], red: ['#38221f', '#eaaca3'], grey: ['#2c2822', '#c0bdb8'],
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

// Flat, in both modes: depth is a rule and an ink step, never a shadow
// (DESIGN.md → Elevation & Depth). Kept as a function so the one caller that
// floats a surface — the chart tooltip — does not need editing.
export const shadow = (_isDark: boolean) => 'none'

// The design's container, and the only one in the product: 84rem between
// clamped gutters, which is what the landing's `.box` computes to — 1344px of
// content at 1440. The app sat at 1232 and the public shell at 1072, so the
// landing's chrome and the page under it did not share an edge.
export const boxSx = {
  width: 'min(84rem, 100% - 2 * clamp(1rem, 3.4vw, 3rem))',
  marginInline: 'auto',
} as const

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
    // 6px is the radius of everything a hand touches; 2px belongs to marks; 0
    // to rules and rows. Nothing else is rounded (DESIGN.md → Shapes).
    shape: { borderRadius: 6 },
    // The app is what the system calls a product fragment: a whole product
    // surface, so its reading size is `detail` 14px and its labels are the mono
    // `ui-label` 11px, over the page's own 20 / 17 / 14 / 12 / 11 band. Nothing
    // outside that band is used, and inside a row hierarchy is face, weight and
    // colour — never a size a reader cannot see.
    typography: {
      fontFamily: sans,
      h1: { fontSize: 'clamp(2.375rem, 1.15rem + 3.4vw, 4.25rem)', fontWeight: 400, letterSpacing: '-0.03em', lineHeight: 1.02 },
      h2: { fontSize: 'clamp(1.5rem, 1.2rem + 1vw, 2rem)', fontWeight: 400, letterSpacing: '-0.018em', lineHeight: 1.15 },
      h3: { fontSize: '1.25rem', fontWeight: 500, letterSpacing: '-0.005em', lineHeight: 1.35 },
      h4: { fontSize: '1.0625rem', fontWeight: 500, letterSpacing: '-0.005em', lineHeight: 1.35 },
      subtitle1: { fontSize: '1.0625rem', fontWeight: 400, lineHeight: 1.55 },
      body1: { fontSize: '0.875rem', lineHeight: 1.55 },
      body2: { fontSize: '0.875rem', lineHeight: 1.45 },
      caption: { fontSize: '0.75rem', lineHeight: 1.4 },
      overline: { fontFamily: mono, fontSize: '0.6875rem', fontWeight: 400, letterSpacing: '0.06em', textTransform: 'uppercase', lineHeight: 1.4 },
      button: { textTransform: 'none', fontWeight: 500, letterSpacing: 0 },
    },
    components: {
      // The control heights are the system's own: 52 for the one action on a
      // page that has one (the auth screens), 40 for the line button that does
      // the app's work, 32 for an icon button.
      MuiButton: {
        defaultProps: { disableElevation: true },
        styleOverrides: {
          root: {
            borderRadius: 6, height: 40, paddingInline: 16, fontSize: 14,
            transition: `background 150ms ${easeCss}, border-color 150ms ${easeCss}, transform 150ms ${easeCss}`,
            '&:active': { transform: 'scale(0.97)' },
          },
          sizeSmall: { height: 32, paddingInline: 12, fontSize: 13 },
          sizeLarge: { height: 52, paddingInline: 24, fontSize: 16 },
          // The line button: paper ground with an ink border, and the wash on
          // hover — the border does not change colour, the ground does.
          outlined: {
            backgroundColor: 'transparent', borderColor: c.text, color: c.text,
            '&:hover': { borderColor: c.text, backgroundColor: c.sunken },
            '&.Mui-disabled': { borderColor: c.border, color: c.faint },
          },
          text: { color: c.muted, '&:hover': { color: c.text, backgroundColor: c.sunken } },
          contained: { '&:hover': { backgroundColor: isDark ? '#cac7c1' : '#3a3631' } },
        },
      },
      // A panel is the system's sheet: the field colour one step off the paper,
      // a 1px hairline, 6px. No shadow anywhere.
      MuiPaper: {
        defaultProps: { variant: 'outlined' },
        styleOverrides: {
          outlined: { borderColor: c.border, backgroundImage: 'none', borderRadius: 6 },
          root: { boxShadow: 'none' },
        },
      },
      // A link that sits inside a sentence cannot be told apart by colour
      // alone (WCAG 1.4.1), so it carries the system's underline — ink rule at
      // .2em offset. A link that stands on its own (a nav item, a cell, a
      // footer column) is found by position and keeps the hover underline.
      // The selector is on the MUI class, so it cannot reach the landing.
      MuiLink: {
        defaultProps: { color: c.link, underline: 'hover' },
        styleOverrides: { root: { 'p &': { textDecorationLine: 'underline', textUnderlineOffset: '0.2em' } } },
      },
      MuiTextField: { defaultProps: { fullWidth: true } },
      // The field sits a step lighter than the ground, its border is the rule
      // at rest, `meaning` on hover and ink on focus (DESIGN.md → Input).
      MuiOutlinedInput: {
        styleOverrides: {
          root: {
            borderRadius: 6, backgroundColor: c.card, fontSize: 14,
            '&:hover .MuiOutlinedInput-notchedOutline': { borderColor: c.faint },
            '&.Mui-focused .MuiOutlinedInput-notchedOutline': { borderColor: c.text, borderWidth: 1 },
          },
          // `minHeight`, not `height`: a `select` renders its value in a div,
          // not an input, and a fixed height did not apply to it while
          // `paddingBlock: 0` did — every Select collapsed to a 20px strip with
          // its label struck through by the outline (true on origin/main too).
          input: {
            minHeight: 40, paddingBlock: 0, boxSizing: 'border-box', display: 'flex', alignItems: 'center',
            // MUI's own `MuiSelect-select` sets `min-height: 1.4375em`, which
            // outranks a single-class override, so a Select collapsed to a 20px
            // strip with its label struck through by the outline (true on
            // origin/main too). The compound selector wins it back.
            '&.MuiSelect-select': { minHeight: 40 },
          },
          notchedOutline: { borderColor: c.border, transition: `border-color 150ms ${easeCss}` },
        },
      },
      MuiFormHelperText: { styleOverrides: { root: { fontSize: 14, marginInline: 2 } } },
      // Rows between rules, with the header as a mono label over the wash.
      MuiTableCell: {
        styleOverrides: {
          root: { borderColor: c.border, paddingInline: 12, whiteSpace: 'nowrap' },
          head: { height: 36, padding: '0 12px', fontFamily: mono, fontSize: 11, fontWeight: 400, letterSpacing: '0.06em', textTransform: 'uppercase', color: c.muted, backgroundColor: c.sunken, border: 0 },
          body: { height: 44, padding: '0 12px', fontSize: 14 },
        },
      },
      MuiTableRow: { styleOverrides: { root: { '&:last-child td': { borderBottom: 0 } } } },
      // No pills: a chip is a mark, and marks take the 2px radius.
      MuiChip: {
        styleOverrides: {
          root: { height: 22, borderRadius: 2, fontSize: 12, fontWeight: 500 },
          label: { paddingInline: 8 },
        },
      },
      MuiTab: { styleOverrides: { root: { textTransform: 'none', fontWeight: 500, fontSize: 14, minHeight: 44 } } },
      MuiAlert: {
        defaultProps: { variant: 'outlined', icon: false },
        styleOverrides: {
          root: { borderRadius: 6, borderColor: c.border, backgroundColor: c.sunken, color: c.text, fontSize: 14, paddingBlock: 8 },
        },
      },
      MuiAccordion: {
        defaultProps: { disableGutters: true, variant: 'outlined' },
        styleOverrides: { root: { borderColor: c.border, '&:before': { display: 'none' } } },
      },
      MuiSkeleton: { styleOverrides: { root: { backgroundColor: c.sunken } } },
      MuiCssBaseline: {
        styleOverrides: {
          // ss01 is General Sans' stylistic set 1, on everywhere the landing
          // has it. `color-scheme` makes the browser's own chrome — scrollbars,
          // the date picker, autofill — follow the mode instead of fighting it.
          body: { WebkitFontSmoothing: 'antialiased', fontFeatureSettings: '"ss01"', colorScheme: isDark ? 'dark' : 'light' },
          // Focus is ink, offset onto the ground so it stays visible on a
          // control that is itself ink.
          ':focus-visible': { outline: `2px solid ${c.text}`, outlineOffset: 3 },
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

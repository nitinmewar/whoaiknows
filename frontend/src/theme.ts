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

// Dataviz. The landing is warm paper, ink and ONE accent; a categorical
// rainbow is not in the system and never was. So a chart here has exactly
// three roles, and `index` no longer picks a hue:
//
//   hero     the one series the page exists to show — the teal that already
//            means "your business" on the landing (`.mg.you`, `.nm.you`)
//   context  every other series, in one neutral off the sand scale
//   focus    a context series the reader has asked for, promoted to ink
//   dim      the rest while one is focused
//
// Identification is on demand (hover the crosshair, or focus a legend entry),
// which is what Dub's analytics and Fingerprint's period comparison do:
// Fingerprint draws the current period at 2px in its accent and the previous
// at 1px in grey — a comparison with no second hue anywhere.
// `context` clears 3:1 on its own ground in both modes (npm run check:contrast).
//
// `ramp` is the one place several categories are coloured at once: a single
// hue stepped by RANK, so position in the ramp is itself the datum. Used by
// the source-type donut, where the slices are ordered by share.
//
// `rivals` is the share-of-voice chart's five rivals in board order (spec/35
// §3): terracotta, ochre, olive, slate, mauve. One OKLCH lightness and chroma
// per mode (L 0.55 C 0.085 light, L 0.74 C 0.09 dark) so they read as one
// muted family beside the teal hero, never a rainbow. Every step clears 3:1
// on the card. They share a lightness, so colour alone does not tell them
// apart for a colour-blind reader: the end labels name every line.
export type Series = { hero: string; context: string; focus: string; dim: string; ramp: string[]; rivals: string[] }

const seriesLight: Series = {
  hero: '#00627a', context: '#87837c', focus: '#1c1915', dim: '#c1bdb7',
  ramp: ['#3a3631', '#5c5752', '#6f6a64', '#87837c', '#a5a19b', '#c1bdb7'],
  rivals: ['#9d5f4f', '#886d32', '#5c7d49', '#4f74a3', '#8e5f89'],
}
const seriesDark: Series = {
  hero: '#5baeca', context: '#8d8982', focus: '#ebe7e2', dim: '#504c46',
  ramp: ['#cac7c1', '#a5a19b', '#8d8982', '#6c6862', '#504c46', '#3b3732'],
  rivals: ['#dd9684', '#c5a767', '#92b87e', '#84aee3', '#cc96c6'],
}
export const series = (dark: boolean): Series => (dark ? seriesDark : seriesLight)

// A ranked category's colour: teal when it is you, else the ramp step for its
// rank. Beyond the ramp the last step repeats — a seventh category is quieter
// than the sixth, never a new hue.
export const rankColor = (dark: boolean, rank: number, own = false) => {
  const s = series(dark)
  return own ? s.hero : s.ramp[Math.min(rank, s.ramp.length - 1)]
}

// Five tones, and every one of them means something. There is no palette of
// six categories any more: a source type, a fix category and a query are all
// labels, not measurements, so they are all `neutral`.
//   neutral  a label — the landing's `.nm`, wash behind ink
//   you      your business — the landing's `.nm.you`, you-wash behind teal
//   good/warn/bad  the score band, and only ever a judgement
export type Tone = 'neutral' | 'you' | 'good' | 'warn' | 'bad'

// The landing's palette (DESIGN.md → Colors), by the role each step plays here.
// `page` is the paper, `card` the field the landing's sheets sit on, `sunken`
// the wash. Ink comes in three steps — text, muted, faint — so a row can carry
// a value and its label without a box.
//
// Teal means ONE thing: your business. It is not an action (the buttons are
// ink) and it is no longer the link colour either — the landing's own prose
// links are ink with an underline (`.qs-esc a { color: var(--ink) }`), and a
// hue cannot mean "you" in a table and "clickable" in the sentence above it.
// `link` is kept as a name so callers need not change, and points at ink.
//
// `good`/`warn`/`bad` are the three steps of the score band (api.band:
// Recommended · Sometimes named · Mostly invisible), generated the way the
// system generates every hue: the same locked lightness step the brand's own
// `you-10` and `error-10` sit on (L 46 light, L 71 dark), at the band's hue.
// The recipe reproduces #93342C and #DE867B exactly, which is how we know it
// is the system's and not an invention.
const light = {
  page: '#f7f3ec', card: '#fbf9f5', sunken: '#eae6df', border: '#d8d4cd', borderStrong: '#1c1915',
  text: '#1c1915', muted: '#5c5752', faint: '#68635d', action: '#1c1915', actionText: '#f7f3ec',
  link: '#1c1915', you: '#00627a', youWash: '#dce3df',
  good: '#006b2d', bad: '#93342c', warn: '#844700', tip: '#1c1915', tipText: '#f7f3ec', tipFaint: '#a5a19b',
  // A tag is a wash behind ink — the landing's `.nm` — and the tone only
  // changes the ink. Five tones, no categorical fills: the six-hue source-type
  // palette was the loudest thing in the product and meant nothing.
  tag: {
    neutral: ['#eae6df', '#1c1915'], you: ['#dce3df', '#00627a'],
    good: ['#dfe9e1', '#00491e'], warn: ['#efe4d3', '#5b3100'], bad: ['#f2ded9', '#6d271f'],
  } as Record<Tone, string[]>,
}

// Dark steps are the system's own sand-dark and you-dark scales, chosen against
// the dark surface, never derived by flipping the light ones. Elevation is a
// lighter step, not a shadow: the field (card) sits one step over the ground.
const dark = {
  page: '#110f0b', card: '#1a1712', sunken: '#211e19', border: '#3b3732', borderStrong: '#ebe7e2',
  text: '#ebe7e2', muted: '#a5a19b', faint: '#8d8982', action: '#ebe7e2', actionText: '#110f0b',
  link: '#ebe7e2', you: '#5baeca', youWash: '#0c2128',
  good: '#6cb57d', bad: '#de867b', warn: '#cd954f', tip: '#ebe7e2', tipText: '#110f0b', tipFaint: '#6c6862',
  // Generated at L 28, one step above the sheet a tag sits on (L 20.6): at the
  // ground's own lightness every fill disappeared into the panel and the
  // neutral tag read as bare text.
  tag: {
    neutral: ['#2c2822', '#ebe7e2'], you: ['#12303a', '#7cc3dc'],
    good: ['#1d2e21', '#8cc79a'], warn: ['#302619', '#dcaa6a'], bad: ['#38221f', '#eaaca3'],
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

// The public pages' container, and the same column the landing's `.wrap` and
// header compute to (landing.css: --wrap 1440px, --gut 32px, 20px at 700px
// and under): 1376px of content between 32px gutters. It was 84rem between
// clamped gutters, the previous landing's column, so the logo sat 16px further
// in on /blog than on / and jumped on every move between them (2026-11-18).
export const boxSx = {
  width: 'min(86rem, 100% - 64px)',
  marginInline: 'auto',
  '@media (max-width:700px)': { width: 'calc(100% - 40px)' },
} as const

// The token bridge, and the reason a colour is never typed twice.
//
// shadcn/Radix components are styled with Tailwind utilities, which read CSS
// custom properties; the MUI side reads this same `tokens()` object. So the
// theme WRITES the properties rather than a stylesheet declaring them: every
// `--wk-*` below is the identical value MUI hands its own palette, and
// `src/tw.css` maps Tailwind's `--color-*` onto these names and nothing else.
// Flip `makeTheme(dark)` and both systems change together — one dark-mode
// switch, not two.
function cssVars(c: Tokens): Record<string, string> {
  const vars: Record<string, string> = {
    '--wk-page': c.page, '--wk-card': c.card, '--wk-sunken': c.sunken,
    '--wk-border': c.border, '--wk-border-strong': c.borderStrong,
    '--wk-text': c.text, '--wk-muted': c.muted, '--wk-faint': c.faint,
    '--wk-action': c.action, '--wk-action-text': c.actionText,
    '--wk-you': c.you, '--wk-you-wash': c.youWash,
    '--wk-good': c.good, '--wk-warn': c.warn, '--wk-bad': c.bad,
    '--wk-tip': c.tip, '--wk-tip-text': c.tipText,
    '--wk-sans': sans, '--wk-mono': mono,
  }
  // The five Tone fills, by the same names the MUI `Tag` reads, so a shadcn
  // badge and a MUI Tag cannot drift apart.
  for (const [tone, [bg, fg]] of Object.entries(c.tag)) {
    vars[`--wk-tag-${tone}`] = bg
    vars[`--wk-tag-${tone}-ink`] = fg
  }
  return vars
}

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
      //
      // minHeight, not height. A fixed height is a box that a label cannot
      // grow: "Start Company — $129 a month" needed 45px of line boxes inside
      // a 38px content box and the second line printed BELOW the border, on
      // the card, in the state a new customer sees first. Every single-line
      // button is unchanged (24.5px of text plus 12px of padding clamps up to
      // the same 40), and a label that wraps now takes the room it needs
      // instead of escaping. The three size rules below say minHeight for the
      // same reason: a `height` there beats the root's minHeight outright.
      MuiButton: {
        defaultProps: { disableElevation: true },
        styleOverrides: {
          root: {
            borderRadius: 6, minHeight: 40, paddingInline: 16, fontSize: 14,
            transition: `background 150ms ${easeCss}, border-color 150ms ${easeCss}, transform 150ms ${easeCss}`,
            '&:active': { transform: 'scale(0.97)' },
          },
          sizeSmall: { minHeight: 32, paddingInline: 12, fontSize: 13 },
          sizeLarge: { minHeight: 52, paddingInline: 24, fontSize: 16 },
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
      // Links are ink with a rule under them, which is the landing's own
      // treatment (`.qs-esc a`: `color: var(--ink)`, 3px offset). They used to
      // be teal, and teal is the hue that means "your business" everywhere
      // else in the product — one hue cannot carry two meanings. With the
      // colour gone the underline is the whole affordance, so it is always on
      // rather than on hover (WCAG 1.4.1), and hover moves the ink instead.
      // The selector is on the MUI class, so it cannot reach the landing.
      MuiLink: {
        defaultProps: { color: c.link, underline: 'always' },
        styleOverrides: {
          root: {
            textUnderlineOffset: '0.2em', textDecorationThickness: 1,
            textDecorationColor: c.border,
            '&:hover': { color: c.muted, textDecorationColor: 'currentColor' },
          },
        },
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
          head: { height: 36, padding: '0 12px', fontFamily: mono, fontSize: 12, fontWeight: 400, letterSpacing: '0.05em', textTransform: 'uppercase', color: `color-mix(in srgb, ${c.text} 80%, transparent)`, backgroundColor: c.sunken, border: 0 },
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
          // Written by the theme, read by Tailwind (src/tw.css). One source.
          ':root': cssVars(c),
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

import { engineLabel } from '../api'
import { useTokens } from '../theme'
import chatgpt from '../assets/engines/chatgpt.svg?raw'
import gemini from '../assets/engines/gemini.svg?raw'
import perplexity from '../assets/engines/perplexity.svg?raw'
import aio from '../assets/engines/aio.svg?raw'
import claude from '../assets/engines/claude.svg?raw'
import grok from '../assets/engines/grok.svg?raw'

// The vendors' own marks, from lobe-icons 1.95.0 (MIT), kept as SVG files in
// src/assets/engines so any one can be swapped by replacing the file. The
// monochrome marks (OpenAI, Grok) are filled with currentColor and take the
// engine ink, which is what turns Grok's black mark white on the dark ground.
// The colour marks keep their vendor's gradients.
const raw: Record<string, string> = { chatgpt, gemini, perplexity, aio, claude, grok }

// Each file ships with its own size and a <title>. Both go, once, at module
// load: the wrapper controls the size, and a mark must not tooltip its name.
const markup: Record<string, string> = Object.fromEntries(
  Object.entries(raw).map(([k, s]) => [k, s.replace(/<title>.*?<\/title>/s, '').replace(/\s(?:width|height|style)="[^"]*"/g, '')]),
)

// Engine marks and names carry their vendor's colour, so a reader picks an
// engine out of a row at a glance. This is the one exception to "colour is
// reserved for data": an engine is an identity, not a measurement.
//
// Light values are the brand hue darkened until it clears 4.5:1 on the paper
// (#F7F3EC); dark values clear 4.5:1 on the dark ground (#110F0B). Computed in
// OKLCH at the brand's own hue and chroma, not eyeballed — and recomputed when
// the page colour changes, which is what the cream retheme needed: four of the
// six sat between 4.48 and 4.58 on the new paper.
const ink: Record<string, [string, string]> = {
  chatgpt: ['#087d62', '#10a37f'],
  gemini: ['#256bce', '#3186ff'],
  perplexity: ['#167987', '#22b8cd'],
  aio: ['#356bc6', '#4285f4'],
  claude: ['#a35941', '#d97757'],
  grok: ['#111113', '#f4f4f5'],
}

export function useEngineInk(engine: string, onDark?: boolean): string | undefined {
  const { dark } = useTokens()
  return ink[engine]?.[(onDark ?? dark) ? 1 : 0]
}

// Plain span + Tailwind rather than MUI `Box`: this is a leaf both idioms
// render — the MUI pages, the shadcn blocks, and the chart legend — so it
// belongs to neither.
export function EngineLogo({ engine, size = 18, onDark }: { engine: string; size?: number | string; onDark?: boolean }) {
  const colour = useEngineInk(engine, onDark)
  const svg = markup[engine]
  if (!svg) return null
  return (
    <span
      aria-hidden
      // Build-time asset from this repository, never user input.
      dangerouslySetInnerHTML={{ __html: svg }}
      className="inline-block flex-none leading-[0] [&_svg]:block [&_svg]:size-full"
      style={{ width: size, height: size, color: colour }}
    />
  )
}

// The MARK carries the vendor's colour; the NAME does not. That is the
// landing's own rule and its reason is written into landing.css: "recolouring
// a brand mark is not ours to do", so `.bm` keeps its svgl colours — while
// `.band-n` and every other engine name on the landing inherit `--ink`.
//
// The app was tinting both, so "Gemini" was blue text, "Claude" orange text
// and "Grok" near-black, six vendors' branding applied to our own type in a
// table whose job is to compare them. The mark is the identity; the name is
// our text.
export function EngineName({ engine, size = 18, bold }: { engine: string; size?: number | string; bold?: boolean }) {
  return (
    <span className="flex min-w-0 items-center gap-2">
      <EngineLogo engine={engine} size={size} />
      <span className={'min-w-0 truncate text-[length:inherit]' + (bold ? ' font-medium' : '')}>
        {engineLabel[engine] ?? engine}
      </span>
    </span>
  )
}

// Every engine we can measure honestly: each answers through its own native
// web search, so what we score is what the product tells real users. Meta AI,
// DeepSeek and Copilot are absent because they cannot be reached that way.
// Which of these a run queries is the backend's engine list.
export const engineOrder = ['chatgpt', 'gemini', 'perplexity', 'aio', 'claude', 'grok']

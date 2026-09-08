import { Box, Stack, Typography } from '@mui/material'
import { engineLabel } from '../api'
import { useTokens } from '../theme'
import chatgpt from '../assets/engines/chatgpt.svg?raw'
import gemini from '../assets/engines/gemini.svg?raw'
import perplexity from '../assets/engines/perplexity.svg?raw'
import aio from '../assets/engines/aio.svg?raw'
import claude from '../assets/engines/claude.svg?raw'
import grok from '../assets/engines/grok.svg?raw'
import meta from '../assets/engines/meta.svg?raw'
import deepseek from '../assets/engines/deepseek.svg?raw'
import copilot from '../assets/engines/copilot.svg?raw'

// The vendors' own marks, from lobe-icons 1.95.0 (MIT), kept as SVG files in
// src/assets/engines so any one can be swapped by replacing the file. The
// monochrome marks (OpenAI, Grok) are filled with currentColor and take the
// engine ink, which is what turns Grok's black mark white on the dark ground.
// The colour marks keep their vendor's gradients.
const raw: Record<string, string> = { chatgpt, gemini, perplexity, aio, claude, grok, meta, deepseek, copilot }

// Each file ships with its own size and a <title>. Both go, once, at module
// load: the wrapper controls the size, and a mark must not tooltip its name.
const markup: Record<string, string> = Object.fromEntries(
  Object.entries(raw).map(([k, s]) => [k, s.replace(/<title>.*?<\/title>/s, '').replace(/\s(?:width|height|style)="[^"]*"/g, '')]),
)

// Engine marks and names carry their vendor's colour, so a reader picks an
// engine out of a row at a glance. This is the one exception to "colour is
// reserved for data": an engine is an identity, not a measurement.
//
// Light values are the brand hue darkened until it clears 4.5:1 on the page
// grey; dark values clear 4.5:1 on the dark ground. Computed, not eyeballed.
const ink: Record<string, [string, string]> = {
  chatgpt: ['#0c7f63', '#10a37f'],
  gemini: ['#286ed1', '#3186ff'],
  perplexity: ['#167987', '#22b8cd'],
  aio: ['#366dc8', '#4285f4'],
  claude: ['#a55a42', '#d97757'],
  grok: ['#111113', '#f4f4f5'],
  meta: ['#764ef5', '#865fff'],
  deepseek: ['#4762ea', '#516efe'],
  copilot: ['#0470cb', '#0588f7'],
}

export function useEngineInk(engine: string): string | undefined {
  const { dark } = useTokens()
  return ink[engine]?.[dark ? 1 : 0]
}

export function EngineLogo({ engine, size = 18 }: { engine: string; size?: number | string }) {
  const colour = useEngineInk(engine)
  const svg = markup[engine]
  if (!svg) return null
  return (
    <Box
      component="span"
      aria-hidden
      // Build-time asset from this repository, never user input.
      dangerouslySetInnerHTML={{ __html: svg }}
      sx={{
        width: size, height: size, flex: 'none', display: 'inline-block', lineHeight: 0, color: colour,
        '& svg': { width: '100%', height: '100%', display: 'block' },
      }}
    />
  )
}

// Mark and name share one colour so the pair reads as a single lockup.
export function EngineName({ engine, size = 18, bold }: { engine: string; size?: number | string; bold?: boolean }) {
  const colour = useEngineInk(engine)
  return (
    <Stack direction="row" sx={{ alignItems: 'center', gap: 1, minWidth: 0, color: colour }}>
      <EngineLogo engine={engine} size={size} />
      <Typography noWrap sx={{ fontSize: 'inherit', fontWeight: bold ? 600 : 'inherit', color: 'inherit' }}>
        {engineLabel[engine] ?? engine}
      </Typography>
    </Stack>
  )
}

// Every engine the interface knows how to draw. Which of these a run actually
// queries is decided by the backend's engine list, not by this array.
export const engineOrder = ['chatgpt', 'gemini', 'perplexity', 'aio', 'claude', 'grok', 'meta', 'deepseek', 'copilot']

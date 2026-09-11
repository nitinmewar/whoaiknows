import { Box, Stack, Table, TableBody, TableCell, TableRow, Typography } from '@mui/material'
import { engineLabel, type Rating, type Recognition } from '../api'
import { EngineName } from './EngineLogo'
import { Card, CardHead, Tag } from './ui'
import type { Tone } from '../theme'

// Does the AI know you by name? A different fact from the score, which is
// about being named when nobody typed the name. One row per engine, the
// verdict as a tag, what the engine thinks the business is in its own
// words, and for a wrong answer the first contradiction. See spec 18.

const verdictTone: Record<string, Tone> = { known: 'green', partial: 'orange', confused: 'red', unknown: 'grey' }
const verdictLabel: Record<string, string> = { known: 'Knows you', partial: 'Mostly right', confused: 'Confused', unknown: 'Never heard of you' }
const label = (e: string) => engineLabel[e] ?? e.charAt(0).toUpperCase() + e.slice(1)
const names = (xs: string[]) => (xs.length <= 1 ? xs[0] ?? '' : `${xs.slice(0, -1).join(', ')} and ${xs[xs.length - 1]}`)

// The same sentence Go writes for the mail, so the two never disagree.
export function headline(r: Rating): string {
  const rows = (r.Recognition ?? []).filter((x) => !x.Missing && x.Verdict)
  if (!r.Recognition?.length) return ''
  if (!rows.length) return 'The name check did not complete this run.'
  const knows = rows.filter((x) => x.Verdict === 'known' || x.Verdict === 'partial')
  const parts: string[] = []
  parts.push(
    knows.length === 0 ? `No engine knows ${r.Profile.name} by name yet.`
      : knows.length === 1 ? `1 of ${rows.length} engines knows ${r.Profile.name} by name.`
      : `${knows.length} of ${rows.length} engines know ${r.Profile.name} by name.`,
  )
  for (const x of rows) if (x.Verdict === 'confused' && x.Summary) parts.push(`${label(x.Engine)} confuses it with ${x.Summary.replace(/\.$/, '')}.`)
  const vague = rows.filter((x) => x.Verdict === 'confused' && !x.Summary).map((x) => label(x.Engine))
  if (vague.length) parts.push(`${names(vague)} ${vague.length === 1 ? 'confuses' : 'confuse'} it with something else.`)
  const unknown = rows.filter((x) => x.Verdict === 'unknown').map((x) => label(x.Engine))
  if (unknown.length) parts.push(`${names(unknown)} ${unknown.length === 1 ? 'has' : 'have'} never heard of it.`)
  const partial = rows.filter((x) => x.Verdict === 'partial').map((x) => label(x.Engine))
  if (partial.length) parts.push(`${names(partial)} ${partial.length === 1 ? 'gets' : 'get'} a detail wrong.`)
  return parts.join(' ')
}

function Row({ x }: { x: Recognition }) {
  const claim = x.Claims?.[0]
  return (
    <TableRow>
      <TableCell sx={{ width: 150, verticalAlign: 'top' }}><EngineName engine={x.Engine} size={16} bold /></TableCell>
      <TableCell sx={{ width: 140, verticalAlign: 'top' }}>
        {x.Missing ? <Tag tone="grey">No answer</Tag>
          : !x.Verdict ? <Tag tone="grey">Not judged</Tag>
          : <Tag tone={verdictTone[x.Verdict]}>{verdictLabel[x.Verdict]}</Tag>}
      </TableCell>
      <TableCell sx={{ whiteSpace: 'normal', verticalAlign: 'top' }}>
        {x.Missing ? <Typography variant="body2" color="text.secondary">The engine did not answer this run.</Typography> : (
          <Stack sx={{ gap: 0.5 }}>
            {x.Summary
              ? <Typography variant="body2">{x.Summary}</Typography>
              : x.Verdict === 'unknown' && <Typography variant="body2" color="text.secondary">Said it had no information, or nothing specific to any business.</Typography>}
            {claim && (
              <Typography variant="caption" color="text.secondary">
                Says <Box component="span" sx={{ color: 'error.main' }}>“{claim.claim}”</Box>. Your site says {claim.correction}.
              </Typography>
            )}
            <Typography variant="caption" color="text.secondary">
              {x.Cited ? 'Read your site.' : x.Searched ? 'Searched the web but did not find your site.' : 'Answered from memory.'}
            </Typography>
          </Stack>
        )}
      </TableCell>
    </TableRow>
  )
}

export default function KnownByName({ r }: { r: Rating }) {
  if (!r.Recognition?.length) return null
  return (
    <Card sx={{ p: 0, overflow: 'hidden' }}>
      <Box sx={{ p: 2.5, pb: 1 }}>
        <CardHead title="Known by name" sub={`Each engine was asked what ${r.Profile.name} is. The score is a different question: whether you are named when nobody typed the name.`} />
        <Typography sx={{ fontWeight: 600, mt: 0.5 }}>{headline(r)}</Typography>
      </Box>
      <Box sx={{ overflowX: 'auto' }}>
        <Table size="small">
          <TableBody>
            {r.Recognition.map((x) => <Row key={x.Engine} x={x} />)}
          </TableBody>
        </Table>
      </Box>
    </Card>
  )
}

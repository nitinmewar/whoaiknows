import { Fragment } from 'react'
import { Link as RouterLink } from 'react-router-dom'
import { Box, Button, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import { EngineName } from '../components/EngineLogo'
import { Group, Scroller, Tag, tabular } from '../components/ui'
import { RatingGate, PageHead } from './RatingPages'
import { engineShort, type Rating } from '../api'
import { useApp } from '../AppLayout'
import { fullReportLink } from '../plan'

// How each engine talks about the brand, from the judge's verdict on every
// answer that named it: the tone it took, and anything it got wrong.
function sentimentByEngine(r: Rating) {
  const out: Record<string, { positive: number; neutral: number; negative: number; named: number }> = {}
  for (const res of r.Results) {
    if (res.Missing || !res.Mentioned) continue
    const row = (out[res.Engine] ??= { positive: 0, neutral: 0, negative: 0, named: 0 })
    row.named++
    const s = res.Sentiment === 'positive' || res.Sentiment === 'negative' ? res.Sentiment : 'neutral'
    row[s]++
  }
  return Object.entries(out).sort((a, b) => b[1].named - a[1].named)
}

const smUp = { display: { xs: 'none', sm: 'table-cell' } } as const

export default function PerceptionPage() {
  const { me } = useApp()
  return (
    <RatingGate title="Perception">
      {(r, full) => {
        const report = fullReportLink(me.user, `${full}#accuracy`)
        const tone = new Map(sentimentByEngine(r))
        // Every assistant that ran, the ones that got something wrong first.
        const rows = r.PerEngine.filter((e) => e.Attempted > 0).map((e) => ({
          engine: e.Engine, asked: r.Results.filter((x) => x.Engine === e.Engine && !x.Missing).length,
          ...(tone.get(e.Engine) ?? { positive: 0, neutral: 0, negative: 0, named: 0 }),
          claims: (r.Claims ?? []).filter((c) => c.Engine === e.Engine),
        })).sort((a, c) => c.claims.length - a.claims.length || c.named - a.named)
        return (
          <Stack sx={{ gap: 2 }}>
            <PageHead
              title="Perception"
              action={
                <>
                  <Typography sx={{ display: { xs: 'none', sm: 'block' }, fontSize: 13, color: 'text.secondary' }}>How assistants describe {r.Domain} when they name it</Typography>
                  <Button component={RouterLink} to={report.to} variant="outlined" size="small">{report.label}</Button>
                </>
              }
            />
            {/* One row per assistant: how often it named you, the tone it took,
                and whether what it said is right. A wrong statement opens
                under its assistant, beside what your site says. */}
            <Group title="Assistant by assistant" lead="How often each one names you, how it speaks about you, and whether what it says is right.">
              <Scroller>
                <Table size="small" sx={{ '& td, & th': { px: { xs: 1, sm: 1.5 } } }}>
                  <TableHead>
                    <TableRow>
                      <TableCell>Assistant</TableCell>
                      <TableCell align="right">Named you</TableCell>
                      <TableCell sx={smUp}>Tone</TableCell>
                      <TableCell align="right">Accuracy</TableCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {rows.map((x) => (
                      <Fragment key={x.engine}>
                        <TableRow sx={x.claims.length ? { '& > td': { borderBottom: 0 } } : undefined}>
                          <TableCell><EngineName engine={x.engine} size={16} bold /></TableCell>
                          <TableCell align="right" sx={{ ...tabular, whiteSpace: 'nowrap' }}>{x.named}<Box component="span" sx={{ color: 'text.secondary' }}> of {x.asked}</Box></TableCell>
                          <TableCell sx={{ whiteSpace: 'normal', color: x.named ? 'text.primary' : 'text.disabled', ...smUp }}>
                            {!x.named ? '–' : [
                              x.positive && `${x.positive} positive`, x.neutral && `${x.neutral} neutral`,
                            ].filter(Boolean).join(', ')}
                            {x.negative > 0 && <Box component="span" sx={{ color: 'error.main' }}>{x.positive + x.neutral ? ', ' : ''}{x.negative} negative</Box>}
                          </TableCell>
                          <TableCell align="right">
                            {!x.named ? <Box component="span" sx={{ color: 'text.secondary' }}>Not named</Box>
                              : x.claims.length ? <Tag tone="warn">{x.claims.length} wrong</Tag> : <Tag tone="good">Accurate</Tag>}
                          </TableCell>
                        </TableRow>
                        {x.claims.map((c, i) => (
                          <TableRow key={i}>
                            <TableCell colSpan={4} sx={{ whiteSpace: 'normal', bgcolor: 'background.default', ...(i < x.claims.length - 1 && { borderBottom: 0 }) }}>
                              <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', md: 'minmax(0, 1fr) minmax(0, 1fr) auto' }, gap: { xs: 1, md: 3 }, alignItems: 'start', py: 0.75 }}>
                                <Box><Typography sx={{ fontSize: 12, color: 'text.secondary' }}>It said, when asked “{c.Query}”</Typography><Typography sx={{ color: 'error.main' }}>“{c.Claim}”</Typography></Box>
                                <Box><Typography sx={{ fontSize: 12, color: 'text.secondary' }}>Your site says</Typography><Typography>{c.Correction}</Typography></Box>
                                <Button component={RouterLink} to="/app/fixes" variant="outlined" size="small" sx={{ justifySelf: 'start' }}>Open fixes</Button>
                              </Box>
                            </TableCell>
                          </TableRow>
                        ))}
                      </Fragment>
                    ))}
                  </TableBody>
                </Table>
              </Scroller>
            </Group>

            {r.PerEngine.some((e) => e.Attempted === 0) && (
              <Typography variant="body2" color="text.secondary">
                Not run this time: {r.PerEngine.filter((e) => e.Attempted === 0).map((e) => engineShort[e.Engine] ?? e.Engine).join(', ')}.
              </Typography>
            )}
          </Stack>
        )
      }}
    </RatingGate>
  )
}

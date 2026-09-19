import { Link as RouterLink } from 'react-router-dom'
import { Box, Button, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import { EngineName } from '../components/EngineLogo'
import { Card, CardHead, Tag, tabular } from '../components/ui'
import { RatingGate, PageHead } from './RatingPages'
import { engineShort, type Rating } from '../api'
import { useTokens } from '../theme'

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

export default function PerceptionPage() {
  const t = useTokens()
  return (
    <RatingGate>
      {(r, full) => {
        const tone = sentimentByEngine(r)
        const claims = r.Claims ?? []
        const lost = (r.Diagnoses ?? []).slice(0, 8)
        const named = r.Overall.Mentioned
        const positive = tone.reduce((a, [, x]) => a + x.positive, 0)
        const negative = tone.reduce((a, [, x]) => a + x.negative, 0)
        return (
          <Stack sx={{ gap: 2, maxWidth: 960 }}>
            <PageHead
              title="Perception"
              lead={`How the engines describe ${r.Domain} when they name it. ${named ? `Of ${named} answers that named you, ${positive} were positive and ${negative} negative.` : 'No answer named you this run.'} ${claims.length ? `${claims.length} ${claims.length === 1 ? 'statement' : 'statements'} contradict your own site.` : ''}`}
              action={<Button component={RouterLink} to={`${full}#accuracy`} variant="outlined" size="small">Full report</Button>}
            />

            <Card>
              <CardHead title="Tone by engine" sub="The judge's read of every answer that named you" />
              {tone.length ? (
                // Six columns do not fit a phone, so the table scrolls inside
                // the card instead of pushing the whole document wider than the
                // viewport (the pattern every other wide table here uses).
                <Box sx={{ overflowX: 'auto' }}>
                <Table size="small">
                  <TableHead>
                    <TableRow>
                      <TableCell>Engine</TableCell>
                      <TableCell align="right">Named you</TableCell>
                      <TableCell align="right">Positive</TableCell>
                      <TableCell align="right">Neutral</TableCell>
                      <TableCell align="right">Negative</TableCell>
                      <TableCell sx={{ width: '30%' }}>Mix</TableCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {tone.map(([engine, x]) => (
                      <TableRow key={engine}>
                        <TableCell sx={{ fontWeight: 600 }}><EngineName engine={engine} size={16} bold /></TableCell>
                        <TableCell align="right" sx={tabular}>{x.named}</TableCell>
                        <TableCell align="right" sx={{ color: 'success.main', ...tabular }}>{x.positive}</TableCell>
                        <TableCell align="right" sx={tabular}>{x.neutral}</TableCell>
                        <TableCell align="right" sx={{ color: x.negative ? 'error.main' : 'text.disabled', ...tabular }}>{x.negative}</TableCell>
                        <TableCell>
                          <Stack direction="row" sx={{ height: 8, borderRadius: 0.5, overflow: 'hidden', gap: '2px', bgcolor: t.sunken }}>
                            <Box sx={{ flex: x.positive, bgcolor: 'success.main' }} />
                            <Box sx={{ flex: x.neutral, bgcolor: t.faint }} />
                            <Box sx={{ flex: x.negative, bgcolor: 'error.main' }} />
                          </Stack>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
                </Box>
              ) : (
                <Typography color="text.secondary">No engine named you this run, so there is no tone to read yet.</Typography>
              )}
            </Card>

            <Card>
              <CardHead title="What engines get wrong" sub="Statements about you that contradict your own site. Each one is a fact to state more plainly." />
              {claims.length ? (
                <Stack sx={{ gap: 0 }}>
                  {claims.map((c, i) => (
                    <Box key={i} sx={{
                      display: 'grid', gridTemplateColumns: { xs: '1fr', md: '140px 1fr 1fr' }, gap: { xs: 0.5, md: 3 }, py: 1.5,
                      borderBottom: i < claims.length - 1 ? 1 : 0, borderColor: 'divider',
                    }}>
                      <Box sx={{ fontSize: 13 }}><EngineName engine={c.Engine} size={15} /></Box>
                      <Typography sx={{ color: 'error.main' }}>“{c.Claim}”</Typography>
                      <Typography>{c.Correction}</Typography>
                    </Box>
                  ))}
                </Stack>
              ) : (
                <Stack direction="row" sx={{ alignItems: 'center', gap: 1 }}>
                  <Tag tone="green">Accurate</Tag>
                  <Typography color="text.secondary">Nothing an engine said about you contradicted your site.</Typography>
                </Stack>
              )}
            </Card>

            <Card>
              <CardHead title="Where you lose" sub="Queries at least one engine answered without naming you: who took the slot and what it read" />
              {lost.length ? (
                <Stack sx={{ gap: 0 }}>
                  {lost.map((d, i) => (
                    <Box key={d.Query} sx={{ py: 1.5, borderBottom: i < lost.length - 1 ? 1 : 0, borderColor: 'divider' }}>
                      <Stack direction="row" sx={{ alignItems: 'baseline', justifyContent: 'space-between', gap: 2 }}>
                        <Typography sx={{ fontWeight: 600 }}>{d.Query}</Typography>
                        <Typography variant="body2" sx={{ whiteSpace: 'nowrap', color: d.Named ? 'warning.main' : 'error.main', ...tabular }}>
                          {d.Named}/{d.Attempted} named you
                        </Typography>
                      </Stack>
                      <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>{d.Why}</Typography>
                      {(d.Winners?.length || d.Hosts?.length) ? (
                        <Stack direction="row" sx={{ flexWrap: 'wrap', gap: 0.75, mt: 1 }}>
                          {(d.Winners ?? []).map((w) => <Tag key={w} tone="violet">{w}</Tag>)}
                          {(d.Hosts ?? []).map((h) => <Tag key={h} tone="grey">{h}</Tag>)}
                        </Stack>
                      ) : null}
                    </Box>
                  ))}
                </Stack>
              ) : (
                <Typography color="text.secondary">Every engine named you on every query. Nothing to diagnose.</Typography>
              )}
            </Card>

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

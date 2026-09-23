import { Link as RouterLink } from 'react-router-dom'
import { Box, Button, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import { EngineName } from '../components/EngineLogo'
import { Group, Scroller, Tag, tabular } from '../components/ui'
import { RatingGate, PageHead } from './RatingPages'
import { engineShort, type Rating } from '../api'
import { useTokens } from '../theme'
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

export default function PerceptionPage() {
  const t = useTokens()
  const { me } = useApp()
  return (
    <RatingGate>
      {(r, full) => {
        const report = fullReportLink(me.user, `${full}#accuracy`)
        const tone = sentimentByEngine(r)
        const claims = r.Claims ?? []
        const lost = (r.Diagnoses ?? []).slice(0, 8)
        const named = r.Overall.Mentioned
        // The scale every mix bar is drawn against: the busiest engine.
        const mostNamed = Math.max(1, ...tone.map(([, x]) => x.named))
        const positive = tone.reduce((a, [, x]) => a + x.positive, 0)
        const negative = tone.reduce((a, [, x]) => a + x.negative, 0)
        return (
          <Stack sx={{ gap: 3 }}>
            <PageHead
              title="Perception"
              lead={`How the engines describe ${r.Domain} when they name it. ${named ? `Of ${named} answers that named you, ${positive} were positive and ${negative} negative.` : 'No answer named you this run.'} ${claims.length ? `${claims.length} ${claims.length === 1 ? 'statement' : 'statements'} contradict your own site.` : ''}`}
              action={<Button component={RouterLink} to={report.to} variant="outlined" size="small">{report.label}</Button>}
            />

            {/* MIX was six identical full-width green bars: a bar chart where
                every bar read 100% because the segments were flexed against
                each other, not against anything. It was the loudest thing on
                the page and it said nothing.

                The bar is now scaled to the answers behind it — Gemini's 3
                is three times ChatGPT's 1 — so length is volume and the
                segments inside are the tone split. A row with nothing to
                report draws nothing. */}
            <Group title="Tone by engine" lead="The judge's read of every answer that named you">
              {tone.length ? (
                <Scroller>
                <Table size="small">
                  <TableHead>
                    <TableRow>
                      <TableCell>Engine</TableCell>
                      <TableCell align="right">Named you</TableCell>
                      <TableCell align="right">Positive</TableCell>
                      <TableCell align="right">Neutral</TableCell>
                      <TableCell align="right">Negative</TableCell>
                      <TableCell sx={{ width: '34%', minWidth: 160 }}>Mix</TableCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {tone.map(([engine, x]) => (
                      <TableRow key={engine}>
                        <TableCell><EngineName engine={engine} size={16} bold /></TableCell>
                        <TableCell align="right" sx={tabular}>{x.named}</TableCell>
                        <TableCell align="right" sx={tabular}>{x.positive}</TableCell>
                        <TableCell align="right" sx={tabular}>{x.neutral}</TableCell>
                        <TableCell align="right" sx={{ color: x.negative ? 'error.main' : 'text.disabled', ...tabular }}>{x.negative}</TableCell>
                        <TableCell>
                          <Box sx={{ width: `${Math.round((100 * x.named) / mostNamed)}%`, minWidth: 2 }}>
                            {/* Colour marks the value worth reacting to, not
                                the one you hope for: positive and neutral are
                                two steps of ink, and red appears only when
                                there is something negative in the mix. Six
                                saturated green bars were shouting good news. */}
                            <Stack direction="row" sx={{ height: 8, borderRadius: '2px', overflow: 'hidden', gap: '1px' }}>
                              <Box sx={{ flex: x.positive, bgcolor: t.muted }} />
                              <Box sx={{ flex: x.neutral, bgcolor: t.border }} />
                              <Box sx={{ flex: x.negative, bgcolor: t.bad }} />
                            </Stack>
                          </Box>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
                </Scroller>
              ) : (
                <Typography color="text.secondary" sx={{ p: 2 }}>No engine named you this run, so there is no tone to read yet.</Typography>
              )}
            </Group>

            <Group title="What engines get wrong" lead="Statements about you that contradict your own site. Each one is a fact to state more plainly.">
              {claims.length ? claims.map((c, i) => (
                <Box key={i} sx={{
                  display: 'grid', gridTemplateColumns: { xs: '1fr', md: '160px 1fr 1fr' }, gap: { xs: 0.5, md: 3 }, px: 2, py: 1.75,
                }}>
                  <Box sx={{ fontSize: 13 }}><EngineName engine={c.Engine} size={15} /></Box>
                  <Typography sx={{ color: 'error.main' }}>“{c.Claim}”</Typography>
                  <Typography>{c.Correction}</Typography>
                </Box>
              )) : (
                <Stack direction="row" sx={{ alignItems: 'center', gap: 1.5, px: 2, py: 1.75 }}>
                  <Tag tone="good">Accurate</Tag>
                  <Typography color="text.secondary">Nothing an engine said about you contradicted your site.</Typography>
                </Stack>
              )}
            </Group>

            <Group title="Where you lose" lead="Queries at least one engine answered without naming you: who took the slot and what it read">
              {lost.length ? lost.map((d) => (
                <Box key={d.Query} sx={{ px: 2, py: 1.75 }}>
                  <Stack direction="row" sx={{ alignItems: 'baseline', justifyContent: 'space-between', gap: 2 }}>
                    <Typography sx={{ fontWeight: 500 }}>{d.Query}</Typography>
                    <Typography variant="body2" sx={{ whiteSpace: 'nowrap', color: d.Named ? 'warning.main' : 'error.main', ...tabular }}>
                      {d.Named}/{d.Attempted} named you
                    </Typography>
                  </Stack>
                  <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>{d.Why}</Typography>
                  {(d.Winners?.length || d.Hosts?.length) ? (
                    <Stack direction="row" sx={{ flexWrap: 'wrap', gap: 0.75, mt: 1 }}>
                      {(d.Winners ?? []).map((w) => <Tag key={w}>{w}</Tag>)}
                      {(d.Hosts ?? []).map((h) => <Tag key={h}>{h}</Tag>)}
                    </Stack>
                  ) : null}
                </Box>
              )) : (
                <Typography color="text.secondary" sx={{ p: 2 }}>Every engine named you on every query. Nothing to diagnose.</Typography>
              )}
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

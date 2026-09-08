import { useState } from 'react'
import { Link as RouterLink } from 'react-router-dom'
import { Alert, Box, Button, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import CalendarTodayRoundedIcon from '@mui/icons-material/CalendarTodayRounded'
import ShowChartRoundedIcon from '@mui/icons-material/ShowChartRounded'
import BarChartRoundedIcon from '@mui/icons-material/BarChartRounded'
import FileDownloadOutlinedIcon from '@mui/icons-material/FileDownloadOutlined'
import HelpOutlineRoundedIcon from '@mui/icons-material/HelpOutlineRounded'
import { useApp } from '../AppLayout'
import Chart, { Donut, Legend, type Line } from '../components/Chart'
import { EngineLogo } from '../components/EngineLogo'
import {
  BrandMark, BrandRow, Card, CardHead, FilterChip, IconButtonSquare, MetricCell, MetricTabs, OpenIcon,
  RankBadge, Tag, VerdictLine, tabular,
} from '../components/ui'
import { seriesColor, useTokens } from '../theme'
import { brands, fixes, metrics, previewDomain, sourceTypes, sources, weeks, type MetricKey } from '../preview'

const engines = ['chatgpt', 'gemini', 'perplexity', 'aio']

const last = (a: number[]) => a[a.length - 1]
const change = (a: number[]) => last(a) - a[a.length - 2]

export default function Overview() {
  const { me } = useApp()
  const t = useTokens()
  const [metric, setMetric] = useState<MetricKey>('score')
  const [shape, setShape] = useState<'line' | 'bar'>('line')

  const suffix = metrics.find((m) => m.key === metric)?.suffix ?? ''
  const lines: Line[] = brands.map((b) => ({ name: b.name, index: b.index, own: b.own, values: b[metric] }))
  const ranked = [...brands].sort((a, b) => last(b.score) - last(a.score))
  const you = brands.find((b) => b.own)!
  const rankOf = (key: 'score' | 'visibility' | 'position') =>
    [...brands].sort((a, b) => last(b[key]) - last(a[key])).findIndex((b) => b.own) + 1

  return (
    <Stack sx={{ gap: 1 }}>
      <Alert
        severity="info"
        action={<Button component={RouterLink} to="/#pricing" size="small" variant="contained" sx={{ whiteSpace: 'nowrap', flex: 'none' }}>Start tracking</Button>}
      >
        <strong>Example data.</strong> Weekly tracking is not running on {me.site?.domain ?? 'your site'} yet, so this dashboard shows a
        worked example for {previewDomain}. None of these figures are yours.
      </Alert>

      <Stack direction="row" sx={{ alignItems: 'center', justifyContent: 'space-between', gap: 1.5, minHeight: 44, flexWrap: 'wrap' }}>
        <Stack direction="row" sx={{ gap: 1, flexWrap: 'wrap' }}>
          <FilterChip icon={<BrandMark name={previewDomain} index={0} size={16} />}>{previewDomain}</FilterChip>
          <FilterChip icon={<CalendarTodayRoundedIcon sx={{ fontSize: 15, color: 'text.secondary' }} />}>Last 8 weeks</FilterChip>
          <FilterChip icon={
            <Stack direction="row" sx={{ '& > *': { mr: '-3px' } }}>
              {engines.map((e) => <EngineLogo key={e} engine={e} size={15} />)}
            </Stack>
          }>
            All engines
          </FilterChip>
        </Stack>
        <Stack direction="row" sx={{ gap: 1, alignItems: 'center' }}>
          <IconButtonSquare label="How these metrics are defined"><HelpOutlineRoundedIcon /></IconButtonSquare>
          <Button variant="outlined" size="small" startIcon={<FileDownloadOutlinedIcon />} disabled>Export</Button>
        </Stack>
      </Stack>

      <VerdictLine
        prefix="Overview"
        ranks={
          <>
            <RankBadge label="Score" rank={rankOf('score')} of={brands.length} up={change(you.score) > 0} />
            <RankBadge label="Visibility" rank={rankOf('visibility')} of={brands.length} up={change(you.visibility) > 0} />
            <RankBadge label="Position" rank={rankOf('position')} of={brands.length} up={change(you.position) > 0} />
          </>
        }
      >
        Score up {change(you.score)} points this week, the fourth rise in a row, but still {last(ranked[0].score) - last(you.score)} behind River City Bicycles.
      </VerdictLine>

      <Box sx={{ display: 'grid', gridTemplateColumns: { xs: 'minmax(0, 1fr)', lg: 'repeat(12, minmax(0, 1fr))' }, gap: 1.5 }}>
        <Card sx={{ gridColumn: { lg: 'span 7' }, p: 2.5 }}>
          <CardHead
            tabs={
              <MetricTabs
                value={metric}
                onChange={setMetric}
                options={metrics.map((m) => ({ value: m.key, label: m.label }))}
              />
            }
            action={
              <MetricTabs
                value={shape}
                onChange={setShape}
                size="sm"
                options={[
                  { value: 'line', title: 'Line', icon: <ShowChartRoundedIcon sx={{ fontSize: 14 }} /> },
                  { value: 'bar', title: 'Latest run', icon: <BarChartRoundedIcon sx={{ fontSize: 14 }} /> },
                ]}
              />
            }
          />
          {shape === 'line' ? (
            <Chart lines={lines} labels={weeks} suffix={suffix} />
          ) : (
            <Stack sx={{ gap: 1.5, py: 1.5 }}>
              {ranked.map((b) => (
                <Stack key={b.name} direction="row" sx={{ alignItems: 'center', gap: 1.5 }}>
                  <Typography variant="body2" noWrap sx={{ width: 170, flex: 'none', fontWeight: b.own ? 600 : 400 }}>{b.name}</Typography>
                  <Box sx={{ flex: 1, height: 12, bgcolor: t.sunken, borderRadius: 0.5, overflow: 'hidden' }}>
                    <Box sx={{ width: `${last(b[metric])}%`, height: 1, bgcolor: seriesColor(t.dark, b.index), borderRadius: 0.5 }} />
                  </Box>
                  <Typography variant="body2" sx={{ width: 44, textAlign: 'right', fontWeight: 600, ...tabular }}>{last(b[metric])}{suffix}</Typography>
                </Stack>
              ))}
            </Stack>
          )}
          {shape === 'line' && <Legend lines={lines} />}
        </Card>

        <Card sx={{ gridColumn: { lg: 'span 5' } }}>
          <CardHead title="Competitors" sub="Same queries, same engines" action={<IconButtonSquare label="Open competitors"><OpenIcon /></IconButtonSquare>} />
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell sx={{ width: 28 }}>#</TableCell>
                <TableCell sx={{ width: '100%' }}>Brand</TableCell>
                <TableCell align="right">Score</TableCell>
                <TableCell align="right">Visibility</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {ranked.map((b, i) => (
                <TableRow key={b.name} sx={b.own ? { bgcolor: t.sunken } : undefined}>
                  <TableCell sx={{ color: 'text.disabled', ...tabular }}>{i + 1}</TableCell>
                  <TableCell sx={{ fontWeight: b.own ? 600 : 400, maxWidth: 0 }}>
                    <BrandRow name={b.name} index={b.index} />
                  </TableCell>
                  <TableCell align="right">
                    <MetricCell kind="dot" color={seriesColor(t.dark, b.index)} value={last(b.score)} delta={change(b.score)} />
                  </TableCell>
                  <TableCell align="right" sx={tabular}>{last(b.visibility)}%</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Card>

        <Card sx={{ gridColumn: { lg: 'span 7' } }}>
          <CardHead title="Where engines get their answers" sub="Cited when answering your tracked queries" action={<IconButtonSquare label="Open sources"><OpenIcon /></IconButtonSquare>} />
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell sx={{ width: 28 }}>#</TableCell>
                <TableCell>Domain</TableCell>
                <TableCell>Type</TableCell>
                <TableCell align="right">Used</TableCell>
                <TableCell align="right">Of citations</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {sources.map((s, i) => (
                <TableRow key={s.host} sx={s.own ? { bgcolor: t.sunken } : undefined}>
                  <TableCell sx={{ color: 'text.disabled', ...tabular }}>{i + 1}</TableCell>
                  <TableCell sx={{ fontWeight: s.own ? 600 : 400, width: '100%', maxWidth: 0 }}>
                    <BrandRow name={s.host} index={s.own ? 0 : i + 3} />
                  </TableCell>
                  <TableCell><Tag tone={s.tone}>{s.type}</Tag></TableCell>
                  <TableCell align="right" sx={tabular}>{s.used}%</TableCell>
                  <TableCell align="right" sx={tabular}>{s.cited}%</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Card>

        <Card sx={{ gridColumn: { lg: 'span 5' } }}>
          <CardHead title="Sources by type" sub="What kind of page engines read about your category" />
          <Stack direction="row" sx={{ alignItems: 'center', gap: 2.5, mt: 1 }}>
            <Donut
              parts={sourceTypes.map((s) => ({ label: s.label, value: s.value, color: t.tag[s.tone][1] }))}
              centre="11%"
              note="cite you"
              size={140}
            />
            <Stack sx={{ gap: 1, flex: 1, minWidth: 0 }}>
              {sourceTypes.map((s) => (
                <Stack key={s.label} direction="row" sx={{ alignItems: 'center', justifyContent: 'space-between', gap: 1 }}>
                  <Stack direction="row" sx={{ alignItems: 'center', gap: 1, minWidth: 0 }}>
                    <Box sx={{ width: 8, height: 8, borderRadius: 0.5, bgcolor: t.tag[s.tone][1], flex: 'none' }} />
                    <Typography variant="body2" noWrap>{s.label}</Typography>
                  </Stack>
                  <Typography variant="body2" sx={{ fontWeight: 600, ...tabular }}>{s.value}%</Typography>
                </Stack>
              ))}
            </Stack>
          </Stack>
        </Card>

        <Card sx={{ gridColumn: { lg: 'span 12' } }}>
          <CardHead
            title="Fixes, ranked by expected gain"
            sub="Each gain is the score recomputed with that fix applied, so the order is the order to work in"
            action={<Button size="small" variant="text" disabled>All fixes</Button>}
          />
          <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', md: 'repeat(3, minmax(0, 1fr))' }, gap: 1.5 }}>
            {fixes.map((f) => (
              <Stack key={f.title} sx={{ gap: 1, p: 1.75, border: 1, borderColor: 'divider', borderRadius: '10px' }}>
                <Stack direction="row" sx={{ alignItems: 'center', justifyContent: 'space-between', gap: 1 }}>
                  <Tag tone={f.tone}>{f.category}</Tag>
                  <Typography variant="body2" sx={{ fontWeight: 600, color: 'success.main', ...tabular }}>+{f.gain} pts</Typography>
                </Stack>
                <Typography sx={{ fontWeight: 600, lineHeight: 1.35 }}>{f.title}</Typography>
                <Typography variant="body2" color="text.secondary">{f.detail}</Typography>
              </Stack>
            ))}
          </Box>
        </Card>
      </Box>

      <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>
        Signed in as {me.user.email}.{' '}
        {me.claimable && <>Your rating for {me.claimable.domain} is ready: <RouterLink to={`/r/${me.claimable.slug}`}>open it</RouterLink>.</>}
      </Typography>
    </Stack>
  )
}

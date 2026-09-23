import { Fragment, useEffect, useState } from 'react'
import { Alert, Box, CircularProgress, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography } from '@mui/material'
import { keyframes } from '@emotion/react'
import CheckRoundedIcon from '@mui/icons-material/CheckRounded'
import CloseRoundedIcon from '@mui/icons-material/CloseRounded'
import { ApiError, engineShort, getRating, type Cell, type Progress, type RatingRow, type Signals } from '../api'
import { EngineName } from './EngineLogo'
import { Card, CardHead, Scroller, Tag, tabular } from './ui'
import { easeCss, useTokens } from '../theme'

// useRatingPoll follows a rating until it is done or failed. The interval is
// short because the page shows every answer the moment it lands.
export function useRatingPoll(slug: string): { row: RatingRow | null; err: string | null } {
  const [row, setRow] = useState<RatingRow | null>(null)
  const [err, setErr] = useState<string | null>(null)
  useEffect(() => {
    setRow(null)
    if (!slug) return
    let timer: ReturnType<typeof setTimeout> | undefined
    let cancelled = false
    async function tick() {
      try {
        const r = await getRating(slug)
        if (cancelled) return
        setRow(r)
        setErr(null)
        if (r.status === 'pending') timer = setTimeout(tick, 2000)
      } catch (x) {
        if (cancelled) return
        const gone = x instanceof ApiError && x.status === 404
        setErr(gone ? 'There is no rating at this address.' : 'Could not load the rating. Retrying.')
        if (!gone) timer = setTimeout(tick, 5000)
      }
    }
    tick()
    return () => {
      cancelled = true
      clearTimeout(timer)
    }
  }, [slug])
  return { row, err }
}

// CSS animations, not Motion: they finish on their own even in a throttled
// tab, so nothing on this page can park at opacity zero.
const rise = keyframes`from { opacity: 0; transform: translateY(6px) } to { opacity: 1; transform: none }`
const fade = keyframes`from { opacity: 0 } to { opacity: 1 }`
const pulse = keyframes`0%, 100% { opacity: .3 } 50% { opacity: 1 }`
const pop = keyframes`from { opacity: 0; transform: scale(.4) } to { opacity: 1; transform: none }`

const steps = ['Read the site', 'Understand the business', 'Write buyer questions', 'Ask the engines', 'Score and write fixes']
const stepOf: Record<string, number> = { crawl: 0, profile: 1, queries: 2, engines: 3, judge: 4, pages: 4, analyze: 4, retry: 0 }

const checks: [keyof Signals, string][] = [
  ['AICrawlersAllowed', 'AI crawlers allowed'], ['ServerRendered', 'Readable without JavaScript'],
  ['JSONLD', 'Organization JSON-LD'], ['EntityPage', 'Entity page'], ['Definition', 'Definition sentence up front'],
  ['QuestionHeadings', 'Question-shaped heading'], ['CitableBlock', 'Citable answer block'],
]

function list(names: string[]): string {
  if (names.length < 2) return names[0] ?? 'the engines'
  return `${names.slice(0, -1).join(', ')} and ${names[names.length - 1]}`
}

function sentence(p: Progress | undefined, domain: string): string {
  const name = p?.name || domain
  switch (p?.stage) {
    case 'profile': return `Read ${p.pages} ${p.pages === 1 ? 'page' : 'pages'}. Working out what ${domain} is.`
    case 'queries': return `Writing the questions a buyer would ask before choosing ${name}.`
    case 'engines': return `Asking ${list((p.engines ?? []).map((e) => engineShort[e] ?? e))} those questions, one at a time.`
    case 'judge': return `Reading what the engines said about ${name}.`
    case 'pages': return 'Reading the pages the engines cited most.'
    case 'analyze': return 'Scoring the answers and writing your fixes.'
    case 'retry': return 'The last attempt failed part-way. The next one starts within a minute.'
    default: return `Reading ${domain}.`
  }
}

function Elapsed({ since }: { since?: string }) {
  const [now, setNow] = useState(Date.now())
  useEffect(() => {
    const id = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(id)
  }, [])
  const s = since ? Math.max(0, Math.floor((now - new Date(since).getTime()) / 1000)) : 0
  return (
    <Typography variant="body2" color="text.secondary" sx={tabular}>
      {Math.floor(s / 60)}:{String(s % 60).padStart(2, '0')}
    </Typography>
  )
}

function Rail({ current }: { current: number }) {
  return (
    <Stack direction={{ xs: 'column', md: 'row' }} sx={{ alignItems: { md: 'center' }, gap: { xs: 1, md: 0 } }}>
      {steps.map((label, i) => {
        const done = i < current
        const now = i === current
        return (
          <Fragment key={label}>
            <Stack direction="row" sx={{ alignItems: 'center', gap: 1, flex: 'none' }}>
              <Box sx={{
                width: 18, height: 18, borderRadius: '50%', display: 'grid', placeItems: 'center', flex: 'none',
                bgcolor: done ? 'text.primary' : 'transparent',
                border: 1.5, borderColor: done || now ? 'text.primary' : 'divider',
                color: 'background.paper', '& svg': { fontSize: 12 },
              }}>
                {done && <CheckRoundedIcon />}
                {now && <Box sx={{ width: 8, height: 8, borderRadius: '50%', bgcolor: 'text.primary', animation: `${pulse} 1.2s ease-in-out infinite` }} />}
              </Box>
              <Typography variant="body2" sx={{ color: done || now ? 'text.primary' : 'text.disabled', fontWeight: now ? 600 : 400, whiteSpace: 'nowrap' }}>
                {label}
              </Typography>
            </Stack>
            {i < steps.length - 1 && (
              <Box sx={{ flex: 1, minWidth: 12, height: '1px', mx: 1.5, bgcolor: done ? 'text.primary' : 'divider', display: { xs: 'none', md: 'block' } }} />
            )}
          </Fragment>
        )
      })}
    </Stack>
  )
}

function SiteCard({ p, domain }: { p: Progress; domain: string }) {
  const s = p.signals!
  // The definition check needs the business name, so it is not known until
  // the profile is; showing it early would show a cross that later flips.
  const shown = checks.filter(([k]) => p.stage !== 'profile' || k !== 'Definition')
  const ok = shown.filter(([k]) => s[k]).length
  return (
    <Card sx={{ animation: `${rise} 400ms ${easeCss} both` }}>
      <CardHead title={`What we found on ${domain}`} sub={`${p.pages} ${p.pages === 1 ? 'page' : 'pages'} read. ${ok} of ${shown.length} AI-readability checks pass.`} />
      <Stack direction="row" sx={{ flexWrap: 'wrap', gap: 0.75 }}>
        {shown.map(([k, label]) => (
          <Tag key={k} tone={s[k] ? 'good' : 'bad'}>
            {s[k] ? <CheckRoundedIcon sx={{ fontSize: 13, mr: 0.5 }} /> : <CloseRoundedIcon sx={{ fontSize: 13, mr: 0.5 }} />}
            {label}
          </Tag>
        ))}
      </Stack>
    </Card>
  )
}

function BusinessCard({ p }: { p: Progress }) {
  return (
    <Card sx={{ animation: `${rise} 400ms ${easeCss} both` }}>
      <CardHead title="Who you are, as far as the engines can tell" />
      <Typography sx={{ fontSize: 16, fontWeight: 500, lineHeight: 1.4 }}>{p.name}</Typography>
      {p.what && <Typography color="text.secondary" sx={{ mt: 0.5, maxWidth: '70ch' }}>{p.what}</Typography>}
    </Card>
  )
}

function Mark({ c, finished }: { c?: Cell; finished: boolean }) {
  const t = useTokens()
  if (!c) {
    return (
      <Box component="span" sx={{
        display: 'inline-block', width: 8, height: 8, borderRadius: '50%', border: 1.5, borderColor: t.faint,
        animation: finished ? 'none' : `${pulse} 1.2s ease-in-out infinite`,
      }} />
    )
  }
  if (c.missing) return <Box component="span" sx={{ color: 'text.disabled' }}>–</Box>
  const Icon = c.mentioned ? CheckRoundedIcon : CloseRoundedIcon
  return <Icon sx={{ fontSize: 16, color: c.mentioned ? 'success.main' : 'error.main', verticalAlign: 'middle', animation: `${pop} 300ms ${easeCss} both` }} />
}

function GridCard({ p }: { p: Progress }) {
  const engines = p.engines ?? []
  const queries = p.queries ?? []
  const answers = p.answers ?? []
  const cells = new Map(answers.map((c) => [`${c.engine}\n${c.query}`, c]))
  const answered = answers.filter((c) => !c.missing).length
  const named = answers.filter((c) => c.mentioned).length
  const finished = p.stage !== 'engines'
  return (
    <Card sx={{ p: 0, overflow: 'hidden', animation: `${rise} 400ms ${easeCss} both` }}>
      <Box sx={{ px: 2, pt: 2 }}>
        <CardHead title="What buyers ask, and who gets named" sub="One question per row, one engine per column. A tick lands when the answer names you." />
      </Box>
      {/* The grid is wider than a phone, so it scrolls sideways — through
          Scroller, which is the one that takes focus and names itself. A
          plain overflow box is reachable by mouse and not by keyboard, which
          axe reports as scrollable-region-focusable (CLAUDE.md). */}
      <Scroller note="Scroll sideways for the rest of the engines">
        <Table size="small">
          <TableHead>
            <TableRow>
              <TableCell>Query</TableCell>
              {engines.map((e) => {
                const done = answers.filter((c) => c.engine === e).length
                return (
                  <TableCell key={e} align="center">
                    <Stack sx={{ alignItems: 'center', gap: 0.25 }}>
                      <EngineName engine={e} size={15} bold />
                      <Box component="span" sx={{ fontSize: 11, color: 'text.secondary', ...tabular }}>{done}/{queries.length}</Box>
                    </Stack>
                  </TableCell>
                )
              })}
            </TableRow>
          </TableHead>
          <TableBody>
            {queries.map((q, i) => (
              <TableRow key={q} sx={{ animation: `${fade} 400ms ${easeCss} both`, animationDelay: `${i * 40}ms` }}>
                <TableCell sx={{ minWidth: 200, whiteSpace: 'normal' }}>{q}</TableCell>
                {engines.map((e) => (
                  <TableCell key={e} align="center"><Mark c={cells.get(`${e}\n${q}`)} finished={finished} /></TableCell>
                ))}
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </Scroller>
      <Typography variant="body2" sx={{ px: 2, py: 1.5, borderTop: 1, borderColor: 'divider', fontWeight: 500, ...tabular }}>
        {answered === 0 ? 'Waiting for the first answer.' : `Named in ${named} of ${answered} answers${finished ? '.' : ' so far.'}`}
      </Typography>
    </Card>
  )
}

// The live page: the stage the run is in and everything it has learned so
// far, in the order it learned it. Findings are real and never simulated, so
// a slow run looks like a slow run.
export default function LiveRun({ row }: { row: RatingRow }) {
  const p = row.progress
  const stage = p?.stage ?? 'crawl'
  return (
    <Stack sx={{ gap: 2.5 }}>
      <Stack direction="row" sx={{ alignItems: 'flex-start', justifyContent: 'space-between', gap: 2 }}>
        <Box sx={{ minWidth: 0 }}>
          <Typography variant="h2" component="h1" sx={{ wordBreak: 'break-word' }}>{row.domain}</Typography>
          <Typography key={stage} color="text.secondary" sx={{ mt: 0.5, animation: `${fade} 300ms ${easeCss} both` }}>
            {sentence(p, row.domain)}
          </Typography>
        </Box>
        <Stack direction="row" sx={{ alignItems: 'center', gap: 1, flex: 'none', pt: 0.5 }}>
          {/* Named, or it is a progressbar with no accessible name. */}
          <CircularProgress size={14} thickness={5} aria-label="This run is still going" sx={{ color: 'text.secondary' }} />
          <Elapsed since={row.created_at} />
        </Stack>
      </Stack>

      <Rail current={stepOf[stage] ?? 0} />

      {stage === 'retry' && (
        <Alert severity="warning">
          Attempt {p?.attempt ?? 1} failed part-way through, usually a slow engine. The next attempt starts within a minute and this page follows it.
        </Alert>
      )}
      {p?.signals && <SiteCard p={p} domain={row.domain} />}
      {p?.name && <BusinessCard p={p} />}
      {p?.queries?.length && p.engines?.length ? <GridCard p={p} /> : null}
      {!p?.signals && stage !== 'retry' && (
        <Typography variant="body2" color="text.disabled">Findings appear here as the run makes them.</Typography>
      )}
    </Stack>
  )
}

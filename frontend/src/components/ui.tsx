import type { ReactNode } from 'react'
import { Box, Paper, Stack, Typography, useTheme } from '@mui/material'
import ArrowUpwardRoundedIcon from '@mui/icons-material/ArrowUpwardRounded'
import ArrowDownwardRoundedIcon from '@mui/icons-material/ArrowDownwardRounded'
import { mono, seriesColor } from '../theme'

export function Card({ children, sx, ...rest }: React.ComponentProps<typeof Paper>) {
  return <Paper {...rest} sx={{ borderRadius: 3, p: { xs: 2, md: 2.5 }, ...sx }}>{children}</Paper>
}

export function SectionHeader({ title, lead, action }: { title: string; lead?: string; action?: ReactNode }) {
  return (
    <Stack direction="row" sx={{ alignItems: 'flex-start', justifyContent: 'space-between', gap: 2, mb: lead ? 2 : 1.5 }}>
      <Box sx={{ minWidth: 0 }}>
        <Typography variant="h2" component="h2">{title}</Typography>
        {lead && <Typography color="text.secondary" sx={{ mt: 0.5, maxWidth: '70ch' }}>{lead}</Typography>}
      </Box>
      {action}
    </Stack>
  )
}

// Delta is the only place besides pass/fail state where green and red appear.
export function Delta({ value, suffix = '', size = 13 }: { value: number | null | undefined; suffix?: string; size?: number }) {
  if (value == null || value === 0) {
    return <Typography component="span" sx={{ fontFamily: mono, fontSize: size, color: 'text.disabled' }}>–</Typography>
  }
  const up = value > 0
  const Icon = up ? ArrowUpwardRoundedIcon : ArrowDownwardRoundedIcon
  return (
    <Typography component="span" sx={{
      fontFamily: mono, fontSize: size, color: up ? 'success.main' : 'error.main',
      display: 'inline-flex', alignItems: 'center', gap: 0.25, whiteSpace: 'nowrap',
    }}>
      <Icon sx={{ fontSize: size }} />{Math.abs(value)}{suffix}
    </Typography>
  )
}

export function Stat({ label, value, delta, deltaSuffix, tone }: {
  label: string; value: ReactNode; delta?: number | null; deltaSuffix?: string; tone?: string
}) {
  return (
    <Box sx={{ minWidth: 0 }}>
      <Stack direction="row" sx={{ alignItems: 'baseline', gap: 1 }}>
        <Typography sx={{ fontFamily: mono, fontSize: 26, fontWeight: 600, lineHeight: 1.1, color: tone ?? 'text.primary' }}>
          {value}
        </Typography>
        {delta !== undefined && <Delta value={delta} suffix={deltaSuffix} />}
      </Stack>
      <Typography variant="body2" color="text.secondary" sx={{ mt: 0.25 }}>{label}</Typography>
    </Box>
  )
}

// BrandMark is a monogram, not a favicon. Real logos would mean sending every
// competitor domain a customer tracks to a third-party icon service on page
// load; a monogram leaks nothing and needs no CSP exception.
export function BrandMark({ name, size = 22, index }: { name: string; size?: number; index?: number }) {
  const theme = useTheme()
  const dark = theme.palette.mode === 'dark'
  const slot = index ?? hash(name)
  const letters = name.trim().split(/\s+/).slice(0, 2).map((w) => w[0]).join('').toUpperCase() || '?'
  return (
    <Box aria-hidden sx={{
      width: size, height: size, flex: 'none', borderRadius: '50%',
      display: 'grid', placeItems: 'center',
      bgcolor: seriesColor(dark, slot), color: '#fff',
      fontSize: size * 0.42, fontWeight: 600, letterSpacing: '-0.02em', lineHeight: 1,
    }}>
      {letters}
    </Box>
  )
}

function hash(s: string): number {
  let h = 0
  for (let i = 0; i < s.length; i++) h = (h * 31 + s.charCodeAt(i)) | 0
  return Math.abs(h)
}

export function BrandRow({ name, index, bold, suffix }: { name: string; index?: number; bold?: boolean; suffix?: ReactNode }) {
  return (
    <Stack direction="row" sx={{ alignItems: 'center', gap: 1.25, minWidth: 0 }}>
      <BrandMark name={name} index={index} />
      <Typography noWrap sx={{ fontWeight: bold ? 600 : 400 }}>{name}</Typography>
      {suffix}
    </Stack>
  )
}

import type { ReactNode } from 'react'
import { Link as RouterLink, useParams } from 'react-router-dom'
import { Box, Link, Typography } from '@mui/material'
import { AuthHead } from './Auth'
import { P } from './Legal'
import { PublicNotFound } from './NotFound'
import { POSTS, type Post } from '../blog.gen'
import { postAt } from '../title'
import { mono, useTokens } from '../theme'

// The blog (spec/39): articles are Markdown in content/blog, turned into
// HTML at build time by scripts/blog.mjs, which refuses raw HTML, so the
// html set below is only markup marked wrote. Both pages are prerendered and
// read at rest; nothing here animates.

const longDate = (d: string) =>
  new Date(d + 'T00:00:00Z').toLocaleDateString('en-GB', { day: 'numeric', month: 'long', year: 'numeric', timeZone: 'UTC' })

function Meta({ children }: { children: ReactNode }) {
  const t = useTokens()
  return <Typography sx={{ fontFamily: mono, fontSize: 13, color: t.faint }}>{children}</Typography>
}

export function BlogIndex() {
  const t = useTokens()
  return (
    <AuthHead label="Blog" head="What we measured," lead="written up in full." layout="wide">
      <Typography sx={{ fontSize: 20, lineHeight: 1.45, color: t.muted, textAlign: 'center', maxWidth: '36rem', mx: 'auto', mt: 3 }}>
        What AI assistants name, what they read and what they skip, with the numbers and how we got them.
      </Typography>
      {POSTS.length === 0
        ? <P>No articles yet.</P>
        : <Box component="ul" sx={{ listStyle: 'none', m: 0, mt: { xs: 5, md: 8 }, p: 0, display: 'grid', gap: 3 }}>
            {POSTS.map((p) => (
              <Box component="li" key={p.slug}>
                {/* The whole card is the link; the article's own figure is the picture (2026-11-18). */}
                <Box component={RouterLink} to={`/blog/${p.slug}`} sx={{
                  display: 'grid', gap: { xs: 3, md: 6 }, alignItems: 'center', p: { xs: 3, md: 5 },
                  gridTemplateColumns: { xs: '1fr', md: p.image ? 'minmax(0, 7fr) minmax(0, 5fr)' : '1fr' },
                  borderRadius: '24px', backgroundColor: 'background.paper', color: 'inherit', textDecoration: 'none',
                  boxShadow: '0 0 0 1px rgba(28,25,21,.08)', transition: 'box-shadow .2s',
                  '&:hover': { boxShadow: '0 0 0 1px rgba(28,25,21,.08), 0 30px 60px -36px rgba(28,25,21,.4)' },
                }}>
                  <Box sx={{ minWidth: 0 }}>
                    <Meta><time dateTime={p.date}>{longDate(p.date)}</time> · {p.minutes} min read</Meta>
                    <Typography variant="h2" sx={{ fontSize: 'clamp(1.625rem, 1.2rem + 1.4vw, 2.25rem)', fontWeight: 500, lineHeight: 1.1, letterSpacing: '-0.03em', mt: 1.5, textWrap: 'balance' }}>{p.title}</Typography>
                    <Typography sx={{ fontSize: 18, lineHeight: 1.5, color: t.muted, mt: 2 }}>{p.dek}</Typography>
                    <Typography sx={{ fontSize: 16, fontWeight: 500, color: t.you, mt: 3 }}>Read the article →</Typography>
                  </Box>
                  {p.image && (
                    <Box component="img" src={p.image.src} alt="" loading="lazy" width={p.image.width} height={p.image.height}
                      sx={{ display: 'block', width: '100%', height: 'auto', borderRadius: '16px', boxShadow: '0 0 0 1px rgba(28,25,21,.08)' }} />
                  )}
                </Box>
              </Box>
            ))}
          </Box>}
    </AuthHead>
  )
}

export function BlogPost() {
  const post = postAt(`/blog/${useParams().slug}`)
  return post ? <Article post={post} /> : <PublicNotFound />
}

function Article({ post }: { post: Post }) {
  const t = useTokens()
  return (
    <AuthHead label="Blog" head={post.title} layout="read">
      <Box component="article">
        <Typography sx={{ fontSize: 'clamp(1.125rem, 1.05rem + 0.3vw, 1.25rem)', lineHeight: 1.45, color: t.muted, mt: 2.5 }}>{post.dek}</Typography>
        <Box sx={{ mt: 2 }}>
          <Meta>{post.author && `${post.author} · `}<time dateTime={post.date}>{longDate(post.date)}</time> · {post.minutes} min read</Meta>
        </Box>
        <Box sx={bodySx(t)} dangerouslySetInnerHTML={{ __html: post.html }} />
        <Box sx={{ mt: { xs: 6, md: 7 }, pt: 3, borderTop: 1, borderColor: t.border }}>
          <Typography sx={{ fontSize: 15, lineHeight: 1.5, color: t.muted }}>
            {post.author && `Written by ${post.author}. `}Who AI Knows measures whether AI assistants recommend a business when buyers ask.
          </Typography>
          <Typography sx={{ fontSize: 15, mt: 1.5 }}><Link component={RouterLink} to="/blog">All articles</Link></Typography>
        </Box>
      </Box>
    </AuthHead>
  )
}

// The rendered Markdown, styled as the legal pages' prose: 17px at 1.62, h2s at
// the Section size, evidence in mono on the sunken surface. Links copy the
// theme's MuiLink, since marked's <a> is not a MUI component.
const bodySx = (t: ReturnType<typeof useTokens>) => ({
  fontSize: 18, lineHeight: 1.62,
  '& p, & ul, & ol, & blockquote': { mt: 2, mb: 0 },
  // Tailwind's preflight strips list markers; an article's list needs them.
  '& ul, & ol': { pl: 3 },
  '& ul': { listStyleType: 'disc' },
  '& ol': { listStyleType: 'decimal' },
  '& li::marker': { color: t.faint },
  '& li + li': { mt: 0.75 },
  '& h2': { fontSize: 'clamp(1.5rem, 1.25rem + 0.9vw, 1.875rem)', fontWeight: 500, lineHeight: 1.15, letterSpacing: '-0.025em', mt: { xs: 5, md: 7 }, mb: 0 },
  '& h3': { fontSize: 17, fontWeight: 500, mt: 4, mb: 0 },
  '& a': { color: 'inherit', textDecorationLine: 'underline', textUnderlineOffset: '0.2em', textDecorationThickness: '1px', textDecorationColor: t.border },
  '& a:hover': { color: t.muted, textDecorationColor: 'currentColor' },
  '& blockquote': { mx: 0, pl: 2.5, borderLeft: 1, borderColor: t.border, color: t.muted },
  '& figure': { mx: 0, my: 4 },
  '& img': { display: 'block', width: '100%', height: 'auto', borderRadius: '16px', border: 1, borderColor: t.border },
  '& figcaption': { fontSize: 14, lineHeight: 1.5, color: t.faint, mt: 1.25 },
  '& code': { fontFamily: mono, fontSize: '0.88em', backgroundColor: t.sunken, px: 0.5, borderRadius: '4px' },
  '& pre': { fontFamily: mono, fontSize: 14, lineHeight: 1.55, backgroundColor: t.sunken, p: 2, mt: 2.5, mb: 0, overflowX: 'auto', borderRadius: '4px' },
  '& pre code': { p: 0, fontSize: 'inherit', backgroundColor: 'transparent' },
  '& .scroll': { overflowX: 'auto', mt: 2.5 },
  '& table': { borderCollapse: 'collapse', fontSize: 15, lineHeight: 1.4, minWidth: '100%' },
  '& th, & td': { textAlign: 'left', px: 1.5, py: 1, borderBottom: 1, borderColor: t.border, verticalAlign: 'bottom' },
  '& th': { fontFamily: mono, fontSize: 12, fontWeight: 400, letterSpacing: '0.06em', textTransform: 'uppercase', color: t.muted },
  '& hr': { border: 0, borderTop: 1, borderColor: t.border, my: 5 },
})

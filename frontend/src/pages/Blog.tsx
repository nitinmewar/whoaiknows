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
    <AuthHead label="Blog" head="What we measured," lead="written up in full.">
      <P>
        Long notes on what we find while building Who AI Knows: what AI assistants name, what they
        read and what they skip, with the numbers and how we got them.
      </P>
      {POSTS.length === 0
        ? <P>No articles yet.</P>
        : <Box component="ul" sx={{ listStyle: 'none', m: 0, mt: { xs: 4, md: 5 }, p: 0, maxWidth: '42rem' }}>
            {POSTS.map((p) => (
              <Box component="li" key={p.slug} sx={{ py: 3, borderTop: 1, borderColor: t.border, display: 'grid', gap: 3, alignItems: 'start', gridTemplateColumns: { xs: '1fr', sm: p.image ? 'minmax(0, 1fr) 220px' : '1fr' } }}>
                <Box sx={{ minWidth: 0 }}>
                <Meta><time dateTime={p.date}>{longDate(p.date)}</time> · {p.minutes} min read</Meta>
                <Typography variant="h2" sx={{ fontSize: 'clamp(1.1875rem, 1.05rem + 0.5vw, 1.375rem)', lineHeight: 1.25, letterSpacing: '-0.015em', mt: 1 }}>
                  <Link component={RouterLink} to={`/blog/${p.slug}`}>{p.title}</Link>
                </Typography>
                <Typography sx={{ fontSize: 17, lineHeight: 1.55, color: t.muted, mt: 1 }}>{p.dek}</Typography>
                </Box>
                {/* the article's own figure, so the list is not only words (2026-11-18) */}
                {p.image && (
                  <RouterLink to={`/blog/${p.slug}`} tabIndex={-1} aria-hidden="true">
                    <Box component="img" src={p.image.src} alt="" loading="lazy" width={p.image.width} height={p.image.height}
                      sx={{ display: 'block', width: '100%', height: 'auto', borderRadius: '12px', border: 1, borderColor: t.border }} />
                  </RouterLink>
                )}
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
    <AuthHead label="Blog" head={post.title}>
      <Box component="article" sx={{ maxWidth: '42rem' }}>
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
  fontSize: 17, lineHeight: 1.62,
  '& p, & ul, & ol, & blockquote': { mt: 2, mb: 0 },
  // Tailwind's preflight strips list markers; an article's list needs them.
  '& ul, & ol': { pl: 3 },
  '& ul': { listStyleType: 'disc' },
  '& ol': { listStyleType: 'decimal' },
  '& li::marker': { color: t.faint },
  '& li + li': { mt: 0.75 },
  '& h2': { fontSize: 'clamp(1.1875rem, 1.05rem + 0.5vw, 1.375rem)', fontWeight: 400, lineHeight: 1.25, letterSpacing: '-0.015em', mt: { xs: 5, md: 6 }, mb: 0 },
  '& h3': { fontSize: 17, fontWeight: 500, mt: 4, mb: 0 },
  '& a': { color: 'inherit', textDecorationLine: 'underline', textUnderlineOffset: '0.2em', textDecorationThickness: '1px', textDecorationColor: t.border },
  '& a:hover': { color: t.muted, textDecorationColor: 'currentColor' },
  '& blockquote': { mx: 0, pl: 2.5, borderLeft: 1, borderColor: t.border, color: t.muted },
  '& figure': { mx: 0, my: 4 },
  '& img': { display: 'block', width: '100%', height: 'auto', border: 1, borderColor: t.border },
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

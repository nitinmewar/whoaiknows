# 39 · A blog on our own domain

## Why

We measure strange things while building: a 700-token cap halved the brands
Claude named, GPTBot reads 0 words of a React shell, Gemini's citation links
all point at Google. These are worth long articles. They belong on
whoaiknows.com, not only on Medium. A product about being cited by AI
engines should be the site those engines cite. Medium gets a copy through
its "Import a story" tool, which sets the canonical link back to us.

## How an article is posted

An article is one Markdown file in the repo. There is no editor, no
database table and no admin screen.

1. Write `frontend/content/blog/<slug>.md` (the `blog` skill drafts it).
   Images go in `frontend/public/blog/<slug>/`.
2. Open a PR. CI builds it. Merging deploys it like any other change.
3. On Medium: Import a story → paste `https://whoaiknows.com/blog/<slug>`.

The file starts with front matter, then the body:

```
---
title: Cap an AI answer at 700 tokens and the brands disappear
dek: Claude named 6.8 brands per answer. With a cap, 3.1.
date: 2026-10-29
---
```

`slug` is the filename and must match `^[a-z0-9-]{3,80}$`. A file with a
missing field, a bad slug, a future date or under 300 words fails the build.
A draft is a file that is not merged.

## Build

- `scripts/blog.mjs` runs before `tsc -b`. It reads `content/blog/*.md`,
  validates the front matter, renders Markdown to HTML with `marked`, and
  writes `src/blog.gen.ts` (gitignored): an array of
  `{slug, title, dek, date, author, minutes, html}`, newest first.
- `marked` is a devDependency only. It runs at build time, so the shipped
  bundle carries no Markdown parser. The input is our own reviewed files,
  but raw HTML in Markdown is still refused (the build fails on it), so a
  pasted snippet can never become script on the page.
- `prerender.mjs` adds `/blog` and every `/blog/<slug>` to its page list,
  with each article's title and dek as `<title>`, description and og tags,
  and a `BlogPosting` JSON-LD block (headline, datePublished, author, url).
  The existing 300-word and `<h1>` gate applies to articles too.
- Go serves `pre/blog.html` and `pre/blog/<slug>.html`. An unknown slug is a
  404 with `noindex`, never the shell. `/sitemap.xml` and `/llms.txt` list
  every article.

## Bots and search

Every blog page is complete HTML before any JavaScript runs, and each tag
below is asserted by a Go test that fetches the page with no browser.
- `<title>` is the article title plus " — Who AI Knows"; the description is
  the dek (capped at 160 characters by the build).
- A self canonical, `og:type` `article`, `og:url`, `og:title`,
  `og:description`, `og:image` (the article's first image, absolute URL),
  `article:published_time`, and `twitter:card` `summary_large_image` when
  there is an image.
- JSON-LD `BlogPosting` (headline, description, datePublished,
  dateModified, author as a Person when the front matter names one and
  the Organization when it does not, publisher as the Organization, image,
  mainEntityOfPage) and a `BreadcrumbList` (Home → Blog → article). `/blog`
  carries a `Blog` block listing its posts.
- One `<h1>` per page; article sections are `<h2>`. Every image has alt
  text (the build fails on an image with none) and width and height so the
  layout does not shift.
- `/sitemap.xml` lists `/blog` and every article with `lastmod`.
  `/llms.txt` lists every article with its dek.
- robots.txt already allows the AI crawlers; the blog adds no rule.
- An optional `updated` date in front matter sets dateModified and lastmod.

## Design

Same design system as `/about` and `/privacy`: the public chrome
(header, footer), Geist and the landing tokens. No new colours, no new font.

- `/blog`: a list, newest first. Each row is the date, the title as the
  link, the dek, and "N min read". No cards, no thumbnails, no tags.
- `/blog/<slug>`: the title, the dek, then the date (and the author, if named) on one line.
  The body sits in one column of about 68 characters. Figures run the
  column width with a caption under them. Code is Geist Mono on the
  surface colour. The page ends with one line on who wrote it and what
  Who AI Knows does, and a link to `/blog`.
- Readable at rest with no JavaScript and no animation (CLAUDE.md
  Patterns). No horizontal scroll at 375 px.
- The header's main nav gets a "Blog" router link after the section
  anchors, and the footer's last list gets "Blog" beside Privacy and Terms.

## Out of scope

RSS, tags, search, comments, pagination, an editor, scheduled posts.
Add pagination when there are more than 30 articles.

## Tests

- Go: `/blog` and a fixture article are served without JavaScript with
  their own title, canonical and over 300 words. `/blog/nope` is 404 and
  `noindex`. The sitemap lists the article.
- Build: `blog.mjs` rejects a bad slug, a missing title, a future date,
  raw HTML, and a body under 300 words (one fixture each).
- Browser: the index and an article at 375 px and 1440 px, with
  `scrollWidth == clientWidth`, and axe clean.

## The blog skill

A `blog` skill next to `social`: the same sourcing rules, the same separate
reviewer, no pitch for the product. Article shape: the strange thing first,
then the experiment, the numbers as worked arithmetic, the mechanism, and
what it means for the reader. 1,200 to 1,800 words. A Notion "Articles"
table tracks Drafted → Published → On Medium, with views. First article:
the 700-token cap, with the two images already made.

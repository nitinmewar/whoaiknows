// The feature pages: one page per thing the report does, each titled with
// the phrase a buyer searches. This is the one list on the frontend. The
// routes, the tab titles, the header and footer menus and the prerender all
// read it. internal/api/seo.go featurePaths is the same four paths for Go.
//
// Every claim on these pages is already true of the product (specs 41, 42,
// 43 and the weekly run). A page for something the report does not do does
// not belong here.

export type Feature = {
  key: 'rivals' | 'cited' | 'fixes' | 'weekly'
  path: string
  name: string // the search phrase: the tab title, og:title and the kicker
  label: string // the menu label
  note: string // the menu's second line
  desc: string // meta description
  h1: string
  lead: string
  see: string // the hero's second button, which scrolls to the page's own body
  close: string // the closing band's headline
  points: [string, string][]
  faq: [string, string][]
}

export const FEATURES: Feature[] = [
  {
    key: 'rivals',
    path: '/features/ai-competitor-analysis',
    name: 'AI competitor analysis',
    label: 'Competitor analysis',
    note: 'Which rival is named instead of you',
    desc: 'See which competitor ChatGPT, Gemini, Perplexity, Claude and Google AI Overviews name instead of you, question by question, and what changed since last week.',
    h1: 'See which rival AI names instead of you.',
    lead: 'Question by question, who five AI assistants name when your buyers ask.',
    see: 'See who took your place',
    close: 'Find out who AI names <em>instead of you</em>.',
    points: [
      ['The questions you lose', 'Each question where a rival was named and you were not, with how many assistants agreed.'],
      ['A page for each rival', 'What assistants say when they recommend them, in their own words.'],
      ['Change you can trust', 'Every count is compared with last week’s, and a move too small to mean anything is labelled noise.'],
    ],
    faq: [
      ['How do you know who my competitors are?', 'We read your site and then the answers. Any business an assistant names beside you, or in your place, is counted. You can add and remove rivals on your own list, and your plan sets how many are tracked.'],
      ['Why is a change marked as noise?', 'Assistants word their answers a little differently each time they are asked. With 50 answers in a run, a rival going from 12 to 14 can happen by chance. A change is marked real only when it is larger than twice the spread expected between two runs.'],
      ['Can I read the answer itself?', 'Yes. Every count opens the answers behind it, with each business name marked where the assistant wrote it.'],
    ],
  },
  {
    key: 'cited',
    path: '/features/ai-citation-analysis',
    name: 'AI citation analysis',
    label: 'Citation analysis',
    note: 'The pages AI reads, and the ones without you',
    desc: 'The pages ChatGPT, Gemini, Perplexity, Claude and Google AI Overviews cite for your buyers’ questions, ranked, with the ones that never mention you marked.',
    h1: 'See the pages AI reads before it answers your buyers.',
    lead: 'The pages assistants cite for your questions, ranked, with the ones that leave you out marked.',
    see: 'See the pages AI reads',
    close: 'See the pages AI reads <em>before it answers</em>.',
    points: [
      ['The ranking', 'Up to 40 pages, ordered by the answers that cited them, each with its kind.'],
      ['Missing from you', 'The pages cited in answers that left you out. These are the ones to get onto.'],
      ['A draft for each page', 'One click writes the outreach message, from the facts on your own site.'],
    ],
    faq: [
      ['Do you sell placement on these pages?', 'No. We show you the page and write the message. You send it yourself, or you buy the placement from the site directly.'],
      ['Are a rival’s own pages in the list?', 'No. Your site and your rivals’ sites are left out. The list holds pages a third party runs, because those are the ones you can get onto.'],
      ['How is this different from a backlink report?', 'A backlink report counts links to your site. This counts what assistants read when they answered your buyers’ questions this week. A page can matter here without linking to anyone.'],
    ],
  },
  {
    key: 'fixes',
    path: '/features/ai-visibility-fixes',
    name: 'AI visibility fixes',
    label: 'Fixes, drafted',
    note: 'What to change, with the work written',
    desc: 'What to change so AI assistants name your business: fixes ranked by the answers each one reaches, with the page, passage or outreach message drafted for you.',
    h1: 'Know what to change so AI names you.',
    lead: 'A short list of fixes after every run, each with the work already drafted.',
    see: 'See a fix, written',
    close: 'Get the fix <em>written</em>, with the work done.',
    points: [
      ['Ranked by reach', 'Each fix says how many of this run’s answers it reaches. A count, not a promise.'],
      ['Built from your run', 'We visit your site as GPTBot, ClaudeBot and PerplexityBot, and tell you when one is blocked.'],
      ['Drafted in one click', 'Your page rewritten in the blocks assistants quote. You paste it; nothing is published for you.'],
    ],
    faq: [
      ['Do you guarantee a fix works?', 'No. Mark a fix done, and next Monday’s run shows whether the answers changed.'],
      ['Do you change my site for me?', 'No. We write the page, the passage or the message, and you or whoever built your site publishes it.'],
      ['How many drafts do I get?', 'Each plan has a weekly number of drafts. The fixes themselves are always listed in full.'],
    ],
  },
  {
    key: 'weekly',
    path: '/features/ai-visibility-tracking',
    name: 'AI visibility tracking',
    label: 'Weekly tracking',
    note: 'The same questions, asked every Monday',
    desc: 'Track whether ChatGPT, Gemini, Perplexity, Claude and Google AI Overviews name your business: the same buyer questions asked every Monday, with what changed.',
    h1: 'Track what AI says about you, every Monday.',
    lead: 'The same buyer questions, asked of five assistants every Monday, with what changed.',
    see: 'See ten Mondays',
    close: 'See what moved, <em>every Monday</em>.',
    points: [
      ['The same questions each week', 'Your questions stay the same, so this Monday compares with last Monday.'],
      ['What moved, and whether it is real', 'Each change is shown, and marked when it is too small to be real.'],
      ['A report in your inbox', 'One Monday email: your score, the answers that named you, and the fix to start with.'],
    ],
    faq: [
      ['Which assistants do you ask?', 'ChatGPT, Gemini, Perplexity, Claude and Google AI Overviews. Each question goes to all five, with live web search.'],
      ['What is the score?', 'A number out of 100. It counts an answer for you when the assistant names your business or cites your site, and it counts more when you are listed near the top.'],
      ['How long does the first run take?', 'About a minute. After that, the run repeats every Monday without you doing anything.'],
    ],
  },
]

export const featureAt = (pathname: string) => FEATURES.find((f) => f.path === pathname)

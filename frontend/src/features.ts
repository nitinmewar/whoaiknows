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
    lead: 'When a buyer asks an AI assistant who to choose, one business is named first. We put your buyers’ questions to five assistants every Monday and show you, question by question, who took the answer.',
    points: [
      ['The questions you lose', 'Every question where an assistant named a rival and left you out. Each row shows the rival that led and how many of the five assistants agreed.'],
      ['A page for each rival', 'The questions they win against you, the words assistants use when they recommend them, and the sites those answers read.'],
      ['Change you can trust', 'Each rival’s count is compared with last week’s. A move smaller than the spread between two runs is labelled as noise, so you react only to a real change.'],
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
    lead: 'An assistant searches the web and answers from a handful of pages. We rank the pages cited for your questions and mark the ones that never mention you. Those are the pages to get onto.',
    points: [
      ['The ranking', 'Up to 40 pages, ordered by how many answers cited them, each with its kind: a review site, a roundup, a community thread, a video.'],
      ['Missing from you', 'The pages cited in answers that left you out. Homepages and reference documents are set aside, because nobody adds a vendor to a specification.'],
      ['A draft for each page', 'One click writes the outreach message for a page, from the facts on your own site. When a site has an advertising page, the row links to it.'],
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
    lead: 'Every run ends in a short list of fixes, ranked by how many answers each one reaches. Each fix comes with the work drafted: the page, the passage or the outreach message.',
    points: [
      ['Ranked by reach', 'A fix says how many of this run’s answers it reaches. “Reaches 14 of 50 answers” is a count from your own run. We do not promise points.'],
      ['Built from your run', 'Every fix comes from your own answers and pages. A fix about other sites points at pages assistants cited this week. We also visit your site as GPTBot, ClaudeBot and PerplexityBot, and tell you when one of them is blocked.'],
      ['Drafted in one click', 'A rewrite of your page in the blocks assistants quote, an outreach message, or text that is ready to paste. Nothing is published or sent for you.'],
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
    lead: 'The same buyer questions go to ChatGPT, Gemini, Perplexity, Claude and Google AI Overviews each week. You see your score, who was named, and what changed since the last run.',
    points: [
      ['The same questions each week', 'Your questions stay the same from run to run, so this Monday compares with last Monday.'],
      ['What moved, and whether it is real', 'Two ratings of one site on the same day can differ by about 4 points. We show each change and say when it sits inside that spread.'],
      ['A report in your inbox', 'A Monday email with your score, how many answers named you, and the fix to start with.'],
    ],
    faq: [
      ['Which assistants do you ask?', 'ChatGPT, Gemini, Perplexity, Claude and Google AI Overviews. Each question goes to all five, with live web search.'],
      ['What is the score?', 'A number out of 100. It counts an answer for you when the assistant names your business or cites your site, and it counts more when you are listed near the top.'],
      ['How long does the first run take?', 'About a minute. After that, the run repeats every Monday without you doing anything.'],
    ],
  },
]

export const featureAt = (pathname: string) => FEATURES.find((f) => f.path === pathname)

import type { Rating, Result } from './api'

// Illustrative data rendered through the real result component on the landing page.
const queries = [
  'best road bike shop in portland',
  'where to get a bike fitted near me',
  'halden bikes vs river city bicycles',
  'custom gravel bike builders in oregon',
]
const engines = ['chatgpt', 'gemini', 'perplexity', 'aio']
const hits: Record<string, number> = {
  'chatgpt|0': 3, 'chatgpt|2': 1, 'gemini|2': 2, 'perplexity|0': 2, 'perplexity|1': 1, 'perplexity|2': 1, 'aio|2': 1,
}

const results: Result[] = queries.flatMap((q, i) =>
  engines.map((e) => {
    const pos = hits[`${e}|${i}`]
    return { Engine: e, Query: q, Missing: false, Mentioned: !!pos, Position: pos ?? 0, Sentiment: 'neutral', Accuracy: pos ? 'ok' : '', Brands: null }
  }),
)

function breakdown(rs: Result[]) {
  const mentioned = rs.filter((r) => r.Mentioned)
  const posW = (p: number) => ({ 1: 1, 2: 0.75, 3: 0.5 } as Record<number, number>)[p] ?? 0.25
  const mr = mentioned.length / rs.length
  const pos = mentioned.length ? mentioned.reduce((a, r) => a + posW(r.Position), 0) / mentioned.length : 0
  const acc = mentioned.length ? 1 : 0
  const sig = 0.75
  return {
    Score: Math.round(100 * (0.5 * mr + 0.2 * pos + 0.15 * acc + 0.15 * sig)),
    MentionRate: mr, Position: pos, Accuracy: acc, Signals: sig, Attempted: rs.length, Mentioned: mentioned.length, Unreliable: false,
  }
}

export const sample: Rating = {
  Domain: 'haldenbikes.com',
  Profile: { name: 'Halden Bikes', what: 'Independent bike shop and custom builder in Portland', category: 'bike shop', location: 'Portland, OR', competitors: null },
  Queries: queries,
  Results: results,
  Overall: breakdown(results),
  PerEngine: engines.map((e) => ({ Engine: e, ...breakdown(results.filter((r) => r.Engine === e)) })),
  Competitors: [
    { Name: 'River City Bicycles', Mentions: 11, Wins: [queries[3], queries[1], queries[0]], Absent: [queries[2]], Engines: engines },
    { Name: 'Western Bikeworks', Mentions: 7, Wins: [queries[3], queries[1]], Absent: [], Engines: ['chatgpt', 'gemini', 'aio'] },
    { Name: 'Sellwood Cycle Repair', Mentions: 4, Wins: [queries[1]], Absent: [queries[0], queries[2], queries[3]], Engines: ['perplexity', 'aio'] },
  ],
  Sources: [
    { Host: 'yelp.com', Count: 9, Own: false, Rival: false, Type: 'review_site', URLs: ['https://yelp.com/search?find_desc=bike+shop&find_loc=Portland'], Action: 'Claim and complete the Yelp listing.' },
    { Host: 'reddit.com', Count: 6, Own: false, Rival: false, Type: 'forum', URLs: ['https://reddit.com/r/Portland/comments/best-bike-shop'], Action: 'Answer the r/Portland bike shop threads.' },
    { Host: 'bikeportland.org', Count: 5, Own: false, Rival: false, Type: 'news', URLs: ['https://bikeportland.org/2026/03/shop-guide'], Action: 'Pitch a shop profile to BikePortland.' },
    { Host: 'haldenbikes.com', Count: 3, Own: true, Rival: false, Type: '', URLs: ['https://haldenbikes.com/'], Action: '' },
  ],
  Headline: 'Halden wins comparison and custom-build queries but loses every "near me" fitting query to River City Bicycles, which engines pull from Yelp and Reddit.',
  Diagnoses: null,
  Fixes: [
    { ID: 1, Key: 'presence:yelp.com', Category: 'presence', Title: 'Get listed on Yelp and the r/Portland bike threads', Detail: '', Queries: [queries[1], queries[3]], Sources: ['yelp.com', 'reddit.com'], Displaces: '', EstGain: 14, Artifact: '' },
    { ID: 2, Key: 'faq', Category: 'content', Title: 'Publish a bike fitting FAQ page', Detail: '', Queries: [queries[1]], Sources: null, Displaces: '', EstGain: 9, Artifact: 'faq_page' },
    { ID: 3, Key: 'llms', Category: 'technical', Title: 'Publish /llms.txt', Detail: '', Queries: null, Sources: null, Displaces: '', EstGain: 4, Artifact: 'llms_txt' },
  ],
  Artifacts: null,
  Claims: null,
  ShareOfVoice: null,
  Rivals: null,
  Signals: { JSONLD: true, LLMsTxt: false, EntityPage: true, AICrawlersAllowed: true, ServerRendered: true, Definition: false, QuestionHeadings: false, CitableBlock: false },
  Detail: { Words: 640, QuestionHeading: '', CitableWords: 0 },
  BlockedAIBots: null,
  Duration: 97e9,
}

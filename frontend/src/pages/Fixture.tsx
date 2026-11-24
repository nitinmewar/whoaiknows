import { Dashboard } from './Overview'
import { FixesPage, SourcesPage } from './RatingPages'
import CompetitorsPage, { RivalPage } from './Competitors'
import PerceptionPage from './Perception'
import RunsPage from './Runs'
import BillingPage from './Billing'
import { QueriesPage } from './Lists'
import { ProfilePage, SettingsPage } from './Account'
import OnboardingPage from './Onboarding'
import { sample } from '../sample'
import { DraftPage } from './Drafts'
import { Route, Routes } from 'react-router-dom'
import type { Change, Draft, Fixes, Me, Rating, SharePoint, TrendPoint } from '../api'
import { usePageTitle } from '../title'

// A fixture Overview, mounted at /app/__fixture in dev only (App.tsx guards
// the route with `import.meta.env.DEV`, which Vite folds to false and shakes
// out of a production build). Spec/26 §8 asks for the four block titles, the
// six fix-card fields and the empty states to be checked in a browser against
// a FIXTURE rating — a real run bills six engines, and the paid rating in the
// dev database is not a test fixture.
//
// `?state=` picks which of §8's cases is rendered:
//   (none)     losses, no fix marked done  → 4.4 absent, 4.3 carries the line
//   done       one fix marked done         → 4.4 present
//   no-losses  every question named        → 4.2's named-everywhere sentence
//   uncited    no answer read the site     → spec/31 §3, open pages and a rival's;
//              domain six days old (spec/33): the chip and the age clause
//   rivals     only rivals' sites were read → spec/31 §3, the third-party way in
//   memory     no answer searched the web  → spec/31 §3, answered from memory
//   read       site read, never named      → spec/31 §3, the fixes change the text
//   incomparable  last two runs asked different questions → spec/43 §3's note

const q = sample.Queries
// The run every fixture state was made on; the uncited site registered its
// domain six days before it (spec/33 §3).
const ranAt = '2026-09-19T09:00:00Z'
const sixDaysBefore = new Date(Date.parse(ranAt) - 6 * 86400000).toISOString().slice(0, 10)

const rating: Rating = {
  ...sample,
  Overall: { ...sample.Overall, Cited: 3, Named: 9, Recommended: 2, Searched: 14, ExternalShare: 0.82 },
  Results: sample.Results.map((x, i) => ({
    ...x,
    Named: x.Mentioned,
    Cited: i % 5 === 0,
    Recommended: x.Position === 1,
    Searched: i % 7 !== 0,
    Missing: i === 3,
    Brands: x.Mentioned ? null : ['River City Bicycles', 'Western Bikeworks'],
    OwnURLs: i % 5 === 0 ? ['https://haldenbikes.com/fitting'] : null,
  })),
  ShareOfVoice: [
    { Brand: 'River City Bicycles', Own: false, ByEngine: {}, Total: 11 },
    { Brand: 'haldenbikes.com', Own: true, ByEngine: {}, Total: 7 },
    { Brand: 'Western Bikeworks', Own: false, ByEngine: {}, Total: 7 },
    { Brand: 'Sellwood Cycle Repair', Own: false, ByEngine: {}, Total: 4 },
    { Brand: 'Bike Gallery', Own: false, ByEngine: {}, Total: 2 },
    { Brand: 'Cat Six Cycles', Own: false, ByEngine: {}, Total: 1 },
  ],
  Rivals: [
    {
      Name: 'River City Bicycles', Tracked: true, Mentions: 11, ByEngine: { chatgpt: 3, gemini: 3, perplexity: 2, aio: 3 },
      ByPrompt: { [q[0]]: 1, [q[1]]: 3, [q[3]]: 4 }, AvgRank: 1.4, Prompts: 3, Takes: [q[3]], Both: [q[0]], HeadWins: 1,
      Sources: [{ Host: 'yelp.com', URL: 'https://yelp.com/biz/river-city', Count: 6 }, { Host: 'rivercitybicycles.com', URL: 'https://rivercitybicycles.com/fitting', Count: 3, Own: true }],
      Quotes: [
        { Engine: 'perplexity', Query: q[3], Text: 'River City Bicycles builds custom gravel frames in-house and is the shop most Portland riders recommend for a first build.' },
        { Engine: 'chatgpt', Query: q[1], Text: 'For a professional fitting, River City Bicycles offers a two-hour session with a published price of $225.' },
      ],
      Credited: 'Same-day fittings and a published price list.',
      Edge: 'Named ahead of you where an engine lists you both.',
      Move: 'Publish a fitting page that states the price and the session length.',
    },
    {
      Name: 'Western Bikeworks', Tracked: true, Mentions: 7, ByEngine: { chatgpt: 2, gemini: 3, aio: 2 },
      ByPrompt: { [q[0]]: 1, [q[1]]: 2, [q[2]]: 1, [q[3]]: 3 }, AvgRank: 2.1, Prompts: 4, Takes: [q[3]], Both: [q[0], q[2]], HeadWins: 0,
      Sources: null, Credited: 'The largest gravel range in Portland.', Edge: '', Move: '',
    },
    {
      Name: 'Sellwood Cycle Repair', Tracked: false, Mentions: 4, ByEngine: { perplexity: 2, aio: 2 },
      ByPrompt: { [q[1]]: 2 }, AvgRank: 2.5, Prompts: 1, Takes: null, Both: null, HeadWins: 0,
      Sources: null, Credited: '', Edge: '', Move: '',
    },
    // Two more so the share chart draws all five rival hues.
    {
      Name: 'Bike Gallery', Tracked: false, Mentions: 2, ByEngine: { gemini: 2 },
      ByPrompt: { [q[2]]: 2 }, AvgRank: 3, Prompts: 1, Takes: null, Both: [q[2]], HeadWins: 0,
      Sources: null, Credited: '', Edge: '', Move: '',
    },
    {
      Name: 'Cat Six Cycles', Tracked: false, Mentions: 1, ByEngine: { chatgpt: 1 },
      ByPrompt: { [q[0]]: 1 }, AvgRank: 3.5, Prompts: 1, Takes: null, Both: null, HeadWins: 0,
      Sources: null, Credited: '', Edge: '', Move: '',
    },
  ],
  // What Go derives from the Results and Rivals above (rating.Races): two
  // prompts lost, two won.
  Races: [
    { Query: q[3], You: 0, Leader: 'River City Bicycles', Them: 4, Engines: 4 },
    { Query: q[1], You: 1, Leader: 'River City Bicycles', Them: 3, Engines: 4 },
    { Query: q[2], You: 4, Leader: 'Bike Gallery', Them: 2, Engines: 4 },
    { Query: q[0], You: 2, Leader: 'River City Bicycles', Them: 1, Engines: 3 },
  ],
  Diagnoses: [
    {
      Query: q[1], Named: 0, Attempted: 4,
      Winners: ['River City Bicycles'], Hosts: ['yelp.com', 'reddit.com'], Pages: ['https://yelp.com/biz/river-city'],
      Why: "River City's fitting page states the price and the session length in its first paragraph; yours has no fitting page.",
    },
    { Query: q[3], Named: 0, Attempted: 4, Winners: ['Western Bikeworks'], Hosts: ['bikeportland.org'], Pages: null, Why: '' },
  ],
  Claims: [
    { Engine: 'gemini', Query: q[2], Claim: 'Halden Bikes closed its Portland store in 2024', Correction: 'The shop has traded on SE Division since 2011.' },
  ],
  Artifacts: [
    { Kind: 'faq_page', Title: 'Bike fitting FAQ, ready to paste', Lang: 'markdown', Content: '## How much does a bike fitting cost?\n\nA full fitting at Halden Bikes is $195 and takes about two hours.\n\n## Do I need an appointment?\n\nYes — fittings are booked one to two weeks out.' },
  ],
  Fixes: [...(sample.Fixes ?? [])].sort((a, b) => (b.Artifact ? 1 : 0) - (a.Artifact ? 1 : 0)).map((f, i) => ({
    ...f,
    Effort: (['S', 'M', 'L'] as const)[i % 3],
    Bucket: f.Category === 'presence' ? 'earn' as const : f.Category === 'technical' ? 'technical' as const : 'create' as const,
    Detail: f.Detail || (f.Key === 'presence'
      ? `Engines read 6 pages that do not name you on ${f.Queries?.length ?? 0} of ${sample.Overall.Attempted} answers. The most read is yelp.com (4 answers). Most-cited pages lists every one with a draft pitch.`
      : 'Engines answered this question four times and cited a review site every time; nothing on your own domain answers it.'),
    Displaces: i === 0 ? 'River City Bicycles' : '',
    Converts: f.Key === 'llms' ? 0 : f.Queries?.length ?? 0,
  })),
}

// Spec/30 §0's run: the engines never opened the site, so on-site content
// converts nothing and only the earn fix changes answers.
const uncited: Rating = {
  ...rating,
  Overall: { ...rating.Overall, Cited: 0 },
  Detail: { ...rating.Detail, Registered: sixDaysBefore },
  Results: rating.Results.map((x) => ({ ...x, Cited: false, OwnURLs: null })),
  Fixes: rating.Fixes!.map((f) => (f.Key === 'presence' ? f : { ...f, Converts: 0 })),
  Sources: [
    ...rating.Sources!,
    { Host: 'rivercitybicycles.com', Count: 4, Own: false, Rival: true, Type: 'competitor', URLs: ['https://rivercitybicycles.com/fitting'], Action: '' },
  ],
}

const rivalsOnly: Rating = {
  ...uncited,
  Detail: rating.Detail, // no registration date: the generic clause and no chip
  Sources: [
    { Host: 'rivercitybicycles.com', Count: 8, Own: false, Rival: true, Type: 'competitor', URLs: ['https://rivercitybicycles.com/fitting'], Action: '' },
    { Host: 'westernbikeworks.com', Count: 5, Own: false, Rival: true, Type: 'other', URLs: ['https://westernbikeworks.com/'], Action: '' },
  ],
}

const memory: Rating = {
  ...uncited,
  Detail: rating.Detail,
  Overall: { ...uncited.Overall, Searched: 0 },
  Results: uncited.Results.map((x) => ({ ...x, Searched: false })),
  Sources: [],
}

const readUnnamed: Rating = {
  ...rating,
  Overall: { ...rating.Overall, Cited: 3, Named: 0 },
  Results: rating.Results.map((x) => ({ ...x, Named: false })),
}

const noLosses: Rating = {
  ...rating,
  Results: rating.Results.map((x) => ({ ...x, Missing: false, Mentioned: true, Named: true })),
}

// `?state=heron`: the sample business the landing page shows (spec/44), so
// its product screenshots can be re-shot from the real screens. Ten questions
// on five assistants; the totals are the ones the landing quotes: score 66,
// named 22 of 50, recommended 14, cited 12, a 23% share behind Ridgevote.
const heronQ = [
  'heronboard vs ridgevote', 'best feedback board tool for a small saas', 'public roadmap tools with a changelog',
  'how to share a public roadmap with customers', 'changelog tool for a small software team', 'feature voting tool for saas',
  'best feature request tracker for startups', 'how do i collect product feedback from users', 'alternatives to ridgevote',
  'customer feedback portal with upvotes',
]
const heronE = ['chatgpt', 'gemini', 'perplexity', 'aio', 'claude']
// Which questions each assistant named Heronboard on: 5, 3, 8, 2 and 4.
const heronHits: Record<string, number[]> = { chatgpt: [0, 1, 3, 4, 7], gemini: [0, 1, 3], perplexity: [0, 1, 2, 3, 4, 6, 7, 8], aio: [0, 7], claude: [0, 1, 3, 4] }
let heronNamed = 0
const heronResults = heronQ.flatMap((Query, i) => heronE.map((Engine) => {
  const hit = heronHits[Engine].includes(i)
  const n = hit ? heronNamed++ : -1
  return {
    Engine, Query, Missing: false, Mentioned: hit, Named: hit, Position: hit ? (n < 14 ? 1 : 2) : 0, Recommended: hit && n < 14,
    Cited: hit && (n % 2 === 0 || n === 1), Searched: true, Sentiment: 'neutral', Accuracy: hit ? 'ok' : '',
    Brands: hit ? (i % 3 === 0 ? ['Ridgevote'] : ['Ferrylog']) : heronE.indexOf(Engine) % 2 ? ['Ridgevote'] : ['Ridgevote', 'Ferrylog'], OwnURLs: hit && n % 2 === 0 ? ['https://heronboard.com/boards'] : null,
  }
}))
const heronBreak = (rs: typeof heronResults) => ({
  ...rating.Overall, Score: 66, Attempted: rs.length, Mentioned: rs.filter((x) => x.Named).length, Named: rs.filter((x) => x.Named).length,
  MentionRate: rs.filter((x) => x.Named).length / rs.length, Recommended: rs.filter((x) => x.Recommended).length,
  Cited: rs.filter((x) => x.Cited).length, Searched: rs.length, Unreliable: false,
})
const heron: Rating = {
  ...rating,
  Domain: 'heronboard.com',
  Profile: { ...rating.Profile, name: 'Heronboard', what: 'Feedback boards, a public roadmap and a changelog for small software teams', category: 'product feedback software', location: '' },
  Headline: 'Heronboard wins comparison and roadmap queries but loses every feature-voting query to Ridgevote, which engines pull from G2 and Reddit.',
  Queries: heronQ,
  Results: heronResults,
  Overall: heronBreak(heronResults),
  PerEngine: heronE.map((Engine) => ({ Engine, ...heronBreak(heronResults.filter((x) => x.Engine === Engine)) })),
  ShareOfVoice: [['Ridgevote', 28], ['heronboard.com', 22], ['Ferrylog', 14], ['Plankboard', 9], ['Votewell', 4], ['Loopnote', 10], ['Upvoty Board', 9]]
    .map(([Brand, Total]) => ({ Brand: Brand as string, Own: Brand === 'heronboard.com', ByEngine: {}, Total: Total as number })),
  Rivals: [], Races: [], Claims: [], Artifacts: [],
  Diagnoses: [{ Query: heronQ[5], Named: 0, Attempted: 5, Winners: ['Ridgevote'], Hosts: ['g2.com', 'reddit.com'], Pages: null, Why: 'Ridgevote has a page for feature voting that states what it does in its first paragraph; your voting feature is only described on the boards page.' }],
  Fixes: rating.Fixes!.map((f, i) => ({
    ...f, Displaces: i === 0 ? 'Ridgevote' : '',
    Title: f.Key === 'presence' ? 'Get onto the G2 and Reddit pages engines read for feature voting' : f.Key === 'faq' ? 'Publish a feature-voting page' : f.Title,
    Queries: f.Key === 'llms' ? null : f.Key === 'presence' ? [heronQ[5], heronQ[6], heronQ[8], heronQ[9]] : [heronQ[5], heronQ[9]],
    Converts: f.Key === 'llms' ? 0 : f.Key === 'presence' ? 14 : 8,
  })),
}

// The most recent Monday 06:00 UTC: when the weekly run last went out.
function lastMonday(): string {
  const d = new Date()
  d.setUTCDate(d.getUTCDate() - ((d.getUTCDay() + 6) % 7))
  d.setUTCHours(6, 0, 0, 0)
  return d.toISOString()
}

const states: Record<string, Rating> = { 'no-losses': noLosses, uncited, rivals: rivalsOnly, memory, read: readUnnamed, heron }
const byState = (state: string | null) => (state && states[state]) || rating

const doneFixes: Fixes = {
  fixes: [{
    key: 'faq',
    marked_at: new Date(Date.now() - 3 * 86400000).toISOString(),
    baseline: { queries: [q[1], q[3]], named: 1, score: 58, mentioned: 1, attempted: 24, at: '' },
    now: { queries: [q[1], q[3]], named: 5, score: 63, mentioned: 5, attempted: 24, at: '' },
    verified_at: new Date(Date.now() - 2 * 86400000).toISOString(),
    verify_note: '',
  }],
  candidates: [],
}

// Five weekly runs ending on the run the dashboard shows, so the Runs page,
// the Overview and the share chart all tell one history.
const trend: TrendPoint[] = [52, 55, 58, 61, rating.Overall.Score].map((score, i, all) => ({
  id: i + 1, kind: 'weekly' as const, at: new Date(Date.parse(ranAt) - (all.length - 1 - i) * 7 * 86400000).toISOString(), score,
  engines: { chatgpt: score + 3, gemini: score - 4 }, models: { chatgpt: 'gpt-5', gemini: i < 3 ? 'gemini-2.5' : 'gemini-3' },
}))

// Share of voice per run for the competitors chart: you and five rivals.
const shareBrands = ['haldenbikes.com', 'River City Bicycles', 'Western Bikeworks', 'Sellwood Cycle Repair', 'Bike Gallery', 'Cat Six Cycles']
// The last two runs as the API compares them, 50 answers each, one brand in
// each state the board shows. The flags are what Go's noise rule says:
// 22 to 11 of 50 is real (a move of 0.22 against two standard errors of
// 0.18), 5 to 7 is not, and Sellwood was not named in the run before.
const shareChange: Record<string, Change> = {
  'haldenbikes.com': { before: 7, now: 7, real: false, new: false },
  'River City Bicycles': { before: 22, now: 11, real: true, new: false },
  'Western Bikeworks': { before: 5, now: 7, real: false, new: false },
  'Sellwood Cycle Repair': { before: 0, now: 4, real: false, new: true },
  'Bike Gallery': { before: 2, now: 2, real: false, new: false },
  'Cat Six Cycles': { before: 1, now: 1, real: false, new: false },
}
const shareTrend: SharePoint[] = [
  // The last two rows are shareChange's counts as a share of all names.
  [15, 60, 13, 4, 5, 3], [17, 61, 12, 3, 4, 3], [18, 60, 13, 0, 6, 3],
  [19, 59, 14, 0, 5, 3], [22, 34, 22, 13, 6, 3],
].map((v, i, all) => ({
  id: i + 1, kind: 'weekly', at: trend[i].at, answers: 50,
  // Zero means not named that run: the brand is absent from the point.
  share: Object.fromEntries(shareBrands.map((b, k) => [b, v[k] as number]).filter(([, x]) => x)),
  mentions: i < all.length - 2 ? {} : Object.fromEntries(Object.entries(shareChange)
    .map(([b, c]) => [b, i === all.length - 1 ? c.now : c.before]).filter(([, x]) => x)),
}))

const account: Me = {
  site: { id: 1, domain: 'haldenbikes.com', slug: 'fixture', country: 'US', language: 'en', onboarded_at: '2026-09-19T09:00:00Z' },
  claimable: null,
  user: {
    email: 'owner@haldenbikes.com', plan_status: 'active', plan: 'company', entitled: true, period_end: '2126-10-12T00:00:00Z',
    cancel_at_period_end: false, has_password: true, admin: false,
  },
}

// `?plan=none|canceled|past_due` swaps the plan state, so every surface the
// entitlement table drives — the banner, the billing page, the four full
// report CTAs — can be seen in each state without touching an account.
//
// `?plan=none` shows this route's locked screen instead of the page, because
// the layout stubs its /api/me and reads the fixture account like everything
// else does. That is the state, not a broken fixture — though the honest look
// at a never-paid account is a real signup against a real server, where the
// 402s are real too. `?plan=canceled` is the one that renders the whole
// dashboard with its paid actions locked.
function fixtureAccount(): Me {
  const plan = new URLSearchParams(location.search).get('plan') as Me['user']['plan_status'] | null
  if (new URLSearchParams(location.search).get('state') === 'heron') {
    return { ...account, site: { ...account.site!, domain: 'heronboard.com' }, user: { ...account.user, email: 'owner@heronboard.com' } }
  }
  if (!plan) return account
  return {
    ...account,
    user: {
      ...account.user,
      plan_status: plan,
      period_end: plan === 'none' ? null : '2026-09-12T00:00:00Z',
      cancel_at_period_end: new URLSearchParams(location.search).has('ending'),
    },
  }
}

// The fixture's answer to one API call, or null to let the real fetch have it.
//
// Exported rather than self-installing: the stub has to be in place BEFORE
// AppLayout asks for /api/me, and AppLayout is the parent route that renders
// while this module is still being fetched. main.tsx installs a DEV-only shim
// that imports this lazily on the first fixture-path call, so the data stays
// out of the production bundle (scripts/no-fixture.mjs asserts that).
//
// An /api call this does not recognise is answered 404, NOT passed through.
// `call` in api.ts sends the whole window to /login on any 401 (api.ts:201),
// so one unstubbed endpoint on a fixture page bounces the fixture to the login
// screen — which is exactly what BotMatrix's /api/site/audit and Earn's
// /api/site/opportunities did on the Fixes page. Answering 404 keeps that
// whole class from recurring the next time a page grows a call, and 404 is
// the "nothing here yet" path these callers already handle.
export function fixtureAnswer(url: string): Response | Promise<Response> | null {
  const state = new URLSearchParams(location.search).get('state')
  if (url.includes('/api/me')) return Response.json(fixtureAccount())
  // `?state=loading`: the account answers and nothing else ever does, so
  // every screen holds on its skeleton.
  if (state === 'loading') return new Promise<Response>(() => {})
  const cur = byState(state)
  if (url.includes('/api/site/trend')) return Response.json({ runs: trend.map((t, i) => ({ ...t, score: cur.Overall.Score - [13, 10, 7, 4, 0][i], ...(state === 'heron' && { models: undefined }) })) })
  if (url.includes('/api/site/latest')) {
    // A bare signup has never been rated: the dashboard reads have nothing,
    // which is the state spec/26 §3's last paragraph is written for.
    if (state === 'bare') return Response.json({ error: 'no run yet' }, { status: 404 })
    return Response.json({
      slug: 'fixture', domain: rating.Domain, status: 'done', kind: 'weekly', id: trend.length,
      created_at: ranAt, rating: byState(state),
    })
  }
  if (url.includes('/api/site/fixes')) {
    return Response.json(state === 'done' ? doneFixes : { fixes: [], candidates: [] })
  }
  if (url.includes('/api/site/audit')) return Response.json({ bot_audit: null, bot_audit_at: null })
  if (url.includes('/api/site/queries')) {
    if (state === 'bare') return Response.json({ queries: [], retired: [] })
    return Response.json({
      queries: rating.Queries.map((text, i) => ({ id: i + 1, text, source: i ? 'auto' : 'user' })),
      retired: [],
    })
  }
  if (url.includes('/api/site/competitors')) {
    return Response.json({ competitors: state === 'bare' ? [] : ['River City Bicycles', 'Western Bikeworks'] })
  }
  if (url.includes('/api/site/share')) {
    // `?state=incomparable`: the last two runs asked different questions.
    return state === 'incomparable'
      ? Response.json({ runs: shareTrend, entered: [], change: null, comparable: false })
      : Response.json({ runs: shareTrend, entered: ['Sellwood Cycle Repair'], change: shareChange, comparable: true })
  }
  // The run before the latest, for the Overview's "since last run": the same
  // rating with two answers that had not named the shop yet.
  if (/\/api\/site\/runs\/\d+\/full/.test(url)) {
    let flipped = 0
    const Results = cur.Results.map((x) => (x.Named ?? x.Mentioned) && !x.Recommended && flipped++ < 2 ? { ...x, Named: false, Mentioned: false, Cited: false, Position: 0 } : x)
    return Response.json({ slug: 'fixture-prev', domain: cur.Domain, status: 'done', id: trend.length - 1,
      rating: { ...cur, Results, Overall: { ...cur.Overall, Recommended: undefined, Cited: undefined } } })
  }
  if (url.includes('/api/site/runs')) {
    // `?state=blocked`: the last run was under 24 hours ago (spec/35 §1).
    const next = state === 'blocked' ? { next_run_at: new Date(Date.now() + 5 * 3600e3).toISOString() } : {}
    return Response.json({
      ...next,
      runs: trend.map((t) => ({
        id: t.id, kind: t.kind, status: 'done', created_at: t.at, finished_at: t.at,
        score: t.score, cost_usd: 0.42, error: '',
      })),
    })
  }
  if (url.includes('/api/site/opportunities')) {
    return Response.json({ opportunities: [{
      URL: 'https://www.yelp.com/search?find_desc=bike+fitting&find_loc=Portland', Host: 'yelp.com', Kind: 'review',
      Answers: 6, Queries: [q[1], q[3]], Competitors: ['River City Bicycles'], Engines: ['chatgpt', 'perplexity'],
    }, {
      URL: 'https://pdxcyclist.example/top-bike-fitters-portland', Host: 'pdxcyclist.example', Kind: 'listicle',
      Answers: 5, Queries: [q[1]], Competitors: ['River City Bicycles'], Engines: ['gemini'],
      Advertise: 'https://pdxcyclist.example/advertise',
    }, {
      URL: 'https://www.bikeportland.org/2026/04/02/best-bike-shops-in-portland', Host: 'bikeportland.org', Kind: 'listicle',
      Answers: 5, WithUs: 2, Queries: [q[0], q[1]], Competitors: ['Western Bikeworks'], Engines: ['chatgpt', 'gemini'],
    }, {
      URL: 'https://en.wikipedia.org/wiki/Bicycle_fitting', Host: 'en.wikipedia.org', Kind: 'reference',
      Answers: 4, Queries: [q[1]], Competitors: [], Engines: ['gemini'],
    }, {
      URL: 'https://www.reddit.com/r/portland/comments/abc/bike_fit/', Host: 'reddit.com', Kind: 'community',
      Answers: 3, Queries: [q[3]], Competitors: ['River City Bicycles'], Engines: ['perplexity'], Status: 'contacted',
    }, {
      URL: 'https://riverbikes.example/', Host: 'riverbikes.example', Kind: 'homepage',
      Answers: 2, Queries: [q[0]], Competitors: ['River City Bicycles'], Engines: ['chatgpt'],
    }] })
  }
  if (url.includes('/api/site/drafts/')) return Response.json({ draft: outreachDraft })
  if (url.includes('/api/')) {
    return Response.json({ error: 'not in the fixture' }, { status: 404 })
  }
  return null
}

// One route, `?page=` choosing the screen: a nested dev route is a second
// thing to keep in step with the real router for no gain.
//
// Every page here renders off the rating the stub already serves, so adding
// one costs a line. That matters because the base layer and PageHead are
// shared by all twelve routes, and a page nobody has rendered is a page
// nobody has checked.
const pages: Record<string, () => React.JSX.Element> = {
  fixes: FixesPage,
  sources: SourcesPage,
  competitors: CompetitorsPage,
  perception: PerceptionPage,
  queries: QueriesPage,
  onboarding: OnboardingPage,
  runs: RunsPage,
  billing: BillingPage,
  profile: ProfilePage,
  settings: SettingsPage,
  // DraftPage reads its id from the route, so it gets one of its own.
  draft: () => <Routes location="/app/__fixture/1"><Route path=":id" element={<DraftPage />} /></Routes>,
  // `&name=` picks the rival; one not on the board shows the not-named state.
  rival: () => (
    <Routes location={`/app/__fixture/${encodeURIComponent(new URLSearchParams(location.search).get('name') ?? 'River City Bicycles')}`}>
      <Route path=":name" element={<RivalPage />} />
    </Routes>
  ),
}

const outreachDraft: Draft = {
  id: 1, kind: 'outreach', target: 'https://www.bikeradar.com/advice/best-bike-fitting-portland', fix_key: '',
  created_at: '2026-09-19T09:00:00Z', cost_usd: 0.02, error: null,
  body: {
    body: 'Hi, I read your roundup of bike fitting in Portland. It answers where to get a professional fit, and Halden Bikes does exactly that with a two-hour session on a motion-capture rig. The list has no shop that fits riders on their own bike today. Would you consider adding us?',
    notes: ['removed: a number the facts do not state'],
    row: {
      best_for: 'Riders in Portland who want a professional fit on their own bike.',
      wins: 'Where to get a bike fitting in Portland: a two-hour session on a motion-capture rig.',
      falls_short: 'No weekend appointments and no mobile fitting service.',
    },
  },
}

export default function FixturePage() {
  // Set here rather than in title.ts's path map: naming this route there put
  // "__fixture" in the production bundle and no-fixture.mjs failed the build.
  // This module never reaches one.
  usePageTitle('Fixture')
  const q = new URLSearchParams(location.search)
  const state = q.get('state')
  const Page = pages[q.get('page') ?? '']
  if (Page) return <Page />
  return (
    <Dashboard
      r={byState(state)}
      full="/r/fixture/full"
      weekly={state !== 'first'}
      // The sample business ran this week, so its screenshot never shows a stale date.
      ranAt={state === 'heron' ? lastMonday() : ranAt}
    />
  )
}

export type Breakdown = {
  Score: number; MentionRate: number; Position: number; Accuracy: number; Signals: number
  Attempted: number; Mentioned: number; Unreliable: boolean
  // Beside the score, not inside it: answers that cited our own domain.
  // Missing on ratings stored before spec 15.
  Cited?: number; CitationRate?: number
  // The share of everything the engines cited that is not ours: the size of
  // the opportunity list. Missing on ratings stored before spec 22.
  ExternalShare?: number
  // Named counts answers whose text names us; Recommended the ones that name
  // us first. Missing on ratings stored before spec 21.
  Named?: number; Recommended?: number; RecommendedRate?: number
  // Answers that read the web; the rest came from the model's memory.
  Searched?: number
}
export type Claim = { claim: string; correction: string }
export type Result = {
  Engine: string; Query: string; Missing: boolean; Mentioned: boolean; Position: number
  // Mentioned is Named or Cited. Both absent on ratings stored before spec 15.
  Named?: boolean; Cited?: boolean; Searched?: boolean
  Recommended?: boolean // named first; missing before spec 21
  Sentiment: string; Accuracy: string; Brands: string[] | null; Claims?: Claim[] | null
  OwnURLs?: string[] | null // our host's cited URLs, at most three; missing before spec 23
}
export type EngineScore = { Engine: string } & Breakdown
export type Answer = { engine: string; query: string; text: string; cited_urls: string[] | null; ran_at: string; cost_usd: number; err?: string }
export type Fix = {
  ID: number; Key: string; Category: string; Title: string
  // Detail is the fix in the model's words and Artifact the artifact that
  // implements it: both are empty on the public rating, where the move is
  // shown locked (rating.Public, spec/26 §2.5).
  Detail: string
  Queries: string[] | null; Sources: string[] | null; Displaces: string; EstGain: number; Artifact: string
  Effort?: 'S' | 'M' | 'L' // missing on ratings stored before spec 21
  Bucket?: Bucket // missing on ratings stored before spec 22
  Converts?: number // answers the fix flips; 0 is hygiene; missing on ratings stored before spec 30
}
export type Diagnosis = { Query: string; Named: number; Attempted: number; Winners: string[] | null; Hosts: string[] | null; Pages?: string[] | null; Why: string }
// A cited page a tracked run read (spec 16): what an engine saw there,
// measured in Go, and the writer model's read of why it wins. Copy fields
// are empty when the page could not be read or the call failed.
export type PageNote = {
  URL: string; Host: string; Type: string; Count: number; Queries: string[] | null; Engines: string[] | null
  ReadAt: string; Fetched: boolean; Reason: string
  Title: string; Words: number; Tables: number; Year: string; Priced: boolean; Questions: number
  Brands: string[] | null; NamesUs: boolean; OurPlace: number
  Move: '' | 'beat' | 'join' | 'pitch' | 'listing'; What: string; Why: string; Do: string
}
export type Artifact = { Kind: string; Title: string; Lang: 'json' | 'markdown' | 'text'; Content: string }
export type ClaimRow = { Engine: string; Query: string; Claim: string; Correction: string }
export type SOVRow = { Brand: string; Own: boolean; ByEngine: Record<string, number>; Total: number }
export type Signals = {
  JSONLD: boolean; LLMsTxt: boolean; EntityPage: boolean; AICrawlersAllowed: boolean
  ServerRendered: boolean; Definition: boolean; QuestionHeadings: boolean; CitableBlock: boolean
}
export type SignalDetail = { Words: number; QuestionHeading: string; CitableWords: number; Registered?: string } // Registered: YYYY-MM-DD, runs after spec 33
// A rival on the competitor board: what the engines did with them, and the
// writer model's read of why. Go field names, no json tags on rating.Rating.
export type RivalSource = { Host: string; URL: string; Count: number; Own?: boolean }
export type Rival = {
  Name: string; Tracked: boolean; Mentions: number
  ByEngine: Record<string, number>; ByPrompt: Record<string, number>
  AvgRank: number; Prompts: number; Takes: string[] | null; Both: string[] | null; HeadWins: number
  Sources: RivalSource[] | null
  Credited: string; Edge: string; Move: string
  Quotes?: Quote[] // derived when served; engine text, shown as plain text only
}

export type Quote = { Engine: string; Query: string; Text: string }

// One prompt, us against the rival most engines named there (spec/43 1).
export type Race = { Query: string; You: number; Leader: string; Them: number; Engines: number }

// Wins, Absent and Engines arrived with spec/32; stored ratings lack them.
export type Competitor = {
  Name: string; Mentions: number
  Wins?: string[] | null; Absent?: string[] | null; Engines?: string[] | null
}

// Rival: a rival's own site (spec/31 §1). Missing on ratings stored before it.
export type Source = { Host: string; Count: number; Own: boolean; Type: string; URLs: string[] | null; Action: string; Rival?: boolean }

// An external page the engines cite on your questions, ranked (spec/41 2).
// Go field names, no json tags on rating.Opportunity; WithUs is omitted when
// 0 and on old ratings. The status fields are promoted from db.Opportunity and
// are absent on the public rating, which shows no controls.
export type OppKind = 'community' | 'video' | 'review' | 'listicle' | 'homepage' | 'reference' | 'other'
export type OppStatus = 'new' | 'contacted' | 'won' | 'skip'
export type Opportunity = {
  URL: string; Host: string; Kind: OppKind
  Answers: number; WithUs?: number; Advertise?: string; Queries: string[] | null; Competitors: string[] | null; Engines: string[] | null
  Status?: OppStatus; WonRunID?: number | null; UpdatedAt?: string
}

// Engine answers are untrusted, so a cited link is only ever rendered when it
// is a well-formed http(s) URL.
export function safeURL(raw: string): string | null {
  try {
    const u = new URL(raw)
    return u.protocol === 'https:' || u.protocol === 'http:' ? u.href : null
  } catch {
    return null
  }
}
export const pagePath = (raw: string) => {
  const u = safeURL(raw)
  if (!u) return raw
  const { pathname, search } = new URL(u)
  return pathname === '/' && !search ? 'home page' : (pathname + search).slice(0, 60)
}
// The host as Go writes it (rating.Host): lowercased, without the www.
export const pageHost = (raw: string) => {
  const u = safeURL(raw)
  return u ? new URL(u).hostname.replace(/^www\./, '') : raw
}

// What each AI crawler got when we visited the site as it (spec/22 §5).
// crawl.BotAudit in Go, lowercase json tags.
export type BotResult = { bot: string; url: string; allowed: boolean; status: number; bytes: number; ms: number; err?: string }
export type BotFinding = { key: string; evidence: string[]; artifact?: string }
export type BotAudit = {
  at: string
  urls: string[]
  sitemap?: string
  results: BotResult[] // one row per URL per bot, plus one as 'control': our own crawler
  findings: BotFinding[]
  requests: number
}

// rating.Scout in Go: no json tags, so Go field names. A fresh question the
// run asked beside the tracked list; nothing here touches the score.
export type Scout = {
  Query: string
  Named: number // engines that named you
  Brands: string[] | null // rivals named, most engines first
  Rivals: number // engines whose answer named a rival
  Engines: number // engines that answered
  Searched: number
}

export type Rating = {
  Domain: string
  // Go json tags are lowercase here. The buyer fields (spec 24) are absent
  // on ratings stored before it.
  Profile: {
    name: string; what: string; audience?: string; category: string; location: string; competitors: string[] | null
    offer?: string; buyer?: string; moment?: string; core?: string[] | null; peripheral?: string[] | null
    buyer_stated?: 'stated' | 'inferred'
    country?: string; language?: string // the market measured; empty or absent is unlocated
  }
  Queries: string[]
  Results: Result[]
  Overall: Breakdown
  PerEngine: EngineScore[]
  Competitors: Competitor[] | null
  Sources: Source[] | null
  Opportunities?: Opportunity[] | null // runs made after spec 22
  Headline: string
  Diagnoses: Diagnosis[] | null
  Fixes: Fix[] | null
  Artifacts: Artifact[] | null // full report only; stripped from /api/r/{slug}
  Claims: ClaimRow[] | null
  ShareOfVoice: SOVRow[] | null
  Rivals: Rival[] | null
  Races?: Race[] // derived when served, so absent only on the public page
  Pages?: PageNote[] | null // tracked runs made after spec 16
  Scouts?: Scout[] | null // weekly runs made after spec 25
  BotAudit?: BotAudit | null // claimed sites only; never on a free rating
  // Engine to the model slug that answered, so the coverage line can name
  // them. Go field name, no json tags on rating.Rating.
  Models?: Record<string, string> | null
  Signals: Signals
  Detail: SignalDetail
  BlockedAIBots: string[] | null
  Duration: number // nanoseconds
  Answers?: Answer[] | null // full report only
  CostUSD?: number
}
// What a pending run has learned so far (rating.Progress in Go, lowercase
// tags). Every field is real; nothing here is answer text.
export type Cell = { engine: string; query: string; mentioned: boolean; missing: boolean }
export type Progress = {
  stage: 'crawl' | 'profile' | 'queries' | 'engines' | 'judge' | 'pages' | 'analyze' | 'retry'
  attempt?: number
  pages?: number
  signals?: Signals
  name?: string
  what?: string
  queries?: string[]
  engines?: string[]
  answers?: Cell[]
}
// The one question the free result page shows in full (spec/26 §2.4), cut in
// Go from the answers before they are stripped. Go field names, no json tags
// on rating.Lost. The excerpt is an engine's own text: untrusted, rendered as
// text and never as markup.
export type Lost = { Query: string; Engine: string; Winner: string; Excerpt: string; Page: string }

export type RatingRow = {
  slug: string; domain: string; status: 'unconfirmed' | 'pending' | 'done' | 'failed'; created_at?: string; rating?: Rating; progress?: Progress
  // Absent when the run lost no question, or was stored without its answers.
  lost?: Lost | null
  // How many pages to earn a mention on the run found; the public page shows
  // the first three of them.
  opportunities_total?: number
}

export class ApiError extends Error {
  status: number
  field?: string
  constructor(status: number, message: string, field?: string) {
    super(message)
    this.status = status
    this.field = field
  }
}

function csrf(): string {
  return document.cookie.match(/(?:^|; )csrf=([a-f0-9]{32})/)?.[1] ?? ''
}

// Paths that handle their own 401: the auth endpoints, the boot check, and the
// public rating pages. Everything else means the session died mid-session, so
// the browser goes to the sign-in page rather than showing a broken screen.
const handlesOwn401 = (path: string) =>
  path.startsWith('/api/auth/') || path === '/api/me' || path.startsWith('/api/r/')

async function call<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, { ...init, headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrf(), ...init?.headers } })
  const body = await res.json().catch(() => ({}))
  if (res.status === 401 && !handlesOwn401(path)) {
    location.assign(`/login?next=${encodeURIComponent(location.pathname + location.search)}`)
  }
  if (!res.ok) throw new ApiError(res.status, body.error ?? 'Something went wrong', body.field)
  return body as T
}

const post = <T,>(path: string, body?: unknown) =>
  call<T>(path, { method: 'POST', body: JSON.stringify(body ?? {}) })

// country and language are sent only when the visitor picked them; the
// worker infers the market from the site otherwise.
// confirm: a link went to the address and the rating starts when it is
// opened (spec/38); existing and shared come back only when it did not.
export const createRating = (domain: string, email: string, country = '', language = '') =>
  post<{ slug: string; existing?: boolean; shared?: boolean; confirm?: boolean }>('/api/rate', {
    domain, email, ...(country ? { country, language } : null),
    referrer: typeof document !== 'undefined' ? document.referrer : '',
  })

export const confirmRating = (token: string) => post<{ slug: string }>('/api/rate/confirm', { token })

export type Me = {
  // slug is the free rating the site was claimed from; empty for a bare site.
  // onboarded_at is when the customer approved their questions (spec/21 §5):
  // null means the four steps are still ahead of them, and it is what sends a
  // paid account to onboarding instead of to the dashboard.
  site: { id: number; domain: string; slug: string; country: string; language: string; onboarded_at: string | null } | null
  // A free rating for this address no account has claimed: finished, or still
  // running so the app can show it live.
  claimable: { slug: string; domain: string; status: 'pending' | 'done' } | null
  user: {
    email: string
    plan_status: 'none' | 'active' | 'past_due' | 'canceled'
    // Which tier, as opposed to what state it is in: a billing.Plans key.
    // Its price, name and caps come from PLANS in plan.ts.
    plan: string
    period_end: string | null
    cancel_at_period_end: boolean
    // The server's own answer to "may this account use the plan", from
    // db.User.Entitled. plan_status alone no longer decides it — period_end
    // does too — so this is read, never re-derived.
    entitled: boolean
    has_password: boolean
    admin: boolean // on GEO_ADMIN_EMAILS; shows the Admin page
  }
}

export const me = () => call<Me>('/api/me')

// The tracked lists. A PUT sends the whole list and gets the stored list back.
// The caps are the account's plan's — `limitsFor(me.user)` in plan.ts —
// and no longer two constants here that "mirrored" two Go constants with
// nothing checking that they still did.
export type Query = { id: number; text: string; source: 'auto' | 'user' }
const put = <T,>(path: string, body: unknown) => call<T>(path, { method: 'PUT', body: JSON.stringify(body) })
// A retired query is one the runs stopped asking, with the reason. Sending
// its text back in the list restores it.
export type RetiredQuery = { id: number; text: string; reason: string; retired_at: string }
export type QueryLists = { queries: Query[]; retired: RetiredQuery[] }
export const getQueries = () => call<QueryLists>('/api/site/queries')
export const setQueries = (queries: string[]) => put<QueryLists>('/api/site/queries', { queries })
export const getCompetitors = () => call<{ competitors: string[] }>('/api/site/competitors')

// Every run the site has had, newest first. The free rating it was claimed
// from is one of them and carries its public slug.
// free: the public rating. first: the run onboarding starts, or the one the
// plan turning active starts on an already-onboarded site. weekly: the Monday
// scheduler. manual: started from the dashboard.
export type RunKind = 'free' | 'first' | 'weekly' | 'manual'

export type Run = {
  id: number
  kind: RunKind
  slug?: string
  status: 'pending' | 'done' | 'failed'
  created_at: string
  finished_at: string | null
  score: number | null
  error?: string
  // What a pending run has learned so far, the same feed a free rating has.
  // Absent once the run finishes: then the report is what there is to show.
  progress?: Progress
}
// next_run_at is when the next run may start (the last one plus 24 hours),
// absent when one may start now.
export const getRuns = () => call<{ runs: Run[]; next_run_at?: string }>('/api/site/runs')
// One run, polled by the page "Run it now" lands on while it is running.
export const getRun = (id: number) => call<{ run: Run; domain: string }>(`/api/site/runs/${id}`)
// Step 4 of onboarding: the questions are approved and the first run starts
// on them. A second call starts nothing and hands back the run already going.
export const finishOnboarding = () => post<{ onboarded: boolean; run: Run | null }>('/api/site/onboarding/done')
export const startRun = () => post<{ run: Run }>('/api/site/runs')

// Share of voice per brand per run, oldest first, as percentages so runs with
// different numbers of prompts compare. `entered` is the brands that appear in
// the newest run and did not in the one before it.
export type SharePoint = { id: number; kind: RunKind; at: string; share: Record<string, number>; answers: number; mentions: Record<string, number> }
// One brand's move since the run before, judged by the noise rule (spec/43 3).
export type Change = { before: number; now: number; real: boolean; new: boolean }
export type ShareTrend = { runs: SharePoint[]; entered: string[]; change: Record<string, Change> | null; comparable: boolean }
export const getShareTrend = () => call<ShareTrend>('/api/site/share')

// One point per finished run, oldest first, the free rating included.
// `models` is engine to model slug; absent on ratings stored before it was
// recorded. Where it differs from the point before, the line broke.
export type TrendPoint = {
  id: number; kind: RunKind; at: string; score: number
  engines: Record<string, number>; models?: Record<string, string>
}
export const getTrend = () => call<{ runs: TrendPoint[] }>('/api/site/trend')

// Both return a Polar-hosted page to send the browser to. The plan itself
// only changes when Polar's webhook says so.
// The tier is required and the server refuses a checkout without one: one
// product id used to be posted whatever the customer picked, so the landing's
// "Start at $79" opened a $129 checkout.
export const billingCheckout = (plan: string) =>
  post<{ url: string }>('/api/billing/checkout', { plan })
export const billingPortal = () => post<{ url: string }>('/api/billing/portal')
export const setCompetitors = (competitors: string[]) => put<{ competitors: string[] }>('/api/site/competitors', { competitors })
export const createSite = (body: { slug: string } | { domain: string }) =>
  post<{ site: Me['site'] }>('/api/site', body)
export const signup = (email: string, password: string) => post('/api/auth/signup', { email, password })
export const login = (email: string, password: string) => post('/api/auth/login', { email, password })
export const magic = (email: string, next: string) => post('/api/auth/magic', { email, next })
export const magicVerify = (token: string) => post<{ next: string }>('/api/auth/magic/verify', { token })
export const logout = () => post('/api/auth/logout')
export const setPassword = (password: string) => post('/api/auth/password', { password })

// What the dashboard renders: the newest finished tracked run, or the free
// rating the site was claimed from when there is none yet.
export type Latest = RatingRow & { kind: RunKind; id?: number }

// A fix the customer marked done: how its prompts stood then, and now. The
// baseline is measured on the server, so the proof is not the browser's word.
export type FixState = { queries?: string[]; named: number; score: number; mentioned: number; attempted: number; at: string }
export type FixDone = {
  key: string; marked_at: string; baseline: FixState; now?: FixState
  // The fix's own title, frozen when it was marked done. A done fix has left
  // the run's fix list, so this is the only place left to read it from.
  // Empty on rows marked before the server started sending it.
  title?: string
  // Verification by re-crawl (spec 21): the first date the change was seen
  // live, else what is still missing; both absent until the worker has looked.
  verified_at?: string | null; verify_note?: string
}
// candidates are the fixes the drafts created (spec/22 §3), beside the ones
// the run found; they leave the list when the customer marks them done.
export type Fixes = { fixes: FixDone[]; candidates: Fix[] }
export const getFixesDone = () => call<Fixes>('/api/site/fixes')
export const markFixDone = (key: string) => post<Fixes>('/api/site/fixes/done', { key })
export const unmarkFix = (key: string) =>
  call<Fixes>(`/api/site/fixes/done/${encodeURIComponent(key)}`, { method: 'DELETE' })

// The last visit we made as each AI crawler, and a request for another one.
// Once a day per site; a second ask inside the day is a 429.
export const getAudit = () => call<{ bot_audit: BotAudit | null; bot_audit_at: string | null }>('/api/site/audit')
export const runAudit = () => post<{ queued: boolean }>('/api/site/audit')

// A draft is copy written for one of the customer's own pages (spec/22 §3).
// These keys are lowercase: the handler builds the row, it is not a Go struct.
// body is absent until the job finishes, and stays absent when it failed.
export type RewriteBody = {
  passages: { question: string; heading: string; text: string }[] | null
  faq: { q: string; a: string }[] | null
  comparison: { columns: string[] | null; rows: string[][] | null }
  notes: string[] | null
  // The page as the writer was shown it, stored with the draft so the app
  // shows what the model read and not a fresh fetch.
  page_text: string
}
// kind says which body the draft carries: a rewrite holds blocks for one of
// the customer's own pages, an outreach draft one message for a page they do
// not own, so the two are one union the app narrows on kind.
type DraftOf<K, B> = {
  id: number; kind: K; target: string; fix_key: string
  created_at: string; cost_usd: number; error: string | null; body?: B
  // Built in Go from the stored FAQ, on the single draft only and absent
  // when the draft has no FAQ.
  faq_jsonld?: string
}
export type Draft = DraftOf<'rewrite', RewriteBody> | DraftOf<'outreach', OutreachBody>
export const requestRewrite = (url: string, fix_key = '') =>
  post<{ id: number }>('/api/site/rewrite', { url, fix_key })
export const getDrafts = () => call<{ drafts: Draft[] }>('/api/site/drafts')
export const getDraft = (id: number) => call<{ draft: Draft }>(`/api/site/drafts/${id}`)

// The merged list: what this run counted plus the status that survives runs.
// A PUT sends the whole answer back, so the list is never patched in place.
type OppList = { opportunities: Opportunity[] }
export const getOpportunities = () => call<OppList>('/api/site/opportunities')
export const setOpportunityStatus = (url: string, status: 'new' | 'contacted' | 'skip') =>
  put<OppList>('/api/site/opportunities', { url, status })
// Asks for a draft of the approach to one page; the draft opens at /app/drafts/{id}.
export const requestOutreach = (url: string) => post<{ id: number }>('/api/site/outreach', { url })

// An outreach draft is one message for one external page the engines already
// cite (spec/22 §4.3): body is the message, notes what could not be written
// into it. A review site's checklist is on the draft as soon as it is made.
// row is a listicle's table row (spec/32 §2), absent when dropped or not asked.
export type OutreachRow = { best_for: string; wins: string; falls_short: string }
export type OutreachBody = { body: string; notes: string[] | null; row?: OutreachRow | null }
export const getLatest = () => call<Latest>('/api/site/latest')
export const getRunReport = (id: number) => call<RatingRow & { id: number }>(`/api/site/runs/${id}/full`)

// The full report of whatever the dashboard is showing: a tracked run lives
// in the app, the free rating on its public page.
export const fullHref = (row: { kind: RunKind; id?: number; slug?: string }) =>
  row.kind === 'free' ? `/r/${row.slug}/full` : `/app/runs/${row.id}/report`

// CSV downloads are plain links, not fetches: the session cookie authenticates
// them and the browser saves the file.
// The market tracked runs ask in. Empty country means US English, which is
// what the free rating always uses.
export const setMarket = (country: string, language: string) =>
  call<{ site: Me['site'] }>('/api/site/market', { method: 'PUT', body: JSON.stringify({ country, language }) })

export const resultsCSVHref = (runID: number) => `/api/site/runs/${runID}/results.csv`
export const historyCSVHref = '/api/site/history.csv'

export const getRating = (slug: string) => call<RatingRow>(`/api/r/${encodeURIComponent(slug)}`)
export const getFullRating = (slug: string) => call<RatingRow>(`/api/r/${encodeURIComponent(slug)}/full`)

// The engines, and how each one is named to a reader. It mirrors
// `engine.Names` in Go, which is the authority — the runs are asked from its
// copy. TestTheEngineListMatchesTheApp in internal/engine reads this file and
// fails if the two disagree, so an engine the app draws that no run asks, or
// one asked that the app cannot name, is a red suite. Keep the shape of this
// literal: that test matches it literally.
export const engineLabel: Record<string, string> = {
  chatgpt: 'ChatGPT', gemini: 'Gemini', perplexity: 'Perplexity', aio: 'Google AI Overviews', claude: 'Claude',
}
export const engineShort: Record<string, string> = { ...engineLabel, aio: 'AI Overviews' }

// "All five", for the pricing ladders on the landing and the Billing page.
// Both used to type the word, and both typed "six" while five were asked.
// Counted, not written: scripts/engines.mjs polices the sentences where a
// computed word would read badly, and this covers the places where it does
// not. Words rather than digits because the pages are set in prose.
const COUNT = ['no', 'one', 'two', 'three', 'four', 'five', 'six', 'seven', 'eight', 'nine', 'ten']
export const allEngines = `All ${COUNT[Object.keys(engineLabel).length] ?? Object.keys(engineLabel).length}`

// The four things a customer can do about a fix, cheapest to own first
// (spec/22 §2). Go sets Fix.Bucket; the app only groups and names them.
export type Bucket = 'technical' | 'refresh' | 'create' | 'earn'
export const buckets: Bucket[] = ['technical', 'refresh', 'create', 'earn']
export const bucketLabel: Record<Bucket, string> = {
  technical: 'Fix something technical', refresh: 'Refresh a page', create: 'Create a page', earn: 'Earn a mention',
}

export const kindLabel: Record<string, string> = {
  community: 'Community', video: 'Video', review: 'Review site', listicle: 'Listicle',
  homepage: 'Homepage', reference: 'Reference', other: 'Other',
}

// Nobody adds a vendor to a homepage or a spec, so those rows offer no
// outreach and stay out of "Missing from you" (spec/41 2, 4).
export const actionable = (o: Opportunity) => o.Kind !== 'homepage' && o.Kind !== 'reference'
export const missingFromYou = (o: Opportunity) => !o.WithUs && actionable(o)

// The count is the reason a page is on the list, so it is the only thing the
// row says about why (spec/22 4.1); nothing here is estimated.
export const citedIn = (answers: number, queries?: number) =>
  `cited in ${answers} ${answers === 1 ? 'answer' : 'answers'}` +
  (queries ? ` across ${queries} ${queries === 1 ? 'question' : 'questions'}` : '')

// Overall.ExternalShare counted in Go; the page only rounds it. A run that
// cited nothing has no share to state, and says nothing.
export const externalShareLine = (share: number | undefined, anyCitations: boolean) =>
  share == null || !anyCitations ? null
    : `${Math.round(share * 100)}% of the pages engines cite on your questions are not yours.`

// A site that never says who it is for leaves us inferring its buyer, and
// the report says so (spec/24 3). Ratings stored before it carry no verdict
// and say nothing.
export const buyerLine = (p: Rating['Profile'] | undefined) =>
  p?.buyer_stated === 'inferred' && p.buyer
    ? `Your site never says who this is for. We read it as ${p.buyer}. Engines are guessing the same way.`
    : null

// What the customer may do next about a page. "won" offers nothing: Go counts
// it from the runs and a click can never claim it (spec/22 4.2).
export const oppActions = (status: OppStatus | undefined): { label: string; to: 'new' | 'contacted' | 'skip' }[] => {
  switch (status) {
    case 'won': return []
    case 'skip': return [{ label: 'Un-skip', to: 'new' }]
    case 'contacted': return [{ label: 'Skip', to: 'skip' }]
    default: return [{ label: 'Mark contacted', to: 'contacted' }, { label: 'Skip', to: 'skip' }]
  }
}
export const oppStatusLabel: Record<string, string> = { contacted: 'Contacted', skip: 'Skipped', won: 'Now cites you' }

export const categoryLabel: Record<string, string> = {
  technical: 'Technical signal', entity: 'Entity clarity', content: 'Missing content', presence: 'Third-party presence', accuracy: 'Accuracy',
}
export const sourceTypeLabel: Record<string, string> = {
  review_site: 'Review site', forum: 'Forum', listicle: 'Listicle', competitor: 'Competitor', docs: 'Docs', news: 'News', directory: 'Directory', other: 'Other',
}

// The eight AI-readability checks, heaviest first, with the evidence behind
// each one. Weights mirror score.SignalWeights in Go (see spec/03-signals.md).
export function signalRows(r: Rating) {
  const s = r.Signals
  const d = r.Detail ?? { Words: 0, QuestionHeading: '', CitableWords: 0 }
  return [
    {
      key: 'crawlers', ok: s.AICrawlersAllowed, weight: 3, label: 'AI crawlers allowed',
      note: r.BlockedAIBots?.length
        ? `robots.txt blocks ${r.BlockedAIBots.join(', ')}, so those engines cannot read the site at all`
        : 'GPTBot, OAI-SearchBot, PerplexityBot, Google-Extended and ClaudeBot can all read the site',
    },
    {
      key: 'rendered', ok: s.ServerRendered, weight: 3, label: 'Readable without JavaScript',
      note: s.ServerRendered
        ? `${d.Words} words of your homepage are in the HTML itself`
        : `Only ${d.Words} words are in the HTML. AI crawlers do not run JavaScript, so the rest is invisible to them`,
    },
    {
      key: 'definition', ok: s.Definition, weight: 2, label: 'Definition sentence up front',
      note: s.Definition
        ? 'Your homepage states what the business is in its opening sentences'
        : `No "${r.Profile?.name || r.Domain} is ..." sentence in the first 60 words, so engines have nothing plain to quote`,
    },
    { key: 'entity', ok: s.EntityPage, weight: 2, label: 'Entity page', note: 'An about or company page engines can cite for who you are' },
    { key: 'jsonld', ok: s.JSONLD, weight: 2, label: 'Organization JSON-LD', note: 'Structured data on the homepage naming the business, what it does and where' },
    {
      key: 'headings', ok: s.QuestionHeadings, weight: 1.5, label: 'Question-shaped heading',
      note: s.QuestionHeadings ? `Found "${d.QuestionHeading}"` : 'No heading phrased the way a buyer asks the question',
    },
    {
      key: 'block', ok: s.CitableBlock, weight: 1.5, label: 'Citable answer block',
      note: s.CitableBlock
        ? `A self-contained ${d.CitableWords}-word passage engines can quote`
        : 'No self-contained passage of 100 to 170 words, the length engines lift into an answer',
    },
    {
      key: 'llms', ok: s.LLMsTxt, weight: 0, label: 'llms.txt',
      note: 'Optional and not scored: Google states Search ignores it and no major engine reads it',
    },
  ]
}

export function band(score: number): { label: string; color: 'success' | 'warning' | 'error' } {
  if (score >= 70) return { label: 'Recommended', color: 'success' }
  if (score >= 40) return { label: 'Sometimes named', color: 'warning' }
  return { label: 'Mostly invisible', color: 'error' }
}

// The admin overview (spec 17): everything the people running the service
// glance at in the morning, from counts and the small per-engine column,
// never from stored results. Lowercase keys throughout.
export type AdminOverview = {
  days: number
  now: {
    paying: number; by_plan: Record<string, number>; sites: number
    pending_jobs: number; oldest_pending: string | null; failed_out_jobs: number; failed_runs_24h: number
    free_today: number; free_cap: number; spent_month: number
    openrouter: { limit_remaining: number | null; usage: number; usage_daily: number; usage_weekly: number; usage_monthly: number } | null
  }
  engines: { engine: string; usd: number; ok: number; missing: number; searched: number }[]
  spend: { day: string; tracked: Record<string, number>; free: Record<string, number> }[]
  users: {
    id: number; email: string; plan: string; period_end: string | null; domain: string; country: string; language: string
    queries: number; competitors: number; runs: number; last_run_at: string | null; last_run_status: string; last_score: number | null
    spend: number; spend_all: number; created_at: string
  }[]
  runs: { id: number; domain: string; kind: string; status: string; created_at: string; finished_at: string | null; cost_usd: number; score: number | null; error: string }[]
  free: {
    count: number; done: number; failed: number; cost_usd: number; claimed: number
    outreach: number; referrers: { host: string; count: number }[]
  }
  billing: { id: string; type: string; received_at: string }[]
}
export const getAdminOverview = (days: number) => call<AdminOverview>(`/api/admin/overview?days=${days}`)

// An outreach rating: no limits, no lead mail, the admin's email on the row.
export const adminRate = (domain: string, country: string, language: string) =>
  post<{ slug: string; existing: boolean }>('/api/admin/rate', { domain, country, language })

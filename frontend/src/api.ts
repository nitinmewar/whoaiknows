export type Breakdown = {
  Score: number; MentionRate: number; Position: number; Accuracy: number; Signals: number
  Attempted: number; Mentioned: number; Unreliable: boolean
}
export type Claim = { claim: string; correction: string }
export type Result = {
  Engine: string; Query: string; Missing: boolean; Mentioned: boolean; Position: number
  Sentiment: string; Accuracy: string; Brands: string[] | null; Claims?: Claim[] | null
}
export type EngineScore = { Engine: string } & Breakdown
export type Answer = { engine: string; query: string; text: string; cited_urls: string[] | null; ran_at: string; cost_usd: number; err?: string }
export type Fix = {
  ID: number; Category: string; Title: string; Detail: string
  Queries: string[] | null; Sources: string[] | null; Displaces: string; EstGain: number; Artifact: string
}
export type Diagnosis = { Query: string; Named: number; Attempted: number; Winners: string[] | null; Hosts: string[] | null; Why: string }
export type Artifact = { Kind: string; Title: string; Lang: 'json' | 'markdown' | 'text'; Content: string }
export type ClaimRow = { Engine: string; Query: string; Claim: string; Correction: string }
export type SOVRow = { Brand: string; Own: boolean; ByEngine: Record<string, number>; Total: number }
export type Source = { Host: string; Count: number; Own: boolean; Type: string; Action: string }

export type Rating = {
  Domain: string
  Profile: { name: string; what: string; category: string; location: string; competitors: string[] | null } // Go json tags are lowercase here
  Queries: string[]
  Results: Result[]
  Overall: Breakdown
  PerEngine: EngineScore[]
  Competitors: { Name: string; Mentions: number }[] | null
  Sources: Source[] | null
  Headline: string
  Diagnoses: Diagnosis[] | null
  Fixes: Fix[] | null
  Artifacts: Artifact[] | null
  Claims: ClaimRow[] | null
  ShareOfVoice: SOVRow[] | null
  Signals: { JSONLD: boolean; LLMsTxt: boolean; EntityPage: boolean; AICrawlersAllowed: boolean }
  BlockedAIBots: string[] | null
  Duration: number // nanoseconds
  Answers?: Answer[] | null // full report only
  CostUSD?: number
}
export type RatingRow = { slug: string; domain: string; status: 'pending' | 'done' | 'failed'; rating?: Rating }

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

async function call<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, { ...init, headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrf(), ...init?.headers } })
  const body = await res.json().catch(() => ({}))
  if (!res.ok) throw new ApiError(res.status, body.error ?? 'Something went wrong', body.field)
  return body as T
}

export const createRating = (domain: string, email: string) =>
  call<{ slug: string; existing: boolean }>('/api/rate', { method: 'POST', body: JSON.stringify({ domain, email }) })

export const getRating = (slug: string) => call<RatingRow>(`/api/r/${encodeURIComponent(slug)}`)
export const getFullRating = (slug: string) => call<RatingRow>(`/api/r/${encodeURIComponent(slug)}/full`)

export const engineLabel: Record<string, string> = {
  chatgpt: 'ChatGPT', gemini: 'Gemini', perplexity: 'Perplexity', aio: 'Google AI Overviews', claude: 'Claude',
}
export const engineShort: Record<string, string> = { ...engineLabel, aio: 'AI Overviews' }

export const categoryLabel: Record<string, string> = {
  technical: 'Technical signal', entity: 'Entity clarity', content: 'Missing content', presence: 'Third-party presence', accuracy: 'Accuracy',
}
export const sourceTypeLabel: Record<string, string> = {
  review_site: 'Review site', forum: 'Forum', listicle: 'Listicle', competitor: 'Competitor', docs: 'Docs', news: 'News', directory: 'Directory', other: 'Other',
}

export function band(score: number): { label: string; color: 'success' | 'warning' | 'error' } {
  if (score >= 70) return { label: 'Recommended', color: 'success' }
  if (score >= 40) return { label: 'Sometimes mentioned', color: 'warning' }
  return { label: 'Mostly invisible', color: 'error' }
}

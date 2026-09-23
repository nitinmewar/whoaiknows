import type { Tone } from './theme'

// Example data for the Overview dashboard. The tracking API does not
// exist yet, so the page renders this behind an unmissable "example data"
// banner rather than inventing numbers about the customer's own site. It
// continues the Halden Bikes story used by the landing page sample, so the
// product reads as one worked example end to end.
export const previewDomain = 'haldenbikes.com'

export const weeks = ['14 Jul', '21 Jul', '28 Jul', '4 Aug', '11 Aug', '18 Aug', '25 Aug', '1 Sep']

export type PreviewBrand = {
  name: string
  index: number
  own?: boolean
  score: number[]
  visibility: number[]
  position: number[]
  sentiment: number[]
}

export const brands: PreviewBrand[] = [
  {
    name: 'haldenbikes.com', index: 0, own: true,
    score: [58, 60, 59, 63, 62, 65, 66, 71],
    visibility: [52, 55, 54, 60, 58, 63, 64, 70],
    position: [38, 40, 39, 44, 43, 47, 48, 54],
    sentiment: [84, 85, 85, 86, 86, 88, 88, 89],
  },
  {
    name: 'River City Bicycles', index: 1,
    score: [79, 80, 82, 81, 84, 83, 83, 82],
    visibility: [82, 84, 86, 85, 88, 87, 86, 85],
    position: [71, 73, 75, 74, 77, 76, 75, 74],
    sentiment: [80, 81, 81, 82, 83, 83, 82, 82],
  },
  {
    name: 'Western Bikeworks', index: 2,
    score: [66, 65, 67, 66, 65, 64, 63, 62],
    visibility: [68, 67, 69, 68, 66, 65, 64, 63],
    position: [55, 54, 56, 55, 53, 52, 51, 50],
    sentiment: [76, 76, 77, 76, 75, 75, 74, 74],
  },
  {
    name: 'Sellwood Cycle Repair', index: 3,
    score: [41, 42, 40, 43, 44, 46, 45, 48],
    visibility: [40, 41, 39, 43, 44, 47, 46, 49],
    position: [28, 29, 27, 31, 32, 34, 33, 36],
    sentiment: [70, 71, 71, 72, 72, 73, 73, 74],
  },
  {
    name: 'Bike Gallery', index: 4,
    score: [37, 36, 38, 37, 36, 35, 36, 34],
    visibility: [36, 35, 37, 36, 35, 34, 35, 33],
    position: [24, 23, 25, 24, 23, 22, 23, 21],
    sentiment: [68, 68, 69, 68, 67, 67, 68, 66],
  },
]

export const metrics = [
  { key: 'score' as const, label: 'Score', suffix: '' },
  { key: 'visibility' as const, label: 'Visibility', suffix: '%' },
  { key: 'position' as const, label: 'Position', suffix: '' },
  { key: 'sentiment' as const, label: 'Sentiment', suffix: '' },
]
export type MetricKey = (typeof metrics)[number]['key']

export const sources: { host: string; type: string; tone: Tone; used: number; cited: number; own?: boolean }[] = [
  { host: 'yelp.com', type: 'Review site', tone: 'neutral', used: 34, cited: 42 },
  { host: 'reddit.com', type: 'UGC', tone: 'neutral', used: 29, cited: 38 },
  { host: 'bikeportland.org', type: 'Editorial', tone: 'neutral', used: 21, cited: 27 },
  { host: 'rivercitybicycles.com', type: 'Competitor', tone: 'neutral', used: 18, cited: 24 },
  { host: 'haldenbikes.com', type: 'Yours', tone: 'you', used: 11, cited: 14, own: true },
]

export const sourceTypes: { label: string; value: number; tone: Tone }[] = [
  { label: 'Review sites', value: 38, tone: 'neutral' },
  { label: 'UGC and forums', value: 29, tone: 'neutral' },
  { label: 'Competitor pages', value: 18, tone: 'neutral' },
  { label: 'Yours', value: 11, tone: 'you' },
  { label: 'Other', value: 4, tone: 'neutral' },
]

export const fixes: { category: string; tone: Tone; gain: number; title: string; detail: string }[] = [
  {
    category: 'Third-party presence', tone: 'neutral', gain: 14,
    title: 'Claim the Yelp listing and answer the r/Portland shop threads',
    detail: 'Yelp is cited in 34% of answers to your queries and River City appears in every one of them. You appear in none.',
  },
  {
    category: 'Missing content', tone: 'neutral', gain: 9,
    title: 'Publish a bike fitting FAQ page',
    detail: 'Three fitting queries name a competitor. Engines quote fitting advice from bikeportland.org instead of a shop page.',
  },
  {
    category: 'Entity clarity', tone: 'neutral', gain: 4,
    title: 'Add a definition sentence to the homepage',
    detail: 'No "Halden Bikes is ..." sentence in the first 60 words, so engines have nothing plain to quote about who you are.',
  },
]

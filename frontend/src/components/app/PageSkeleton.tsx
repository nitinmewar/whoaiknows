import { PageHead } from '../ui'

// What a screen shows while its data loads: the real page title, and grey
// placeholders in the shape of what is coming, so nothing jumps when it lands.
// The pulse is decoration; with reduced motion the blocks simply sit there.

type Shape = 'overview' | 'table' | 'strip-table' | 'split' | 'steps'

const bar = 'rounded bg-sunken motion-safe:animate-pulse'
const card = 'min-w-0 rounded-md border border-rule bg-card'

const Rows = ({ n = 5 }: { n?: number }) => (
  <div className={card}>
    <div className="h-9 rounded-t-md bg-sunken" />
    {Array.from({ length: n }, (_, i) => (
      <div key={i} className="flex items-center gap-4 border-t border-rule px-4 py-3.5">
        <div className={`${bar} h-3.5`} style={{ width: `${46 - (i % 3) * 9}%` }} />
        <div className={`${bar} ml-auto h-3.5 w-12`} />
        <div className={`${bar} hidden h-3.5 w-24 sm:block`} />
      </div>
    ))}
  </div>
)

const Strip = () => (
  <div className={`${card} grid grid-cols-2 lg:grid-cols-4`}>
    {Array.from({ length: 4 }, (_, i) => (
      <div key={i} className="px-4 py-3.5">
        <div className={`${bar} h-3 w-24`} />
        <div className={`${bar} mt-2.5 h-7 w-16`} />
        <div className={`${bar} mt-2.5 hidden h-3 w-32 sm:block`} />
      </div>
    ))}
  </div>
)

const Lines = ({ n }: { n: number }) => (
  <div className={card}>
    {Array.from({ length: n }, (_, i) => (
      <div key={i} className="flex items-center gap-3 border-t border-rule px-4 py-3.5 first:border-t-0">
        <div className={`${bar} size-6 flex-none rounded-full`} />
        <div className={`${bar} h-3.5`} style={{ width: `${58 - (i % 3) * 12}%` }} />
      </div>
    ))}
  </div>
)

function Body({ shape }: { shape: Shape }) {
  if (shape === 'overview') {
    return (
      <>
        <div className="grid min-w-0 gap-4 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
          <div className={`${card} p-4`}>
            <div className={`${bar} h-3 w-12`} />
            <div className={`${bar} mt-3 h-14 w-32`} />
            <div className={`${bar} mt-4 h-3.5 w-2/3`} />
            <div className="mt-6 grid grid-cols-3 gap-4 border-t border-rule pt-4">
              {[0, 1, 2].map((i) => <div key={i}><div className={`${bar} h-3 w-16`} /><div className={`${bar} mt-2.5 h-7 w-14`} /></div>)}
            </div>
          </div>
          <Lines n={4} />
        </div>
        <Rows n={4} />
      </>
    )
  }
  if (shape === 'split') {
    return (
      <div className="grid min-w-0 gap-4 lg:grid-cols-[minmax(0,5fr)_minmax(0,7fr)]">
        <Lines n={4} />
        <div className={`${card} p-5`}>
          <div className={`${bar} h-5 w-1/2`} />
          <div className={`${bar} mt-5 h-3.5 w-full`} />
          <div className={`${bar} mt-2.5 h-3.5 w-5/6`} />
          <div className={`${bar} mt-2.5 h-3.5 w-2/3`} />
          <div className={`${bar} mt-6 h-9 w-36`} />
        </div>
      </div>
    )
  }
  if (shape === 'steps') return <Lines n={4} />
  return <>{shape === 'strip-table' && <Strip />}<Rows /></>
}

export function PageSkeleton({ title, shape = 'table' }: { title?: string; shape?: Shape }) {
  return (
    <div className="flex min-w-0 flex-col gap-4" role="status" aria-label={title ? `Loading ${title}` : 'Loading'}>
      {title && <PageHead title={title} />}
      <Body shape={shape} />
    </div>
  )
}

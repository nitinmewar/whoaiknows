import type { CSSProperties, ReactNode } from 'react'
import { Link as RouterLink, useLocation } from 'react-router-dom'
import { EngineLogo } from '../components/EngineLogo'
import { FEATURES, featureAt, type Feature } from '../features'
import { PLANS, amount } from '../plan'
import { FIXES as FIX_PICS } from './pictures'
import './fonts.css'
import './landing.css'

// One page per feature (features.ts), drawn in the landing's own system, so
// it sits inside a `.wk-landing` element as About does. The words are data;
// what differs per page is the specimen under the heading: the part of the
// report that page is about, drawn at reading size. The specimens show the
// landing's sample business, heronboard.com, with the same numbers the
// landing shows (50 answers, named in 22, Ridgevote leading), and say so.

const REPORT = '/r/usersnap-com-9ff6426c'
const [INDIE] = PLANS

const Tag = ({ kind, children }: { kind: 'win' | 'lose' | 'amber' | 'plain'; children: ReactNode }) => (
  <em className={`tag ${kind}`}>{children}</em>
)

// "30 → 19" with its verdict: the row the report shows beside every rival.
const MOVES: [string, number, number, boolean, boolean][] = [
  ['Ridgevote', 30, 19, true, false],
  ['Ferrylog', 12, 14, false, false],
  ['Heronboard', 17, 22, false, true],
]
function Moves({ rows = MOVES }: { rows?: typeof MOVES }) {
  return (
    <ul className="ft-moves">
      {rows.map(([name, was, now, real, you]) => (
        <li key={name} className={you ? 'you' : undefined}>
          <span>{name}{you && <small>you</small>}</span>
          <b>{was}<i aria-hidden="true">→</i><span className="sr">to</span>{now}</b>
          <Tag kind={real ? 'win' : 'plain'}>{real ? 'Real change' : 'Within noise'}</Tag>
        </li>
      ))}
    </ul>
  )
}

const LOST: [string, string, number][] = [
  ['feature voting tool for b2b saas', 'Ridgevote', 5],
  ['public roadmap tools with a changelog', 'Ridgevote', 4],
  ['collect feature requests without a login', 'Ferrylog', 3],
  ['feedback widget for a web app', 'Ridgevote', 3],
]
const SEATS = [['chatgpt', 'ChatGPT'], ['gemini', 'Gemini'], ['perplexity', 'Perplexity'], ['claude', 'Claude'], ['aio', 'Google AI']] as const
function Rivals() {
  return (
    <div className="stage st-ink ft-stage">
      <div className="seat-card">
        <div className="seat-head">
          <p className="seat-tally"><b>5 of 5</b> assistants named a rival</p>
          <p className="mc-ask">{LOST[0][0]}</p>
        </div>
        <ol className="seats">
          {SEATS.map(([id, name]) => <li key={id}><EngineLogo engine={id} size={56} /><span>{name}</span><em className="nm">Ridgevote</em></li>)}
        </ol>
        <ol className="rows"><li className="gap"><b>Heronboard</b><em>named by 0 of 5</em></li></ol>
      </div>
    </div>
  )
}

const PAGES: [string, string, string, number, boolean, boolean][] = [
  ['g2.com', '/categories/feature-voting', 'Review site', 9, false, false],
  ['reddit.com', '/r/SaaS: best feedback board for a small SaaS?', 'Community', 6, false, false],
  ['producthunt.com', '/categories/user-feedback', 'Roundup', 5, false, true],
  ['capterra.com', '/feedback-management-software', 'Review site', 4, true, false],
]
function Cited() {
  return (
    <div className="stage st-amber ft-stage ft-8-4">
      <PagesCard />
      <div className="ft-figure">
        <p className="huge">14</p>
        <p className="cell-s">of 50 answers read a page that leaves you out.</p>
        <p className="ft-figure-foot">Each answer is counted once, however many of these pages it cites.</p>
      </div>
    </div>
  )
}

const FIXES: [string, string, string, string][] = [
  ['Earn a mention', 'Get onto the pages engines read for your questions', 'Reaches 14 of 50 answers', 'Draft outreach'],
  ['Create a page', 'Publish a feature-voting FAQ page', 'Reaches 9 of 50 answers', 'Ready to paste'],
  ['Readable to AI', 'Let PerplexityBot read your site', 'Your robots.txt blocks it', 'Ready to paste'],
]
function Fixes() {
  return (
    <div className="stage st-wash ft-stage ft-7-5">
      <ol className="ft-fixes">
        {FIXES.map(([kind, title, reach, button], i) => (
          <li key={title} className="ft-card">
            <span className="ft-rank">{i + 1}</span>
            <div>
              <p className="ft-kind">{kind}</p>
              <h3>{title}</h3>
              <p className="ft-reach">{reach}</p>
            </div>
            <span className={i === 0 ? 'ft-btn on' : 'ft-btn'}>{button}</span>
          </li>
        ))}
      </ol>
      <figure className="ft-card ft-draft">
        <figcaption>The message, written</figcaption>
        <p className="ft-to">To the editor of g2.com/categories/feature-voting</p>
        <p>Your roundup of feature-voting tools lists Ridgevote and Ferrylog. Heronboard does the same job, with a public roadmap and a changelog.</p>
        <p>Small software teams use it to collect requests on a public board and show what shipped.</p>
        <p className="ft-copy">Copy message</p>
      </figure>
    </div>
  )
}

const RUNS: [string, number][] = [
  ['Jul 13', 41], ['Jul 20', 44], ['Jul 27', 43], ['Aug 3', 48], ['Aug 10', 52],
  ['Aug 17', 51], ['Aug 24', 55], ['Aug 31', 58], ['Sep 7', 61], ['Sep 14', 66],
]
function Weekly() {
  return (
    <div className="stage st-sand ft-stage">
      <figure className="ft-card ft-runs">
        <figcaption className="ft-card-h"><b>Score, ten Mondays</b><span>out of 100</span></figcaption>
        <ol aria-label={`Score over ten weekly runs: ${RUNS.map(([, s]) => s).join(', ')}.`}>
          {RUNS.map(([d, s], i) => (
            <li key={d} className={i === RUNS.length - 1 ? 'you' : undefined}>
              <b>{s}</b><i style={{ height: `${s}%` }} aria-hidden="true"></i><span>{d}</span>
            </li>
          ))}
        </ol>
      </figure>
    </div>
  )
}

function LostCard() {
  return (
    <div className="ft-card">
      <p className="ft-card-h"><b>Questions you lose</b><span>4 of 10</span></p>
      <ol className="ft-lost">
        {LOST.map(([q, who, n]) => (
          <li key={q}>
            <p>{q}</p>
            <p className="ft-lost-who"><span className="nm">{who}</span> named by {n} of 5 assistants<Tag kind="lose">You: not named</Tag></p>
          </li>
        ))}
      </ol>
    </div>
  )
}
function QuoteCard() {
  return (
    <figure className="ft-card ft-quote">
      <figcaption><EngineLogo engine="gemini" size={20} />What Gemini says about Ridgevote</figcaption>
      <blockquote>“<span className="nm">Ridgevote</span> is the usual pick for feature voting. Customers vote without an account, and votes roll up by plan.”</blockquote>
      <p className="ft-fine">Asked: feature voting tool for b2b saas</p>
    </figure>
  )
}
function MovesCard({ youFirst = false }: { youFirst?: boolean }) {
  return (
    <div className="ft-card">
      <p className="ft-card-h"><b>Since last Monday</b><span>answers naming them, of 50</span></p>
      <Moves rows={youFirst ? [MOVES[2], MOVES[0], MOVES[1]] : MOVES} />
    </div>
  )
}
function PagesCard() {
  return (
    <div className="ft-card">
      <p className="ft-card-h"><b>Most-cited pages</b><span>for your 10 questions</span></p>
      <ol className="ft-pages">
        {PAGES.map(([host, path, kind, n, on, ad], i) => (
          <li key={host}>
            <span className="ft-rank">{i + 1}</span>
            <div>
              <p className="ft-url"><b>{host}</b>{path}</p>
              <p className="ft-meta">{kind} · cited in {n} answers{ad && <span className="ft-ad">This site has an advertising page</span>}</p>
            </div>
            <Tag kind={on ? 'win' : 'lose'}>{on ? 'You’re on it' : 'Missing from you'}</Tag>
          </li>
        ))}
      </ol>
    </div>
  )
}

// The share-of-voice chart and its two headline numbers. Exported: the
// landing's rivals section draws the same chart.
export function Duel() {
  return (
    <dl className="duel">
      <div><dt><span className="sw" style={{ '--c': '#e0857a' } as CSSProperties}></span>Ridgevote</dt><dd>29%</dd></div>
      <div className="you"><dt><span className="sw" style={{ '--c': '#5baeca' } as CSSProperties}></span>heronboard.com</dt><dd>23%</dd></div>
    </dl>
  )
}
export function SovChart() {
  return (
    <figure className="sov" data-component="Competitors: share of voice over time">
      <svg viewBox="0 0 1376 360" preserveAspectRatio="none" role="img" aria-label="Share of voice over ten runs, Jul 13 to Sep 14: Ridgevote falls from about 40% to 29%; heronboard.com rises from about 11% to 23%; Ferrylog 15%, Plankboard 9%, Votewell 4%, Roadloop 2%.">
        <g className="grid-l"><line x1="24" x2="1176" y1="10" y2="10"/><line x1="24" x2="1176" y1="90" y2="90"/><line x1="24" x2="1176" y1="170" y2="170"/><line x1="24" x2="1176" y1="250" y2="250"/><line x1="24" x2="1176" y1="330" y2="330"/></g>
        <g className="ax"><text x="0" y="14">40</text><text x="0" y="94">30</text><text x="0" y="174">20</text><text x="0" y="254">10</text></g>
        <path className="area" d="M24.0 242.0 C45.3 240.7 109.3 238.0 152.0 234.0 C194.7 230.0 237.3 222.0 280.0 218.0 C322.7 214.0 365.3 214.0 408.0 210.0 C450.7 206.0 493.3 199.3 536.0 194.0 C578.7 188.7 621.3 179.3 664.0 178.0 C706.7 176.7 749.3 184.7 792.0 186.0 C834.7 187.3 877.3 190.0 920.0 186.0 C962.7 182.0 1005.3 168.7 1048.0 162.0 C1090.7 155.3 1154.7 148.7 1176.0 146.0 L1176 330 L24 330Z"/>
        <g className="ln" fill="none" strokeWidth="2">
          <path stroke="#c58fd0" d="M24.0 298.0 C45.3 298.0 109.3 298.0 152.0 298.0 C194.7 298.0 237.3 296.7 280.0 298.0 C322.7 299.3 365.3 304.7 408.0 306.0 C450.7 307.3 493.3 307.3 536.0 306.0 C578.7 304.7 621.3 298.0 664.0 298.0 C706.7 298.0 749.3 303.3 792.0 306.0 C834.7 308.7 877.3 312.7 920.0 314.0 C962.7 315.3 1005.3 314.0 1048.0 314.0 C1090.7 314.0 1154.7 314.0 1176.0 314.0"/>
          <path stroke="#7aa6e0" d="M24.0 282.0 C45.3 282.0 109.3 282.0 152.0 282.0 C194.7 282.0 237.3 283.3 280.0 282.0 C322.7 280.7 365.3 275.3 408.0 274.0 C450.7 272.7 493.3 271.3 536.0 274.0 C578.7 276.7 621.3 288.7 664.0 290.0 C706.7 291.3 749.3 283.3 792.0 282.0 C834.7 280.7 877.3 280.7 920.0 282.0 C962.7 283.3 1005.3 287.3 1048.0 290.0 C1090.7 292.7 1154.7 296.7 1176.0 298.0"/>
          <path stroke="#8fc08a" d="M24.0 234.0 C45.3 234.0 109.3 234.0 152.0 234.0 C194.7 234.0 237.3 232.7 280.0 234.0 C322.7 235.3 365.3 240.7 408.0 242.0 C450.7 243.3 493.3 239.3 536.0 242.0 C578.7 244.7 621.3 256.7 664.0 258.0 C706.7 259.3 749.3 251.3 792.0 250.0 C834.7 248.7 877.3 248.7 920.0 250.0 C962.7 251.3 1005.3 256.7 1048.0 258.0 C1090.7 259.3 1154.7 258.0 1176.0 258.0"/>
          <path stroke="#d9b56a" d="M24.0 194.0 C45.3 194.0 109.3 192.7 152.0 194.0 C194.7 195.3 237.3 200.7 280.0 202.0 C322.7 203.3 365.3 200.7 408.0 202.0 C450.7 203.3 493.3 210.0 536.0 210.0 C578.7 210.0 621.3 204.7 664.0 202.0 C706.7 199.3 749.3 195.3 792.0 194.0 C834.7 192.7 877.3 192.7 920.0 194.0 C962.7 195.3 1005.3 199.3 1048.0 202.0 C1090.7 204.7 1154.7 208.7 1176.0 210.0"/>
          <path stroke="#e0857a" strokeWidth="3" d="M24.0 14.0 C45.3 15.3 109.3 20.7 152.0 22.0 C194.7 23.3 237.3 18.7 280.0 22.0 C322.7 25.3 365.3 37.3 408.0 42.0 C450.7 46.7 493.3 46.0 536.0 50.0 C578.7 54.0 621.3 60.7 664.0 66.0 C706.7 71.3 749.3 78.0 792.0 82.0 C834.7 86.0 877.3 88.7 920.0 90.0 C962.7 91.3 1005.3 88.7 1048.0 90.0 C1090.7 91.3 1154.7 96.7 1176.0 98.0"/>
          <path stroke="#5baeca" strokeWidth="4" d="M24.0 242.0 C45.3 240.7 109.3 238.0 152.0 234.0 C194.7 230.0 237.3 222.0 280.0 218.0 C322.7 214.0 365.3 214.0 408.0 210.0 C450.7 206.0 493.3 199.3 536.0 194.0 C578.7 188.7 621.3 179.3 664.0 178.0 C706.7 176.7 749.3 184.7 792.0 186.0 C834.7 187.3 877.3 190.0 920.0 186.0 C962.7 182.0 1005.3 168.7 1048.0 162.0 C1090.7 155.3 1154.7 148.7 1176.0 146.0"/>
        </g>
        <g className="ends">
          <circle cx="1176" cy="98" r="5" fill="#e0857a"/><text x="1192" y="104" fill="#e0857a">Ridgevote 29%</text>
          <circle cx="1176" cy="146" r="6" fill="#5baeca"/><text x="1192" y="152" fill="#5baeca" className="you">heronboard.com 23%</text>
          <circle cx="1176" cy="210" r="4" fill="#d9b56a"/><text x="1192" y="216" fill="#d9b56a">Ferrylog 15%</text>
          <circle cx="1176" cy="258" r="4" fill="#8fc08a"/><text x="1192" y="264" fill="#8fc08a">Plankboard 9%</text>
          <circle cx="1176" cy="298" r="4" fill="#7aa6e0"/><text x="1192" y="294" fill="#7aa6e0">Votewell 4%</text>
          <circle cx="1176" cy="314" r="4" fill="#c58fd0"/><text x="1192" y="322" fill="#c58fd0">Roadloop 2%</text>
        </g>
        <g className="ax x"><text x="24" y="356">Jul 13</text><text x="280" y="356">Jul 27</text><text x="536" y="356">Aug 10</text><text x="792" y="356">Aug 24</text><text x="1048" y="356">Sep 7</text><text x="1176" y="356" textAnchor="end">Sep 14</text></g>
      </svg>
    </figure>
  )
}

// Share of voice over ten runs, with room to read it.
function ShareOfVoice() {
  return (
    <section className="ft-sov stage st-ink" aria-labelledby="ft-sov-h">
      <div className="riv-head">
        <div>
          <h2 id="ft-sov-h">Share of the answers, over ten runs.</h2>
          <p className="sub">Ridgevote still leads; you are closing.</p>
        </div>
        <Duel />
      </div>
      <SovChart />
    </section>
  )
}

// One picture per point (features.ts), in the points' order.
const Bars = ({ title, note, rows }: { title: string; note: string; rows: [string, number][] }) => (
  <div className="ft-card">
    <p className="ft-card-h"><b>{title}</b><span>{note}</span></p>
    <ul className="bars">
      {rows.map(([name, n], i) => <li key={name} className={i === 0 ? 'you' : undefined}><span>{name}</span><span className="meter" aria-hidden="true"><i style={{ width: `${(n / rows[0][1]) * 100}%` }}></i></span><b>{n}</b></li>)}
    </ul>
  </div>
)
const Bots = () => (
  <div className="ft-card">
    <p className="ft-card-h"><b>Who can read heronboard.com</b><span>checked this run</span></p>
    <ul className="ft-moves">
      <li><span>GPTBot</span><b></b><Tag kind="win">Can read</Tag></li>
      <li><span>ClaudeBot</span><b></b><Tag kind="win">Can read</Tag></li>
      <li><span>PerplexityBot</span><b></b><Tag kind="lose">Blocked</Tag></li>
    </ul>
  </div>
)
const WEEKS: [string, boolean, boolean][] = [['heronboard vs ridgevote', true, true], ['best feedback board tool for a small saas', false, true], ['public roadmap tools with a changelog', false, false]]
const SameQs = () => (
  <div className="ft-card">
    <p className="ft-card-h ft-weeks-h"><b>Named by ChatGPT</b><span>Sep 7</span><span>Sep 14</span></p>
    <ul className="ft-weeks">
      {WEEKS.map(([q, was, now]) => <li key={q}><span>{q}</span><i className={was ? 'yes' : 'no'} role="img" aria-label={was ? 'named' : 'not named'}></i><i className={now ? 'yes' : 'no'} role="img" aria-label={now ? 'named' : 'not named'}></i></li>)}
    </ul>
  </div>
)
const Mail = () => (
  <div className="ft-card ft-mail">
    <p className="ft-kind">Monday’s email</p>
    <h3>heronboard.com: 66 of 100</h3>
    <p>Named in 22 of 50 answers. The fix to start with reaches 14 of them.</p>
  </div>
)
// The body of each page has its own shape: a bento, a three-step strip, one
// large piece over two small ones, a Monday timeline. `pt(i)` is point i of
// features.ts: its heading and its one sentence.
type Pt = (i: number) => ReactNode
const Kinds = () => <Bars title="Cited most" note="answers, by kind of page" rows={[['Review sites', 13], ['Community threads', 6], ['Roundups', 5]]} />
const BODY: Record<Feature['key'], (pt: Pt) => ReactNode> = {
  rivals: (pt) => (
    <section className="ft-body ft-bento stage st-ink" id="ft-body" aria-label="What you get">
      <div className="bt bt-a">{pt(0)}<LostCard /></div>
      <div className="bt">{pt(1)}<QuoteCard /></div>
      <div className="bt">{pt(2)}<MovesCard /></div>
    </section>
  ),
  cited: (pt) => (
    <section className="ft-body ft-flow stage st-amber" id="ft-body" aria-label="What you get">
      <ol>
        <li><Kinds />{pt(0)}</li>
        <li><div className="ft-card">{FIX_PICS[0].gap}</div>{pt(1)}</li>
        <li><div className="ft-card">{FIX_PICS[0].fix}</div>{pt(2)}</li>
      </ol>
    </section>
  ),
  fixes: (pt) => (
    <section className="ft-body ft-lead-two" id="ft-body" aria-label="What you get">
      <div className="stage st-wash ft-top">
        {pt(2)}
        <div className="ft-ba">
          <div><p className="ft-kind">Before</p>{FIX_PICS[2].gap}</div>
          <div><p className="ft-kind">After one click</p>{FIX_PICS[2].fix}</div>
        </div>
      </div>
      <div className="ft-pair">
        <div className="stage st-wash"><Bots />{pt(1)}</div>
        <div className="stage st-ink ft-stat"><p className="huge">14</p><p className="cell-s">of 50 answers reached by the first fix.</p>{pt(0)}</div>
      </div>
    </section>
  ),
  weekly: (pt) => (
    <section className="ft-body ft-time" id="ft-body" aria-label="What you get">
      <ol>
        <li><p className="ft-when">Monday morning</p><div>{pt(0)}<div className="stage st-sand"><SameQs /></div></div></li>
        <li><p className="ft-when">The same run</p><div>{pt(1)}<div className="stage st-sand"><MovesCard youFirst /></div></div></li>
        <li><p className="ft-when">In your inbox</p><div>{pt(2)}<div className="stage st-sand"><Mail /></div></div></li>
      </ol>
    </section>
  ),
}

const SPECIMEN: Record<Feature['key'], () => ReactNode> = { rivals: Rivals, cited: Cited, fixes: Fixes, weekly: Weekly }

export default function FeaturePage() {
  const f = featureAt(useLocation().pathname)
  if (!f) return null
  const Specimen = SPECIMEN[f.key]
  const next = FEATURES[(FEATURES.indexOf(f) + 1) % FEATURES.length]
  return (
    <div className={`wk-landing ft ft-${f.key}`}>
      <header className={f.key === 'cited' || f.key === 'weekly' ? 'ft-head split' : 'ft-head'}>
        <div>
          <p className="kicker">{f.name}</p>
          <h1>{f.h1}</h1>
        </div>
        <div>
          <p className="ft-lead">{f.lead}</p>
          <p className="cta-row">
            <RouterLink className="btn btn-ink" to="/#pricing">See plans, from {amount(INDIE.price)} a month</RouterLink>
            <a className="btn btn-line" href="#ft-body">{f.see}</a>
          </p>
        </div>
      </header>

      <section className="ft-spec" aria-label={`${f.label}, as the report shows it`}>
        <Specimen />
        <p className="ft-sample">This screen shows a sample business, heronboard.com: feedback boards, a public roadmap and a changelog for small software teams.</p>
      </section>

      {BODY[f.key]((i) => <div className="pt"><h2>{f.points[i][0]}</h2><p>{f.points[i][1]}</p></div>)}

      {f.key === 'rivals' && <ShareOfVoice />}

      <section className="ft-faq" aria-labelledby="ft-faq-h">
        <div>
          <h2 id="ft-faq-h">{f.label}, in short</h2>
          <p className="ft-faq-sub">The rest are on the <RouterLink to="/#questions">pricing questions</RouterLink> and the <RouterLink to="/about">about page</RouterLink>.</p>
        </div>
        <div className="faq-list">
          {f.faq.map(([q, a], i) => <details key={q} open={i === 0}><summary>{q}</summary><p>{a}</p></details>)}
        </div>
      </section>

      <nav className="ft-next" aria-label="Next feature">
        <RouterLink to={next.path}><span>Next</span><b>{next.label}</b><em>{next.note}</em></RouterLink>
      </nav>

      <section className="close-stage ft-close" aria-labelledby="ft-close-h">
        <h2 id="ft-close-h" dangerouslySetInnerHTML={{ __html: f.close }}></h2>
        <p className="cta-row">
          <RouterLink className="btn btn-paper" to="/#pricing">See plans, from {amount(INDIE.price)} a month</RouterLink>
          <RouterLink className="btn btn-ghost" to={REPORT}>See a real report</RouterLink>
        </p>
      </section>
    </div>
  )
}

import type { ReactNode } from 'react'
import { Link as RouterLink, useLocation } from 'react-router-dom'
import { EngineLogo } from '../components/EngineLogo'
import { FEATURES, featureAt, type Feature } from '../features'
import { PLANS, amount } from '../plan'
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
function Rivals() {
  return (
    <div className="stage st-ink ft-stage ft-7-5">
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
      <div className="ft-stack">
        <figure className="ft-card ft-quote">
          <figcaption><EngineLogo engine="gemini" size={20} />What Gemini says about Ridgevote</figcaption>
          <blockquote>“<span className="nm">Ridgevote</span> is the usual pick for feature voting. Customers vote without an account, and votes roll up by plan.”</blockquote>
          <p className="ft-fine">Asked: feature voting tool for b2b saas</p>
        </figure>
        <div className="ft-card">
          <p className="ft-card-h"><b>Since last Monday</b><span>answers naming them, of 50</span></p>
          <Moves />
        </div>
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
    <div className="stage st-sand ft-stage ft-7-5">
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
      <div className="ft-stack">
        <div className="ft-card">
          <p className="ft-card-h"><b>Since last Monday</b><span>answers naming them, of 50</span></p>
          <Moves rows={[MOVES[2], MOVES[0], MOVES[1]]} />
        </div>
        <div className="ft-card ft-mail">
          <p className="ft-kind">Monday’s email</p>
          <h3>heronboard.com: 66 of 100</h3>
          <p>Named in 22 of 50 answers. The fix to start with reaches 14 of them.</p>
        </div>
      </div>
    </div>
  )
}

const SPECIMEN: Record<Feature['key'], () => ReactNode> = { rivals: Rivals, cited: Cited, fixes: Fixes, weekly: Weekly }

export default function FeaturePage() {
  const f = featureAt(useLocation().pathname)
  if (!f) return null
  const Specimen = SPECIMEN[f.key]
  return (
    <div className={`wk-landing ft ft-${f.key}`}>
      <header className="ft-head">
        <p className="kicker">{f.name}</p>
        <h1>{f.h1}</h1>
        <p className="ft-lead">{f.lead}</p>
        <p className="cta-row">
          <RouterLink className="btn btn-ink" to="/#pricing">See plans, from {amount(INDIE.price)} a month</RouterLink>
          <RouterLink className="btn btn-line" to={REPORT}>See a real report</RouterLink>
        </p>
      </header>

      <section className="ft-spec" aria-label={`${f.label}, as the report shows it`}>
        <Specimen />
        <p className="ft-sample">This screen shows a sample business, heronboard.com: feedback boards, a public roadmap and a changelog for small software teams.</p>
      </section>

      <section className="ft-what" aria-labelledby="ft-what-h">
        <h2 id="ft-what-h">What you get</h2>
        <ol>
          {f.points.map(([t, d], i) => (
            <li key={t}><span className="ft-n">{i + 1}</span><h3>{t}</h3><p>{d}</p></li>
          ))}
        </ol>
      </section>

      <section className="ft-faq" aria-labelledby="ft-faq-h">
        <div>
          <h2 id="ft-faq-h">Short answers</h2>
          <p className="ft-faq-sub">The rest are on the <RouterLink to="/#questions">pricing questions</RouterLink> and the <RouterLink to="/about">about page</RouterLink>.</p>
        </div>
        <div className="faq-list">
          {f.faq.map(([q, a], i) => <details key={q} open={i === 0}><summary>{q}</summary><p>{a}</p></details>)}
        </div>
      </section>

      <nav className="ft-more" aria-labelledby="ft-more-h">
        <h2 id="ft-more-h">The rest of the report</h2>
        <ul>
          {FEATURES.filter((o) => o !== f).map((o) => (
            <li key={o.path}><RouterLink to={o.path}><b>{o.label}</b><span>{o.note}</span></RouterLink></li>
          ))}
        </ul>
      </nav>

      <section className="close-stage ft-close" aria-labelledby="ft-close-h">
        <h2 id="ft-close-h">Find out what AI says about <em>your business</em>.</h2>
        <p className="cta-row">
          <RouterLink className="btn btn-paper" to="/#pricing">See plans, from {amount(INDIE.price)} a month</RouterLink>
          <RouterLink className="btn btn-ghost" to={REPORT}>See a real report</RouterLink>
        </p>
        <ul className="assure">
          <li>All five assistants</li>
          <li>Asked again every Monday</li>
          <li>Cancel any time</li>
        </ul>
      </section>
    </div>
  )
}

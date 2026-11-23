import { Link as RouterLink } from 'react-router-dom'
import { engineLabel } from '../api'
import { EngineLogo } from '../components/EngineLogo'
import './fonts.css'
import './landing.css'

// The audit's E-E-A-T finding: trust signals sat at 70 on /privacy and near
// zero on the pages people actually read. This page says who runs the product
// and how a rating is made. Every claim here is already true somewhere else
// on the site — the landing FAQ, the privacy page, the rating pages — and is
// restated, never extended. If a fact is not on those pages, it does not
// belong here either.
//
// The facts are the ones this page has always carried; what changed
// (2026-11-24) is the shape: the two people are named beside the
// headline, a rating is four small pictures on one band, the score is three
// figures, and the limits are a dark band of three. It is drawn in the
// landing's own system, so it sits inside a `.wk-landing` element.

const OWNERS = [
  { name: 'Nitin Mewar', href: 'https://github.com/nitinmewar' },
  { name: 'Sidhanth Pandey', href: 'https://github.com/sidpan2011' },
]
const CONTACT = 'hello@whoaiknows.com'

// What a rating is made of, as four small pictures. The questions are the
// landing's sample ones; none carries a brand name, which is the point of
// step two.
const QUESTIONS = ['best feedback board tool for a small saas', 'public roadmap tools with a changelog', 'feature voting tool for b2b saas']
const FACTS = [
  ['100', 'The score is out of 100. It counts an answer for you when it names your business or cites your site.'],
  ['½', 'We check what each assistant says about you against your own site. One wrong fact counts half; all right counts in full.'],
  ['±4', 'Two ratings of one site on the same day can differ by about 4 points. The score is a measurement with error bars, not a verdict.'],
]
const NOT = [
  ['No guaranteed points', 'We do not guarantee points.'],
  ['No paid placement', 'We do not sell placement in anyone’s answers.'],
  ['No invented fixes', 'The fixes we hand you are computed from your own answers and pages, never invented.'],
]

export default function AboutPage() {
  const engines = Object.keys(engineLabel)
  return (
    <div className="wk-landing ab">
      <header className="ab-head">
        <p className="kicker">About</p>
        <h1>Two people, asking AI <em>what your buyers ask.</em></h1>
        <p className="ab-lead">Who AI Knows measures whether AI assistants name your business, and tells you what to change when they do not.</p>
        <p className="ab-who">
          It is built and run by {OWNERS.map((o, i) => <span key={o.name}>{i > 0 && ' and '}<a href={o.href} rel="noopener">{o.name}</a></span>)}, and
          the two of us are who you reach at <a href={`mailto:${CONTACT}`}>{CONTACT}</a>. Who AI Knows is a product of Nolabs Tech
          Private Limited, a deep-tech company in India that builds AI products.
        </p>
      </header>

      <section className="ab-how stage st-wash" aria-labelledby="ab-how-h">
        <h2 id="ab-how-h">How a rating is made</h2>
        <ol>
          <li>
            <div className="ab-pic"><div className="win"><p className="win-bar"><i></i><i></i><i></i><span>yoursite.com</span></p><div className="win-body ab-bars" aria-hidden="true"><i></i><i></i><i></i><i></i></div></div></div>
            <h3>We read your site</h3>
            <p>A rating starts from your website, not from a keyword list.</p>
          </li>
          <li>
            <div className="ab-pic"><ul className="ab-qs">{QUESTIONS.map((q) => <li key={q}>{q}</li>)}</ul></div>
            <h3>We write your buyers’ questions</h3>
            <p>They never contain your brand name.</p>
          </li>
          <li>
            <div className="ab-pic"><ul className="ab-five" aria-label="The five AI assistants we ask">{engines.map((e) => <li key={e}><EngineLogo engine={e} size={32} /><span className="sr">{engineLabel[e]}</span></li>)}</ul></div>
            <h3>Five assistants answer</h3>
            <p>Each question goes to all five, with live web search.</p>
          </li>
          <li>
            <div className="ab-pic"><ul className="ab-three"><li>Are you in it?</li><li>How high?</li><li>Which sources?</li></ul></div>
            <h3>Every answer is read three ways</h3>
            <p>Are you in it, how high, and which sources it cites.</p>
          </li>
        </ol>
      </section>

      <section className="ab-score" aria-labelledby="ab-score-h">
        <h2 id="ab-score-h">What the score means</h2>
        <ul className="ab-facts">
          {FACTS.map(([n, d]) => (
            <li key={n}><p className="ab-fig">{n}</p><p>{d}</p></li>
          ))}
        </ul>
      </section>

      <section className="ab-not stage st-ink" aria-labelledby="ab-not-h">
        <h2 id="ab-not-h">What we do not do</h2>
        <ul>
          {NOT.map(([t, d]) => <li key={t}><h3>{t}</h3><p>{d}</p></li>)}
        </ul>
        <p className="ab-after">
          Paying customers get the same questions asked again every Monday, so a change on your
          site shows up as a change in the answers, or it does not, and you see which.
        </p>
      </section>

      <section className="close-stage ab-close" aria-labelledby="ab-close-h">
        <h2 id="ab-close-h">Ask us, or <em>see a real report</em>.</h2>
        <p className="cta-row">
          <RouterLink className="btn btn-paper" to="/#pricing">See plans</RouterLink>
          <RouterLink className="btn btn-ghost" to="/r/usersnap-com-9ff6426c">Open a real report</RouterLink>
          <a className="btn btn-ghost" href={`mailto:${CONTACT}`}>Write to us</a>
        </p>
      </section>
    </div>
  )
}

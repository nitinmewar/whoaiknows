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
// The words are the ones this page has always carried; what changed
// (2026-11-18) is that they are shown, not only set as paragraphs: the
// five assistants by their marks under the opening, the rating as four steps
// on one band, the three facts about the score as three figures, and the
// people and the limits side by side. It is drawn in the
// landing's own system, so it sits inside a `.wk-landing` element.

const OWNERS = [
  { name: 'Nitin Mewar', href: 'https://github.com/nitinmewar' },
  { name: 'Sidhanth Pandey', href: 'https://github.com/sidpan2011' },
]
const CONTACT = 'hello@whoaiknows.com'

const STEPS = [
  ['We read your site', 'A rating starts from your website, not from a keyword list. We work out what you sell and who buys it.'],
  ['We write your buyers’ questions', 'They never contain your brand name: a buyer who already knows your name is not the one you are trying to reach.'],
  ['Five assistants answer', 'Each question goes to all five assistants, with live web search.'],
  ['Every answer is read three ways', 'Are you in it, how high, and which sources it cites.'],
]
const FACTS = [
  ['100', 'The score is out of 100. It counts an answer for you when it names your business or cites your site.'],
  ['½', 'We check what each assistant says about you against your own site. One wrong fact counts half; all right counts in full.'],
  ['±4', 'Two ratings of one site on the same day can differ by about 4 points. The score is a measurement with error bars, not a verdict.'],
]
const NOT = [
  'We do not guarantee points.',
  'We do not sell placement in anyone’s answers.',
  'The fixes we hand you are computed from your own answers and pages, never invented.',
]

export default function AboutPage() {
  return (
    <div className="wk-landing ab">
      <header className="ab-head">
        <p className="kicker">About</p>
        <h1>Who runs this, and how a rating is made.</h1>
        <p className="ab-lead">
          When a buyer asks an AI assistant who to choose, some businesses are in the answer and
          most are not. Who AI Knows measures which one you are: we ask the questions your buyers
          ask, read every answer, and tell you where you were named, where a rival was named
          instead, and what to change.
        </p>
        <ul className="ab-engines" aria-label="The five AI assistants we ask">
          {Object.keys(engineLabel).map((e) => (
            <li key={e}><EngineLogo engine={e} size={22} /><span>{engineLabel[e]}</span></li>
          ))}
        </ul>
      </header>

      <section className="ab-how" aria-labelledby="ab-how-h">
        <h2 id="ab-how-h">How a rating is made</h2>
        <ol className="ab-steps">
          {STEPS.map(([t, d], i) => (
            <li key={t}><span className="ab-n">{i + 1}</span><h3>{t}</h3><p>{d}</p></li>
          ))}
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

      <div className="ab-pair">
        <section className="ab-card" aria-labelledby="ab-who-h">
          <h2 id="ab-who-h">Who we are</h2>
          <p>
            Who AI Knows is a product of Nolabs Tech Private Limited, a deep-tech company in India
            that builds AI products. It is built and run by two people, and the two of us are who
            you reach when you write to <a href={`mailto:${CONTACT}`}>{CONTACT}</a>.
          </p>
          <ul className="ab-people">
            {OWNERS.map((o) => (
              <li key={o.name}><span>{o.name}</span><a href={o.href} rel="noopener">GitHub</a></li>
            ))}
          </ul>
        </section>
        <section className="ab-card" aria-labelledby="ab-not-h">
          <h2 id="ab-not-h">What we do not do</h2>
          <ul className="ab-nots">
            {NOT.map((n) => <li key={n}>{n}</li>)}
          </ul>
          <p className="ab-after">
            Paying customers get the same questions asked again every Monday, so a change on your
            site shows up as a change in the answers, or it does not, and you see which.
          </p>
        </section>
      </div>

      <ul className="ab-links">
        <li><span>Have a question?</span><a href={`mailto:${CONTACT}`}>Write to us</a></li>
        <li><span>Want to see what you get?</span><RouterLink to="/r/usersnap-com-9ff6426c">Open a real report</RouterLink></li>
        <li><span>Ready to start?</span><RouterLink to="/#pricing">See plans</RouterLink></li>
      </ul>
    </div>
  )
}

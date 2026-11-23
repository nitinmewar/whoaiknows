import { useEffect, useState, type ReactNode } from 'react'
import { Link as RouterLink } from 'react-router-dom'
import { Box, Link, Typography } from '@mui/material'
import { AuthHead } from './Auth'
import { AnalyticsChoice } from '../components/Consent'
import { PLANS } from '../plan'
import { mono, useTokens } from '../theme'

// The two pages the footer has linked to since the chrome was lifted out of
// Landing.tsx, neither of which existed: /privacy and /terms both fell through
// spa() to index.html and answered 200, so the footer of every public page —
// on a product taking subscription payments — pointed at the marketing page.
//
// Every factual claim below was read out of this repository's code and schema.
// The promises that are not in the code — who the controller is, the refund
// stance, the liability cap, governing law — were decided by the author on
// 2026-09-21 and live in the text, not in a config.
// ---------------------------------------------------------------------------

const UPDATED = '18 November 2026'
const CONTACT = 'hello@whoaiknows.com'
const BASED_IN = 'India'
// The legal entity (the author, 2026-11-18): the company is who a customer
// contracts with and who controls the data, not the two people as individuals.
// Spec/40 §5 named this change; the footer already carries the short form.
const COMPANY = 'Nolabs Tech Private Limited'
// From the company's public registry record (checked 2026-11-18): incorporated
// 4 April 2025 with RoC-Haryana, status Active, registered office in Gurugram.
const CIN = 'U62020HR2025PTC130339'
const REGISTERED = 'Gurugram, Haryana'

// The reading measure for a document. The product's own prose sits at 40ch
// because it is captions and notes; this is a page someone reads end to end.
const measure = { fontSize: 17, lineHeight: 1.62, maxWidth: '56rem' } as const

export function P({ children }: { children: ReactNode }) {
  return <Typography sx={{ ...measure, mt: 2 }}>{children}</Typography>
}

export function Section({ n, title, children }: { n: number; title: string; children: ReactNode }) {
  const t = useTokens()
  return (
    <Box component="section" id={`s-${n}`} data-title={title} sx={{ mt: { xs: 5, md: 6 }, scrollMarginTop: '96px' }}>
      <Typography
        variant="h2"
        sx={{ fontSize: 'clamp(1.1875rem, 1.05rem + 0.5vw, 1.375rem)', lineHeight: 1.25, letterSpacing: '-0.015em', m: 0 }}
      >
        <Box component="span" sx={{ fontFamily: mono, fontSize: 13, color: t.faint, mr: 1.5 }}>{n}</Box>
        {title}
      </Typography>
      {children}
    </Box>
  )
}

// Rows under hairlines. The system has no bulleted list and no card; a list
// here is the same object as a list anywhere else in the product.
function Rows({ children }: { children: ReactNode }) {
  return <Box component="ul" sx={{ ...measure, listStyle: 'none', m: 0, mt: 2.5, p: 0 }}>{children}</Box>
}

function Row({ children }: { children: ReactNode }) {
  const t = useTokens()
  return (
    <Box
      component="li"
      sx={{ py: 1.5, borderTop: 1, borderColor: t.border, '&:first-of-type': { borderTop: 0, pt: 0 } }}
    >
      {children}
    </Box>
  )
}

// A table, for the two places the policy is a list of the same three facts
// about several things (2026-11-18: what we collect, and who else receives
// data, were each a column of paragraphs to be read in full to compare two
// rows). On a phone a row stacks: its first cell is the row's name.
function Table({ head, rows }: { head: string[]; rows: ReactNode[][] }) {
  const t = useTokens()
  const cell = { display: { xs: 'block', md: 'table-cell' }, verticalAlign: 'top', textAlign: 'left', py: { xs: 0.5, md: 1.75 }, pr: { md: 3 } } as const
  return (
    <Box component="table" sx={{ mt: 3, width: '100%', maxWidth: '56rem', borderCollapse: 'collapse', fontSize: 16, lineHeight: 1.5 }}>
      <Box component="thead" sx={{ display: { xs: 'none', md: 'table-header-group' } }}>
        <tr>
          {head.map((h) => (
            <Box component="th" scope="col" key={h} sx={{ ...cell, py: 1.25, fontSize: 13, fontWeight: 500, color: t.muted, borderBottom: 1, borderColor: 'text.primary' }}>{h}</Box>
          ))}
        </tr>
      </Box>
      <tbody>
        {rows.map((r, i) => (
          <Box component="tr" key={i} sx={{ display: { xs: 'block', md: 'table-row' }, py: { xs: 1.5, md: 0 }, borderBottom: 1, borderColor: t.border }}>
            {r.map((c, j) => (
              <Box
                component={j === 0 ? 'th' : 'td'} scope={j === 0 ? 'row' : undefined} key={j}
                sx={{ ...cell, fontWeight: j === 0 ? 500 : 400, width: { md: j === 0 ? '24%' : '38%' }, color: j === 2 ? t.muted : 'inherit' }}
              >{c}</Box>
            ))}
          </Box>
        ))}
      </tbody>
    </Box>
  )
}

// The thing a row is about, named before it is described. 500 is the heaviest
// weight General Sans ships and the heaviest the system allows.
function Term({ children }: { children: ReactNode }) {
  return <Box component="span" sx={{ fontWeight: 500 }}>{children}</Box>
}

// A value quoted from the code — a cookie name, a storage key — is evidence,
// and evidence is set in mono everywhere in this product.
function Code({ children }: { children: ReactNode }) {
  const t = useTokens()
  return <Box component="code" sx={{ fontFamily: mono, fontSize: '0.9em', color: t.muted }}>{children}</Box>
}

// The page's own sections, listed beside it (2026-11-18: the legal pages were
// fifteen sections of text with no way to see what is in them or jump to one).
// Read from the sections the page rendered, so the list cannot drift from the
// headings; it is navigation only and adds no words to the policy.
function Contents({ other }: { other: { to: string; label: string } }) {
  const t = useTokens()
  const [items, setItems] = useState<{ id: string; n: string; title: string }[]>([])
  useEffect(() => {
    setItems(Array.from(document.querySelectorAll<HTMLElement>('section[id^="s-"][data-title]')).map((s) => ({
      id: s.id, n: s.id.slice(2), title: s.dataset.title ?? '',
    })))
  }, [])
  if (!items.length) return null
  return (
    <Box component="nav" aria-label="On this page" sx={{ position: 'sticky', top: 96, mt: 1, display: 'grid', gap: 0.25 }}>
      {items.map((i) => (
        <Link
          key={i.id} href={`#${i.id}`} underline="none"
          sx={{ display: 'flex', gap: 1.25, py: 0.6, fontSize: 14, lineHeight: 1.35, color: t.muted, '&:hover': { color: 'text.primary' } }}
        >
          <Box component="span" sx={{ fontFamily: mono, fontSize: 12, color: t.faint, minWidth: '1.5em' }}>{i.n}</Box>
          {i.title}
        </Link>
      ))}
      <Link
        component={RouterLink} to={other.to} underline="none"
        sx={{ mt: 2, pt: 2, borderTop: 1, borderColor: t.border, fontSize: 14, fontWeight: 500, color: 'text.primary', '&:hover': { color: t.muted } }}
      >
        {other.label} →
      </Link>
    </Box>
  )
}

function Updated() {
  const t = useTokens()
  return (
    <Typography sx={{ fontFamily: mono, fontSize: 13, color: t.faint, mt: 3 }}>
      Last updated {UPDATED}
    </Typography>
  )
}

export function Mail() {
  return <Link href={`mailto:${CONTACT}`}>{CONTACT}</Link>
}

export function Owners() {
  return (
    <>
      <Link href="https://github.com/nitinmewar">Nitin Mewar</Link> and{' '}
      <Link href="https://github.com/sidpan2011">Sidhanth Pandey</Link>
    </>
  )
}

// ---------------------------------------------------------------------------

export function PrivacyPage() {
  return (
    <AuthHead label="Privacy" head="What we keep," lead="and who else sees it." note={<Contents other={{ to: '/terms', label: 'Terms' }} />}>
      <Updated />

      <Section n={1} title="Who this is about">
        <P>
          Who AI Knows is a product of {COMPANY} (CIN {CIN}), a company incorporated in {BASED_IN}
          with its registered office in {REGISTERED}, built and run
          by <Owners />. &ldquo;We&rdquo; on this page means {COMPANY}. We decide what happens
          to the personal data described here, which makes us its controller. Write to us
          at <Mail /> about anything on this page.
        </P>
      </Section>

      <Section n={2} title="What we collect, and when">
        <P>
          We collect three things today, and each one has a moment it arrives in. Nothing is bought from
          anyone, and nothing is inferred about you from anywhere else.
        </P>
        <Table
          head={['When', 'What we keep', 'What we do not']}
          rows={[
            ['You make an account',
              'Your email address. If you set a password, its argon2id hash. Sign-in links and session tokens, as hashes.',
              'The password itself. A copy of our database does not sign anyone in.'],
            ['You pay',
              'The customer and subscription references Polar gives us, which plan you are on, whether it is live, and when the period ends.',
              'Your card. Polar is the merchant of record and takes the payment; we never see it.'],
            ['We produce a rating',
              <>The text of the pages on the domain you gave us and of the third-party pages the AI assistants cited, the assistants&rsquo; answers, and our analysis of them. Those pages are written by other people and can contain personal data: a founder&rsquo;s name on an about page, an author byline on a review.</>,
              'We keep those pages as they were published, and we do not go looking for the people in them.'],
            ['You ran a free rating before 3 November 2026',
              'Your email address, the domain you typed, and a one-way hash of your IP address. The free rating is closed; what it collected is kept until you ask us to delete it.',
              'The IP address itself. We did not store it and did not write it to our logs.'],
          ]}
        />
      </Section>

      <Section n={3} title="Your rating page is public">
        <P>
          A finished rating can have a page at a public address. Anyone with the link can read it.
          It shows the domain and the score; it never shows the email address that asked for it.
          The address itself contains the domain, so the link is not a secret — treat it as
          something you can share, because that is what it is.
        </P>
        <P>
          The full report behind it is not public. It needs you to be signed in, to be the account
          the rating belongs to, and to have a live plan.
        </P>
        <P>
          Anyone can ask us to rate any domain, including one they have nothing to do with. If a
          page rates a website of yours and you want it taken down, write to <Mail /> and say which
          one. We will remove it.
        </P>
      </Section>

      <Section n={4} title="Cookies, and what else your browser keeps">
        <P>
          Two cookies, both strictly necessary, neither used to follow you anywhere.
        </P>
        <Rows>
          <Row>
            <Term><Code>sid</Code></Term> — your signed-in session. It is
            HttpOnly, so the page cannot read it, SameSite=Lax, Secure in production, and it lasts
            30 days. Signing out deletes it.
          </Row>
          <Row>
            <Term><Code>csrf</Code></Term> — a token the page reads and sends
            back on every write, which is how we know a request came from our own screens and not
            from someone else&rsquo;s. It is deliberately readable by the page, SameSite=Strict,
            Secure in production, and it lasts a day.
          </Row>
        </Rows>
        <P>
          Your browser also keeps three preferences for you, on your own machine, that never reach
          us: <Code>theme</Code> (dark or light), <Code>wk.plan</Code> (the plan you clicked, so
          the choice survives the way to the till) and <Code>wk.analytics</Code> (your answer to
          section 5).
        </P>
        <P>
          The analytics SDK we bundle sets no cookie and keeps its own identifiers in memory for
          the life of the page.
        </P>
      </Section>

      <Section n={5} title="Analytics, and your choice">
        <P>
          We count page views with OpenPanel so we can see which pages get read. It does not run
          until you say yes, and saying no is one click and keeps working.
        </P>
        <P>
          What it never receives: your email address, and the domain you asked us to rate. The
          address of every page you are on is rewritten before it leaves the browser — a rating
          page is reported as <Code>/r/:slug</Code> and never as the domain, the page title is
          dropped because a rating page titles itself after the business, and the page you arrived
          from is reduced the same way.
        </P>
        <AnalyticsChoice />
      </Section>

      <Section n={6} title="Who else receives data">
        <P>
          These are the companies that process something on our behalf, and the one thing each of
          them gets. We do not sell personal data to anyone, and there is no advertising network
          anywhere in this product.
        </P>
        <Table
          head={['Company', 'What it does for us', 'What it receives']}
          rows={[
            ['Polar', 'Payments, as merchant of record. They hold the card, we never do.', 'Your email address and an account reference when you start a checkout.'],
            ['Resend', 'Email.', 'Your address and the message: a sign-in link, or your weekly report.'],
            ['OpenRouter', 'The language models that produce every rating.', 'The pages we read and the questions we ask. Not your email address, and not your IP address.'],
            ['Serper', 'Google AI Overviews.', 'The buying question, a country code and a language code. Nothing about you.'],
            ['OpenPanel', 'Page-view analytics, and only after you have said yes.', 'Page views, with addresses rewritten as section 5 describes.'],
            ['DuckDuckGo', 'Site icons. Our server asks their icon service for the favicon of the domain you track, and of the sites a public rating already names, then serves it from our own domain.',
              'A hostname and nothing about you. Your browser never contacts them. Inside the dashboard your competitors are drawn as monograms, so the set you track is never named to anyone.'],
            ['Railway', 'Runs the service and its database.', 'Everything the service stores. It keeps the IP addresses of requests in its logs, as any web host does.'],
            ['Cloudflare', 'The DNS and the proxy every request passes through on its way to Railway.', 'The IP addresses of requests, in its logs.'],
          ]}
        />
        <P>
          Our own crawler is not a third party, but worth saying plainly: producing a rating means
          fetching the domain you gave us and the third-party pages the assistants cited. Those
          websites see the request and our user agent in their own logs, as they would any other
          visitor.
        </P>
      </Section>

      <Section n={7} title="How long we keep it">
        <P>
          Expired sessions, and sign-in links that have been used or have run out, are deleted by a
          cleanup that runs weekly — so within about a week of expiring.
        </P>
        <P>
          Everything else we keep until you ask us to delete it: your account, your ratings, the
          runs behind them and the pages we read to produce them. There is no automatic expiry on
          any of it, and we would rather say so than print a number we do not keep.
        </P>
      </Section>

      <Section n={8} title="Getting a copy, or getting it deleted">
        <P>
          Write to <Mail /> from the address on the account and say what you want: a copy of what
          we hold, a correction, or deletion. We will do it within 30 days.
        </P>
        <P>
          There is no button for this in the product yet. It is done by hand, which is why it is an
          email address and not a screen. If that changes, this page changes with it.
        </P>
      </Section>

      <Section n={9} title="Your rights">
        <P>
          If you are in the UK or the EU, the law gives you the right to see what we hold, to have
          it corrected, to have it deleted, to get it in a portable form, to object to how we use
          it, and to ask us to restrict what we do with it while something is being sorted out.
          Section 8 is how you use any of them. You can also complain to the data protection authority where you live.
        </P>
        <P>
          Our lawful bases: performing the contract, for everything the product does for a paying
          account; legitimate interests, for keeping the service from being abused and for
          keeping it secure; and consent, for analytics, which you can withdraw in
          section 5 as easily as you gave it.
        </P>
      </Section>

      <Section n={10} title="Where the data is">
        <P>
          The service and its database are hosted by Railway. Railway and the other companies in
          section 6 process data in their own regions, which may be outside the UK, the EU and the
          country you live in; where that is so, transfers rely on the standard contractual clauses
          or the provider&rsquo;s own approved transfer mechanism.
        </P>
      </Section>

      <Section n={11} title="Children">
        <P>
          This is a tool for businesses. It is not meant for anyone under 16, and we do not
          knowingly keep data about them. If you think we have some, tell us and it goes.
        </P>
      </Section>

      <Section n={12} title="Changes">
        <P>
          When this page changes, the date at the top changes. If a change means something
          materially different happens to data we already hold, we will email the account before it
          takes effect rather than quietly editing this page.
        </P>
        <P>
          The terms that go with this are at <Link component={RouterLink} to="/terms">Terms</Link>.
        </P>
      </Section>
    </AuthHead>
  )
}

// ---------------------------------------------------------------------------

export function TermsPage() {
  return (
    <AuthHead label="Terms" head="What you are buying," lead="and what we owe you." note={<Contents other={{ to: '/privacy', label: 'Privacy' }} />}>
      <Updated />

      <Section n={1} title="Who you are agreeing with">
        <P>
          These terms are between you and {COMPANY} (CIN {CIN}), the company incorporated in
          {BASED_IN}, with its registered office in {REGISTERED}, that builds and
          runs Who AI Knows. Using Who AI Knows means accepting them. If you
          are agreeing on behalf of a company, you are saying you may.
        </P>
      </Section>

      <Section n={2} title="What the service does">
        <P>
          We ask AI assistants the questions your buyers ask, and measure whether they recommend
          you. We read your website and the pages those assistants cite, score what we find, and
          list the changes worth making. A plan does it every week
          and keeps the history, so a change means something.
        </P>
      </Section>

      <Section n={3} title="Your account">
        <P>
          One account, one email address. Keep it to yourself — anything done through your account
          is treated as done by you. Tell us at <Mail /> if you think someone else is in it.
        </P>
      </Section>

      <Section n={4} title="The plans">
        <P>
          Three plans. What separates them is how many buying questions we track and how many
          competitors we watch beside you.
        </P>
        <Rows>
          {PLANS.map((p) => (
            <Row key={p.key}>
              <Term>{p.name}</Term> — {p.price}
              {p.yearPrice ? `, or ${p.yearPrice}` : ''}. {p.queries} questions and {p.rivals}{' '}
              competitors, tracked weekly
              {p.perDomain ? ', priced for each domain you track' : ''}.
            </Row>
          ))}
        </Rows>
        <P>
          Prices exclude any tax that applies where you are; Polar adds it at the checkout. The
          current prices and what each plan includes are always the ones on
          the <Link component={RouterLink} to="/#pricing">pricing section</Link>, and those are the
          ones you are charged.
        </P>
      </Section>

      <Section n={5} title="Paying, and renewing">
        <P>
          Payment goes through Polar, who are the merchant of record for every sale. That means
          your contract for the payment itself is with them, they handle the card and the tax, and
          the receipt comes from them. We never see or store card details.
        </P>
        <P>
          A plan renews automatically at the end of each period, at the price then published, until
          you cancel it. If a payment fails we will keep the plan running for a short while and
          tell you to update the card; if it keeps failing, the plan lapses.
        </P>
      </Section>

      <Section n={6} title="Cancelling, and what happens to your data">
        <P>
          Cancel whenever you like, from the billing screen. There is no notice period and nothing
          to ask us for.
        </P>
        <Rows>
          <Row>
            <Term>Until the period ends</Term> — nothing changes. You have paid for it and the
            weekly runs keep going.
          </Row>
          <Row>
            <Term>After it ends</Term> — the weekly runs stop, and so do new full reports, new
            drafts and the exports. Everything you had already is still there: every run, every
            score, the whole history. A week of AI answers that went unmeasured cannot be bought
            back later, so we do not delete the ones you paid for.
          </Row>
          <Row>
            <Term>If you want it gone</Term> — cancelling does not delete anything. Ask us, and we
            delete it. That is section 8 of the{' '}
            <Link component={RouterLink} to="/privacy">privacy policy</Link>.
          </Row>
        </Rows>
      </Section>

      <Section n={7} title="Refunds">
        <P>
          A plan runs to the end of the period you paid for. Cancelling stops the next charge; it
          does not refund the current one, and we do not refund part-used periods. If a charge was
          a mistake — you were billed after cancelling, or billed twice — write to <Mail /> and we
          put it right.
        </P>
      </Section>

      <Section n={8} title="What you may not do">
        <Rows>
          <Row>Resell the service, or run it for other people as if it were yours.</Row>
          <Row>
            Use it to attack, overload or probe anything — ours, or the websites we fetch on your
            behalf.
          </Row>
          <Row>
            Ask us to crawl a domain you have no legitimate interest in, or use the service in
            bulk to build a list of other people&rsquo;s scores.
          </Row>
          <Row>
            Work around the limits of your plan — with extra accounts, or any other way.
          </Row>
          <Row>
            Break the law with it, or use it to harass a business or the people behind one.
          </Row>
        </Rows>
        <P>
          If you do any of these we may suspend the account. Where the problem can be fixed, we
          will say what it is first.
        </P>
      </Section>

      <Section n={9} title="What a rating is, and what it is not">
        <P>
          Every rating is produced by third-party language models. We do not control them, we did
          not train them, and their answers change — the same question can be answered differently
          an hour later, and a model can be replaced by its vendor without telling anyone.
        </P>
        <P>
          So a score is a measurement of one sample at one moment, not a fact about your business
          and not a promise about what any assistant will say tomorrow. The fixes we list are
          suggestions from a model about what tends to help; they are not professional advice, and
          doing them does not guarantee that a score moves. Anything an assistant says about you,
          right or wrong, is that assistant&rsquo;s, not ours — we report it, we do not endorse it.
        </P>
        <P>
          Decide what to do with your own website the way you would with any other measurement.
        </P>
      </Section>

      <Section n={10} title="Your website, and your content">
        <P>
          You keep everything of yours. By entering a domain you confirm you may ask us to fetch it,
          and you let us fetch it, read it and store what we read for as long as we run ratings for
          you. The copy we draft for your pages is yours to use however you like.
        </P>
        <P>
          We fetch pages the way any well-behaved crawler does, and we read each site&rsquo;s
          robots.txt before we do.
        </P>
      </Section>

      <Section n={11} title="Availability">
        <P>
          We do not promise an uptime figure, because we do not measure one yet and a number we do
          not measure is not a commitment. The service is provided as it is. If a weekly run does
          not happen because something of ours broke, tell us and we will run it.
        </P>
      </Section>

      <Section n={12} title="Limits on what we owe you">
        <P>
          Nothing here limits liability for death or personal injury caused by negligence, for
          fraud, or for anything else the law does not let us limit.
        </P>
        <P>
          Beyond that: we are not liable for lost profits, lost revenue, lost business or lost
          data, or for anything that follows indirectly from using the service — including any
          decision made on the strength of a rating. Our total liability for everything else is
          capped at what you paid us in the twelve months before the claim.
        </P>
      </Section>

      <Section n={13} title="Changes">
        <P>
          We change the product often; that is what a subscription to this kind of tool is. If we
          change these terms in a way that matters to you, we will email the account at least 30
          days before it takes effect, and you can cancel before it does. The date at the top says
          when this page last changed.
        </P>
      </Section>

      <Section n={14} title="Law">
        <P>
          These terms are governed by the law of {BASED_IN}, and its courts are where any dispute
          is settled. If you are a consumer rather than a business, this does not take away
          rights your own country gives you.
        </P>
      </Section>

      <Section n={15} title="Getting hold of us">
        <P>
          <Mail />. One inbox, read by the people who built this.
        </P>
      </Section>
    </AuthHead>
  )
}

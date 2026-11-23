import type { ReactNode } from 'react'

// Pictures the landing and the feature pages both draw: a fix as what the run
// found and what one click wrote. Only the words that carry the point are
// written; everything else on a pictured page is a grey bar (Sk).
export const Sk = ({ w }: { w: string }) => <i className="sk" style={{ width: w }} aria-hidden="true"></i>
export const Win = ({ url, children }: { url: string; children: ReactNode }) => (
  <div className="win"><p className="win-bar"><i></i><i></i><i></i><span>{url}</span></p><div className="win-body">{children}</div></div>
)
export const FIXES: { kind: string; reach: string; unit: string; gap: ReactNode; gapSays: string; fix: ReactNode; fixSays: string }[] = [
  {
    kind: 'Earn a mention', reach: '14', unit: 'of 50 answers',
    gapSays: 'AI read this page for 14 answers. You are not on it.',
    gap: (
      <Win url="g2.com/categories/feature-voting">
        <ol className="rows">
          <li><b>Ridgevote</b><Sk w="52%" /></li>
          <li><b>Ferrylog</b><Sk w="40%" /></li>
          <li className="gap"><b>Heronboard</b><em>not on this page</em></li>
        </ol>
      </Win>
    ),
    fixSays: 'The message to the page’s editor, written for you.',
    fix: (
      <>
        <div className="sheet">
          <p className="sheet-to">To the editor of <b>g2.com</b></p>
          <p className="sheet-q">Heronboard for your feature-voting roundup</p>
          <p className="sheet-p">Your roundup lists Ridgevote and Ferrylog. Heronboard does the same job.</p>
          <Sk w="84%" /><Sk w="60%" />
          <p className="sheet-act"><span className="b-ink">Copy message</span></p>
        </div>
      </>
    ),
  },
  {
    kind: 'Create a page', reach: '9', unit: 'of 50 answers',
    gapSays: 'Buyers ask this in 9 answers. No page of yours answers it.',
    gap: (
      <Win url="heronboard.com">
        <p className="q">“collect feature requests without a login”</p>
        <ol className="rows">
          <li><b>/boards</b><Sk w="44%" /></li>
          <li><b>/roadmap</b><Sk w="36%" /></li>
          <li className="gap"><b>/feature-voting</b><em>no such page</em></li>
        </ol>
      </Win>
    ),
    fixSays: 'The page, written and ready to paste into your site.',
    fix: (
      <>
        <div className="sheet">
          <p className="sheet-to"><b>Feature voting, answered</b></p>
          <p className="sheet-q">Can customers vote without an account?</p><Sk w="78%" />
          <p className="sheet-q">How do you keep a board free of spam?</p><Sk w="66%" />
          <p className="sheet-act"><span className="b-ink">Copy page</span></p>
        </div>
      </>
    ),
  },
  {
    kind: 'Refresh a page', reach: 'Any', unit: 'page',
    gapSays: 'A wall of text. Nothing an assistant can lift out and quote.',
    gap: (
      <Win url="heronboard.com/boards">
        <div className="wall"><Sk w="96%" /><Sk w="100%" /><Sk w="92%" /><Sk w="98%" /><Sk w="88%" /><Sk w="100%" /><Sk w="94%" /><Sk w="70%" /></div>
      </Win>
    ),
    fixSays: 'The same page, rebuilt in the blocks assistants quote.',
    fix: (
      <>
        <div className="sheet blocks">
          <div><b>Quotable passage</b><Sk w="86%" /></div>
          <div><b>FAQ</b><Sk w="64%" /></div>
          <div><b>Comparison table</b><p className="tbl" aria-hidden="true"><i></i><i></i><i></i></p></div>
          <p className="sheet-act"><span className="b-ink">Copy as Markdown</span></p>
        </div>
      </>
    ),
  },
]

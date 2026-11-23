# 39 · Mail that looks like the product

## Why

Every customer mail is plain text (`mail.Send` posts only `text` to
Resend). The lead mail a free rating earns is the first thing a prospect
reads from us after the result page, and it reads like a server log: raw
questions, a raw pricing URL, and an unsubscribe URL with its token
spelled out. The result page is designed; the mail that sells it is not.

## Scope

In: the lead mails (`report.Lead`, steps 0, 1, 2), the sign-in link
(`api/magic.go`) and the start-your-rating link (`api/server.go`).
Out: the weekly report (`report.Weekly`, its own spec later) and the owner
alert (`notifyOwner`), which stays plain text.

## Mail package

1. `Send` takes a message with `Subject`, `Text`, `HTML` (optional) and
   `Unsubscribe` (optional URL). Resend gets `text` always, `html` when
   set, and, when `Unsubscribe` is set, the headers
   `List-Unsubscribe: <url>` and `List-Unsubscribe-Post:
   List-Unsubscribe=One-Click`. The unconfigured path logs the text part
   only, as today.
2. One layout (`html/template`, embedded): a 600px card on the sand page.
   Every value from a model, a customer or a page goes through the
   template's escaping; no `template.HTML` from untrusted strings.
3. Email constraints: table layout, inline styles, no web fonts (system
   sans, a mono stack for numbers), no images, no JavaScript. Readable with
   styles stripped. A hidden preheader line.
4. One-click unsubscribe (RFC 8058). `List-Unsubscribe-Post` promises that
   a cookie-less `POST` to the unsubscribe URL opts the address out, so
   `POST /unsubscribe` exists beside `GET /unsubscribe` and runs the same
   handler. That exact method and path is exempt from the CSRF gate: the
   HMAC token in the URL is the authorization, and a mail provider cannot
   carry our cookie. A wrong or missing token is refused and writes
   nothing; posting twice is fine; every other POST stays CSRF-gated.

## Design (brand tokens from frontend/src/pages/landing.css)

- Page `sand-2 #f7f3ec`, card `#ffffff` with a `sand-4 #e1ddd7` border,
  ink `sand-12 #1c1915`, secondary `sand-10 #5c5752`.
- `you-10 #00627a` is the one accent and means "your business": the domain
  in the headline and the button. Rivals are neutral chips (`sand-3`
  ground, ink text). Weights 400 and 500 only, as on the site.
- Header: "Who AI Knows" in small type. Footer: why you got this mail and
  a short "Unsubscribe" link, never the raw URL.

## The mails

- **Lead step 1, questions lost.** Headline "{domain} lost {n} buying
  questions" and the score in large mono. Up to five question cards: the
  question, then "Named instead" and one chip per rival. Past five, a link
  "See all {n} questions" to the result page (new: step 1 never linked the
  result before). The text part gains the same link only then, as the line
  `  See all {n} questions: {result}` under `  and {m} more.`; with five
  or fewer lost, neither part links the result. The top fix with a "+{gain} points" badge. One button,
  "Track these every week", to pricing. The no-loss branch keeps its copy.
- **Lead step 0, the result.** Score, headline, up to three rivals with
  their answer counts, button "See your rating".
- **Lead step 2, rate again.** One paragraph and the button "Rate {domain}
  again".
- **Sign-in.** One line, button "Sign in", the 15-minute note.
- **Start your rating.** One line, button "Start the rating", the one-hour
  note and the ignore line.

Subjects are unchanged. Text parts are unchanged byte for byte, except
that lead step 1 gains the result link past five lost questions.

## Tests

- The Resend request carries `text`, `html` and the unsubscribe headers
  when set, and no `html` key when not.
- A query containing `<script>alert(1)</script>` and a rival named
  `"><img src=x>` come out escaped in the HTML part.
- The text parts of every mail match today's output (step 1 plus the
  result link).
- Every link in each text part also appears in its HTML part.
- A cookie-less `POST /unsubscribe` with a valid token and the body
  `List-Unsubscribe=One-Click` answers 200 and writes the opt-out; twice is
  fine; a wrong or missing token is refused and writes nothing; `GET` is
  unchanged; another cookie-less POST is still refused by the CSRF gate.
- `geo mailpreview <dir>` writes every mail, with fixture data, to HTML
  files for a visual check.

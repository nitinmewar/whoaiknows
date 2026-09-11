# Spec 16: Read the winning pages (proposed 2026-09-11)

## Why

A citation count tells a customer they are losing. The cited page tells them
why, and what to build. Today we type each cited host (`Source.Type`) and
write an action from the type; we never open the page. So "your move" for a
listicle that ranks seven tools is the same sentence whether the page has a
pricing table dated this month or is a thin post from 2023, and whether it
names the customer at #2 or not at all.

Spec 15 made the numbers honest. This makes the advice specific: for each
page the engines lean on, what it is, why engines cite it, who it recommends
and where we stand, and the one way to own it.

## Which pages

- Candidates are every URL cited in this run's answers, minus our own host,
  under the rule `sources()` (`rating.go`) already applies: http(s), at most
  300 characters. Ranked by the number of answers citing that exact URL,
  ties by the host's total. The top `maxPagesRead = 10` are read.
- Tracked runs only. The free rating reads nothing; its Sources page says
  how many pages drive its answers and that a plan reads each one. This is
  the paid step, and it is the one the article says pays for the rest.
- A page read in either of the two previous runs, within 30 days, is not
  read again: `Options.KnownPages []PageNote` carries the notes forward from
  `hist` in `runTracked`, and the note is copied with its counts refreshed
  from this run's answers. No table, no cache layer: the stored ratings are
  the cache. In steady state only new pages cost anything.

## Fetch

- `crawl.Client.Page(ctx, url) (Page, error)`: one `get` plus `extract`.
  The SSRF dial guard, the five-redirect cap, the 1 MB body cap and the 10 s
  timeout already apply to every fetch this client makes; a cited URL is
  untrusted input and gets exactly that treatment, nothing weaker.
- robots.txt is respected per host, with the parser `Site()` already uses,
  one `robots.txt` fetch per host per run. Reddit, G2 and most review sites
  refuse our agent; those pages come back unfetched and the note carries the
  facts from the answers alone. Say so in the UI rather than pretend.
- Four fetches at a time, the whole stage under a 45 s sub-context. The
  fetch starts the moment the answers are in and runs beside the judge, so
  it adds no wall time to a run unless the judge is faster than the web.
- `extract` gains a `Tables int` count (`<table>` elements): comparison
  tables are the single most cited shape and today we cannot see one.

## What Go records

```go
// PageNote is one cited page, read: what the engines saw, measured, and the
// writer model's read of why it wins. Copy fields are empty when the page
// could not be fetched or the model call failed; the facts stand alone.
type PageNote struct {
	URL, Host string
	Type      string   // the host's Source.Type
	Count     int      // answers citing this URL in this run
	Queries   []string // queries whose answers cited it, at most 5
	Engines   []string
	ReadAt    time.Time
	Fetched   bool     // false: robots, 403, timeout, or not html
	Title     string
	Words     int
	Tables    int      // comparison tables on the page
	Year      string   // newest year in the text, "" when none; freshness
	Priced    bool     // a currency amount appears
	Questions int      // question-shaped headings (crawl.isQuestion)
	Brands    []string // brands named on the page in first-appearance order
	NamesUs   bool
	OurPlace  int      // 1-based order in Brands, 0 when absent
	Move      string   // beat|join|pitch|listing, from Type, never the model
	What, Why, Do string
}
```

`Brands` is matched deterministically: our aliases through the run's
`match.Matcher`, plus every brand in this run's `ShareOfVoice` through
`brandKey`, in the order they first appear in the page text. `OurPlace` is
where we fall in that order. This is the page's recommendation list as an
engine would read it, not as the model summarises it.

`Move` is picked in Go from the host type, so the label is an enumerated
fact and the model only writes the sentence under it:

| Type | Move | Meaning |
|---|---|---|
| forum | join | contribute an honest answer to the thread being cited |
| review_site, directory | listing | finish or correct our profile there |
| listicle, news | pitch | get into the roundup, or beat it |
| competitor, docs, other | beat | publish the better page |

## The model call

`llm.Pages(ctx, p Profile, in []PageEvidence) ([]PageCopy, float64, error)`
on the writer model, in the `Rivals` mould. Its system prompt opens with the
tag `read the winning pages`, which must be unique across every prompt and
added to both test routers (the `GEO (generative` trap, spec 13).

Per page in: url, type, count, up to three queries, the Go facts, brands,
names_us, our_place, move, and an excerpt of title plus the first 1500
characters of text behind the `untrusted` marker. Per page out:

- `what`: at most 20 words, the page in one phrase, e.g. "a 2026 roundup of
  seven trackers with a pricing table".
- `why`: at most 40 words on why an engine cites it, and it must rest on a
  fact given (table, price, year, direct answer in the first lines, question
  headings). "Well written" and "authoritative" are banned.
- `do`: at most 35 words, imperative, consistent with `move`: what to
  publish, post, pitch or fix, naming what this page has that ours lacks.

Budget `350*len(in)+1000`. Validation in the `kept := xs[:0]` idiom: entries
whose url is not in the input are dropped, fields capped, cost returned on
error. Failure leaves every `PageNote` with its facts and empty copy, and a
test proves the run stays green (`TestRunSurvivesAFailedPageCall`).

## Wiring

In `Run`, after `RunBudget`: pick candidates from the answers, start the
fetch goroutine. After `ShareOfVoice`: join the fetch, build `r.Pages`
(`pageNotes()`), then the model call joins the existing `WaitGroup` beside
`Analyze`, `WriteArtifacts` and `Rivals`. Cost added unconditionally. A new
progress stage `pages` sits between `judge` and `analyze` so the live run
names it.

`Diagnosis` gains `Pages []string`: the read URLs among its `Hosts`, so a
losing query can link straight to the pages that win it. `strip` keeps
`Pages`; the dashboard gets them.

## Where it shows

Sources page, under each host: one block per read page. The title as a link,
the move as a `Tag` (Beat it, Join it, Pitch it, Fix your listing), then
"Recommends: A, B, C · you: #2" or "· you: not named", then the fact chips
(table, priced, 2026, 3 question headings), then `What`, `Why`, `Do`. An
unfetched page shows its counts and "Could not be read" with the reason,
which for Reddit and G2 will be most of them. The free rating's Sources page
shows the count of pages and one line saying a plan reads them.

The full report's own section and the per-query brief wait for spec 17.

## Not in this spec

- The one-page brief per losing query (who wins it, which pages power them,
  what they share, what ours must add): composed from these notes, spec 17.
- Headless fetching for hosts that refuse us. A decision for when the
  unfetched count on real runs says it matters.

## Cost

Ten pages at about 1500 characters each is roughly four thousand tokens in
and one thousand out: a few cents on the writer model. In steady state most
pages are known and the call is smaller. The fetch is free.

## Tests, written first

- `internal/crawl`: `Page()` returns title, text and table count; refuses a
  private address; honours a robots disallow; a non-html content type is an
  error.
- `internal/rating`: candidates are the top ten cited URLs by answer count
  with our own host excluded; a known note within 30 days is reused with
  refreshed counts and the fake crawler records no fetch for it; `Brands`
  order and `OurPlace`; `Move` per type; an unfetched page keeps its answer
  facts; `Diagnosis.Pages` links only read URLs; the failed-call test.
- `internal/llm`: caps, unknown-url drop, budget scaling, the tag in both
  routers, a case in `TestWriterModelWritesWhatTheCustomerReads`, and the
  live check `GEO_LIVE=1 go test ./internal/llm -run LivePages -v`.
- `internal/api`: `strip` keeps `Pages`; the results of `/api/site/latest`
  carry them.
- Browser: the Sources page on a real run made with the new code, one h1, no
  overflow at 375 px, an unfetched Reddit row rendered honestly.

## PR split

1. `page-fetch`: `crawl.Page`, `Tables`, per-host robots, tests. About 120
   lines.
2. `page-facts`: `PageNote`, candidates, fetch wiring beside the judge, Go
   facts, `Move`, known-page reuse, `Diagnosis.Pages`, `strip`, `api.ts`
   types. About 300 lines.
3. `page-copy`: `llm.Pages`, router tags, the `WaitGroup` wiring, the
   soft-failure test, the live check. About 250 lines.
4. `pages-ui`: the Sources page blocks, the free-rating line, the progress
   stage label, browser check. About 250 lines.

Merged top-down with the retarget-first procedure.

# Spec 15: Honest counting (proposed 2026-09-11)

Four datapoints the product does not record, each of which makes a number we
already show less true than it looks. None changes the score formula; each
adds a fact beside the numbers the score uses, so the decision to change the
formula can be made on evidence later.

## 1. Cited is not named

`match.Mentioned` returns true when an alias appears in the answer text *or*
the customer's domain appears in the citations. So an answer that cites the
customer's pricing page while recommending a competitor counts as a mention,
and an answer that recommends the customer without citing them looks the same
as one that does both. The article's "mentioned yes, cited no" cannot be
expressed in our data.

- `Matcher.Named(text)` is the alias check; `Matcher.Cited(urls)` is the host
  check; `Mentioned` stays `Named || Cited`, so the score and every stored
  trend keep their meaning.
- `Result` gains `Named` and `Cited`. `Mentioned` is unchanged.
- `score.Result` and `Breakdown` gain `Cited`; `Breakdown` gains
  `CitationRate` (cited over attempted). Not a score input.
- The results CSV gains `named` and `cited` columns. The Overview shows the
  citation count beside the mention count.

Open question, deliberately not decided here: whether `Mentioned` should
become `Named` alone. That changes every score, so it waits for a look at how
often cited-but-unnamed actually happens across real runs.

## 2. Did the engine search?

A memory answer measures the model's training data, not visibility. We cannot
see the engine's search directly; the proxy is citations. On an engine that
searches the web, an answer with no citations did not search. On Google AI
Overviews the answer is the search, so it is always true.

- `engine.Answer` gains `Searched bool` (json `searched`), set by the adapter.
- `Result` copies it; `score.Result` and `Breakdown` gain `Searched` (a count
  in the breakdown). Not a score input.
- The results CSV gains `searched`. The Overview says how many answers
  searched.

Open question: whether unsearched answers should be excluded from every ratio,
as the article does. Deferred until we have the counts.

## 3. Pin the model

We store the engine name, not the model. When a model changes, the trend line
breaks and nothing on the chart says so.

- `engine.Answer` gains `Model string` (json `model`): the OpenRouter slug, or
  `serper/aio` for the overview engine.
- `Rating` gains `Models map[string]string`, engine to model, built from the
  answers at run time.
- `/api/site/trend` points gain `models`. The history CSV gains a `model`
  column on engine rows. The Overview lists, under the trend chart, each run
  where an engine's model differs from the run before.

## 4. Confirm before alerting

Runs are daily now. A three-point drop on one run is noise; the article's rule
is to hold a change until the next run confirms it.

- `report.alerts(now, hist)` takes the runs before this one, newest first. A
  change is an alert when it is present against the run two back and was
  already present in the previous run: the level shifted and held.
  - drop: `hist[1].Score - hist[0].Score >= 3 && hist[1].Score - now.Score >= 3`,
    reported as from `hist[1]` to `now`.
  - overtake: the competitor is ahead in `now` and in `hist[0]`, and was not
    in `hist[1]`.
  - lost prompts: won in `hist[1]`, not won in `hist[0]`, not won in `now`.
- With fewer than two earlier runs there are no alerts. The Monday summary
  still goes.
- `Due` and `Weekly` take the same history. `runTracked` loads two.

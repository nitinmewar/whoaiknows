-- What each engine cost and how it did, per run, small enough to aggregate
-- across every run without loading results. One definition serves the write
-- at finish and the backfill below, so the two cannot disagree. See spec/17.
CREATE OR REPLACE FUNCTION engine_stats(result jsonb, total numeric) RETURNS jsonb
LANGUAGE sql IMMUTABLE AS $$
  WITH a AS (
    SELECT x->>'engine' AS engine,
           coalesce((x->>'cost_usd')::numeric, 0) AS usd,
           (x->>'err') IS NULL AS ok,
           coalesce((x->>'searched')::boolean, false) AS searched
    -- A Go nil slice arrives as JSON null, which is not SQL NULL.
    FROM jsonb_array_elements(CASE WHEN jsonb_typeof(result->'Answers') = 'array' THEN result->'Answers' ELSE '[]'::jsonb END) x
  ),
  per AS (
    SELECT engine, jsonb_build_object(
      'usd', round(sum(usd), 4),
      'ok', count(*) FILTER (WHERE ok),
      'missing', count(*) FILTER (WHERE NOT ok),
      'searched', count(*) FILTER (WHERE searched)) AS stats
    FROM a GROUP BY engine
  )
  SELECT coalesce((SELECT jsonb_object_agg(engine, stats) FROM per), '{}'::jsonb)
      || jsonb_build_object('llm', jsonb_build_object('usd',
           round(coalesce(total, 0) - coalesce((SELECT sum(usd) FROM a), 0), 4)))
$$;

ALTER TABLE runs ADD COLUMN engines jsonb;
ALTER TABLE free_ratings ADD COLUMN engines jsonb;

UPDATE runs SET engines = engine_stats(result, cost_usd) WHERE finished_at IS NOT NULL;
UPDATE free_ratings SET engines = engine_stats(result, cost_usd) WHERE finished_at IS NOT NULL;

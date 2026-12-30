-- name: CreateJourney :one
INSERT INTO journeys (name, definition) VALUES ($1, $2) RETURNING *;

-- name: UpdateJourney :one
UPDATE journeys j SET
  name = @name,
  definition = @definition,
  updated_at = now(),
  changed = EXISTS (
    SELECT 1 FROM journey_versions v
    WHERE v.journey_id = j.id AND v.version = j.version AND v.definition <> @definition
  )
WHERE id = @id AND (sqlc.narg('seen')::timestamptz IS NULL OR updated_at = sqlc.narg('seen'))
RETURNING *;

-- name: DeleteJourney :execrows
DELETE FROM journeys WHERE id = $1 AND version IS NULL;

-- name: Journey :one
SELECT * FROM journeys WHERE id = $1;

-- name: ListJourneys :many
SELECT * FROM journeys
WHERE (sqlc.narg('after')::uuid IS NULL OR id < sqlc.narg('after'))
ORDER BY id DESC
LIMIT @lim;

-- name: PublishJourney :one
UPDATE journeys SET
  status = 'active',
  version = coalesce(version, 0) + 1,
  published_at = now(),
  changed = false,
  activated_at = CASE WHEN @activate::boolean THEN now() ELSE activated_at END
WHERE id = @id AND updated_at = @updated_at
RETURNING *;

-- name: DiscardJourneyChanges :one
UPDATE journeys j SET definition = v.definition, updated_at = now(), changed = false
FROM journey_versions v
WHERE j.id = $1 AND v.journey_id = j.id AND v.version = j.version
RETURNING j.*;

-- name: SaveJourneyVersion :exec
INSERT INTO journey_versions (journey_id, version, definition) VALUES ($1, $2, $3);

-- name: JourneyVersion :one
SELECT * FROM journey_versions WHERE journey_id = $1 AND version = $2;

-- name: OpenVersions :many
SELECT * FROM journey_versions v
WHERE v.journey_id = @journey_id AND EXISTS (
  SELECT 1 FROM journey_runs r
  WHERE r.journey_id = v.journey_id AND r.version = v.version AND (
    r.status = 'active'
    OR r.converted_at IS NULL AND r.finished_at > now() - make_interval(days => @goal_days::int)
  )
);

-- name: JourneysToSweep :many
SELECT id FROM journeys WHERE version IS NOT NULL;

-- name: ForgetMatches :exec
DELETE FROM journey_matches m
WHERE m.journey_id = $1 AND NOT EXISTS (
  SELECT 1 FROM journey_runs r
  WHERE r.contact_id = m.contact_id
    AND r.journey_id = m.journey_id
    AND r.object_id IS NOT DISTINCT FROM m.object_id
);

-- name: StopJourney :one
UPDATE journeys SET status = 'stopped' WHERE id = $1 AND version IS NOT NULL RETURNING *;

-- name: CancelJourneyRuns :exec
WITH stopped AS (
  UPDATE journey_runs r SET status = 'cancelled', step = NULL, wake_at = NULL, finished_at = now()
  WHERE r.journey_id = $1 AND r.status = 'active'
  RETURNING r.id
)
UPDATE journey_run_steps s SET left_at = now()
FROM stopped
WHERE s.run_id = stopped.id AND s.left_at IS NULL;

-- name: JourneysForEvent :many
SELECT v.* FROM journeys j JOIN journey_versions v ON v.journey_id = j.id AND v.version = j.version
WHERE j.status = 'active'
  AND v.definition -> 'trigger' -> 'event' ->> 'name' = @event::text
  AND (v.definition ->> 'object' IS NULL OR EXISTS (
    SELECT 1 FROM objects o WHERE o.id = sqlc.narg('object_id') AND o.type = v.definition ->> 'object'
  ));

-- name: RunsForEvent :many
SELECT r.id, v.definition
FROM journey_runs r JOIN journey_versions v ON v.journey_id = r.journey_id AND v.version = r.version
WHERE r.contact_id = @contact_id AND (
  r.status = 'active'
  OR r.converted_at IS NULL AND r.finished_at > now() - make_interval(days => @goal_days::int)
);

-- name: LockContact :exec
SELECT id FROM contacts WHERE id = $1 FOR NO KEY UPDATE;

-- name: LockActiveJourney :one
SELECT id FROM journeys WHERE id = $1 AND version = $2 AND status = 'active' FOR SHARE;

-- name: LastRun :one
SELECT entered_at FROM journey_runs
WHERE contact_id = @contact_id
  AND journey_id = @journey_id
  AND object_id IS NOT DISTINCT FROM sqlc.narg('object_id')
ORDER BY entered_at DESC
LIMIT 1;

-- name: CreateRun :one
INSERT INTO journey_runs (journey_id, version, contact_id, event_id, object_id, step)
VALUES ($1, $2, $3, $4, $5, @step::text)
ON CONFLICT DO NOTHING
RETURNING id;

-- name: CreateRuns :many
WITH runs AS (
  INSERT INTO journey_runs (journey_id, version, contact_id, object_id, step)
  SELECT @journey_id::uuid, @version::int, entry.contact_id, entry.object_id, @step::text
  FROM (
    SELECT unnest(@contact_ids::bigint[]) AS contact_id, unnest(@object_ids::bigint[]) AS object_id
  ) entry
  WHERE NOT EXISTS (
    SELECT 1 FROM journey_runs earlier
    WHERE earlier.contact_id = entry.contact_id
      AND earlier.journey_id = @journey_id
      AND earlier.object_id IS NOT DISTINCT FROM entry.object_id
      AND (
        earlier.status = 'active'
        OR @once::boolean
        OR earlier.entered_at > now() - make_interval(days => @days::int)
      )
  )
  RETURNING id
), steps AS (
  INSERT INTO journey_run_steps (run_id, step, journey_id)
  SELECT id, @step::text, @journey_id::uuid FROM runs
)
SELECT id FROM runs;

-- name: EnterStep :exec
INSERT INTO journey_run_steps (run_id, step, journey_id) VALUES ($1, $2, $3);

-- name: LeaveStep :exec
UPDATE journey_run_steps SET left_at = now(), error = $3, outcome = $4
WHERE run_id = $1 AND step = $2;

-- name: FailStep :exec
UPDATE journey_run_steps SET error = $3 WHERE run_id = $1 AND step = $2;

-- name: Run :one
SELECT
  sqlc.embed(r),
  j.name AS journey,
  v.definition,
  sqlc.embed(c),
  coalesce(e.data, '{}')::jsonb AS event_data,
  o.type AS object_type,
  o.external_id AS object,
  coalesce(o.attributes ->> 'name', '')::text AS object_name,
  coalesce(o.attributes, '{}')::jsonb AS object_attributes,
  coalesce(rel.attributes, '{}')::jsonb AS relationship,
  (rel.contact_id IS NOT NULL)::boolean AS related
FROM journey_runs r
JOIN journeys j ON j.id = r.journey_id
JOIN journey_versions v ON v.journey_id = r.journey_id AND v.version = r.version
JOIN contacts c ON c.id = r.contact_id
LEFT JOIN events e ON e.id = r.event_id
LEFT JOIN objects o ON o.id = r.object_id
LEFT JOIN relationships rel ON rel.object_id = r.object_id AND rel.contact_id = r.contact_id
WHERE r.id = $1;

-- name: MoveRun :execrows
UPDATE journey_runs SET
  step = sqlc.narg('next'),
  wake_at = NULL,
  status = @status,
  exit_reason = sqlc.narg('exit_reason'),
  last_sent_at = coalesce(sqlc.narg('sent_at'), last_sent_at),
  finished_at = CASE WHEN @status::text <> 'active' THEN now() END
WHERE id = @id AND status = 'active' AND step = @step::text;

-- name: SleepRun :execrows
UPDATE journey_runs SET wake_at = @wake_at::timestamptz
WHERE id = @id
  AND status = 'active'
  AND step = @step::text
  AND wake_at IS NOT DISTINCT FROM sqlc.narg('was')::timestamptz;

-- name: HeldUntil :one
SELECT (max(coalesce(m.sent_at, m.created_at)) + make_interval(hours => s.marketing_gap_hours))::timestamptz AS until
FROM settings s
JOIN messages m ON m.contact_id = @contact_id::bigint
  AND m.topic IS NOT NULL
  AND m.test_stream IS NULL
  AND m.status NOT IN ('scheduled', 'cancelled', 'suppressed', 'failed')
WHERE s.marketing_gap_hours > 0
GROUP BY s.marketing_gap_hours
HAVING max(coalesce(m.sent_at, m.created_at)) + make_interval(hours => s.marketing_gap_hours) > now();

-- name: LockJourneyAddress :exec
SELECT pg_advisory_xact_lock(
  hashtextextended(concat_ws(' ', @journey_id::text, @step::text, @address::text), 0)
);

-- name: ReachedByOther :one
SELECT EXISTS (
  SELECT 1 FROM messages m LEFT JOIN journey_runs r ON r.id = m.journey_run_id
  WHERE m.addresses @> ARRAY[@address::text]
    AND m.journey_id = @journey_id::uuid
    AND m.journey_step = @step::text
    AND m.contact_id IS DISTINCT FROM @contact_id::bigint
    AND r.object_id IS NOT DISTINCT FROM sqlc.narg('object_id')::bigint
    AND m.status NOT IN ('cancelled', 'suppressed', 'failed')
    AND m.created_at > @since::timestamptz
);

-- name: ConvertRun :exec
UPDATE journey_runs SET converted_at = now() WHERE id = $1 AND converted_at IS NULL;

-- name: ListRuns :many
SELECT
  sqlc.embed(r),
  c.external_id,
  c.email,
  o.type AS object_type,
  o.external_id AS object,
  coalesce(o.attributes ->> 'name', '')::text AS object_name
FROM journey_runs r
JOIN contacts c ON c.id = r.contact_id
LEFT JOIN objects o ON o.id = r.object_id
WHERE r.journey_id = @journey_id
  AND (
    sqlc.narg('contact')::text IS NULL
    OR c.external_id = sqlc.narg('contact')
    OR c.email = lower(sqlc.narg('contact'))
  )
  AND (sqlc.narg('status')::text IS NULL OR r.status = sqlc.narg('status'))
  AND (sqlc.narg('after')::uuid IS NULL OR r.id < sqlc.narg('after'))
ORDER BY r.id DESC
LIMIT @lim;

-- name: RunsOf :many
SELECT
  sqlc.embed(r),
  j.name AS journey,
  v.definition,
  c.external_id,
  c.email,
  o.type AS object_type,
  o.external_id AS object,
  coalesce(o.attributes ->> 'name', '')::text AS object_name
FROM journey_runs r
JOIN journeys j ON j.id = r.journey_id
JOIN journey_versions v ON v.journey_id = r.journey_id AND v.version = r.version
JOIN contacts c ON c.id = r.contact_id
LEFT JOIN objects o ON o.id = r.object_id
WHERE (sqlc.narg('contact_id')::bigint IS NULL OR r.contact_id = sqlc.narg('contact_id'))
  AND (sqlc.narg('object_id')::bigint IS NULL OR r.object_id = sqlc.narg('object_id'))
  AND (sqlc.narg('after')::uuid IS NULL OR r.id < sqlc.narg('after'))
ORDER BY r.id DESC
LIMIT @lim;

-- name: RunSteps :many
SELECT s.*, m.id AS message_id, m.status AS message_status
FROM journey_run_steps s LEFT JOIN messages m ON m.journey_run_id = s.run_id AND m.journey_step = s.step
WHERE s.run_id = $1
ORDER BY s.entered_at, s.left_at NULLS LAST;

-- name: RunStats :one
SELECT
  count(*) AS entered,
  count(*) FILTER (WHERE status = 'active') AS active,
  count(*) FILTER (WHERE status = 'completed') AS completed,
  count(*) FILTER (WHERE status = 'exited') AS exited,
  count(*) FILTER (WHERE status = 'cancelled') AS cancelled,
  count(converted_at) AS converted
FROM journey_runs
WHERE journey_id = $1;

-- name: StepStats :many
SELECT
  step,
  coalesce(outcome, '')::text AS outcome,
  count(*) AS entered,
  count(*) FILTER (WHERE left_at IS NULL) AS waiting,
  count(error) AS errors
FROM journey_run_steps
WHERE journey_id = $1
GROUP BY step, outcome;

-- name: JourneyMessageStats :many
SELECT
  journey_step::text AS step,
  count(*) FILTER (WHERE status = 'queued') AS queued,
  count(sent_at) AS sent,
  count(delivered_at) AS delivered,
  count(opened_at) AS opened,
  count(clicked_at) AS clicked,
  count(*) FILTER (WHERE status = 'bounced') AS bounced,
  count(*) FILTER (WHERE status = 'complained') AS complained,
  count(*) FILTER (WHERE status = 'failed') AS failed,
  count(*) FILTER (WHERE status = 'suppressed') AS suppressed
FROM messages
WHERE journey_id = @id::uuid
GROUP BY journey_step;

-- name: JourneyActivity :many
WITH period AS (
  SELECT @since::timestamptz AS since
), entries AS (
  SELECT
    journey_id,
    date_trunc(@unit::text, entered_at AT TIME ZONE @timezone::text) AS at,
    count(*) AS entered,
    count(converted_at) AS converted
  FROM journey_runs
  WHERE entered_at >= (SELECT since FROM period)
  GROUP BY 1, 2
), mail AS (
  SELECT
    journey_id,
    count(sent_at) AS sent,
    count(delivered_at) AS delivered,
    count(opened_at) AS opened,
    count(clicked_at) AS clicked
  FROM messages
  WHERE journey_id IS NOT NULL AND created_at >= (SELECT since FROM period) AND test_stream IS NULL
  GROUP BY 1
), inside AS (
  SELECT journey_id, count(*) AS total FROM journey_runs WHERE status = 'active' GROUP BY 1
)
SELECT
  j.id,
  coalesce(i.total, 0)::bigint AS active,
  coalesce(m.sent, 0)::bigint AS sent,
  coalesce(m.delivered, 0)::bigint AS delivered,
  coalesce(m.opened, 0)::bigint AS opened,
  coalesce(m.clicked, 0)::bigint AS clicked,
  p.entries,
  p.converted
FROM journeys j
CROSS JOIN LATERAL (
  SELECT
    array_agg(coalesce(e.entered, 0) ORDER BY s.at)::bigint[] AS entries,
    coalesce(sum(e.converted), 0)::bigint AS converted
  FROM period
  CROSS JOIN LATERAL generate_series(
    date_trunc(@unit::text, period.since AT TIME ZONE @timezone::text),
    now() AT TIME ZONE @timezone::text,
    ('1 ' || @unit::text)::interval
  ) AS s(at)
  LEFT JOIN entries e ON e.journey_id = j.id AND e.at = s.at
) p
LEFT JOIN mail m ON m.journey_id = j.id
LEFT JOIN inside i ON i.journey_id = j.id
WHERE j.version IS NOT NULL
ORDER BY j.id DESC;

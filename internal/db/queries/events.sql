-- name: ClaimEventID :execrows
INSERT INTO event_ids (id) VALUES ($1) ON CONFLICT DO NOTHING;

-- name: CreateEvent :one
INSERT INTO events (contact_id, name, data, occurred_at, object_id)
VALUES (
  @contact_id,
  @name,
  @data,
  coalesce(sqlc.narg('occurred_at')::timestamptz, now()),
  (SELECT o.id FROM objects o WHERE o.type = sqlc.narg('object_type') AND o.external_id = sqlc.narg('object'))
)
RETURNING id;

-- name: Event :one
SELECT * FROM events WHERE id = $1;

-- name: ContactEvents :many
SELECT e.name, e.data, e.occurred_at, e.received_at, o.type AS object_type, o.external_id AS object
FROM events e LEFT JOIN objects o ON o.id = e.object_id
WHERE e.contact_id = @contact_id AND (sqlc.narg('name')::text IS NULL OR e.name = sqlc.narg('name'))
ORDER BY e.occurred_at DESC, e.id DESC
LIMIT @lim;

-- name: DeleteEventIDs :exec
DELETE FROM event_ids WHERE created_at < now() - interval '30 days';

-- name: EventNames :many
SELECT
  n.name::text AS name,
  ARRAY(
    SELECT DISTINCT jsonb_object_keys(recent.data)
    FROM (SELECT e.data FROM events e WHERE e.name = n.name ORDER BY e.occurred_at DESC LIMIT 100) recent
  )::text[] AS fields,
  (SELECT max(e.occurred_at) FROM events e WHERE e.name = n.name)::timestamptz AS last_occurred_at
FROM event_names n
LIMIT 1000;

-- name: ListEvents :many
WITH start AS (
  SELECT occurred_at, id FROM events WHERE id = @after::bigint
  UNION ALL
  SELECT 'infinity', 0 WHERE @after::bigint = 0
), found AS (
  SELECT e.* FROM event_names n
  CROSS JOIN start s
  CROSS JOIN LATERAL (
    SELECT * FROM events
    WHERE events.name = n.name
      AND (events.occurred_at, events.id) < (s.occurred_at, s.id)
      AND events.occurred_at >= @since::timestamptz
      AND events.occurred_at < coalesce(sqlc.narg('until')::timestamptz, 'infinity')
    ORDER BY events.occurred_at DESC, events.id DESC
    LIMIT @lim
  ) e
  WHERE sqlc.narg('contact')::bigint IS NULL
    AND sqlc.narg('object')::bigint IS NULL
    AND (sqlc.narg('name')::text IS NULL OR n.name = sqlc.narg('name'))
  UNION ALL
  SELECT events.* FROM events CROSS JOIN start s
  WHERE events.contact_id = sqlc.narg('contact')::bigint
    AND (sqlc.narg('object')::bigint IS NULL OR events.object_id = sqlc.narg('object'))
    AND (sqlc.narg('name')::text IS NULL OR events.name = sqlc.narg('name'))
    AND (events.occurred_at, events.id) < (s.occurred_at, s.id)
    AND events.occurred_at >= @since::timestamptz
    AND events.occurred_at < coalesce(sqlc.narg('until')::timestamptz, 'infinity')
  UNION ALL
  SELECT events.* FROM events CROSS JOIN start s
  WHERE sqlc.narg('contact')::bigint IS NULL
    AND events.object_id = sqlc.narg('object')::bigint
    AND (sqlc.narg('name')::text IS NULL OR events.name = sqlc.narg('name'))
    AND (events.occurred_at, events.id) < (s.occurred_at, s.id)
    AND events.occurred_at >= @since::timestamptz
    AND events.occurred_at < coalesce(sqlc.narg('until')::timestamptz, 'infinity')
)
SELECT
  e.id,
  e.name,
  e.data,
  e.occurred_at,
  e.received_at,
  c.external_id AS contact,
  c.email,
  o.type AS object_type,
  o.external_id AS object
FROM found e
JOIN contacts c ON c.id = e.contact_id
LEFT JOIN objects o ON o.id = e.object_id
ORDER BY e.occurred_at DESC, e.id DESC
LIMIT @lim;

-- name: EventActivity :many
WITH period AS (
  SELECT @since::timestamptz AS since
), counts AS (
  SELECT date_trunc(@unit::text, occurred_at AT TIME ZONE @timezone::text) AS at, name, count(*) AS total
  FROM (
    SELECT occurred_at, name FROM events WHERE sqlc.narg('contact')::bigint IS NULL
    UNION ALL
    SELECT occurred_at, name FROM events WHERE contact_id = sqlc.narg('contact')::bigint
  ) e
  WHERE occurred_at >= (SELECT since FROM period)
  GROUP BY 1, 2
), periods AS (
  SELECT at, jsonb_object_agg(name, total) AS events FROM counts GROUP BY at
)
SELECT (s.at AT TIME ZONE @timezone::text)::timestamptz AS at, coalesce(p.events, '{}')::jsonb AS events
FROM period
CROSS JOIN LATERAL generate_series(
  date_trunc(@unit::text, period.since AT TIME ZONE @timezone::text),
  now() AT TIME ZONE @timezone::text,
  ('1 ' || @unit::text)::interval
) AS s(at)
LEFT JOIN periods p ON p.at = s.at
ORDER BY s.at;

-- name: EventSeen :one
SELECT EXISTS (SELECT 1 FROM event_names WHERE name = $1);

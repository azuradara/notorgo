-- name: UpsertContact :one
INSERT INTO contacts (external_id, email, phone, locale, attributes, created_at)
VALUES (
  @external_id,
  sqlc.narg('email'),
  sqlc.narg('phone'),
  sqlc.narg('locale'),
  @attributes,
  coalesce(sqlc.narg('created_at'), now())
)
ON CONFLICT (external_id) DO UPDATE SET
  email = coalesce(excluded.email, contacts.email),
  phone = coalesce(excluded.phone, contacts.phone),
  locale = coalesce(excluded.locale, contacts.locale),
  attributes = contacts.attributes || excluded.attributes,
  created_at = coalesce(sqlc.narg('created_at'), contacts.created_at),
  updated_at = now()
WHERE (
  contacts.email,
  contacts.phone,
  contacts.locale,
  contacts.attributes,
  contacts.created_at
) IS DISTINCT FROM (
  coalesce(excluded.email, contacts.email),
  coalesce(excluded.phone, contacts.phone),
  coalesce(excluded.locale, contacts.locale),
  contacts.attributes || excluded.attributes,
  coalesce(sqlc.narg('created_at'), contacts.created_at)
)
RETURNING *;

-- name: ContactByExternalID :one
SELECT * FROM contacts WHERE external_id = $1;

-- name: KnownContacts :many
SELECT external_id FROM contacts WHERE external_id = ANY(@ids::text[]);

-- name: ContactByID :one
SELECT * FROM contacts WHERE id = $1;

-- name: ContactsByID :many
SELECT * FROM contacts WHERE id = ANY(@ids::bigint[]) ORDER BY id;

-- name: ContactAttributes :many
SELECT DISTINCT jsonb_object_keys(attributes)::text AS name
FROM (SELECT attributes FROM contacts ORDER BY id DESC LIMIT 1000) recent
ORDER BY name;

-- name: ContactActivity :many
WITH period AS (
  SELECT @since::timestamptz AS since
), counts AS (
  SELECT date_trunc(@unit::text, created_at AT TIME ZONE @timezone::text) AS at, count(*) AS total
  FROM contacts
  WHERE created_at >= (SELECT since FROM period)
  GROUP BY 1
)
SELECT (s.at AT TIME ZONE @timezone::text)::timestamptz AS at, coalesce(c.total, 0)::bigint AS created
FROM period
CROSS JOIN LATERAL generate_series(
  date_trunc(@unit::text, period.since AT TIME ZONE @timezone::text),
  now() AT TIME ZONE @timezone::text,
  ('1 ' || @unit::text)::interval
) AS s(at)
LEFT JOIN counts c ON c.at = s.at
ORDER BY s.at;

-- name: SaveObjectType :one
INSERT INTO object_types (name, label, icon)
VALUES (@name, @label, coalesce(sqlc.narg('icon')::text, 'box'))
ON CONFLICT (name) DO UPDATE SET
  label = excluded.label,
  icon = coalesce(sqlc.narg('icon'), object_types.icon)
RETURNING *;

-- name: ObjectType :one
SELECT * FROM object_types WHERE name = $1;

-- name: DeleteObjectType :execrows
DELETE FROM object_types WHERE name = $1;

-- name: ListObjectTypes :many
SELECT
  t.name,
  t.label,
  t.icon,
  ARRAY(
    SELECT DISTINCT jsonb_object_keys(o.attributes) AS name
    FROM (SELECT attributes FROM objects WHERE type = t.name ORDER BY id DESC LIMIT 1000) o
    ORDER BY name
  )::text[] AS attributes,
  ARRAY(
    SELECT DISTINCT jsonb_object_keys(r.attributes) AS name
    FROM (SELECT id FROM objects WHERE type = t.name ORDER BY id DESC LIMIT 1000) o
    JOIN relationships r ON r.object_id = o.id
    ORDER BY name
  )::text[] AS relationship_attributes
FROM object_types t
ORDER BY t.created_at, t.name;

-- name: UpsertObject :one
INSERT INTO objects (type, external_id, attributes, created_at)
VALUES (@type, @external_id, @attributes, coalesce(sqlc.narg('created_at')::timestamptz, now()))
ON CONFLICT (type, external_id) DO UPDATE SET
  attributes = objects.attributes || excluded.attributes,
  created_at = coalesce(sqlc.narg('created_at')::timestamptz, objects.created_at),
  updated_at = now()
WHERE (objects.attributes, objects.created_at) IS DISTINCT FROM (
  objects.attributes || excluded.attributes,
  coalesce(sqlc.narg('created_at')::timestamptz, objects.created_at)
)
RETURNING *;

-- name: AddObjects :exec
INSERT INTO objects (type, external_id)
SELECT DISTINCT unnest(@types::text[]) AS type, unnest(@ids::text[]) AS id
ORDER BY 1, 2
ON CONFLICT DO NOTHING;

-- name: Object :one
SELECT * FROM objects WHERE type = $1 AND external_id = $2;

-- name: DeleteObject :execrows
DELETE FROM objects WHERE type = $1 AND external_id = $2;

-- name: ListObjects :many
SELECT * FROM objects
WHERE objects.type = @type
  AND (
    sqlc.narg('search')::text IS NULL
    OR objects.external_id ^@ sqlc.narg('search')
    OR lower(objects.attributes ->> 'name') ^@ lower(sqlc.narg('search'))
  )
  AND (sqlc.narg('after')::text IS NULL OR objects.id < (
    SELECT last.id FROM objects last WHERE last.type = @type AND last.external_id = sqlc.narg('after')
  ))
ORDER BY id DESC
LIMIT @lim;

-- name: AddContacts :exec
INSERT INTO contacts (external_id)
SELECT DISTINCT unnest(@ids::text[]) AS id
ORDER BY 1
ON CONFLICT DO NOTHING;

-- name: SaveRelationships :exec
INSERT INTO relationships (object_id, contact_id, attributes)
SELECT @object_id, c.id, member.attributes
FROM (
  SELECT unnest(@contacts::text[]) AS contact, unnest(@attributes::jsonb[]) AS attributes
) member
JOIN contacts c ON c.external_id = member.contact
ORDER BY c.id
ON CONFLICT (object_id, contact_id) DO UPDATE SET attributes = excluded.attributes
WHERE relationships.attributes IS DISTINCT FROM excluded.attributes;

-- name: KeepRelationships :exec
DELETE FROM relationships r USING contacts c
WHERE r.object_id = @object_id AND c.id = r.contact_id AND c.external_id <> ALL(@contacts::text[]);

-- name: DeleteRelationship :execrows
DELETE FROM relationships r USING contacts c, objects o
WHERE c.id = r.contact_id
  AND o.id = r.object_id
  AND o.type = @type
  AND o.external_id = @id
  AND c.external_id = @contact;

-- name: ObjectContacts :many
SELECT c.external_id, c.email, r.attributes, r.created_at
FROM relationships r JOIN contacts c ON c.id = r.contact_id
WHERE r.object_id = @object_id
  AND (sqlc.narg('after')::text IS NULL OR c.id > (
    SELECT last.id FROM contacts last WHERE last.external_id = sqlc.narg('after')
  ))
ORDER BY c.id
LIMIT @lim;

-- name: ContactObjects :many
SELECT sqlc.embed(o), r.attributes AS relationship
FROM relationships r JOIN objects o ON o.id = r.object_id
WHERE r.contact_id = @contact_id
  AND o.type = @type
  AND (sqlc.narg('after')::text IS NULL OR o.id < (
    SELECT last.id FROM objects last WHERE last.type = @type AND last.external_id = sqlc.narg('after')
  ))
ORDER BY o.id DESC
LIMIT @lim;

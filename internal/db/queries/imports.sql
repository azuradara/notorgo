-- name: CreateImport :one
INSERT INTO imports (filename, key, columns, total) VALUES ($1, $2, $3, $4) RETURNING *;

-- name: FindImport :one
SELECT * FROM imports WHERE id = $1;

-- name: ListImports :many
SELECT * FROM imports
WHERE (sqlc.narg('after')::uuid IS NULL OR id < sqlc.narg('after'))
ORDER BY id DESC
LIMIT @lim;

-- name: CheckImport :one
UPDATE imports SET
  status = 'checking',
  columns = @columns,
  segment = sqlc.narg('segment'),
  create_contacts = @create_contacts,
  done = 0,
  created = 0,
  updated = 0,
  refused = 0,
  error = NULL
WHERE id = @id AND status IN ('uploaded', 'checked', 'failed') AND key IS NOT NULL
RETURNING *;

-- name: StartImport :one
UPDATE imports SET status = 'importing', done = 0, created = 0, updated = 0, refused = 0
WHERE id = $1 AND status = 'checked' AND key IS NOT NULL
RETURNING *;

-- name: AdvanceImport :exec
UPDATE imports SET
  done = done + @done,
  created = created + @created,
  updated = updated + @updated,
  refused = refused + @refused,
  error = NULL
WHERE id = @id;

-- name: EndImport :exec
UPDATE imports SET
  status = CASE status WHEN 'checking' THEN 'checked' ELSE 'finished' END,
  finished_at = CASE status WHEN 'importing' THEN now() END
WHERE id = $1;

-- name: NoteImport :exec
UPDATE imports SET
  error = @error::text,
  status = CASE WHEN @failed::bool THEN 'failed' ELSE status END
WHERE id = @id;

-- name: AddRefusals :exec
INSERT INTO import_refusals (import_id, row, reason)
SELECT @import_id, unnest(@rows::int[]), unnest(@reasons::text[]);

-- name: DeleteRefusals :exec
DELETE FROM import_refusals WHERE import_id = $1;

-- name: Refusals :many
SELECT row, reason FROM import_refusals WHERE import_id = $1;

-- name: RefusalReasons :many
SELECT reason, count(*) AS rows FROM import_refusals
WHERE import_id = $1
GROUP BY reason
ORDER BY rows DESC, reason
LIMIT 20;

-- name: ExpiredImports :many
SELECT id, key::text AS key FROM imports
WHERE key IS NOT NULL
  AND status NOT IN ('checking', 'importing')
  AND coalesce(finished_at, created_at) < now() - interval '30 days';

-- name: DeleteUnfinishedImport :exec
DELETE FROM imports WHERE id = $1 AND finished_at IS NULL;

-- name: ForgetImport :exec
UPDATE imports SET key = NULL, columns = '[]' WHERE id = $1;

-- name: CreateImage :one
INSERT INTO images (key, filename, content_type, size) VALUES ($1, $2, $3, $4) RETURNING *;

-- name: ListImages :many
SELECT * FROM images
WHERE (sqlc.narg('search')::text IS NULL OR strpos(lower(filename), lower(sqlc.narg('search'))) > 0)
  AND (sqlc.narg('after')::uuid IS NULL OR id < sqlc.narg('after'))
ORDER BY id DESC
LIMIT @lim;

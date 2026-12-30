-- name: CreateKey :exec
INSERT INTO api_keys (name, hash, scopes) VALUES ($1, $2, $3);

-- name: KeyByHash :one
SELECT * FROM api_keys WHERE hash = $1;

-- name: TouchKey :exec
UPDATE api_keys SET last_used_at = now()
WHERE id = $1 AND (last_used_at IS NULL OR last_used_at < now() - interval '1 minute');

-- name: ListKeys :many
SELECT * FROM api_keys ORDER BY id;

-- name: DeleteKey :execrows
DELETE FROM api_keys WHERE id = $1;

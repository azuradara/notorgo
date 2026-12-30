-- name: CreateLink :exec
INSERT INTO links (code, message_id, url) VALUES ($1, $2, $3);

-- name: Link :one
SELECT * FROM links WHERE code = $1;

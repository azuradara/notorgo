-- name: CreateUser :one
INSERT INTO users (email, role) VALUES ($1, $2) ON CONFLICT DO NOTHING RETURNING *;

-- name: User :one
SELECT * FROM users WHERE id = $1;

-- name: UserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: ListUsers :many
SELECT * FROM users ORDER BY email;

-- name: LockAdmins :many
SELECT id FROM users WHERE role = 'admin' ORDER BY id FOR UPDATE;

-- name: SetRole :one
UPDATE users SET role = $2 WHERE id = $1 RETURNING *;

-- name: SetPassword :exec
UPDATE users SET password = $2, attempts = 0 WHERE id = $1;

-- name: DeleteUser :execrows
DELETE FROM users WHERE id = $1;

-- name: ClaimAttempt :one
UPDATE users SET
  attempts = CASE WHEN attempts_since < now() - interval '1 minute' THEN 1 ELSE attempts + 1 END,
  attempts_since = CASE WHEN attempts_since < now() - interval '1 minute' THEN now() ELSE attempts_since END
WHERE email = @email
  AND password IS NOT NULL
  AND (attempts < 5 OR attempts_since < now() - interval '1 minute')
RETURNING *;

-- name: CompleteLogin :exec
UPDATE users SET attempts = 0, last_login_at = now() WHERE id = $1;

-- name: CreateSession :exec
INSERT INTO sessions (hash, user_id, expires_at) VALUES ($1, $2, $3);

-- name: SessionUser :one
SELECT u.* FROM sessions s JOIN users u ON u.id = s.user_id
WHERE s.hash = $1 AND s.expires_at > now();

-- name: DeleteSession :exec
DELETE FROM sessions WHERE hash = $1;

-- name: DeleteSessions :exec
DELETE FROM sessions WHERE user_id = $1;

-- name: SavePasswordLink :execrows
INSERT INTO password_links (user_id, hash, expires_at) VALUES ($1, $2, $3)
ON CONFLICT (user_id) DO UPDATE SET
  hash = excluded.hash,
  expires_at = excluded.expires_at,
  created_at = now()
WHERE password_links.created_at < now() - interval '1 minute';

-- name: UsePasswordLink :one
DELETE FROM password_links WHERE hash = $1 AND expires_at > now() RETURNING user_id;

-- name: DeleteExpiredLogins :exec
WITH links AS (DELETE FROM password_links WHERE password_links.expires_at < now())
DELETE FROM sessions WHERE sessions.expires_at < now();

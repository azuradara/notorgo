-- name: PushApps :many
SELECT a.*, (SELECT count(*) FROM devices d WHERE d.app_id = a.id) AS devices
FROM push_apps a
ORDER BY a.project_id;

-- name: PushApp :one
SELECT * FROM push_apps WHERE id = $1;

-- name: PushAppFor :one
SELECT a.* FROM settings s
JOIN push_apps a ON a.id = CASE WHEN @marketing::boolean THEN s.marketing_push ELSE s.transactional_push END;

-- name: CreatePushApp :one
WITH app AS (
  INSERT INTO push_apps (project_id, credentials, sound, data) VALUES ($1, $2, $3, $4) RETURNING *
), used AS (
  UPDATE settings SET
    transactional_push = coalesce(transactional_push, (SELECT id FROM app)),
    marketing_push = coalesce(marketing_push, (SELECT id FROM app))
)
SELECT * FROM app;

-- name: UpdatePushApp :one
UPDATE push_apps SET credentials = $2, sound = $3, data = $4, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeletePushApp :execrows
DELETE FROM push_apps WHERE id = $1;

-- name: SaveDevices :exec
INSERT INTO devices (token, contact_id, app_id, platform, app_version, seen_at)
SELECT DISTINCT ON (device.token)
  device.token,
  c.id,
  device.app_id,
  device.platform,
  device.app_version,
  least(device.seen_at, now())
FROM (
  SELECT
    unnest(@tokens::text[]) AS token,
    unnest(@contacts::text[]) AS contact,
    unnest(@apps::bigint[]) AS app_id,
    unnest(@platforms::text[]) AS platform,
    unnest(@versions::text[]) AS app_version,
    unnest(@seen::timestamptz[]) AS seen_at
) device
JOIN contacts c ON c.external_id = device.contact
ORDER BY device.token, device.seen_at DESC
ON CONFLICT (token) DO UPDATE SET
  contact_id = excluded.contact_id,
  app_id = excluded.app_id,
  platform = excluded.platform,
  app_version = excluded.app_version,
  seen_at = excluded.seen_at
WHERE excluded.seen_at >= devices.seen_at;

-- name: DeleteDevice :execrows
DELETE FROM devices WHERE token = $1;

-- name: ContactDevices :many
SELECT d.*, a.project_id FROM devices d JOIN push_apps a ON a.id = d.app_id
WHERE d.contact_id = $1
ORDER BY d.seen_at DESC;

-- name: PushDevices :many
SELECT * FROM devices WHERE app_id = $1 AND contact_id = $2 ORDER BY seen_at DESC;

-- name: DeleteOldDevices :exec
DELETE FROM devices WHERE seen_at < now() - interval '270 days';

-- name: PushTemplates :many
SELECT * FROM push_templates ORDER BY name;

-- name: PushTemplate :one
SELECT * FROM push_templates WHERE name = $1;

-- name: SavePushTemplate :one
INSERT INTO push_templates (name, locales) VALUES ($1, $2)
ON CONFLICT (name) DO UPDATE SET locales = excluded.locales, updated_at = now()
RETURNING *;

-- name: DeletePushTemplate :execrows
DELETE FROM push_templates WHERE name = $1;

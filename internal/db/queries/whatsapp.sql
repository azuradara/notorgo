-- name: WhatsAppNumbers :many
SELECT * FROM whatsapp_numbers ORDER BY name;

-- name: WhatsAppNumber :one
SELECT * FROM whatsapp_numbers WHERE id = $1;

-- name: WhatsAppNumberFor :one
SELECT n.* FROM settings s
JOIN whatsapp_numbers n ON n.id = CASE
  WHEN @marketing::boolean THEN s.marketing_whatsapp
  ELSE s.transactional_whatsapp
END;

-- name: CreateWhatsAppNumber :one
INSERT INTO whatsapp_numbers (
  name, phone, phone_number_id, account_id, app_id, token, app_secret, quality, messaging_limit, unknown_reply
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: UpdateWhatsAppNumber :one
UPDATE whatsapp_numbers SET
  name = $2,
  phone = $3,
  phone_number_id = $4,
  account_id = $5,
  app_id = $6,
  token = $7,
  app_secret = $8,
  quality = $9,
  messaging_limit = $10,
  unknown_reply = $11,
  updated_at = now()
WHERE id = $1
RETURNING *;

-- name: SaveWhatsAppLimit :exec
UPDATE whatsapp_numbers SET quality = $2, messaging_limit = $3 WHERE id = $1;

-- name: DeleteWhatsAppNumber :execrows
DELETE FROM whatsapp_numbers WHERE id = $1;

-- name: DeleteWhatsAppTemplates :exec
DELETE FROM whatsapp_templates WHERE account_id = $1 AND name || ' ' || language <> ALL(@kept::text[]);

-- name: CreateWhatsAppTemplate :exec
INSERT INTO whatsapp_templates (account_id, name, language, category, status, components, id, reason)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (account_id, name, language) DO UPDATE SET
  category = excluded.category,
  status = excluded.status,
  components = excluded.components,
  id = excluded.id,
  reason = excluded.reason;

-- name: SaveWhatsAppLinks :one
UPDATE whatsapp_templates SET links = $4
WHERE account_id = $1 AND name = $2 AND language = $3
RETURNING *;

-- name: DeleteWhatsAppTemplate :exec
DELETE FROM whatsapp_templates WHERE account_id = $1 AND name = $2 AND language = $3;

-- name: WhatsAppTemplate :many
SELECT * FROM whatsapp_templates WHERE account_id = $1 AND name = $2 ORDER BY language;

-- name: UsableWhatsAppTemplates :many
SELECT t.* FROM whatsapp_templates t CROSS JOIN settings s
WHERE t.category = 'UTILITY' AND t.account_id = (
  SELECT n.account_id FROM whatsapp_numbers n WHERE n.id = s.transactional_whatsapp
) OR t.category = 'MARKETING' AND t.account_id = (
  SELECT n.account_id FROM whatsapp_numbers n WHERE n.id = s.marketing_whatsapp
)
ORDER BY t.name, t.language;

-- name: SaveWhatsAppUser :exec
INSERT INTO whatsapp_users (user_id, phone) VALUES ($1, $2)
ON CONFLICT (user_id) DO UPDATE SET phone = excluded.phone
WHERE whatsapp_users.phone <> excluded.phone;

-- name: WhatsAppUserPhone :one
SELECT phone FROM whatsapp_users WHERE user_id = $1;

-- name: OptedOut :one
SELECT created_at FROM suppressions WHERE channel = $1 AND recipient = $2 AND reason = 'unsubscribed';

-- name: EndOptOut :exec
DELETE FROM suppressions WHERE channel = $1 AND recipient = $2 AND reason = 'unsubscribed';

-- name: LockWhatsAppReach :exec
SELECT pg_advisory_xact_lock(hashtext('whatsapp_reach'));

-- name: SaveWhatsAppReach :execrows
INSERT INTO whatsapp_reach (phone, reached_at)
SELECT @phone, now()
WHERE EXISTS (SELECT 1 FROM whatsapp_reach r WHERE r.phone = @phone AND r.reached_at > now() - interval '24 hours')
  OR (SELECT count(*) FROM whatsapp_reach r WHERE r.reached_at > now() - interval '24 hours') < @allowed::bigint
ON CONFLICT (phone) DO UPDATE SET reached_at = excluded.reached_at;

-- name: WhatsAppReached :one
SELECT count(*) FROM whatsapp_reach WHERE reached_at > now() - interval '24 hours';

-- name: ForgetWhatsAppReach :exec
DELETE FROM whatsapp_reach WHERE reached_at <= now() - interval '24 hours';

-- name: OpenWhatsAppWindow :execrows
INSERT INTO whatsapp_windows (phone, number_id, opened_at)
SELECT @phone, n.id, @opened_at FROM whatsapp_numbers n WHERE n.phone_number_id = @phone_number_id::text
ON CONFLICT (phone) DO UPDATE SET
  number_id = excluded.number_id,
  opened_at = greatest(whatsapp_windows.opened_at, excluded.opened_at);

-- name: WhatsAppWindow :one
SELECT n.* FROM whatsapp_windows w JOIN whatsapp_numbers n ON n.id = w.number_id
WHERE w.phone = $1 AND w.opened_at > now() - interval '24 hours';

-- name: UnknownReply :one
SELECT n.unknown_reply FROM whatsapp_windows w JOIN whatsapp_numbers n ON n.id = w.number_id
WHERE w.phone = @phone
  AND w.opened_at > now() - interval '24 hours'
  AND n.unknown_reply <> ''
  AND NOT EXISTS (
    SELECT 1 FROM messages m
    WHERE m.type = @type
      AND m.addresses @> ARRAY[@phone::text]
      AND m.created_at > now() - interval '24 hours'
  );

-- name: CloseWhatsAppWindow :exec
DELETE FROM whatsapp_windows WHERE phone = $1;

-- name: ForgetWhatsAppWindows :exec
DELETE FROM whatsapp_windows WHERE opened_at <= now() - interval '24 hours';

-- name: AnsweredWhatsApp :one
SELECT m.id, m.type, m.contact_id, m.journey_step, j.name AS journey, b.name AS broadcast
FROM messages m
LEFT JOIN journeys j ON j.id = m.journey_id
LEFT JOIN broadcasts b ON b.id = m.broadcast_id
WHERE m.channel = 'whatsapp'
  AND m.addresses @> ARRAY[sqlc.arg('phone')::text]
  AND (
    m.provider_id = sqlc.narg('answered')
    OR sqlc.narg('answered')::text IS NULL
      AND m.sent_at > sqlc.arg('replied_at')::timestamptz - interval '72 hours'
  )
ORDER BY m.sent_at DESC NULLS LAST
LIMIT 1;

-- name: WhatsAppContact :one
SELECT external_id FROM contacts
WHERE id = sqlc.narg('id')::bigint OR sqlc.narg('id')::bigint IS NULL AND phone = @phone::text
ORDER BY id
LIMIT 1;

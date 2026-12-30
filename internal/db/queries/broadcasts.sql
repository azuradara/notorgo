-- name: CreateBroadcast :one
INSERT INTO broadcasts (name, segment, topic, template, data, sender, reply_to, utm, channel)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: UpdateBroadcast :one
UPDATE broadcasts SET
  name = $2,
  segment = $3,
  topic = $4,
  template = $5,
  data = $6,
  sender = $7,
  reply_to = $8,
  utm = $9,
  channel = $10
WHERE id = $1 AND status = 'draft'
RETURNING *;

-- name: DeleteBroadcast :execrows
DELETE FROM broadcasts WHERE id = $1 AND status = 'draft';

-- name: Broadcast :one
SELECT * FROM broadcasts WHERE id = $1;

-- name: ListBroadcasts :many
WITH valued AS (
  SELECT b.id, CASE @sort::text
    WHEN 'name' THEN row_number() OVER (ORDER BY lower(b.name))
    WHEN 'contacts' THEN b.recipients
    WHEN 'send_at' THEN extract(epoch FROM b.send_at)
    WHEN 'sent' THEN stats.sent::float8 / nullif(b.recipients, 0)
    WHEN 'failed' THEN stats.failed::float8 / nullif(b.recipients, 0)
    WHEN 'delivered' THEN CASE WHEN b.channel <> 'push' THEN stats.delivered::float8 / nullif(stats.sent, 0) END
    WHEN 'opened' THEN stats.opened::float8 / nullif(stats.delivered, 0)
    WHEN 'clicked' THEN stats.clicked::float8 / nullif(stats.delivered, 0)
  END::float8 AS value
  FROM broadcasts b
  LEFT JOIN LATERAL (
    SELECT
      count(sent_at) AS sent,
      count(delivered_at) AS delivered,
      count(opened_at) AS opened,
      count(clicked_at) AS clicked,
      count(*) FILTER (WHERE status = 'failed') AS failed
    FROM messages
    WHERE broadcast_id = b.id AND @sort::text IN ('sent', 'failed', 'delivered', 'opened', 'clicked')
  ) stats ON true
  WHERE (sqlc.narg('channel')::text IS NULL OR b.channel = sqlc.narg('channel'))
), listed AS (
  SELECT id, row_number() OVER (
    ORDER BY CASE WHEN @ascending::bool THEN value ELSE -value END NULLS LAST, id DESC
  ) AS place
  FROM valued
)
SELECT b.* FROM broadcasts b JOIN listed l ON l.id = b.id
WHERE (sqlc.narg('after')::uuid IS NULL OR l.place > (SELECT place FROM listed WHERE id = sqlc.narg('after')))
ORDER BY l.place
LIMIT @lim;

-- name: BroadcastStatus :one
SELECT status FROM broadcasts WHERE id = $1;

-- name: MoveBroadcast :one
UPDATE broadcasts SET
  status = @status,
  job_id = sqlc.narg('job_id'),
  send_at = CASE WHEN @status::text = 'draft' THEN NULL ELSE coalesce(sqlc.narg('send_at'), send_at) END,
  error = NULL,
  finished_at = CASE WHEN @status::text = 'cancelled' THEN now() END
WHERE id = @id AND status = ANY(@from_status::text[])
RETURNING *;

-- name: StartBroadcast :execrows
UPDATE broadcasts SET status = 'sending', recipients = @recipients::int, started_at = now()
WHERE id = @id AND status = 'scheduled' AND job_id = @job_id::bigint;

-- name: FailBroadcast :exec
UPDATE broadcasts SET status = 'failed', error = @error::text, finished_at = now()
WHERE id = @id AND status = 'scheduled' AND job_id = @job_id::bigint;

-- name: FinishBroadcast :execrows
UPDATE broadcasts SET status = 'sent', error = NULL, finished_at = now()
WHERE id = $1 AND status = 'sending';

-- name: NoteBroadcast :exec
UPDATE broadcasts SET error = sqlc.narg('error')
WHERE id = @id AND status = 'sending' AND error IS DISTINCT FROM sqlc.narg('error');

-- name: SaveBroadcastLocale :exec
INSERT INTO broadcast_locales (broadcast_id, locale, subject, html, text, push) VALUES ($1, $2, $3, $4, $5, $6);

-- name: BroadcastContent :one
SELECT * FROM broadcast_locales
WHERE broadcast_id = @broadcast_id AND locale = ANY(@locales::text[])
ORDER BY array_position(@locales::text[], locale)
LIMIT 1;

-- name: DeleteBroadcastContacts :exec
DELETE FROM broadcast_contacts WHERE broadcast_id = $1;

-- name: BroadcastProgress :one
SELECT
  EXISTS (
    SELECT 1 FROM broadcasts b
    JOIN broadcast_contacts c ON c.broadcast_id = b.id AND c.contact_id > b.last_contact_id
    WHERE b.id = @id
  ) AS remaining,
  count(*) FILTER (WHERE m.broadcast_id = @id) AS queued,
  count(*) FILTER (WHERE m.broadcast_id = @id AND m.error IS NULL) AS untried,
  count(*) FILTER (WHERE m.channel = (SELECT b.channel FROM broadcasts b WHERE b.id = @id)) AS queued_all
FROM messages m
WHERE m.status = 'queued' AND m.broadcast_id IS NOT NULL;

-- name: CreateBroadcastMessages :many
WITH broadcast AS (
  SELECT * FROM broadcasts b
  WHERE b.id = @id AND b.status = 'sending' AND b.job_id = @job_id::bigint
  FOR UPDATE
), batch AS (
  SELECT c.contact_id FROM broadcast_contacts c
  JOIN broadcast b ON c.broadcast_id = b.id AND c.contact_id > b.last_contact_id
  ORDER BY c.contact_id
  LIMIT @lim
), moved AS (
  UPDATE broadcasts SET last_contact_id = (SELECT max(contact_id) FROM batch)
  WHERE broadcasts.id = @id AND EXISTS (SELECT 1 FROM batch)
)
INSERT INTO messages (
  request, contact_id, channel, type, sender, recipients, addresses, reply_to, subject, topic, broadcast_id
)
SELECT
  '',
  contact.id,
  b.channel,
  b.template,
  b.sender,
  ARRAY[contact.address],
  ARRAY[contact.address],
  b.reply_to,
  CASE WHEN b.channel = 'whatsapp' THEN b.template ELSE '' END,
  b.topic,
  b.id
FROM broadcast b
JOIN batch ON true
JOIN LATERAL (
  SELECT c.id, CASE b.channel
    WHEN 'whatsapp' THEN c.phone
    WHEN 'push' THEN c.external_id
    ELSE c.email
  END AS address
  FROM contacts c
  WHERE c.id = batch.contact_id
) contact ON contact.address IS NOT NULL
RETURNING id;

-- name: WhatsAppTaken :one
SELECT ((
  SELECT count(*) FROM broadcasts b
  JOIN broadcast_contacts c ON c.broadcast_id = b.id AND c.contact_id > b.last_contact_id
  WHERE b.channel = 'whatsapp' AND b.status IN ('sending', 'paused')
) + (
  SELECT count(*) FROM messages m
  WHERE m.status = 'queued' AND m.broadcast_id IS NOT NULL AND m.channel = 'whatsapp'
) + (
  SELECT count(*) FROM whatsapp_reach r WHERE r.reached_at > now() - interval '24 hours'
))::bigint AS taken;

-- name: BroadcastStats :one
SELECT
  count(*) FILTER (WHERE status = 'queued') AS queued,
  count(sent_at) AS sent,
  count(delivered_at) AS delivered,
  count(opened_at) AS opened,
  count(clicked_at) AS clicked,
  count(*) FILTER (WHERE status = 'bounced') AS bounced,
  count(*) FILTER (WHERE status = 'complained') AS complained,
  count(*) FILTER (WHERE status = 'failed') AS failed,
  count(*) FILTER (WHERE status = 'suppressed') AS suppressed
FROM messages WHERE broadcast_id = @id::uuid;

-- name: FirstBroadcastContact :one
SELECT c.* FROM broadcast_contacts b JOIN contacts c ON c.id = b.contact_id
WHERE b.broadcast_id = $1
ORDER BY b.contact_id
LIMIT 1;

-- name: SameBroadcasts :many
SELECT name FROM broadcasts
WHERE channel = @channel AND template = @template AND segment = @segment AND id <> @id
  AND status IN ('scheduled', 'sending', 'paused', 'sent')
  AND created_at > now() - interval '30 days'
ORDER BY created_at DESC
LIMIT 3;

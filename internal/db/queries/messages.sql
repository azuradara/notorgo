-- name: CreateMessage :one
INSERT INTO messages (
  key, request, contact_id, channel, type, sender, recipients, cc, bcc, addresses,
  reply_to, subject, metadata, status, send_at, topic, journey_id, journey_run_id, journey_step, test_stream
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)
ON CONFLICT (key) DO NOTHING
RETURNING *;

-- name: MessageByKey :one
SELECT * FROM messages WHERE key = $1;

-- name: CreateMessageBody :exec
INSERT INTO message_bodies (message_id, html, text, headers, keep, template)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: CreateAttachment :exec
INSERT INTO message_attachments (message_id, position, filename, content_type, content_id, content)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: Attachments :many
SELECT * FROM message_attachments WHERE message_id = $1 ORDER BY position;

-- name: ListAttachments :many
SELECT filename, content_type, content_id, octet_length(content) AS size
FROM message_attachments
WHERE message_id = $1
ORDER BY position;

-- name: MessageBody :one
SELECT * FROM message_bodies WHERE message_id = $1;

-- name: DropMessageBody :exec
DELETE FROM message_bodies WHERE message_id = $1 AND NOT keep;

-- name: Message :one
SELECT * FROM messages WHERE id = $1;

-- name: ListMessages :many
SELECT * FROM messages
WHERE (sqlc.narg('type')::text IS NULL OR type = sqlc.narg('type'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('channel')::text IS NULL OR channel = sqlc.narg('channel'))
  AND (sqlc.narg('recipient')::text IS NULL OR addresses @> ARRAY[sqlc.narg('recipient')::text])
  AND (sqlc.narg('contact_id')::bigint IS NULL OR contact_id = sqlc.narg('contact_id')
    OR (contact_id IS NULL AND addresses @> ARRAY[sqlc.narg('contact_email')::text]))
  AND (sqlc.narg('metadata')::jsonb IS NULL OR metadata @> sqlc.narg('metadata')::jsonb)
  AND (sqlc.narg('broadcast_id')::uuid IS NULL OR broadcast_id = sqlc.narg('broadcast_id'))
  AND (sqlc.narg('journey_id')::uuid IS NULL OR journey_id = sqlc.narg('journey_id'))
  AND CASE sqlc.narg('source')::text
    WHEN 'broadcast' THEN broadcast_id IS NOT NULL
    WHEN 'journey' THEN journey_id IS NOT NULL
    WHEN 'test' THEN test_stream IS NOT NULL
    WHEN 'api' THEN broadcast_id IS NULL AND journey_id IS NULL AND test_stream IS NULL
    ELSE true END
  AND (sqlc.narg('after')::uuid IS NULL OR id < sqlc.narg('after'))
ORDER BY id DESC
LIMIT @lim;

-- name: MessageStats :many
SELECT
  type,
  channel,
  count(*) AS total,
  count(*) FILTER (WHERE status = 'scheduled') AS scheduled,
  count(*) FILTER (WHERE status = 'queued') AS queued,
  count(sent_at) AS sent,
  count(delivered_at) AS delivered,
  count(opened_at) AS opened,
  count(clicked_at) AS clicked,
  count(*) FILTER (WHERE status = 'bounced') AS bounced,
  count(*) FILTER (WHERE status = 'complained') AS complained,
  count(*) FILTER (WHERE status = 'failed') AS failed,
  count(*) FILTER (WHERE status = 'suppressed') AS suppressed,
  count(*) FILTER (WHERE status = 'cancelled') AS cancelled
FROM messages
WHERE created_at >= @since
  AND test_stream IS NULL
  AND CASE sqlc.narg('source')::text
    WHEN 'broadcast' THEN broadcast_id IS NOT NULL
    WHEN 'journey' THEN journey_id IS NOT NULL
    WHEN 'api' THEN broadcast_id IS NULL AND journey_id IS NULL
    ELSE true
  END
GROUP BY type, channel
ORDER BY total DESC;

-- name: MessageActivity :many
WITH period AS (
  SELECT @since::timestamptz AS since
), counts AS (
  SELECT
    date_trunc(@unit::text, created_at AT TIME ZONE @timezone::text) AS at,
    count(*) FILTER (WHERE status = 'queued') AS queued,
    count(sent_at) AS sent,
    count(delivered_at) AS delivered,
    count(opened_at) AS opened,
    count(clicked_at) AS clicked,
    count(*) FILTER (WHERE status = 'bounced') AS bounced,
    count(*) FILTER (WHERE status = 'complained') AS complained,
    count(*) FILTER (WHERE status = 'failed') AS failed,
    count(*) FILTER (WHERE status = 'suppressed') AS suppressed
  FROM messages
  WHERE created_at >= (SELECT since FROM period)
    AND test_stream IS NULL
    AND (sqlc.narg('channel')::text IS NULL OR channel = sqlc.narg('channel'))
    AND CASE sqlc.narg('source')::text
      WHEN 'broadcast' THEN broadcast_id IS NOT NULL
      WHEN 'journey' THEN journey_id IS NOT NULL
      WHEN 'api' THEN broadcast_id IS NULL AND journey_id IS NULL
      ELSE true
    END
  GROUP BY 1
)
SELECT
  (s.at AT TIME ZONE @timezone::text)::timestamptz AS at,
  coalesce(c.queued, 0)::bigint AS queued,
  coalesce(c.sent, 0)::bigint AS sent,
  coalesce(c.delivered, 0)::bigint AS delivered,
  coalesce(c.opened, 0)::bigint AS opened,
  coalesce(c.clicked, 0)::bigint AS clicked,
  coalesce(c.bounced, 0)::bigint AS bounced,
  coalesce(c.complained, 0)::bigint AS complained,
  coalesce(c.failed, 0)::bigint AS failed,
  coalesce(c.suppressed, 0)::bigint AS suppressed
FROM period
CROSS JOIN LATERAL generate_series(
  date_trunc(@unit::text, period.since AT TIME ZONE @timezone::text),
  now() AT TIME ZONE @timezone::text,
  ('1 ' || @unit::text)::interval
) AS s(at)
LEFT JOIN counts c ON c.at = s.at
ORDER BY s.at;

-- name: Release :execrows
UPDATE messages SET status = 'queued' WHERE id = $1 AND status = 'scheduled';

-- name: Cancel :one
UPDATE messages SET status = 'cancelled' WHERE id = $1 AND status = 'scheduled' RETURNING *;

-- name: SaveComposed :exec
UPDATE messages SET sender = $2, subject = $3 WHERE id = $1;

-- name: MarkSent :exec
UPDATE messages SET
  status = CASE WHEN status = 'queued' THEN 'sent' ELSE status END,
  sent_at = now(),
  provider_id = $2,
  subject = $3,
  mailer_id = $4,
  error = NULL
WHERE id = $1;

-- name: MarkStopped :exec
UPDATE messages SET status = @status, error = @error WHERE id = @id AND status = 'queued';

-- name: RecordError :exec
UPDATE messages SET error = $2 WHERE id = $1 AND status = 'queued';

-- name: CreateMessageEvent :execrows
INSERT INTO message_events (message_id, type, recipient, detail, bot, occurred_at)
SELECT m.id, @type, @recipient, left(@detail::text, 500), @bot, @occurred_at
FROM messages m
WHERE m.id = @message_id
ON CONFLICT DO NOTHING;

-- name: MessageEvents :many
SELECT * FROM message_events WHERE message_id = $1 ORDER BY occurred_at;

-- name: ApplyMessageEvent :one
UPDATE messages SET
  status = CASE
    WHEN @type::text IN ('bounced', 'complained', 'failed', 'suppressed') THEN @type::text
    WHEN (@type::text = 'delivered' OR @type::text = 'opened' AND channel = 'whatsapp')
      AND status IN ('queued', 'sent') THEN 'delivered'
    ELSE status
  END,
  error = CASE
    WHEN @type::text IN ('bounced', 'failed', 'suppressed') THEN @detail::text
    ELSE error
  END,
  delivered_at = CASE
    WHEN @type::text = 'delivered' OR @type::text = 'opened' AND channel = 'whatsapp'
      THEN coalesce(delivered_at, @occurred_at::timestamptz)
    ELSE delivered_at
  END,
  opened_at = CASE
    WHEN @type::text = 'opened' THEN coalesce(opened_at, @occurred_at::timestamptz)
    ELSE opened_at
  END,
  clicked_at = CASE
    WHEN @type::text = 'clicked' THEN coalesce(clicked_at, @occurred_at::timestamptz)
    ELSE clicked_at
  END
WHERE id = @id
  AND (@recipient::text = '' OR @recipient::text = ANY(addresses[1:cardinality(recipients)]))
RETURNING *;

-- name: DeleteOldBodies :exec
DELETE FROM message_bodies b USING messages m
WHERE m.id = b.message_id
  AND m.status NOT IN ('scheduled', 'queued')
  AND b.created_at < now() - make_interval(days => @days::int);

-- name: DeleteOldMessages :exec
DELETE FROM messages
WHERE created_at < now() - make_interval(days => @days::int) AND status <> 'scheduled';

-- name: Suppress :one
INSERT INTO suppressions (channel, recipient, reason) VALUES ($1, $2, $3)
ON CONFLICT (channel, recipient) DO UPDATE SET reason = CASE
  WHEN suppressions.reason = 'unsubscribed' THEN excluded.reason
  ELSE suppressions.reason
END
RETURNING *;

-- name: Suppressed :many
SELECT * FROM suppressions
WHERE channel = @channel
  AND recipient = ANY(@addresses::text[])
  AND (@marketing::boolean OR reason <> 'unsubscribed');

-- name: Unsuppress :execrows
DELETE FROM suppressions WHERE channel = $1 AND recipient = $2;

-- name: ListSuppressions :many
SELECT * FROM suppressions s
WHERE s.channel = @channel
  AND strpos(s.recipient, @search::text) > 0
  AND (sqlc.narg('reason')::text IS NULL OR s.reason = sqlc.narg('reason'))
  AND (@after::text = '' OR (s.created_at, s.recipient) < (
    SELECT last.created_at, last.recipient FROM suppressions last
    WHERE last.channel = @channel AND last.recipient = @after::text
  ))
ORDER BY s.created_at DESC, s.recipient DESC
LIMIT @lim;

-- name: MessageContacts :many
SELECT id, external_id, email FROM contacts
WHERE id = ANY(@ids::bigint[]) OR email = ANY(@emails::text[]);

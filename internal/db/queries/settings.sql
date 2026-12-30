-- name: Settings :one
SELECT * FROM settings;

-- name: UpdateSettings :one
UPDATE settings SET
  transactional_mailer = sqlc.narg('transactional_mailer'),
  transactional_from = @transactional_from,
  transactional_whatsapp = sqlc.narg('transactional_whatsapp'),
  transactional_push = sqlc.narg('transactional_push'),
  marketing_mailer = sqlc.narg('marketing_mailer'),
  marketing_from = @marketing_from,
  marketing_whatsapp = sqlc.narg('marketing_whatsapp'),
  marketing_push = sqlc.narg('marketing_push'),
  broadcast_share = @broadcast_share,
  marketing_gap_hours = @marketing_gap_hours,
  body_days = @body_days,
  message_days = @message_days,
  logo_url = @logo_url,
  dark_logo_url = @dark_logo_url,
  brand_color = @brand_color,
  organization_name = @organization_name,
  organization_address = @organization_address,
  timezone = @timezone,
  domains = @domains,
  utm_enabled = @utm_enabled,
  utm_source = @utm_source,
  utm_medium = @utm_medium
RETURNING *;

-- name: Mailers :many
SELECT * FROM mailers ORDER BY name;

-- name: Mailer :one
SELECT * FROM mailers WHERE id = $1;

-- name: MailerFor :one
SELECT m.* FROM settings s
JOIN mailers m ON m.id = CASE WHEN @marketing::boolean THEN s.marketing_mailer ELSE s.transactional_mailer END;

-- name: CreateMailer :one
WITH mailer AS (
  INSERT INTO mailers (name, config, secret, per_second, daily) VALUES ($1, $2, $3, $4, $5) RETURNING *
), used AS (
  UPDATE settings SET
    transactional_mailer = coalesce(transactional_mailer, (SELECT id FROM mailer)),
    marketing_mailer = coalesce(marketing_mailer, (SELECT id FROM mailer))
)
SELECT * FROM mailer;

-- name: UpdateMailer :one
UPDATE mailers SET name = $2, config = $3, secret = $4, per_second = $5, daily = $6, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: SaveMailerConfig :one
UPDATE mailers SET config = @config, updated_at = now()
WHERE id = @id AND updated_at = @updated_at
RETURNING *;

-- name: DeleteMailer :execrows
DELETE FROM mailers WHERE id = $1;

-- name: SentByMailer :one
SELECT coalesce(sum(cardinality(addresses)), 0)::bigint FROM messages
WHERE mailer_id = @mailer_id::bigint AND sent_at > now() - interval '1 day';

-- name: KnownTopic :one
SELECT EXISTS (SELECT 1 FROM mailers WHERE config -> 'ses' ->> 'topic_arn' = @arn::text);

-- name: UpdateBucket :exec
UPDATE settings SET bucket = @bucket, bucket_secret = @secret;

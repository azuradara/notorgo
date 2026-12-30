-- name: SaveTopic :one
INSERT INTO topics (name, subscribed, locales) VALUES ($1, $2, $3)
ON CONFLICT (name) DO UPDATE SET locales = excluded.locales
WHERE topics.subscribed = excluded.subscribed
RETURNING *;

-- name: ListTopics :many
SELECT * FROM topics ORDER BY name;

-- name: TopicExists :one
SELECT EXISTS (SELECT 1 FROM topics WHERE name = $1);

-- name: ContactByToken :one
SELECT * FROM contacts WHERE token = $1;

-- name: ContactTopics :many
SELECT t.name, t.locales, coalesce(s.subscribed, t.subscribed) AS subscribed, s.source, s.updated_at
FROM topics t
LEFT JOIN subscriptions s ON s.topic = t.name AND s.contact_id = @contact_id AND s.channel = @channel
ORDER BY t.name;

-- name: SaveSubscription :execrows
INSERT INTO subscriptions (contact_id, channel, topic, subscribed, source)
SELECT @contact_id, @channel, t.name, @subscribed, @source FROM topics t WHERE t.name = @topic
ON CONFLICT (contact_id, channel, topic) DO UPDATE SET
  subscribed = excluded.subscribed,
  source = excluded.source,
  updated_at = excluded.updated_at;

-- name: Unsubscribe :exec
UPDATE contacts SET unsubscribed_at = now(), unsubscribed_source = @source::text
WHERE id = @id AND unsubscribed_at IS NULL;

-- name: Resubscribe :exec
UPDATE contacts SET unsubscribed_at = NULL, unsubscribed_source = NULL WHERE id = $1;

-- name: Subscribed :one
SELECT (coalesce(s.subscribed, t.subscribed) AND NOT EXISTS (
  SELECT 1 FROM contacts same
  LEFT JOIN subscriptions choice
    ON choice.contact_id = same.id AND choice.channel = @channel AND choice.topic = t.name
  WHERE (
    same.id = c.id
    OR @channel <> 'whatsapp' AND same.email = c.email
    OR @channel = 'whatsapp' AND same.phone = c.phone
  ) AND (same.unsubscribed_at IS NOT NULL OR choice.subscribed = false)
))::boolean
FROM contacts c
JOIN topics t ON t.name = @topic
LEFT JOIN subscriptions s ON s.contact_id = c.id AND s.channel = @channel AND s.topic = t.name
WHERE c.id = @contact_id;

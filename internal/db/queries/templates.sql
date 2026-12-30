-- name: SaveTemplate :one
INSERT INTO templates (name) VALUES ($1)
ON CONFLICT (name) DO UPDATE SET updated_at = now()
RETURNING *;

-- name: DeleteTemplateLocales :many
DELETE FROM template_locales WHERE template_id = $1 RETURNING design IS NOT NULL AS built;

-- name: CreateTemplateLocale :exec
INSERT INTO template_locales (template_id, locale, subject, html, text, design) VALUES ($1, $2, $3, $4, $5, $6);

-- name: ListTemplates :many
SELECT
  t.*,
  array_agg(l.locale ORDER BY l.locale)::text[] AS locales,
  bool_or(l.design IS NOT NULL)::bool AS built
FROM templates t JOIN template_locales l ON l.template_id = t.id
GROUP BY t.id
ORDER BY t.name;

-- name: TemplateLocales :many
SELECT l.* FROM template_locales l JOIN templates t ON t.id = l.template_id
WHERE t.name = $1
ORDER BY l.locale;

-- name: TemplateInUse :one
SELECT (EXISTS (
  SELECT 1 FROM journeys j JOIN journey_versions v ON v.journey_id = j.id
  WHERE (
    j.status = 'active' AND v.version = j.version
    OR EXISTS (
      SELECT 1 FROM journey_runs r
      WHERE r.journey_id = v.journey_id AND r.version = v.version AND r.status = 'active'
    )
  ) AND CASE @channel::text
    WHEN 'whatsapp' THEN jsonb_path_exists(
      v.definition, '$.**.whatsapp.template ? (@ == $name)', jsonb_build_object('name', @name::text)
    )
    WHEN 'push' THEN jsonb_path_exists(
      v.definition, '$.**.push.template ? (@ == $name)', jsonb_build_object('name', @name::text)
    )
    ELSE jsonb_path_exists(
      v.definition, '$.**.send.template ? (@ == $name)', jsonb_build_object('name', @name::text)
    )
  END
) OR @channel::text = 'whatsapp' AND EXISTS (
  SELECT 1 FROM broadcasts b
  WHERE b.channel = 'whatsapp' AND b.template = @name::text AND b.status IN ('scheduled', 'sending', 'paused')
))::boolean;

-- name: DeleteTemplate :execrows
DELETE FROM templates WHERE name = $1;

-- name: TemplateTested :one
SELECT EXISTS (
  SELECT 1 FROM messages m
  WHERE m.channel = @channel::text
    AND m.type = @name::text
    AND m.test_stream IS NOT NULL
    AND m.created_at > CASE
      WHEN @channel::text = 'push' THEN (SELECT p.updated_at FROM push_templates p WHERE p.name = @name::text)
      ELSE (SELECT t.updated_at FROM templates t WHERE t.name = @name::text)
    END
);

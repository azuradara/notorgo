-- name: SaveSegment :execrows
INSERT INTO segments (name, conditions) VALUES ($1, $2)
ON CONFLICT (name) DO UPDATE SET conditions = excluded.conditions, updated_at = now()
WHERE (segments.conditions IS NULL) = (excluded.conditions IS NULL);

-- name: Segment :one
SELECT * FROM segments WHERE name = $1;

-- name: ListSegments :many
SELECT * FROM segments ORDER BY name;

-- name: AddSegmentContact :exec
INSERT INTO segment_contacts (segment_id, contact_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: AddSegmentContacts :exec
INSERT INTO segment_contacts (segment_id, contact_id)
SELECT @segment::bigint, unnest(@contacts::bigint[])
ON CONFLICT DO NOTHING;

-- name: RemoveSegmentContact :exec
DELETE FROM segment_contacts WHERE segment_id = $1 AND contact_id = $2;

-- name: DeleteSegment :execrows
DELETE FROM segments WHERE name = $1;

-- name: SegmentInUse :one
SELECT (EXISTS (
  SELECT 1 FROM segments s
  WHERE s.name <> @name::text
    AND jsonb_path_exists(s.conditions, '$.**.segment ? (@ == $name)', jsonb_build_object('name', @name::text))
) OR EXISTS (
  SELECT 1 FROM journeys j JOIN journey_versions v ON v.journey_id = j.id
  WHERE (
    j.status = 'active' AND v.version = j.version
    OR EXISTS (
      SELECT 1 FROM journey_runs r
      WHERE r.journey_id = v.journey_id AND r.version = v.version AND r.status = 'active'
    )
  ) AND jsonb_path_exists(v.definition, '$.**.segment ? (@ == $name)', jsonb_build_object('name', @name::text))
))::boolean;

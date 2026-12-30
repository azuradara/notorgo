-- +goose Up
CREATE VIEW event_names AS
WITH RECURSIVE names AS (
  (SELECT name FROM events ORDER BY name LIMIT 1)
  UNION ALL
  SELECT (SELECT e.name FROM events e WHERE e.name > n.name ORDER BY e.name LIMIT 1) FROM names n WHERE n.name IS NOT NULL
)
SELECT name FROM names WHERE name IS NOT NULL;

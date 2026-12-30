package journeys

import (
	"cmp"
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/segments"
)

var dueDays = map[string]string{
	"":      "x.date = x.target",
	once:    "x.date = x.target",
	monthly: "x.date <= x.target AND (x.date + make_interval(months => (extract(year FROM x.target) * 12 + extract(month FROM x.target) - extract(year FROM x.date) * 12 - extract(month FROM x.date))::int))::date = x.target",
	yearly:  "x.date <= x.target AND (x.date + make_interval(years => (extract(year FROM x.target) - extract(year FROM x.date))::int))::date = x.target",
}

type entry struct {
	ContactID int64
	ObjectID  *int64
}

func newMatches(
	ctx context.Context, tx pgx.Tx, segmentsSvc *segments.Service, journeyID string, d Definition,
) ([]entry, error) {
	from, args, scope := d.audience([]any{journeyID})
	where, args, err := segmentsSvc.With(tx).Compile(ctx, *d.Trigger.Conditions, scope, args...)
	if err != nil {
		return nil, err
	}

	samePair := "m.contact_id = n.id AND m.object_id IS NULL AND n.object_id IS NULL"
	if d.Object != "" {
		samePair = "m.contact_id = n.id AND m.object_id = n.object_id"
	}

	rows, _ := tx.Query(ctx, `WITH matched AS MATERIALIZED (SELECT c.id, l.object_id FROM `+from+` WHERE `+where+`),
		gone AS (DELETE FROM journey_matches m WHERE m.journey_id = $1 AND NOT EXISTS (SELECT 1 FROM matched n WHERE `+samePair+`))
		INSERT INTO journey_matches (journey_id, contact_id, object_id) SELECT $1, n.id, n.object_id FROM matched n
		WHERE NOT EXISTS (SELECT 1 FROM journey_matches m WHERE m.journey_id = $1 AND `+samePair+`)
		ON CONFLICT DO NOTHING RETURNING contact_id, object_id`, args...)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[entry])
}

func dueDates(
	ctx context.Context, tx pgx.Tx, segmentsSvc *segments.Service, journey db.Journey, d Definition,
) ([]entry, error) {
	date := d.Trigger.Date
	from, args, scope := d.audience([]any{
		journey.ID,
		journey.ActivatedAt,
		date.Attribute,
		cmp.Or(date.Time, "09:00"),
		date.Days,
		cmp.Or(d.Timezone, "UTC"),
		d.ContactTimezone,
	})

	where := "true"
	if d.Trigger.Conditions != nil {
		var err error
		where, args, err = segmentsSvc.With(tx).Compile(ctx, *d.Trigger.Conditions, scope, args...)
		if err != nil {
			return nil, err
		}
	}

	table := "c"
	if d.Object != "" {
		table = "o"
	}

	rows, _ := tx.Query(ctx, `WITH zones AS MATERIALIZED (SELECT name FROM pg_timezone_names)
		INSERT INTO journey_matches (journey_id, contact_id, object_id, day)
		SELECT $1, x.id, x.object_id, x.day FROM (
			SELECT c.id, l.object_id, z.zone, d.day, d.day - $5::int AS target, CASE WHEN pg_input_is_valid(v.value, 'timestamp') THEN CASE WHEN isfinite(v.value::timestamp) THEN v.value::timestamp::date END END AS date
			FROM `+from+`
			LEFT JOIN zones own ON $7::boolean AND own.name = c.attributes ->> 'timezone'
			CROSS JOIN LATERAL (SELECT coalesce(own.name, $6::text) AS zone) z
			CROSS JOIN LATERAL (SELECT ((now() AT TIME ZONE z.zone) - $4::text::interval)::date AS day) d
			CROSS JOIN LATERAL (SELECT CASE WHEN $3::text = 'created_at' THEN (`+table+`.created_at AT TIME ZONE z.zone)::text ELSE `+table+`.attributes ->> $3::text END AS value) v
			WHERE `+where+`
		) x
		WHERE (x.day + $4::text::time) AT TIME ZONE x.zone >= $2::timestamptz AND `+dueDays[date.Repeat]+`
		ON CONFLICT (journey_id, contact_id, object_id) DO UPDATE SET day = excluded.day WHERE coalesce(journey_matches.day < excluded.day, true)
		RETURNING contact_id, object_id`, args...)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[entry])
}

func (d Definition) audience(args []any) (string, []any, segments.Scope) {
	if d.Object == "" {
		return "contacts c CROSS JOIN (SELECT NULL::bigint AS object_id) l", args, segments.Everyone
	}

	args = append(args, d.Object)
	from := "relationships l JOIN contacts c ON c.id = l.contact_id JOIN objects o ON o.id = l.object_id AND o.type = " + segments.Placeholder(len(args)) + "::text"
	return from, args, segments.Pairs
}

func closeReachedGoals(
	ctx context.Context, tx pgx.Tx, segmentsSvc *segments.Service, d Definition, runIDs []string,
) error {
	if d.Goal == nil || onlyEvents(d.Goal.Conditions) {
		return nil
	}

	where, args, err := segmentsSvc.With(tx).Compile(ctx, sinceStart(d.Goal.Conditions), segments.Run, runIDs)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, "UPDATE journey_runs SET goal_open = false WHERE id IN (SELECT r.id FROM "+runTables+" WHERE r.id = ANY($1::uuid[]) AND "+where+")", args...)
	return err
}

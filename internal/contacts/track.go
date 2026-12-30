package contacts

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/azuradara/notorgo/internal/db"
)

const Queue = "events"

type EventInput struct {
	ID         *string        `json:"id,omitempty" minLength:"1" maxLength:"255" doc:"An event with an ID that was received in the last 30 days is ignored" example:"evt_9001"`
	Contact    Ref            `json:"contact"`
	Object     *ObjectRef     `json:"object,omitempty" doc:"The object that the event is about. It is created when the ID is new, and its type has to be saved first"`
	Name       string         `json:"name" minLength:"1" maxLength:"100" doc:"Event name, e.g. order_placed" example:"order_placed"`
	Data       map[string]any `json:"data,omitempty" example:"{\"order_id\":\"1042\",\"total\":249.5}"`
	OccurredAt *time.Time     `json:"occurred_at,omitempty" doc:"Defaults to now"`
	Backfill   bool           `json:"backfill,omitempty" doc:"Set to true for imported history. No journey is started by the event"`
}

type Tracked struct {
	EventIDs []int64 `json:"event_ids"`
}

func (Tracked) Kind() string { return "events_tracked" }

func (Tracked) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: Queue} }

func (s *Service) Track(ctx context.Context, events ...EventInput) error {
	for _, e := range events {
		if e.OccurredAt != nil && time.Until(*e.OccurredAt) > time.Hour {
			return huma.Error422UnprocessableEntity("occurred_at is in the future")
		}
	}

	byContact := slices.SortedStableFunc(slices.Values(events), func(a, b EventInput) int {
		return strings.Compare(a.Contact.ID, b.Contact.ID)
	})
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := addObjects(ctx, q, byContact); err != nil {
			return err
		}

		var ids []int64
		for _, e := range byContact {
			id, err := track(ctx, q, e)
			if err != nil {
				return err
			}

			if id != 0 && !e.Backfill {
				ids = append(ids, id)
			}
		}

		if len(ids) == 0 {
			return nil
		}

		_, err := s.jobs.InsertTx(ctx, tx, Tracked{EventIDs: ids}, nil)
		return err
	})
}

func addObjects(ctx context.Context, q *db.Queries, events []EventInput) error {
	var params db.AddObjectsParams
	for _, e := range events {
		if e.Object != nil {
			params.Types = append(params.Types, e.Object.Type)
			params.Ids = append(params.Ids, e.Object.ID)
		}
	}

	if len(params.Ids) == 0 {
		return nil
	}

	return db.UnknownType(q.AddObjects(ctx, params))
}

func track(ctx context.Context, q *db.Queries, input EventInput) (int64, error) {
	if input.ID != nil {
		claimed, err := q.ClaimEventID(ctx, *input.ID)
		if err != nil || claimed == 0 {
			return 0, err
		}
	}

	data, err := EncodeAttributes(input.Data)
	if err != nil {
		return 0, err
	}

	c, err := Save(ctx, q, input.Contact)
	if err != nil {
		return 0, err
	}

	params := db.CreateEventParams{ContactID: c.ID, Name: input.Name, Data: data, OccurredAt: input.OccurredAt}
	if input.Object != nil {
		params.ObjectType = &input.Object.Type
		params.Object = &input.Object.ID
	}

	return q.CreateEvent(ctx, params)
}

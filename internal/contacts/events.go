package contacts

import (
	"context"
	"encoding/json"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/db"
)

var ErrNoObject = huma.Error404NotFound("object not found")

type ObjectRef struct {
	Type string `json:"type" maxLength:"50" doc:"The name of an object type" example:"company"`
	ID   string `json:"id" minLength:"1" maxLength:"255" doc:"The ID of the object in your own system" example:"cmp_77"`
}

type Event struct {
	Name       string         `json:"name" example:"order_placed"`
	Data       map[string]any `json:"data" example:"{\"order_id\":\"1042\",\"total\":249.5}"`
	Object     *ObjectRef     `json:"object" doc:"The object that the event is about"`
	OccurredAt time.Time      `json:"occurred_at"`
	ReceivedAt time.Time      `json:"received_at" doc:"When notorgo received the event"`
}

type EventContact struct {
	ID    string  `json:"id" example:"usr_1042"`
	Email *string `json:"email" example:"ada@example.com"`
}

type LoggedEvent struct {
	ID      int64        `json:"id" example:"81204"`
	Contact EventContact `json:"contact"`
	Event
}

type EventFilter struct {
	Contact string    `query:"contact" maxLength:"255" doc:"The ID of a contact"`
	Type    string    `query:"object_type" maxLength:"50" doc:"The type of 'object'"`
	Object  string    `query:"object" maxLength:"255" doc:"The ID of an object. Needs 'object_type'"`
	Name    string    `query:"name" maxLength:"100"`
	From    time.Time `query:"from" doc:"Only events that occurred at this time or later"`
	To      time.Time `query:"to" doc:"Only events that occurred before this time"`
	After   int64     `query:"after" minimum:"0" doc:"The ID of the last event of the previous page"`
	Limit   int32     `query:"limit" minimum:"1" maximum:"100" default:"50"`
}

type EventActivity struct {
	At     time.Time        `json:"at"`
	Events map[string]int64 `json:"events" doc:"Events per name. A name without events is left out" example:"{\"order_placed\":120,\"sign_up\":14}"`
}

type EventName struct {
	Name           string    `json:"name" example:"order_placed"`
	Fields         []string  `json:"fields" doc:"The data fields of its 100 newest events" example:"[\"order_id\",\"total\"]"`
	LastOccurredAt time.Time `json:"last_occurred_at"`
}

func (s *Service) EventNames(ctx context.Context) ([]EventName, error) {
	rows, err := s.q.EventNames(ctx)
	return db.Map(rows, err, func(r db.EventNamesRow) EventName { return EventName(r) })
}

func (s *Service) Events(ctx context.Context, id, name string, limit int32) ([]Event, error) {
	c, err := s.Find(ctx, id)
	if err != nil {
		return nil, err
	}

	rows, err := s.q.ContactEvents(ctx, db.ContactEventsParams{ContactID: c.ID, Name: db.Optional(name), Lim: limit})
	return db.Try(rows, err, event)
}

func (s *Service) ListEvents(ctx context.Context, filter EventFilter) (db.Page[LoggedEvent], error) {
	contactID, err := s.contactID(ctx, filter.Contact)
	if err != nil {
		return db.Page[LoggedEvent]{}, err
	}

	objectID, err := s.objectID(ctx, filter.Type, filter.Object)
	if err != nil {
		return db.Page[LoggedEvent]{}, err
	}

	var until *time.Time
	if !filter.To.IsZero() {
		until = &filter.To
	}

	rows, err := s.q.ListEvents(ctx, db.ListEventsParams{
		Contact: contactID,
		Object:  objectID,
		Name:    db.Optional(filter.Name),
		Since:   filter.From,
		Until:   until,
		After:   filter.After,
		Lim:     filter.Limit + 1,
	})
	return db.NewPage(rows, err, filter.Limit, loggedEvent)
}

func (s *Service) Activity(ctx context.Context, contact string, days int, timezone string) ([]EventActivity, error) {
	contactID, err := s.contactID(ctx, contact)
	if err != nil {
		return nil, err
	}

	unit, since := db.Period(days)
	rows, err := s.q.EventActivity(ctx, db.EventActivityParams{Contact: contactID, Unit: unit, Timezone: timezone, Since: since})
	return db.Try(rows, db.Timezone(err), func(r db.EventActivityRow) (EventActivity, error) {
		activity := EventActivity{At: r.At}
		err := json.Unmarshal(r.Events, &activity.Events)
		return activity, err
	})
}

func (s *Service) contactID(ctx context.Context, id string) (*int64, error) {
	if id == "" {
		return nil, nil
	}

	c, err := s.Find(ctx, id)
	if err != nil {
		return nil, err
	}

	return &c.ID, nil
}

func (s *Service) objectID(ctx context.Context, kind, id string) (*int64, error) {
	if id == "" {
		return nil, nil
	}

	o, err := s.q.Object(ctx, db.ObjectParams{Type: kind, ExternalID: id})
	if err != nil {
		return nil, db.NoRows(err, ErrNoObject)
	}

	return &o.ID, nil
}

func loggedEvent(r db.ListEventsRow) (LoggedEvent, error) {
	e, err := event(db.ContactEventsRow{
		Name:       r.Name,
		Data:       r.Data,
		OccurredAt: r.OccurredAt,
		ReceivedAt: r.ReceivedAt,
		ObjectType: r.ObjectType,
		Object:     r.Object,
	})
	return LoggedEvent{ID: r.ID, Contact: EventContact{ID: r.Contact, Email: r.Email}, Event: e}, err
}

func event(r db.ContactEventsRow) (Event, error) {
	e := Event{Name: r.Name, OccurredAt: r.OccurredAt, ReceivedAt: r.ReceivedAt}
	if r.Object != nil {
		e.Object = &ObjectRef{Type: *r.ObjectType, ID: *r.Object}
	}

	err := json.Unmarshal(r.Data, &e.Data)
	return e, err
}

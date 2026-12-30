package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
)

func registerEvents(api huma.API, svc Services, scope scoped) {
	huma.Get(api, "/v1/contacts/{id}/events", func(ctx context.Context, in *struct {
		ID    string `path:"id" example:"usr_1042"`
		Name  string `query:"name" doc:"Only events with this name"`
		Limit int32  `query:"limit" minimum:"1" maximum:"100" default:"50"`
	},
	) (*list[contacts.Event], error) {
		return many(svc.Contacts.Events(ctx, in.ID, in.Name, in.Limit))
	}, scope(auth.Read, about("List the events of a contact", "The newest events are listed first.")))

	huma.Get(api, "/v1/events", func(ctx context.Context, in *contacts.EventFilter) (*object[db.Page[contacts.LoggedEvent]], error) {
		return one(svc.Contacts.ListEvents(ctx, *in))
	}, scope(auth.Read, about("List events", "The events of all contacts are sorted by `occurred_at`, and the newest ones are listed first.")))

	huma.Get(api, "/v1/events/activity", func(ctx context.Context, in *struct {
		Contact  string `query:"contact" maxLength:"255" doc:"The ID of a contact"`
		Days     int    `query:"days" minimum:"1" maximum:"365" default:"7" doc:"Counts are per hour up to 7 days and per day above"`
		Timezone string `query:"timezone" default:"UTC" doc:"Where a day starts, e.g. Africa/Casablanca"`
	},
	) (*list[contacts.EventActivity], error) {
		return many(svc.Contacts.Activity(ctx, in.Contact, in.Days, in.Timezone))
	}, scope(auth.Read, about("Count events over time", "")))

	huma.Post(api, "/v1/events/batch", func(ctx context.Context, in *struct {
		Body struct {
			Events []contacts.EventInput `json:"events" minItems:"1" maxItems:"1000"`
		}
	},
	) (*struct{}, error) {
		return none(svc.Contacts.Track(ctx, in.Body.Events...))
	}, scope(
		auth.Write,
		about("Send events", "Up to 1,000 events are saved together. When one of them is refused, none is saved."),
		accepted,
	))

	huma.Post(api, "/v1/events", func(ctx context.Context, in *struct {
		Body contacts.EventInput
	},
	) (*struct{}, error) {
		return none(svc.Contacts.Track(ctx, in.Body))
	}, scope(
		auth.Write,
		about("Send an event", "The contact is created or updated with the fields in `contact`. A journey that starts with this event is started."),
		accepted,
	))
}

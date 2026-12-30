package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/segments"
)

func registerContacts(api huma.API, svc Services, scope scoped) {
	huma.Put(api, "/v1/contacts/{id}", func(ctx context.Context, in *struct {
		ID   string `path:"id" minLength:"1" maxLength:"255" doc:"The ID of the user in your own system" example:"usr_1042"`
		Body contacts.Fields
	},
	) (*object[contacts.Contact], error) {
		return one(svc.Contacts.Save(ctx, contacts.Ref{ID: in.ID, Fields: in.Body}))
	}, scope(auth.Write, about("Save a contact", "The contact is created when the ID is new. A field that is left out or `null` is kept, and attributes are merged with the saved ones.")))

	huma.Get(api, "/v1/contacts", func(ctx context.Context, in *struct {
		Search string `query:"search" maxLength:"255" doc:"Parts of the email address, the ID, the phone number or the attributes 'name', 'first_name' and 'last_name'"`
		After  string `query:"after" maxLength:"255" doc:"The ID of the last contact of the previous page"`
		Limit  int32  `query:"limit" minimum:"1" maximum:"100" default:"50"`
	},
	) (*object[db.Page[contacts.Contact]], error) {
		return one(svc.Segments.Search(ctx, segments.Query{Search: in.Search}, in.After, in.Limit))
	}, scope(auth.Read, about("List contacts", "The newest contacts are listed first.")))

	huma.Get(api, "/v1/contacts/activity", func(ctx context.Context, in *struct {
		Days     int    `query:"days" minimum:"1" maximum:"365" default:"7" doc:"Counts are per hour up to 7 days and per day above"`
		Timezone string `query:"timezone" default:"UTC" doc:"Where a day starts, e.g. Africa/Casablanca"`
	},
	) (*list[contacts.ContactActivity], error) {
		return many(svc.Contacts.Created(ctx, in.Days, in.Timezone))
	}, scope(auth.Read, about("Count new contacts over time", "")))

	huma.Post(api, "/v1/contacts/search", func(ctx context.Context, in *struct {
		Body struct {
			segments.Query
			After string `json:"after,omitempty" maxLength:"255" doc:"The ID of the last contact of the previous page"`
			Limit int32  `json:"limit,omitempty" minimum:"1" maximum:"100" default:"50"`
		}
	},
	) (*object[db.Page[contacts.Contact]], error) {
		return one(svc.Segments.Search(ctx, in.Body.Query, in.Body.After, in.Body.Limit))
	}, scope(auth.Read, about("Search contacts", "Use the same `conditions` as in a segment, e.g. `{\"segment\": \"beta_testers\"}` for the contacts of a segment.")))

	huma.Get(api, "/v1/attributes", all(svc.Contacts.Attributes), scope(auth.Read, about("List attribute names", "You get the attribute names of the 1,000 newest contacts.")))

	huma.Get(api, "/v1/event-names", all(svc.Contacts.EventNames), scope(auth.Read, about("List event names", "You get the name of each event with the fields of its data.")))

	huma.Get(api, "/v1/contacts/{id}", func(ctx context.Context, in *struct {
		ID string `path:"id" example:"usr_1042"`
	},
	) (*object[contacts.Contact], error) {
		return one(svc.Contacts.Get(ctx, in.ID))
	}, scope(auth.Read, about("Get a contact", "")))
}

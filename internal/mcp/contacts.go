package mcp

import (
	"context"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/azuradara/notorgo/internal/api"
	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/segments"
)

type previewInput struct {
	Conditions segments.Condition `json:"conditions"`
}

type searchInput struct {
	segments.Query
	After string `json:"after,omitempty" doc:"The ID of the last contact of the previous page"`
}

type contactInput struct {
	ID string `json:"id"`
}

type eventsInput struct {
	ContactID string `json:"contact_id"`
	Name      string `json:"name,omitempty" doc:"Only events with this name"`
}

func addContactTools(s *sdk.Server, svc api.Services) {
	add(s, auth.Read, "list_segments",
		"List the segments with their conditions. One without conditions is a manual segment, which holds the contacts that were added to it.",
		all(svc.Segments.List))

	add(s, auth.Read, "preview_segment",
		"Count the contacts that match conditions and get the first 10. Use it before save_segment.",
		func(ctx context.Context, in previewInput) (segments.Preview, error) {
			return svc.Segments.Preview(ctx, segments.Query{Conditions: &in.Conditions})
		})

	add(s, auth.Write, "save_segment", "Create or replace a segment", svc.Segments.Save)

	add(s, auth.Read, "list_contacts",
		"List 50 contacts who match, newest first",
		func(ctx context.Context, in searchInput) (db.Page[contacts.Contact], error) {
			return svc.Segments.Search(ctx, in.Query, in.After, 50)
		})

	add(s, auth.Read, "get_contact",
		"Get a contact by its ID",
		func(ctx context.Context, in contactInput) (contacts.Contact, error) {
			return svc.Contacts.Get(ctx, in.ID)
		})

	add(s, auth.Read, "list_contact_events",
		"List the last 50 events of a contact",
		func(ctx context.Context, in eventsInput) (list[contacts.Event], error) {
			return wrap(svc.Contacts.Events(ctx, in.ContactID, in.Name, 50))
		})

	add(s, auth.Read, "list_event_names",
		"List the names of the events with their data fields",
		all(svc.Contacts.EventNames))
}

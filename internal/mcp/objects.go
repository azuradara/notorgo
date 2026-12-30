package mcp

import (
	"context"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/azuradara/notorgo/internal/api"
	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/objects"
)

type objectsInput struct {
	Type   string `json:"type"`
	Search string `json:"search,omitempty" doc:"Start of the ID or of the attribute name"`
	After  string `json:"after,omitempty" doc:"The ID of the last object of the previous page"`
}

type objectContactsInput struct {
	contacts.ObjectRef
	After string `json:"after,omitempty" doc:"The ID of the last contact of the previous page"`
}

type contactObjectsInput struct {
	ContactID string `json:"contact_id"`
	Type      string `json:"type"`
	After     string `json:"after,omitempty" doc:"The ID of the last object of the previous page"`
}

func addObjectTools(s *sdk.Server, svc api.Services) {
	add(s, auth.Read, "list_object_types",
		"List the object types with the attribute names of their objects and relationships",
		all(svc.Objects.Types))

	add(s, auth.Write, "save_object_type", "Create an object type or change its label", svc.Objects.SaveType)

	add(s, auth.Read, "list_objects",
		"List 50 objects of a type, newest first. Search by the start of the ID or of the attribute name.",
		func(ctx context.Context, in objectsInput) (db.Page[objects.Object], error) {
			return svc.Objects.List(ctx, in.Type, in.Search, in.After, 50)
		})

	add(s, auth.Read, "get_object", "Get an object by its type and ID", svc.Objects.Get)

	add(s, auth.Read, "list_object_contacts",
		"List 50 contacts of an object with the attributes of each relationship",
		func(ctx context.Context, in objectContactsInput) (db.Page[objects.RelatedContact], error) {
			return svc.Objects.Contacts(ctx, in.ObjectRef, in.After, 50)
		})

	add(s, auth.Read, "list_contact_objects",
		"List 50 objects of a contact with the attributes of each relationship",
		func(ctx context.Context, in contactObjectsInput) (db.Page[objects.RelatedObject], error) {
			return svc.Objects.ListForContact(ctx, in.ContactID, in.Type, in.After, 50)
		})
}

package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/objects"
)

type ObjectPath struct {
	Type string `path:"type" maxLength:"50" doc:"The name of an object type" example:"company"`
	ID   string `path:"id" minLength:"1" maxLength:"255" doc:"The ID of the object in your own system" example:"cmp_77"`
}

func (p ObjectPath) ref() contacts.ObjectRef { return contacts.ObjectRef(p) }

func registerObjects(api huma.API, svc Services, scope scoped) {
	huma.Get(api, "/v1/object-types", all(svc.Objects.Types), scope(auth.Read, about("List object types", "")))

	huma.Put(api, "/v1/object-types/{name}", func(ctx context.Context, in *struct {
		Name string `path:"name" minLength:"1" maxLength:"50" pattern:"^[a-z][a-z0-9_]*$" example:"company"`
		Body objects.TypeFields
	},
	) (*object[objects.Type], error) {
		return one(svc.Objects.SaveType(ctx, objects.Type{Name: in.Name, TypeFields: in.Body}))
	}, scope(auth.Write, about("Save an object type", "The type is created when the name is new.")))

	huma.Delete(api, "/v1/object-types/{name}", func(ctx context.Context, in *struct {
		Name string `path:"name" example:"company"`
	},
	) (*struct{}, error) {
		return none(svc.Objects.DeleteType(ctx, in.Name))
	}, scope(auth.Write, about("Delete an object type", "A type that still has objects cannot be deleted.")))

	huma.Post(api, "/v1/objects/batch", func(ctx context.Context, in *struct {
		Body struct {
			Objects []objects.ObjectInput `json:"objects" minItems:"1" maxItems:"1000"`
		}
	},
	) (*struct{}, error) {
		return none(svc.Objects.Save(ctx, in.Body.Objects...))
	}, scope(
		auth.Write,
		about("Save objects", "Up to 1,000 objects are saved together. When one of them is refused, none is saved."),
		large,
	))

	huma.Get(api, "/v1/objects/{type}", func(ctx context.Context, in *struct {
		Type   string `path:"type" example:"company"`
		Search string `query:"search" maxLength:"255" doc:"Start of the ID or of the attribute 'name'"`
		After  string `query:"after" maxLength:"255" doc:"The ID of the last object of the previous page"`
		Limit  int32  `query:"limit" minimum:"1" maximum:"100" default:"50"`
	},
	) (*object[db.Page[objects.Object]], error) {
		return one(svc.Objects.List(ctx, in.Type, in.Search, in.After, in.Limit))
	}, scope(auth.Read, about("List objects", "")))

	huma.Get(api, "/v1/objects/{type}/{id}", func(ctx context.Context, in *ObjectPath) (*object[objects.Object], error) {
		return one(svc.Objects.Get(ctx, in.ref()))
	}, scope(auth.Read, about("Get an object", "")))

	huma.Put(api, "/v1/objects/{type}/{id}", func(ctx context.Context, in *struct {
		ObjectPath
		Body objects.ObjectFields
	},
	) (*object[objects.Object], error) {
		if err := svc.Objects.Save(ctx, objects.ObjectInput{ObjectRef: in.ref(), ObjectFields: in.Body}); err != nil {
			return nil, Internal(err)
		}

		return one(svc.Objects.Get(ctx, in.ref()))
	}, scope(auth.Write, about("Save an object", "The object is created when the ID is new. Attributes are merged with the saved ones.")))

	huma.Delete(api, "/v1/objects/{type}/{id}", func(ctx context.Context, in *ObjectPath) (*struct{}, error) {
		return none(svc.Objects.Delete(ctx, in.ref()))
	}, scope(auth.Write, about("Delete an object", "Its relationships are deleted too. Its events stay on the contacts.")))

	huma.Get(api, "/v1/objects/{type}/{id}/contacts", func(ctx context.Context, in *struct {
		ObjectPath
		After string `query:"after" maxLength:"255" doc:"The ID of the last contact of the previous page"`
		Limit int32  `query:"limit" minimum:"1" maximum:"100" default:"50"`
	},
	) (*object[db.Page[objects.RelatedContact]], error) {
		return one(svc.Objects.Contacts(ctx, in.ref(), in.After, in.Limit))
	}, scope(auth.Read, about("List the contacts of an object", "")))

	huma.Put(api, "/v1/objects/{type}/{id}/contacts/{contact}", func(ctx context.Context, in *struct {
		ObjectPath
		Contact string `path:"contact" minLength:"1" maxLength:"255" doc:"The ID of a contact. The contact is created when the ID is new" example:"usr_1042"`
		Body    struct {
			Attributes map[string]any `json:"attributes,omitempty" doc:"Attributes of the relationship. They replace the saved ones" example:"{\"role\":\"admin\"}"`
		}
	},
	) (*struct{}, error) {
		return none(svc.Objects.Relate(ctx, in.ref(), objects.Member{ID: in.Contact, Attributes: in.Body.Attributes}))
	}, scope(auth.Write, about("Relate a contact to an object", "The other relationships of the object are kept.")))

	huma.Delete(api, "/v1/objects/{type}/{id}/contacts/{contact}", func(ctx context.Context, in *struct {
		ObjectPath
		Contact string `path:"contact" example:"usr_1042"`
	},
	) (*struct{}, error) {
		return none(svc.Objects.Unrelate(ctx, in.ref(), in.Contact))
	}, scope(auth.Write, about("Delete a relationship", "")))

	huma.Get(api, "/v1/contacts/{id}/objects/{type}", func(ctx context.Context, in *struct {
		ID    string `path:"id" example:"usr_1042"`
		Type  string `path:"type" example:"company"`
		After string `query:"after" maxLength:"255" doc:"The ID of the last object of the previous page"`
		Limit int32  `query:"limit" minimum:"1" maximum:"100" default:"50"`
	},
	) (*object[db.Page[objects.RelatedObject]], error) {
		return one(svc.Objects.ListForContact(ctx, in.ID, in.Type, in.After, in.Limit))
	}, scope(auth.Read, about("List the objects of a contact", "")))
}

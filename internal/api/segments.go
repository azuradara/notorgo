package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/segments"
)

type segmentContactPath struct {
	Name string `path:"name" example:"beta_testers"`
	ID   string `path:"id" example:"usr_1042"`
}

func registerSegments(api huma.API, svc Services, scope scoped) {
	huma.Get(api, "/v1/segments", all(svc.Segments.List), scope(auth.Read, about("List segments", "")))

	huma.Get(api, "/v1/segments/{name}", func(ctx context.Context, in *struct {
		Name string `path:"name" example:"active_customers"`
	},
	) (*object[segments.Segment], error) {
		return one(svc.Segments.Get(ctx, in.Name))
	}, scope(auth.Read, about("Get a segment", "")))

	huma.Put(api, "/v1/segments/{name}", func(ctx context.Context, in *struct {
		Name string `path:"name" minLength:"1" maxLength:"100" pattern:"^[a-z0-9_]+$" example:"active_customers"`
		Body struct {
			Conditions *segments.Condition `json:"conditions,omitempty" doc:"Leave it out for a manual segment, where you add the contacts yourself"`
		}
	},
	) (*object[segments.Segment], error) {
		return one(svc.Segments.Save(ctx, segments.Segment{Name: in.Name, Conditions: in.Body.Conditions}))
	}, scope(auth.Write, about("Save a segment", "The segment is created when the name is new. A change applies to the journeys and the segments that use it. A manual segment cannot get conditions later.")))

	huma.Delete(api, "/v1/segments/{name}", func(ctx context.Context, in *struct {
		Name string `path:"name" example:"active_customers"`
	},
	) (*struct{}, error) {
		return none(svc.Segments.Delete(ctx, in.Name))
	}, scope(auth.Write, about("Delete a segment", "A segment that is used in a journey or in another segment cannot be deleted.")))

	huma.Put(api, "/v1/segments/{name}/contacts/{id}", func(ctx context.Context, in *segmentContactPath) (*struct{}, error) {
		return none(svc.Segments.Add(ctx, in.Name, in.ID))
	}, scope(auth.Write, about("Add a contact to a manual segment", "A journey that starts when contacts match this segment is started for the contact.")))

	huma.Delete(api, "/v1/segments/{name}/contacts/{id}", func(ctx context.Context, in *segmentContactPath) (*struct{}, error) {
		return none(svc.Segments.Remove(ctx, in.Name, in.ID))
	}, scope(auth.Write, about("Remove a contact from a manual segment", "")))

	huma.Post(api, "/v1/segments/preview", byBody(svc.Segments.Preview), scope(auth.Read, about("Count contacts", "You get the number of contacts who match and the first 10 of them. No segment is saved.")))
}

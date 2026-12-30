package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/journeys"
)

func registerJourneys(api huma.API, svc Services, scope scoped) {
	huma.Get(api, "/v1/journeys", func(ctx context.Context, in *struct {
		After string `query:"after" format:"uuid" doc:"The ID of the last journey of the previous page"`
		Limit int32  `query:"limit" minimum:"1" maximum:"100" default:"50"`
	},
	) (*object[db.Page[journeys.Journey]], error) {
		return one(svc.Journeys.List(ctx, in.After, in.Limit))
	}, scope(auth.Read, about("List journeys", "")))

	huma.Post(api, "/v1/journeys", byBody(svc.Journeys.Create), scope(auth.Write, about("Create a journey", "The journey is saved as a draft.")))

	huma.Get(api, "/v1/journeys/activity", func(ctx context.Context, in *struct {
		Days     int    `query:"days" minimum:"1" maximum:"365" default:"30" doc:"Entries are per hour up to 7 days and per day above"`
		Timezone string `query:"timezone" default:"UTC" doc:"Where a day starts, e.g. Africa/Casablanca"`
	},
	) (*list[journeys.Trend], error) {
		return many(svc.Journeys.Activity(ctx, in.Days, in.Timezone))
	}, scope(auth.Read, about("Compare journeys", "You get the entries, the messages and the goal of every journey that was published.")))

	huma.Get(api, "/v1/journeys/{id}", byID(svc.Journeys.Get), scope(
		auth.Read,
		about("Get a journey", "You get the journey with the numbers of each step."),
		shown(map[string]any{"status": "active", "version": 1, "published_at": "2026-01-31T09:00:00Z"}),
	))

	huma.Put(api, "/v1/journeys/{id}", func(ctx context.Context, in *struct {
		ID   string `path:"id" format:"uuid"`
		Body journeys.Plan
	},
	) (*object[journeys.Journey], error) {
		return one(svc.Journeys.Update(ctx, in.ID, in.Body))
	}, scope(auth.Write, about("Update a journey", "Contacts are not affected until the journey is published again.")))

	huma.Delete(api, "/v1/journeys/{id}", func(ctx context.Context, in *uuidPath) (*struct{}, error) {
		return none(svc.Journeys.Delete(ctx, in.ID))
	}, scope(auth.Write, about("Delete a journey", "A journey that was published cannot be deleted.")))

	huma.Get(api, "/v1/journeys/{id}/check", byID(svc.Journeys.Check), scope(auth.Read, about("Check a journey", "You get the problems and the links of its messages.")))

	huma.Post(api, "/v1/journeys/{id}/publish", byID(svc.Journeys.Publish), scope(
		auth.Send,
		about("Publish a journey", "Contacts who are in the journey stay on the version they started with."),
		shown(map[string]any{"status": "active", "version": 1, "published_at": "2026-01-31T09:00:00Z"}),
	))

	huma.Post(api, "/v1/journeys/{id}/discard", byID(svc.Journeys.Discard), scope(
		auth.Write,
		about("Discard changes", "The definition goes back to the published version. The name is kept."),
		shown(map[string]any{
			"status":       "active",
			"version":      1,
			"changed":      false,
			"published_at": "2026-01-31T09:00:00Z",
		}),
	))

	huma.Post(api, "/v1/journeys/{id}/stop", func(ctx context.Context, in *struct {
		ID   string `path:"id" format:"uuid"`
		Body struct {
			CancelRuns bool `json:"cancel_runs,omitempty" doc:"Contacts in the journey leave at once. They finish it by default"`
		}
	},
	) (*object[journeys.Journey], error) {
		return one(svc.Journeys.Stop(ctx, in.ID, in.Body.CancelRuns))
	}, scope(
		auth.Send,
		about("Stop a journey", "No contact enters a stopped journey."),
		shown(map[string]any{
			"status":       "stopped",
			"version":      1,
			"published_at": "2026-01-31T09:00:00Z",
		}),
	))

	huma.Get(api, "/v1/journeys/{id}/runs", func(ctx context.Context, in *struct {
		ID string `path:"id" format:"uuid"`
		journeys.RunFilter
	},
	) (*object[db.Page[journeys.Run]], error) {
		return one(svc.Journeys.Runs(ctx, in.ID, in.RunFilter))
	}, scope(auth.Read, about("List runs", "A run is one entry of a contact in the journey.")))

	huma.Get(api, "/v1/contacts/{id}/journey-runs", func(ctx context.Context, in *struct {
		ID    string `path:"id" example:"usr_1042"`
		After string `query:"after" format:"uuid" doc:"The ID of the last run of the previous page"`
		Limit int32  `query:"limit" minimum:"1" maximum:"100" default:"50"`
	},
	) (*object[db.Page[journeys.ContactRun]], error) {
		return one(svc.Journeys.ContactRuns(ctx, in.ID, in.After, in.Limit))
	}, scope(auth.Read, about("List the runs of a contact", "You get every journey that the contact entered, and the newest entry is listed first.")))

	huma.Get(api, "/v1/objects/{type}/{id}/journey-runs", func(ctx context.Context, in *struct {
		ObjectPath
		After string `query:"after" format:"uuid" doc:"The ID of the last run of the previous page"`
		Limit int32  `query:"limit" minimum:"1" maximum:"100" default:"50"`
	},
	) (*object[db.Page[journeys.ContactRun]], error) {
		return one(svc.Journeys.ObjectRuns(ctx, in.ref(), in.After, in.Limit))
	}, scope(auth.Read, about("List the runs of an object", "You get the runs of journeys that are run for each object of this type, and the newest entry is listed first.")))

	huma.Get(api, "/v1/journey-runs/{id}", byID(svc.Journeys.Run), scope(auth.Read, about("Get a run", "You get each step that the contact entered.")))
}

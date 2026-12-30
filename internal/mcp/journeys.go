package mcp

import (
	"cmp"
	"context"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/azuradara/notorgo/internal/api"
	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/journeys"
)

type journeyPage struct {
	After string `json:"after,omitempty" pattern:"^[0-9a-f-]{36}$" doc:"The ID of the last journey of the previous page"`
}

type journeyInput struct {
	ID string `json:"id,omitempty" pattern:"^[0-9a-f-]{36}$" doc:"Set it to change a journey"`
	journeys.Plan
}

type stopInput struct {
	ID         string `json:"id" pattern:"^[0-9a-f-]{36}$"`
	CancelRuns bool   `json:"cancel_runs,omitempty" doc:"Contacts in the journey leave at once. They finish it by default"`
}

type runsInput struct {
	JourneyID string `json:"journey_id" pattern:"^[0-9a-f-]{36}$"`
	journeys.RunFilter
}

type contactRunsInput struct {
	ContactID string `json:"contact_id"`
	After     string `json:"after,omitempty" pattern:"^[0-9a-f-]{36}$" doc:"The ID of the last run of the previous page"`
}

func addJourneyTools(s *sdk.Server, svc api.Services) {
	add(s, auth.Read, "list_journeys",
		"List 50 journeys, newest first",
		func(ctx context.Context, in journeyPage) (db.Page[journeys.Journey], error) {
			return svc.Journeys.List(ctx, in.After, 50)
		})

	add(s, auth.Read, "get_journey",
		"Get a journey with the number of contacts and the message stats of each step",
		byID(svc.Journeys.Get))

	add(s, auth.Write, "save_journey",
		"Create a journey, or change one with its ID. Nothing is sent until it is published.",
		func(ctx context.Context, in journeyInput) (journeys.Journey, error) {
			if in.ID == "" {
				return svc.Journeys.Create(ctx, in.Plan)
			}

			return svc.Journeys.Update(ctx, in.ID, in.Plan)
		})

	add(s, auth.Read, "check_journey",
		"Find problems in the messages of a journey. Use it before publish_journey and tell the user about them.",
		byID(svc.Journeys.Check))

	add(s, auth.Send, "publish_journey",
		"Check a journey and start it. Ask the user first.",
		byID(svc.Journeys.Publish))

	add(s, auth.Write, "discard_journey_changes",
		"Set the definition of a journey back to the published version. Ask the user first, since the changes are lost.",
		byID(svc.Journeys.Discard))

	add(s, auth.Send, "stop_journey",
		"Stop a journey for new contacts",
		func(ctx context.Context, in stopInput) (journeys.Journey, error) {
			return svc.Journeys.Stop(ctx, in.ID, in.CancelRuns)
		})

	add(s, auth.Read, "list_journey_runs",
		"List the contacts who entered a journey, newest first",
		func(ctx context.Context, in runsInput) (db.Page[journeys.Run], error) {
			in.Limit = cmp.Or(in.Limit, 50)
			return svc.Journeys.Runs(ctx, in.JourneyID, in.RunFilter)
		})

	add(s, auth.Read, "list_contact_journeys",
		"List the journeys a contact entered, newest first",
		func(ctx context.Context, in contactRunsInput) (db.Page[journeys.ContactRun], error) {
			return svc.Journeys.ContactRuns(ctx, in.ContactID, in.After, 50)
		})

	add(s, auth.Read, "get_journey_run",
		"Get the steps a contact went through in a journey, with their messages",
		byID(svc.Journeys.Run))
}

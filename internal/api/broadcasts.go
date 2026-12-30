package api

import (
	"context"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/broadcasts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/messages"
)

func registerBroadcasts(api huma.API, svc Services, scope scoped) {
	huma.Get(api, "/v1/broadcasts", func(ctx context.Context, in *broadcasts.Filter) (*object[db.Page[broadcasts.Broadcast]], error) {
		return one(svc.Broadcasts.List(ctx, *in))
	}, scope(auth.Read, about("List broadcasts", "")))

	huma.Post(api, "/v1/broadcasts", byBody(svc.Broadcasts.Create), scope(auth.Write, about("Create a broadcast", "The broadcast is saved as a draft.")))

	huma.Get(api, "/v1/broadcasts/{id}", byID(svc.Broadcasts.Get), scope(
		auth.Read,
		about("Get a broadcast", "You get the broadcast with its stats."),
		shown(map[string]any{
			"status":      "sent",
			"recipients":  1200,
			"send_at":     "2026-01-31T09:00:00Z",
			"started_at":  "2026-01-31T09:00:00Z",
			"finished_at": "2026-01-31T09:04:00Z",
		}),
	))

	huma.Put(api, "/v1/broadcasts/{id}", func(ctx context.Context, in *struct {
		ID   string `path:"id" format:"uuid"`
		Body broadcasts.Draft
	},
	) (*object[broadcasts.Broadcast], error) {
		return one(svc.Broadcasts.Update(ctx, in.ID, in.Body))
	}, scope(auth.Write, about("Update a broadcast", "Only a draft can be changed.")))

	huma.Delete(api, "/v1/broadcasts/{id}", func(ctx context.Context, in *uuidPath) (*struct{}, error) {
		return none(svc.Broadcasts.Delete(ctx, in.ID))
	}, scope(auth.Write, about("Delete a broadcast", "Only a draft can be deleted.")))

	huma.Get(api, "/v1/broadcasts/{id}/preview", byID(svc.Broadcasts.Preview), scope(auth.Read, about("Preview a broadcast", "The message is filled in for one contact of the segment.")))

	huma.Get(api, "/v1/broadcasts/{id}/check", byID(svc.Broadcasts.Check), scope(auth.Read, about("Check a broadcast", "You get the problems of its message, and the links of an email.")))

	huma.Post(api, "/v1/broadcasts/{id}/test", func(ctx context.Context, in *struct {
		ID   string `path:"id" format:"uuid"`
		Body struct {
			To        messages.Addresses `json:"to,omitempty" doc:"Only for email, where it is required" example:"\"ada@example.com\""`
			ContactID string             `json:"contact_id,omitempty" doc:"The message is filled in for this contact. Defaults to the first one who would get the broadcast. Required for push, where the test is sent to the devices of this contact"`
		}
	},
	) (*object[messages.Message], error) {
		return one(svc.Broadcasts.SendTest(ctx, in.ID, in.Body.ContactID, in.Body.To))
	}, scope(
		auth.Test,
		about("Send a test of a broadcast", "A test of an email is only sent to addresses on the email domains in the settings, and a test notification to a contact with such an address. A WhatsApp broadcast has no test."),
		shown(map[string]any{
			"test":     true,
			"type":     "monthly_news",
			"subject":  "[Test] News for January",
			"metadata": map[string]any{},
		}),
	))

	huma.Post(api, "/v1/broadcasts/{id}/send", func(ctx context.Context, in *struct {
		ID   string `path:"id" format:"uuid"`
		Body struct {
			SendAt *time.Time `json:"send_at,omitempty" doc:"Defaults to now"`
		}
	},
	) (*object[broadcasts.Broadcast], error) {
		return one(svc.Broadcasts.Send(ctx, in.ID, in.Body.SendAt))
	}, scope(
		auth.Send,
		about("Send a broadcast", "The broadcast is sent now or at `send_at`. Its recipients are fixed when sending starts, and so is the template of an email or a notification. A WhatsApp broadcast to more contacts than the messaging limit allows is refused."),
		shown(map[string]any{"status": "scheduled", "send_at": "2026-02-01T09:00:00Z"}),
	))

	huma.Post(api, "/v1/broadcasts/{id}/pause", byID(svc.Broadcasts.Pause), scope(
		auth.Send,
		about("Pause a broadcast", "Messages that are already in the queue are sent after the resume."),
		shown(map[string]any{"status": "paused"}),
	))

	huma.Post(api, "/v1/broadcasts/{id}/resume", byID(svc.Broadcasts.Resume), scope(
		auth.Send,
		about("Resume a broadcast", ""),
		shown(map[string]any{"status": "sending"}),
	))

	huma.Post(api, "/v1/broadcasts/{id}/cancel", byID(svc.Broadcasts.Cancel), scope(
		auth.Send,
		about("Cancel a broadcast", "A scheduled broadcast is set back to draft. A broadcast that is sending or paused is stopped and cannot be resumed."),
		shown(map[string]any{"status": "cancelled"}),
	))
}

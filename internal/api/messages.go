package api

import (
	"context"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/messages"
)

func registerMessages(api huma.API, svc Services, scope scoped) {
	huma.Post(api, "/v1/messages", func(ctx context.Context, in *struct {
		Key  string `header:"Idempotency-Key" maxLength:"255" doc:"The first message is returned when the same request is sent again. A different request with the same key is refused with a 409"`
		Body messages.Input
	},
	) (*object[messages.Message], error) {
		in.Body.Key = in.Key
		return one(svc.Messages.Send(ctx, in.Body))
	}, scope(
		auth.Send,
		about("Send a message", "The message is saved and then sent in the background. Send a `template` with its `data`, or a `subject` with `html` or `text`, or the `push` notification. A message without `topic` is transactional. On WhatsApp, a message with `topic` uses the marketing number and a marketing template, and one without it uses the transactional number and a utility template. A push notification is sent to every device that the contact has when it is sent. It is refused with a 410 when the contact has no device."),
		accepted,
		maxBody(messages.MaxBytes),
		readTimeout(30*time.Second),
	))

	huma.Post(api, "/v1/messages/test", byBody(svc.Messages.SendTest), scope(
		auth.Test,
		about("Send a test", "The subject starts with `[Test]`. A test is only sent to addresses on the email domains in the settings and is left out of the stats."),
		shown(map[string]any{
			"test":     true,
			"subject":  "[Test] Order 1042 is on its way",
			"metadata": map[string]any{},
		}),
		accepted,
	))

	huma.Post(api, "/v1/messages/{id}/cancel", byID(svc.Messages.Cancel), scope(
		auth.Send,
		about("Cancel a message", "Only a message with the status `scheduled` can be cancelled."),
		shown(map[string]any{"status": "cancelled", "send_at": "2026-02-01T09:00:00Z"}),
	))

	huma.Get(api, "/v1/messages", func(ctx context.Context, in *messages.Filter) (*object[db.Page[messages.Message]], error) {
		return one(svc.Messages.List(ctx, *in))
	}, scope(auth.Read, about("List messages", "The newest messages are listed first.")))

	huma.Get(api, "/v1/messages/stats", func(ctx context.Context, in *struct {
		Days   int    `query:"days" minimum:"1" maximum:"365" default:"7" doc:"Messages that were created in this many days"`
		Source string `query:"source" enum:"api,broadcast,journey" doc:"What created the messages"`
	},
	) (*list[messages.Stats], error) {
		return many(svc.Messages.Stats(ctx, in.Days, in.Source))
	}, scope(auth.Read, about("Count messages by type", "")))

	huma.Get(api, "/v1/messages/activity", func(ctx context.Context, in *struct {
		Days     int    `query:"days" minimum:"1" maximum:"365" default:"7" doc:"Counts are per hour up to 7 days and per day above"`
		Timezone string `query:"timezone" default:"UTC" doc:"Where a day starts, e.g. Africa/Casablanca"`
		Source   string `query:"source" enum:"api,broadcast,journey" doc:"What created the messages"`
		Channel  string `query:"channel" enum:"email,whatsapp,push"`
	},
	) (*list[messages.Activity], error) {
		return many(svc.Messages.Activity(ctx, in.Days, in.Timezone, in.Source, in.Channel))
	}, scope(auth.Read, about("Count messages over time", "")))

	huma.Get(api, "/v1/messages/{id}", byID(svc.Messages.Get), scope(
		auth.Read,
		about("Get a message", "You get the content of the message and its delivery events."),
		shown(map[string]any{
			"status":       "delivered",
			"sent_at":      "2026-01-31T09:00:01Z",
			"delivered_at": "2026-01-31T09:00:03Z",
		}),
	))
}

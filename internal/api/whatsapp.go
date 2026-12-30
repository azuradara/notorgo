package api

import (
	"context"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/whatsapp"
)

func registerWhatsApp(api huma.API, svc Services, scope scoped) {
	huma.Get(api, "/v1/whatsapp/templates", all(svc.WhatsApp.Templates), scope(auth.Read, about("List WhatsApp templates", "You get the utility templates of the transactional number and the marketing templates of the marketing number. They are read from Meta every 10 minutes.")))

	huma.Post(api, "/v1/whatsapp/templates/sync", func(ctx context.Context, _ *struct{}) (*list[whatsapp.WhatsAppTemplate], error) {
		if err := svc.WhatsApp.Sync(ctx); err != nil {
			return nil, Internal(err)
		}

		return many(svc.WhatsApp.Templates(ctx))
	}, scope(auth.Write, about("Read the WhatsApp templates again", "")))

	huma.Put(api, "/v1/whatsapp/templates/{name}/{language}", func(ctx context.Context, in *struct {
		Name     string `path:"name" minLength:"1" maxLength:"512" pattern:"^[a-z0-9_]+$" example:"order_shipped"`
		Language string `path:"language" pattern:"^[a-z]{2,3}(_[A-Z]{2})?$" example:"en_US"`
		Body     struct {
			Marketing bool `json:"marketing" doc:"Saves a marketing template in the account of the marketing number. The others are utility templates in the account of the transactional number"`
			whatsapp.WhatsAppContent
		}
	},
	) (*object[whatsapp.WhatsAppTemplate], error) {
		return one(svc.WhatsApp.SaveTemplate(ctx, whatsapp.WhatsAppTemplateInput{
			Name:            in.Name,
			Language:        in.Language,
			Marketing:       in.Body.Marketing,
			WhatsAppContent: in.Body.WhatsAppContent,
		}))
	}, scope(auth.Write, about("Save a WhatsApp template", "The template is created when the name is new in this language, and Meta reviews it in up to 24 hours. An approved template can be edited once in 24 hours and 10 times in 30 days, and its category cannot be changed.")))

	huma.Delete(api, "/v1/whatsapp/templates/{name}/{language}", func(ctx context.Context, in *struct {
		Name     string `path:"name" example:"order_shipped"`
		Language string `path:"language" example:"en_US"`
	},
	) (*struct{}, error) {
		return none(svc.WhatsApp.DeleteTemplate(ctx, in.Name, in.Language))
	}, scope(auth.Write, about("Delete a WhatsApp template", "The other languages are kept. The last language of a template that is used in a journey cannot be deleted. Meta blocks the name of a deleted approved template for 30 days.")))

	huma.Post(api, "/v1/whatsapp/media", func(ctx context.Context, in *struct {
		Marketing bool `query:"marketing" doc:"The same value as in the template"`
		RawBody   huma.MultipartFormFiles[struct {
			File huma.FormFile `form:"file" required:"true" doc:"JPEG, PNG, MP4 or PDF, up to 16 MB"`
		}]
	},
	) (*object[whatsapp.WhatsAppExample], error) {
		file := in.RawBody.Data().File
		return one(svc.WhatsApp.Upload(ctx, in.Marketing, file.Filename, file))
	}, scope(
		auth.Write,
		about("Upload an example file", "Meta reviews this file as the example of the image, video or document in a header."),
		maxBody(whatsapp.MaxMediaBytes+1<<20),
		readTimeout(time.Minute),
	))

	huma.Get(api, "/v1/whatsapp/setup", func(context.Context, *struct{}) (*object[whatsapp.WebhookSetup], error) {
		return one(svc.WhatsApp.Setup(), nil)
	}, scope(auth.Admin))

	huma.Get(api, "/v1/whatsapp/numbers", all(svc.WhatsApp.List), scope(auth.Admin))

	huma.Post(api, "/v1/whatsapp/numbers", byBody(svc.WhatsApp.Create), scope(auth.Admin))

	huma.Put(api, "/v1/whatsapp/numbers/{id}", func(ctx context.Context, in *struct {
		ID   int64 `path:"id"`
		Body whatsapp.NumberConnection
	},
	) (*object[whatsapp.Number], error) {
		return one(svc.WhatsApp.Update(ctx, in.ID, in.Body))
	}, scope(auth.Admin))

	huma.Delete(api, "/v1/whatsapp/numbers/{id}", onRow(svc.WhatsApp.Delete), scope(auth.Admin))

	huma.Get(api, "/v1/whatsapp/numbers/{id}/status", byRow(svc.WhatsApp.Status), scope(auth.Admin))
}

package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/consent"
)

func registerConsent(api huma.API, svc Services, scope scoped) {
	huma.Get(api, "/v1/topics", all(svc.Consent.Topics), scope(auth.Read, about("List topics", "")))

	huma.Put(api, "/v1/topics/{name}", func(ctx context.Context, in *struct {
		Name string `path:"name" minLength:"1" maxLength:"100" pattern:"^[a-z0-9_]+$" example:"newsletter"`
		Body consent.TopicFields
	},
	) (*object[consent.Topic], error) {
		return one(svc.Consent.SaveTopic(ctx, consent.Topic{Name: in.Name, TopicFields: in.Body}))
	}, scope(auth.Write, about("Save a topic", "The topic is created when the name is new. The default locale is required.")))

	huma.Get(api, "/v1/contacts/{id}/subscriptions", func(ctx context.Context, in *struct {
		ID      string `path:"id" example:"usr_1042"`
		Channel string `query:"channel" enum:"email,whatsapp,push" default:"email"`
	},
	) (*object[consent.Subscriptions], error) {
		return one(svc.Consent.Get(ctx, in.ID, in.Channel))
	}, scope(auth.Read, about("Get the subscriptions of a contact", "Every topic is listed with the state of the contact.")))

	huma.Patch(api, "/v1/contacts/{id}/subscriptions", func(ctx context.Context, in *struct {
		ID   string `path:"id" example:"usr_1042"`
		Body consent.Change
	},
	) (*object[consent.Subscriptions], error) {
		return one(svc.Consent.Update(ctx, in.ID, in.Body))
	}, scope(auth.Write, about("Change the subscriptions of a contact", "Topics that are left out are not changed.")))
}

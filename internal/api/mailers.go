package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/email"
	"github.com/azuradara/notorgo/internal/mailers"
)

func registerMailers(api huma.API, svc Services, scope scoped) {
	huma.Get(api, "/v1/mailers", all(svc.Mailers.List), scope(auth.Admin))

	huma.Post(api, "/v1/mailers", byBody(svc.Mailers.Create), scope(auth.Admin, func(o *huma.Operation) {
		o.Description = "The connection is tested before the mailer is saved. The first mailer is used for all messages"
	}))

	huma.Put(api, "/v1/mailers/{id}", func(ctx context.Context, in *struct {
		ID   int64 `path:"id"`
		Body mailers.Connection
	},
	) (*object[mailers.Mailer], error) {
		return one(svc.Mailers.Update(ctx, in.ID, in.Body))
	}, scope(auth.Admin))

	huma.Delete(api, "/v1/mailers/{id}", onRow(svc.Mailers.Delete), scope(auth.Admin))

	huma.Get(api, "/v1/mailers/{id}/status", byRow(svc.Mailers.Status), scope(auth.Admin))

	huma.Post(api, "/v1/mailers/{id}/test", func(ctx context.Context, in *struct {
		ID   int64 `path:"id"`
		Body struct {
			To string `json:"to" format:"email" maxLength:"254"`
		}
	},
	) (*struct{}, error) {
		return none(svc.Mailers.SendTest(ctx, in.ID, in.Body.To))
	}, scope(auth.Admin))

	huma.Post(api, "/v1/mailers/{id}/events", func(ctx context.Context, in *struct {
		ID   int64 `path:"id"`
		Body email.Tracking
	},
	) (*object[mailers.Mailer], error) {
		return one(svc.Mailers.Track(ctx, in.ID, in.Body))
	}, scope(auth.Admin, func(o *huma.Operation) {
		o.Description = "Creates the configuration set and the SNS topic in AWS and subscribes to it"
	}))
}

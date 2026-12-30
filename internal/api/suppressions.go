package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/messages"
)

func registerSuppressions(api huma.API, svc Services, scope scoped) {
	huma.Get(api, "/v1/suppressions", func(ctx context.Context, in *struct {
		Channel string `query:"channel" enum:"email,whatsapp" default:"email"`
		Reason  string `query:"reason" enum:"bounced,complained,manual,unsubscribed"`
		Search  string `query:"search" maxLength:"255" doc:"Part of the address"`
		After   string `query:"after" doc:"The last address of the previous page"`
		Limit   int32  `query:"limit" minimum:"1" maximum:"100" default:"50"`
	},
	) (*object[db.Page[messages.Suppression]], error) {
		return one(svc.Messages.Suppressions(ctx, in.Channel, in.Reason, in.Search, in.After, in.Limit))
	}, scope(auth.Read, about("List blocked recipients", "The newest ones are listed first.")))

	huma.Post(api, "/v1/suppressions", func(ctx context.Context, in *struct {
		Body struct {
			Email string `json:"email" doc:"An email address, or a phone number in E.164 format for WhatsApp" example:"ada@example.com"`
		}
	},
	) (*object[messages.Suppression], error) {
		return one(svc.Messages.Suppress(ctx, in.Body.Email))
	}, scope(auth.Write, about("Block a recipient", "A blocked recipient gets no messages, and transactional ones are blocked too.")))

	huma.Delete(api, "/v1/suppressions/{email}", func(ctx context.Context, in *struct {
		Email string `path:"email" doc:"An email address or a phone number" example:"ada@example.com"`
	},
	) (*struct{}, error) {
		return none(svc.Messages.Unsuppress(ctx, in.Email))
	}, scope(auth.Write, about("Unblock a recipient", "")))
}

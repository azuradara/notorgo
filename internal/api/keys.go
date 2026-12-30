package api

import (
	"context"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/db"
)

type key struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Scopes     []string   `json:"scopes"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
}

type created struct {
	Key string `json:"key" doc:"Shown once"`
}

type signing struct {
	Secret string `json:"secret"`
}

func registerKeys(api huma.API, svc Services, scope scoped) {
	huma.Get(api, "/v1/keys", func(ctx context.Context, _ *struct{}) (*list[key], error) {
		rows, err := svc.Auth.List(ctx)
		return many(db.Map(rows, err, func(k db.ApiKey) key {
			return key{
				ID:         k.ID,
				Name:       k.Name,
				Scopes:     k.Scopes,
				CreatedAt:  k.CreatedAt,
				LastUsedAt: k.LastUsedAt,
			}
		}))
	}, scope(auth.Admin))

	huma.Post(api, "/v1/keys", func(ctx context.Context, in *struct {
		Body struct {
			Name   string   `json:"name" minLength:"1" maxLength:"100"`
			Scopes []string `json:"scopes" minItems:"1" enum:"read,write,send"`
		}
	},
	) (*object[created], error) {
		value, err := svc.Auth.Create(ctx, in.Body.Name, in.Body.Scopes)
		return one(created{value}, err)
	}, scope(auth.Admin))

	huma.Delete(api, "/v1/keys/{id}", onRow(svc.Auth.Revoke), scope(auth.Admin))

	huma.Get(api, "/v1/webhook-secret", func(context.Context, *struct{}) (*object[signing], error) {
		return one(signing{svc.Courier.Secret()}, nil)
	}, scope(auth.Admin))
}

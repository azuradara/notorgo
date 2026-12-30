package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/users"
)

func registerUsers(api huma.API, svc Services, scope scoped) {
	huma.Get(api, "/v1/users", all(svc.Users.List), scope(auth.Admin))

	huma.Post(api, "/v1/users", func(ctx context.Context, in *struct {
		Body struct {
			Email string `json:"email"`
			Role  string `json:"role" enum:"admin,editor,viewer"`
		}
	},
	) (*object[users.User], error) {
		user, err := svc.Users.Create(ctx, in.Body.Email, in.Body.Role)
		if err != nil {
			return nil, Internal(err)
		}

		return one(user, svc.Users.Invite(ctx, user.ID))
	}, scope(auth.Admin))

	huma.Patch(api, "/v1/users/{id}", func(ctx context.Context, in *struct {
		ID   int64 `path:"id"`
		Body struct {
			Role string `json:"role" enum:"admin,editor,viewer"`
		}
	},
	) (*object[users.User], error) {
		return one(svc.Users.SetRole(ctx, in.ID, in.Body.Role))
	}, scope(auth.Admin))

	huma.Delete(api, "/v1/users/{id}", onRow(svc.Users.Delete), scope(auth.Admin))

	huma.Post(api, "/v1/users/{id}/password-link", onRow(svc.Users.Invite), scope(auth.Admin))
}

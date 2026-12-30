package api

import (
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/users"
)

type scoped = func(names string, more ...option) option

func scopes(api huma.API, svc Services) scoped {
	return func(names string, more ...option) option {
		return func(o *huma.Operation) {
			required := strings.Fields(names)
			o.Security = []map[string][]string{{"key": required}}
			o.Hidden = slices.Contains(required, auth.Admin)
			for _, scope := range required {
				o.Middlewares = append(o.Middlewares, authorize(api, svc, scope))
			}

			for _, apply := range more {
				apply(o)
			}
		}
	}
}

func authorize(api huma.API, svc Services, scope string) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		ok, err := allowed(ctx, svc, scope)
		switch {
		case errors.Is(err, auth.ErrInvalid), errors.Is(err, users.ErrSession):
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, err.Error())
		case err != nil:
			slog.Error("authorization failed", "err", err)
			_ = huma.WriteErr(api, ctx, http.StatusInternalServerError, "internal error")
		case !ok:
			_ = huma.WriteErr(api, ctx, http.StatusForbidden, "the "+scope+" scope is missing")
		default:
			next(ctx)
		}
	}
}

func allowed(ctx huma.Context, svc Services, scope string) (bool, error) {
	header := ctx.Header("Authorization")
	session, err := huma.ReadCookie(ctx, cookie)
	if err == nil && header == "" {
		user, err := svc.Users.Session(ctx.Context(), session.Value)
		return user.Can(scope), err
	}

	key, err := svc.Auth.Verify(ctx.Context(), strings.TrimPrefix(header, "Bearer "))
	return slices.Contains(key.Scopes, scope), err
}

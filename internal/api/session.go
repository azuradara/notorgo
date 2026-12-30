package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/users"
)

const cookie = "notorgo_session"

type token struct {
	Value string `cookie:"notorgo_session"`
}

type visitor struct {
	users.User
	DefaultLocale string `json:"default_locale"`
}

type session struct {
	Cookie http.Cookie `header:"Set-Cookie"`
	Body   visitor
}

type endedSession struct {
	Cookie http.Cookie `header:"Set-Cookie"`
}

func registerSession(api huma.API, svc Services, secure bool) {
	open := func(value string, user users.User, err error) (*session, error) {
		if err != nil {
			return nil, Internal(err)
		}

		return &session{
			Cookie: newCookie(value, int(users.SessionTime.Seconds()), secure),
			Body:   visitor{user, svc.Templates.DefaultLocale()},
		}, nil
	}

	huma.Post(api, "/v1/session", func(ctx context.Context, in *struct {
		Body struct {
			Email    string `json:"email" maxLength:"320"`
			Password string `json:"password" maxLength:"128"`
		}
	},
	) (*session, error) {
		return open(svc.Users.Login(ctx, in.Body.Email, in.Body.Password))
	}, hidden)

	huma.Get(api, "/v1/session", func(ctx context.Context, in *token) (*object[visitor], error) {
		user, err := svc.Users.Session(ctx, in.Value)
		return one(visitor{user, svc.Templates.DefaultLocale()}, err)
	}, hidden)

	huma.Delete(api, "/v1/session", func(ctx context.Context, in *token) (*endedSession, error) {
		if err := svc.Users.Logout(ctx, in.Value); err != nil {
			return nil, Internal(err)
		}

		return &endedSession{newCookie("", -1, secure)}, nil
	}, hidden)

	huma.Put(api, "/v1/session/password", func(ctx context.Context, in *struct {
		Value string `cookie:"notorgo_session"`
		Body  struct {
			Current  string `json:"current" maxLength:"128"`
			Password string `json:"password"`
		}
	},
	) (*session, error) {
		user, err := svc.Users.Session(ctx, in.Value)
		if err != nil {
			return nil, Internal(err)
		}

		value, err := svc.Users.ChangePassword(ctx, user, in.Body.Current, in.Body.Password)
		return open(value, user, err)
	}, hidden)

	huma.Post(api, "/v1/password-links", func(ctx context.Context, in *struct {
		Body struct {
			Email string `json:"email" maxLength:"320"`
		}
	},
	) (*struct{}, error) {
		return none(svc.Users.Forgot(ctx, in.Body.Email))
	}, hidden)

	huma.Post(api, "/v1/password-links/redeem", func(ctx context.Context, in *struct {
		Body struct {
			Token    string `json:"token"`
			Password string `json:"password"`
		}
	},
	) (*session, error) {
		return open(svc.Users.Redeem(ctx, in.Body.Token, in.Body.Password))
	}, hidden)
}

func newCookie(value string, age int, secure bool) http.Cookie {
	return http.Cookie{
		Name:     cookie,
		Value:    value,
		Path:     "/",
		MaxAge:   age,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	}
}

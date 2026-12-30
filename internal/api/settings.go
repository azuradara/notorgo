package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/settings"
)

type workspace struct {
	settings.Organization
	LogoURL string `json:"logo_url" doc:"The address of the logo. Empty when there is none"`
}

func registerSettings(api huma.API, svc Services, scope scoped) {
	huma.Get(api, "/v1/settings", func(ctx context.Context, _ *struct{}) (*object[settings.Settings], error) {
		return one(svc.Settings.Get(ctx))
	}, scope(auth.Admin))

	huma.Put(api, "/v1/settings", byBody(svc.Settings.Update), scope(auth.Admin))

	huma.Get(api, "/v1/organization", func(ctx context.Context, _ *struct{}) (*object[workspace], error) {
		current, err := svc.Settings.Get(ctx)
		return one(workspace{current.Organization, current.Brand.LogoURL}, err)
	}, scope(auth.Read, about("Get the organization", "")))

	huma.Get(api, "/v1/utm", func(ctx context.Context, _ *struct{}) (*object[settings.UTM], error) {
		current, err := svc.Settings.Get(ctx)
		return one(current.UTM, err)
	}, scope(auth.Read, about("Get the UTM tags", "You get the default tags for the links of marketing emails.")))
}

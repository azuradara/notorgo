package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/templates"
)

func registerTemplates(api huma.API, svc Services, scope scoped) {
	huma.Get(api, "/v1/templates", all(svc.Templates.List), scope(auth.Read, about("List templates", "")))

	huma.Get(api, "/v1/templates/{name}", func(ctx context.Context, in *struct {
		Name string `path:"name" example:"order_shipped"`
	},
	) (*object[templates.Template], error) {
		return one(svc.Templates.Get(ctx, in.Name))
	}, scope(auth.Read, about("Get a template", "")))

	huma.Put(api, "/v1/templates/{name}", func(ctx context.Context, in *struct {
		Name string `path:"name" minLength:"1" maxLength:"100" pattern:"^[a-z0-9_]+$" example:"order_shipped"`
		Body struct {
			Locales map[string]templates.Content `json:"locales" minProperties:"1"`
		}
	},
	) (*object[templates.Template], error) {
		return one(svc.Templates.Save(ctx, templates.Template{Name: in.Name, Locales: in.Body.Locales}))
	}, scope(
		auth.Write,
		about("Save a template", "The template is created when the name is new. All saved locales are replaced by the ones you send, and the default locale is required. A template that is made in the drag and drop builder cannot be replaced."),
		large,
	))

	huma.Delete(api, "/v1/templates/{name}", func(ctx context.Context, in *struct {
		Name string `path:"name" example:"order_shipped"`
	},
	) (*struct{}, error) {
		return none(svc.Templates.Delete(ctx, in.Name))
	}, scope(auth.Write, about("Delete a template", "A template that is used in a journey cannot be deleted.")))

	huma.Post(api, "/v1/templates/preview", byBody(svc.Messages.Preview), scope(auth.Read, about("Preview an email", "The email is filled in for a contact without sending it. A saved template or your own `subject`, `html` and `text` can be used.")))

	huma.Post(api, "/v1/templates/check", byBody(svc.Messages.Check), scope(
		auth.Read,
		about("Check a template", "Links and images are opened to find broken ones, except those with Liquid in the address."),
		large,
	))
}

func registerTemplateRender(api huma.API, svc Services, scope scoped) {
	huma.Post(api, "/v1/templates/{name}/render", func(ctx context.Context, in *struct {
		Name string `path:"name" example:"order_shipped"`
		Body struct {
			Locale string         `json:"locale,omitempty"`
			Data   map[string]any `json:"data,omitempty" example:"{\"name\":\"Ada\",\"order_id\":\"1042\"}"`
		}
	},
	) (*object[templates.Content], error) {
		return one(svc.Templates.Render(ctx, in.Name, in.Body.Locale, in.Body.Data))
	}, scope(auth.Read, about("Render a template", "The template is filled in with `data` only. A missing variable is refused with a `422`.")))
}

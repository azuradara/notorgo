package mcp

import (
	"context"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/azuradara/notorgo/internal/api"
	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/templates"
)

type byName struct {
	Name string `json:"name"`
}

type renderInput struct {
	Name   string         `json:"name"`
	Locale string         `json:"locale,omitempty"`
	Data   map[string]any `json:"data,omitempty"`
}

func addTemplateTools(s *sdk.Server, svc api.Services) {
	add(s, auth.Read, "list_templates", "List the email templates", all(svc.Templates.List))

	add(s, auth.Read, "get_template",
		"Get a template with all its locales",
		func(ctx context.Context, in byName) (templates.Template, error) {
			t, err := svc.Templates.Get(ctx, in.Name)
			for locale, c := range t.Locales {
				c.Design = nil
				t.Locales[locale] = c
			}

			return t, err
		})

	add(s, auth.Read, "render_template",
		"Preview a template with data. Nothing is sent.",
		func(ctx context.Context, in renderInput) (templates.Content, error) {
			return svc.Templates.Render(ctx, in.Name, in.Locale, in.Data)
		})

	add(s, auth.Read, "check_template",
		"Find broken links and images, missing fields and other problems in a template. Use it before save_template.",
		svc.Messages.Check)

	add(s, auth.Write, "save_template",
		"Create or replace an HTML template. Locales that are left out are deleted. A template that is made in the drag and drop builder cannot be replaced.",
		svc.Templates.Save)

	add(s, auth.Read, "list_whatsapp_templates",
		"List the WhatsApp templates with their content, variables and review status. Marketing templates need a topic.",
		all(svc.WhatsApp.Templates))

	add(s, auth.Write, "save_whatsapp_template",
		"Create or edit a WhatsApp template in one language and submit it to Meta for review. An approved one can be edited once in 24 hours.",
		svc.WhatsApp.SaveTemplate)

	add(s, auth.Read, "list_push_templates",
		"List the push templates with their content",
		all(svc.Push.Templates))

	add(s, auth.Write, "save_push_template",
		"Create a push template or replace all its locales",
		svc.Push.SaveTemplate)

	add(s, auth.Test, "test_push",
		"Send a test of a push template or of your own content to a contact of your own organization",
		svc.Messages.SendPushTest)
}

package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/broadcasts"
	"github.com/azuradara/notorgo/internal/consent"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/images"
	"github.com/azuradara/notorgo/internal/imports"
	"github.com/azuradara/notorgo/internal/journeys"
	"github.com/azuradara/notorgo/internal/mailers"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/objects"
	"github.com/azuradara/notorgo/internal/push"
	"github.com/azuradara/notorgo/internal/segments"
	"github.com/azuradara/notorgo/internal/settings"
	"github.com/azuradara/notorgo/internal/templates"
	"github.com/azuradara/notorgo/internal/users"
	"github.com/azuradara/notorgo/internal/whatsapp"
)

type Services struct {
	Auth       *auth.Service
	Consent    *consent.Service
	Contacts   *contacts.Service
	Templates  *templates.Service
	Messages   *messages.Service
	Objects    *objects.Service
	Segments   *segments.Service
	Users      *users.Service
	WhatsApp   *whatsapp.Service
	Push       *push.Service
	Broadcasts *broadcasts.Service
	Images     *images.Service
	Imports    *imports.Service
	Journeys   *journeys.Service
	Courier    *journeys.Courier
	Mailers    *mailers.Service
	Settings   *settings.Service
}

func Register(mux *http.ServeMux, version string, svc Services, secure bool) huma.API {
	huma.DefaultArrayNullable = false
	api := humago.New(mux, config(version))
	scope := scopes(api, svc)

	registerContacts(api, svc, scope)
	registerEvents(api, svc, scope)
	registerTemplates(api, svc, scope)
	registerSegments(api, svc, scope)
	registerTemplateRender(api, svc, scope)
	registerMessages(api, svc, scope)
	registerSuppressions(api, svc, scope)
	registerObjects(api, svc, scope)
	registerImages(api, svc, scope)
	registerImports(api, svc, scope)
	registerBroadcasts(api, svc, scope)
	registerJourneys(api, svc, scope)
	registerConsent(api, svc, scope)
	registerSession(api, svc, secure)
	registerUsers(api, svc, scope)
	registerKeys(api, svc, scope)
	registerSettings(api, svc, scope)
	registerMailers(api, svc, scope)
	registerWhatsApp(api, svc, scope)
	registerPush(api, svc, scope)

	orderProperties(api.OpenAPI().Components.Schemas)
	return api
}

func config(version string) huma.Config {
	c := huma.DefaultConfig("notorgo", version)
	c.DocsPath = ""
	c.Tags = sections
	c.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"key": {Type: "http", Scheme: "bearer"},
	}
	return c
}

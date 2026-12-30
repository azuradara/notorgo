package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/push"
)

func registerPush(api huma.API, svc Services, scope scoped) {
	huma.Put(api, "/v1/devices/{token}", func(ctx context.Context, in *struct {
		Token string `path:"token" minLength:"1" maxLength:"4096" doc:"The registration token or the installation ID from Firebase" example:"dGhpcyBpcyBhIHRva2Vu"`
		Body  push.DeviceFields
	},
	) (*struct{}, error) {
		return none(svc.Push.Register(ctx, push.DeviceInput{Token: in.Token, DeviceFields: in.Body}))
	}, scope(auth.Write, about("Save a device", "Send it each time the app is opened. A device belongs to one contact, and it is moved when another contact logs in. A device that was not seen for 270 days is deleted.")))

	huma.Post(api, "/v1/devices/batch", func(ctx context.Context, in *struct {
		Body struct {
			Devices []push.DeviceInput `json:"devices" minItems:"1" maxItems:"1000"`
		}
	},
	) (*struct{}, error) {
		return none(svc.Push.Register(ctx, in.Body.Devices...))
	}, scope(
		auth.Write,
		about("Save devices", "Up to 1,000 devices are saved together. When one of them is refused, none is saved."),
		large,
	))

	huma.Delete(api, "/v1/devices/{token}", func(ctx context.Context, in *struct {
		Token string `path:"token" example:"dGhpcyBpcyBhIHRva2Vu"`
	},
	) (*struct{}, error) {
		return none(svc.Push.Forget(ctx, in.Token))
	}, scope(auth.Write, about("Delete a device", "Use it when a contact logs out. A device with a token that Firebase no longer knows is deleted at the next notification.")))

	huma.Get(api, "/v1/contacts/{id}/devices", func(ctx context.Context, in *struct {
		ID string `path:"id" example:"usr_1042"`
	},
	) (*list[push.Device], error) {
		contact, err := svc.Contacts.Find(ctx, in.ID)
		if err != nil {
			return nil, Internal(err)
		}

		return many(svc.Push.Devices(ctx, contact.ID))
	}, scope(
		auth.Read,
		about("List the devices of a contact", ""),
		func(o *huma.Operation) { o.Tags = []string{"Push"} },
	))

	huma.Get(api, "/v1/push/templates", all(svc.Push.Templates), scope(auth.Read, about("List push templates", "")))

	huma.Get(api, "/v1/push/templates/{name}", func(ctx context.Context, in *struct {
		Name string `path:"name" example:"order_shipped"`
	},
	) (*object[push.PushTemplate], error) {
		return one(svc.Push.Template(ctx, in.Name))
	}, scope(auth.Read, about("Get a push template", "")))

	huma.Put(api, "/v1/push/templates/{name}", func(ctx context.Context, in *struct {
		Name string `path:"name" minLength:"1" maxLength:"100" pattern:"^[a-z0-9_]+$" example:"order_shipped"`
		Body struct {
			Locales map[string]push.PushContent `json:"locales" minProperties:"1"`
		}
	},
	) (*object[push.PushTemplate], error) {
		return one(svc.Push.SaveTemplate(ctx, push.PushTemplateInput{Name: in.Name, Locales: in.Body.Locales}))
	}, scope(auth.Write, about("Save a push template", "The template is created when the name is new. All saved locales are replaced by the ones you send, and the default locale is required.")))

	huma.Delete(api, "/v1/push/templates/{name}", func(ctx context.Context, in *struct {
		Name string `path:"name" example:"order_shipped"`
	},
	) (*struct{}, error) {
		return none(svc.Push.DeleteTemplate(ctx, in.Name))
	}, scope(auth.Write, about("Delete a push template", "A template that is used in a journey cannot be deleted.")))

	huma.Post(api, "/v1/push/preview", byBody(svc.Messages.PreviewPush), scope(auth.Read, about("Preview a push notification", "The notification is filled in for a contact without sending it.")))

	huma.Post(api, "/v1/push/test", byBody(svc.Messages.SendPushTest), scope(
		auth.Test,
		about("Send a test notification", "The title starts with `[Test]`. A test is only sent to a contact with an email address on the email domains in the settings and is left out of the stats."),
		shown(map[string]any{
			"channel":  "push",
			"test":     true,
			"from":     "",
			"to":       []string{"usr_1042"},
			"subject":  "[Test] Order 1042 is on its way",
			"metadata": map[string]any{},
		}),
		accepted,
	))

	huma.Get(api, "/v1/push/apps", all(svc.Push.Apps), scope(auth.Admin))

	huma.Post(api, "/v1/push/apps", func(ctx context.Context, in *struct{ Body push.PushAppInput }) (*struct{}, error) {
		return none(svc.Push.Create(ctx, in.Body))
	}, scope(auth.Admin))

	huma.Put(api, "/v1/push/apps/{id}", func(ctx context.Context, in *struct {
		ID   int64 `path:"id"`
		Body push.PushAppInput
	},
	) (*struct{}, error) {
		return none(svc.Push.Update(ctx, in.ID, in.Body))
	}, scope(auth.Admin))

	huma.Delete(api, "/v1/push/apps/{id}", onRow(svc.Push.Delete), scope(auth.Admin))
}

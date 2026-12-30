package messages

import (
	"cmp"
	"context"
	"encoding/json"
	"maps"
	"strings"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/push"
	"github.com/azuradara/notorgo/internal/settings"
	"github.com/azuradara/notorgo/internal/templates"
)

type PreviewInput struct {
	Template  string         `json:"template,omitempty" doc:"Name of a saved template. Leave it empty to use 'subject', 'html' and 'text'" example:"order_shipped"`
	Locale    string         `json:"locale,omitempty" doc:"Defaults to the locale of the contact"`
	Subject   string         `json:"subject,omitempty" maxLength:"998" doc:"Liquid"`
	HTML      string         `json:"html,omitempty" doc:"Liquid"`
	Text      string         `json:"text,omitempty" doc:"Liquid"`
	ContactID string         `json:"contact_id,omitempty" doc:"The email is filled in for this contact. Defaults to an example. The unsubscribe and preferences links have no effect" example:"usr_1042"`
	Data      map[string]any `json:"data,omitempty" doc:"More values for the template, e.g. 'event'. A missing attribute of 'contact' is empty, and any other missing variable is refused. An object type in the template, e.g. 'company.name', and 'relationship' are filled in for the newest object of the contact" example:"{\"name\":\"Ada\",\"order_id\":\"1042\"}"`
	Campaign  string         `json:"campaign,omitempty" maxLength:"100" doc:"Name of the broadcast or the journey for 'utm_campaign'"`
	UTM       settings.Tags  `json:"utm,omitzero"`
}

type PushPreviewInput struct {
	Template  string            `json:"template,omitempty" doc:"Name of a saved push template. Leave it empty to use 'content'" example:"order_shipped"`
	Locale    string            `json:"locale,omitempty" doc:"Defaults to the locale of the contact"`
	Content   *push.PushContent `json:"content,omitempty"`
	ContactID string            `json:"contact_id,omitempty" doc:"The notification is filled in for this contact. Defaults to an example" example:"usr_1042"`
	Data      map[string]any    `json:"data,omitempty" doc:"More values for the template, e.g. 'event'" example:"{\"name\":\"Ada\",\"order_id\":\"1042\"}"`
}

func (s *Service) Preview(ctx context.Context, in PreviewInput) (templates.Content, error) {
	content, _, err := s.previewEmail(ctx, in)
	return content, err
}

func (s *Service) previewEmail(ctx context.Context, in PreviewInput) (content templates.Content, stream string, err error) {
	contact, data, err := s.previewData(ctx, in.ContactID, in.Data)
	if err != nil {
		return templates.Content{}, "", err
	}

	content, err = s.previewContent(ctx, in, contact)
	if err != nil {
		return templates.Content{}, "", err
	}

	if err := s.addObjects(ctx, contact, content.Subject+content.HTML+content.Text, data); err != nil {
		return templates.Content{}, "", err
	}

	stream = transactional
	if strings.Contains(cmp.Or(content.HTML, content.Text), "unsubscribe_url") {
		stream = marketing
	}

	content, err = s.templates.FillContact(ctx, content, data)
	if err != nil {
		return templates.Content{}, "", err
	}

	if stream == marketing {
		campaign := cmp.Or(in.Campaign, in.Template, "preview")
		name := cmp.Or(in.Template, "preview")
		content.HTML, err = s.settings.Tag(ctx, content.HTML, in.UTM, campaign, name, s.consent.Preferences(contact))
		if err != nil {
			return templates.Content{}, "", err
		}
	}

	return content, stream, nil
}

func (s *Service) previewContent(ctx context.Context, in PreviewInput, contact db.Contact) (templates.Content, error) {
	content := templates.Content{Subject: in.Subject, HTML: in.HTML, Text: in.Text}
	if in.Template == "" {
		return content, nil
	}

	if content != (templates.Content{}) {
		return templates.Content{}, invalid("template cannot be used with subject, html or text")
	}

	t, err := s.templates.Get(ctx, in.Template)
	if err != nil {
		return templates.Content{}, err
	}

	return s.templates.Pick(t, cmp.Or(in.Locale, contacts.Locale(contact))), nil
}

func (s *Service) PreviewPush(ctx context.Context, in PushPreviewInput) (push.PushContent, error) {
	contact, data, err := s.previewData(ctx, in.ContactID, in.Data)
	if err != nil {
		return push.PushContent{}, err
	}

	if (in.Template == "") == (in.Content == nil) {
		return push.PushContent{}, invalid("either template or content is required")
	}

	var content push.PushContent
	if in.Content != nil {
		content = *in.Content
	} else {
		t, err := s.push.Template(ctx, in.Template)
		if err != nil {
			return push.PushContent{}, err
		}

		content = s.push.Pick(t, cmp.Or(in.Locale, contacts.Locale(contact)))
	}

	if err := s.addObjects(ctx, contact, strings.Join(content.Texts(), "\n"), data); err != nil {
		return push.PushContent{}, err
	}

	return s.push.Fill(ctx, content, data, true)
}

func (s *Service) previewData(ctx context.Context, contactID string, extra map[string]any) (db.Contact, map[string]any, error) {
	contact := db.Contact{ExternalID: "usr_1", Email: new("ada@example.test"), Attributes: []byte("{}")}
	if contactID != "" {
		var err error
		if contact, err = s.contacts.Find(ctx, contactID); err != nil {
			return db.Contact{}, nil, err
		}
	}

	contact.Token = "preview"
	variables, err := contacts.Variables(contact)
	if err != nil {
		return db.Contact{}, nil, err
	}

	data := map[string]any{
		"contact":         variables,
		"unsubscribe_url": s.consent.Link(contact, "preview"),
		"preferences_url": s.consent.Preferences(contact),
	}
	maps.Copy(data, extra)
	return contact, data, nil
}

func (s *Service) addObjects(ctx context.Context, contact db.Contact, source string, data map[string]any) error {
	types, err := s.q.ListObjectTypes(ctx)
	if err != nil {
		return err
	}

	for _, t := range types {
		if _, known := data[t.Name]; known || !strings.Contains(source, t.Name+".") {
			continue
		}

		object, relationship, err := s.newestObject(ctx, contact.ID, t.Name)
		if err != nil {
			return err
		}

		data[t.Name] = object
		data["relationship"] = relationship
	}

	return nil
}

func (s *Service) newestObject(ctx context.Context, contactID int64, objectType string) (object, relationship templates.Record, err error) {
	object = templates.Record{}
	relationship = templates.Record{}
	rows, err := s.q.ContactObjects(ctx, db.ContactObjectsParams{ContactID: contactID, Type: objectType, Lim: 1})
	if err != nil || len(rows) == 0 {
		return object, relationship, err
	}

	if err := json.Unmarshal(rows[0].Object.Attributes, &object); err != nil {
		return nil, nil, err
	}

	if err := json.Unmarshal(rows[0].Relationship, &relationship); err != nil {
		return nil, nil, err
	}

	object["id"] = rows[0].Object.ExternalID
	return object, relationship, nil
}

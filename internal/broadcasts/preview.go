package broadcasts

import (
	"context"
	"encoding/json"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/push"
	"github.com/azuradara/notorgo/internal/templates"
)

type Sample struct {
	Recipients int64  `json:"recipients" doc:"Contacts who would get the broadcast now" example:"1180"`
	ContactID  string `json:"contact_id" doc:"The contact used in the preview" example:"usr_1042"`
	Email      string `json:"email,omitempty" doc:"The email address of that contact" example:"ada@example.com"`
	Phone      string `json:"phone,omitempty" doc:"The phone number of that contact in a WhatsApp broadcast"`
	templates.Content
	Push *push.PushContent `json:"push,omitempty" doc:"The notification of a push broadcast"`
}

func (s *Service) Preview(ctx context.Context, id string) (Sample, error) {
	b, err := s.find(ctx, id)
	if err != nil {
		return Sample{}, err
	}

	recipients, firstContact, err := s.countAudience(ctx, b)
	if err != nil {
		return Sample{}, err
	}

	if firstContact == nil {
		return Sample{}, huma.Error422UnprocessableEntity("no contact in the segment is subscribed to the topic and can be reached on this channel")
	}

	contact, err := s.q.ContactByID(ctx, *firstContact)
	if err != nil {
		return Sample{}, err
	}

	contact.Token = "preview"
	channel := s.channels[b.Channel]
	locales, err := channel.templateLocales(ctx, b)
	if err != nil {
		return Sample{}, err
	}

	template := templates.Pick(locales, contacts.Locale(contact), s.templates.DefaultLocale())
	content, err := channel.compose(ctx, b, contact, template)
	if err != nil {
		return Sample{}, err
	}

	sample := Sample{Recipients: recipients, ContactID: contact.ExternalID}
	if err := channel.fillSample(&sample, contact, content); err != nil {
		return Sample{}, err
	}

	return sample, nil
}

func (s *Service) SendTest(ctx context.Context, id, contactID string, to messages.Addresses) (messages.Message, error) {
	b, err := s.find(ctx, id)
	if err != nil {
		return messages.Message{}, err
	}

	return s.channels[b.Channel].sendTest(ctx, b, contactID, to)
}

func (s *Service) templateData(b db.Broadcast, contact db.Contact) (map[string]any, error) {
	data := map[string]any{}
	if err := json.Unmarshal(b.Data, &data); err != nil {
		return nil, err
	}

	variables, err := contacts.Variables(contact)
	if err != nil {
		return nil, err
	}

	data["contact"] = variables
	data["preferences_url"] = s.consent.Preferences(contact)
	return data, nil
}

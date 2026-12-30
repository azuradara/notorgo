package broadcasts

import (
	"context"
	"encoding/json"
	"net/mail"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/consent"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/push"
	"github.com/azuradara/notorgo/internal/settings"
	"github.com/azuradara/notorgo/internal/templates"
)

type channel struct {
	contactColumn   string
	reachable       string
	validate        func(ctx context.Context, in *Draft) error
	checkReady      func(ctx context.Context, b db.Broadcast) error
	checkLimit      func(ctx context.Context, q *db.Queries, recipients int64, sendsNow bool) error
	templateLocales func(ctx context.Context, b db.Broadcast) (map[string]db.BroadcastLocale, error)
	compose         func(ctx context.Context, b db.Broadcast, contact db.Contact, template db.BroadcastLocale) (delivery.Content, error)
	fillSample      func(sample *Sample, contact db.Contact, content delivery.Content) error
	sendTest        func(ctx context.Context, b db.Broadcast, contactID string, to messages.Addresses) (messages.Message, error)
}

func (s *Service) newChannels() map[string]channel {
	return map[string]channel{
		delivery.Email: {
			contactColumn:   "c.email",
			reachable:       "true",
			validate:        s.validateEmail,
			checkReady:      alwaysReady,
			templateLocales: s.emailLocales,
			compose:         s.composeEmail,
			fillSample:      fillEmailSample,
			sendTest:        s.sendEmailTest,
		},
		delivery.WhatsApp: {
			contactColumn:   "c.phone",
			reachable:       "NOT EXISTS (SELECT 1 FROM suppressions z WHERE z.channel = 'whatsapp' AND z.recipient = c.phone)",
			validate:        validateWhatsApp,
			checkReady:      s.checkWhatsAppReady,
			checkLimit:      s.whatsapp.CheckLimit,
			templateLocales: whatsAppLocales,
			compose:         s.composeWhatsApp,
			fillSample:      fillWhatsAppSample,
			sendTest:        refuseWhatsAppTest,
		},
		delivery.Push: {
			contactColumn:   "c.id",
			reachable:       "EXISTS (SELECT 1 FROM devices d JOIN settings p ON p.marketing_push = d.app_id WHERE d.contact_id = c.id)",
			validate:        s.validatePush,
			checkReady:      alwaysReady,
			templateLocales: s.pushLocales,
			compose:         s.composePush,
			fillSample:      fillPushSample,
			sendTest:        s.sendPushTest,
		},
	}
}

func alwaysReady(context.Context, db.Broadcast) error { return nil }

func (s *Service) validateEmail(ctx context.Context, in *Draft) error {
	if in.From == "" {
		stream, err := s.settings.Stream(ctx, true)
		if err != nil {
			return err
		}

		if stream.From == "" {
			return huma.Error422UnprocessableEntity("from is missing and the settings have no default sender")
		}

		in.From = stream.From
	}

	for _, address := range append([]string{in.From}, in.ReplyTo...) {
		if _, err := mail.ParseAddress(address); err != nil {
			return huma.Error422UnprocessableEntity("from or reply_to has an invalid email address")
		}
	}

	return s.messages.CheckTemplate(ctx, in.Template, in.Topic)
}

func (s *Service) emailLocales(ctx context.Context, b db.Broadcast) (map[string]db.BroadcastLocale, error) {
	t, err := s.templates.Get(ctx, b.Template)
	if err != nil {
		return nil, err
	}

	locales := map[string]db.BroadcastLocale{}
	for name, c := range t.Locales {
		locales[name] = db.BroadcastLocale{Subject: c.Subject, Html: c.HTML, Text: c.Text}
	}

	return locales, nil
}

func (s *Service) composeEmail(ctx context.Context, b db.Broadcast, contact db.Contact, template db.BroadcastLocale) (delivery.Content, error) {
	data, err := s.templateData(b, contact)
	if err != nil {
		return delivery.Content{}, err
	}

	unsubscribeURL := s.consent.Link(contact, b.Topic)
	data["unsubscribe_url"] = unsubscribeURL
	source := templates.Content{Subject: template.Subject, HTML: template.Html, Text: template.Text}
	content, err := s.templates.FillContact(ctx, source, data)
	if err != nil {
		return delivery.Content{}, err
	}

	if err := consent.CheckLink(content, unsubscribeURL); err != nil {
		return delivery.Content{}, err
	}

	var utm settings.Tags
	if err := json.Unmarshal(b.Utm, &utm); err != nil {
		return delivery.Content{}, err
	}

	html, err := s.settings.Tag(ctx, content.HTML, utm, b.Name, b.Template, unsubscribeURL)
	if err != nil {
		return delivery.Content{}, err
	}

	return delivery.Content{
		From:    b.Sender,
		Subject: content.Subject,
		HTML:    html,
		Text:    content.Text,
		Headers: consent.Headers(unsubscribeURL),
	}, nil
}

func fillEmailSample(sample *Sample, contact db.Contact, content delivery.Content) error {
	sample.Email = *contact.Email
	sample.Content = templates.Content{Subject: content.Subject, HTML: content.HTML, Text: content.Text}
	return nil
}

func (s *Service) sendEmailTest(ctx context.Context, b db.Broadcast, contactID string, to messages.Addresses) (messages.Message, error) {
	if contactID == "" {
		sample, err := s.Preview(ctx, b.ID)
		if err != nil {
			return messages.Message{}, err
		}

		contactID = sample.ContactID
	}

	in := messages.TestInput{
		Template:  b.Template,
		ContactID: contactID,
		Campaign:  b.Name,
		To:        to,
		From:      b.Sender,
		ReplyTo:   b.ReplyTo,
	}
	if err := json.Unmarshal(b.Data, &in.Data); err != nil {
		return messages.Message{}, err
	}

	if err := json.Unmarshal(b.Utm, &in.UTM); err != nil {
		return messages.Message{}, err
	}

	return s.messages.SendTest(ctx, in)
}

func refuseEmailFields(in *Draft) error {
	if in.From != "" || len(in.ReplyTo) > 0 {
		return huma.Error422UnprocessableEntity("from and reply_to are only for email")
	}

	return nil
}

func validateWhatsApp(_ context.Context, in *Draft) error { return refuseEmailFields(in) }

func (s *Service) checkWhatsAppReady(ctx context.Context, b db.Broadcast) error {
	use, err := templateUse(b)
	if err != nil {
		return err
	}

	return s.whatsapp.Check(ctx, true, use.Template, use.Data)
}

func whatsAppLocales(context.Context, db.Broadcast) (map[string]db.BroadcastLocale, error) {
	return nil, nil
}

func (s *Service) composeWhatsApp(ctx context.Context, b db.Broadcast, contact db.Contact, _ db.BroadcastLocale) (delivery.Content, error) {
	values := map[string]any{}
	if err := json.Unmarshal(b.Data, &values); err != nil {
		return delivery.Content{}, err
	}

	variables, err := contacts.Variables(contact)
	if err != nil {
		return delivery.Content{}, err
	}

	data := map[string]any{"contact": variables, "preferences_url": s.consent.Preferences(contact)}
	return s.whatsapp.Render(ctx, true, b.Template, contacts.Locale(contact), values, data, true)
}

func fillWhatsAppSample(sample *Sample, contact db.Contact, content delivery.Content) error {
	sample.Phone = *contact.Phone
	sample.Text = content.Text
	return nil
}

func refuseWhatsAppTest(context.Context, db.Broadcast, string, messages.Addresses) (messages.Message, error) {
	return messages.Message{}, huma.Error422UnprocessableEntity("a test cannot be sent on WhatsApp")
}

func (s *Service) validatePush(ctx context.Context, in *Draft) error {
	if err := refuseEmailFields(in); err != nil {
		return err
	}

	_, err := s.push.CheckTemplate(ctx, true, in.Template)
	return err
}

func (s *Service) pushLocales(ctx context.Context, b db.Broadcast) (map[string]db.BroadcastLocale, error) {
	t, err := s.push.CheckTemplate(ctx, true, b.Template)
	if err != nil {
		return nil, err
	}

	locales := map[string]db.BroadcastLocale{}
	for name, content := range t.Locales {
		raw, err := json.Marshal(content)
		if err != nil {
			return nil, err
		}

		locales[name] = db.BroadcastLocale{Push: raw}
	}

	return locales, nil
}

func (s *Service) composePush(ctx context.Context, b db.Broadcast, contact db.Contact, template db.BroadcastLocale) (delivery.Content, error) {
	var source push.PushContent
	if err := json.Unmarshal(template.Push, &source); err != nil {
		return delivery.Content{}, err
	}

	data, err := s.templateData(b, contact)
	if err != nil {
		return delivery.Content{}, err
	}

	content, err := s.push.Fill(ctx, source, data, true)
	if err != nil {
		return delivery.Content{}, err
	}

	return content.Pack()
}

func fillPushSample(sample *Sample, _ db.Contact, content delivery.Content) error {
	return json.Unmarshal(content.Payload, &sample.Push)
}

func (s *Service) sendPushTest(ctx context.Context, b db.Broadcast, contactID string, _ messages.Addresses) (messages.Message, error) {
	if contactID == "" {
		return messages.Message{}, huma.Error422UnprocessableEntity("a test notification needs contact_id")
	}

	in := messages.PushPreviewInput{Template: b.Template, ContactID: contactID}
	if err := json.Unmarshal(b.Data, &in.Data); err != nil {
		return messages.Message{}, err
	}

	return s.messages.SendPushTest(ctx, in)
}

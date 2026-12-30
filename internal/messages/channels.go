package messages

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"slices"
	"strings"

	"github.com/azuradara/notorgo/internal/consent"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/push"
	"github.com/azuradara/notorgo/internal/templates"
)

type channel struct {
	validate  func(in Input) error
	recipient func(contact db.Contact) Addresses
	addresses func(in Input) ([]string, error)
	compose   func(ctx context.Context, in Input, contact db.Contact, contactData map[string]any) (delivery.Content, error)
	review    func(ctx context.Context, use Use, found *inspection) error
	hasTests  bool
}

func (s *Service) newChannels() map[string]channel {
	return map[string]channel{
		delivery.Email: {
			validate:  validateEmail,
			recipient: emailRecipient,
			addresses: emailAddresses,
			compose:   s.composeEmail,
			review:    s.reviewEmail,
			hasTests:  true,
		},
		delivery.WhatsApp: {
			validate:  validateWhatsApp,
			recipient: whatsAppRecipient,
			addresses: whatsAppAddresses,
			compose:   s.composeWhatsApp,
			review:    s.reviewWhatsApp,
		},
		delivery.Push: {
			validate:  validatePush,
			recipient: pushRecipient,
			addresses: pushAddresses,
			compose:   s.composePush,
			review:    s.reviewPush,
			hasTests:  true,
		},
	}
}

func validateEmail(in Input) error {
	if in.Topic != "" && len(in.To)+len(in.Cc)+len(in.Bcc) > 0 {
		return invalid("to, cc and bcc cannot be used with topic")
	}

	return nil
}

func emailRecipient(contact db.Contact) Addresses {
	if contact.Email == nil {
		return nil
	}

	return Addresses{*contact.Email}
}

func emailAddresses(in Input) ([]string, error) {
	addresses, err := in.parseRecipients()
	if err != nil {
		return nil, err
	}

	if err := in.checkHeaders(); err != nil {
		return nil, err
	}

	for i := range in.Attachments {
		if err := normalizeAttachment(&in.Attachments[i]); err != nil {
			return nil, err
		}
	}

	return addresses, nil
}

func (s *Service) composeEmail(ctx context.Context, in Input, contact db.Contact, contactData map[string]any) (delivery.Content, error) {
	data := merge(in.Data, contactData)
	headers := in.Headers
	unsubscribeURL := ""
	if in.Topic != "" {
		unsubscribeURL = s.consent.Link(contact, in.Topic)
		data["unsubscribe_url"] = unsubscribeURL
		headers = merge(in.Headers, consent.Headers(unsubscribeURL))
	}

	content, err := s.renderEmail(ctx, in, data)
	if err != nil {
		return delivery.Content{}, err
	}

	if in.Topic != "" {
		if err := consent.CheckLink(content, unsubscribeURL); err != nil {
			return delivery.Content{}, err
		}

		campaign := cmp.Or(in.Type, in.Template)
		if in.Journey != nil {
			campaign = in.Journey.Name
		}

		content.HTML, err = s.settings.Tag(ctx, content.HTML, in.UTM, campaign, in.Template, unsubscribeURL)
		if err != nil {
			return delivery.Content{}, err
		}
	}

	from, err := s.emailSender(ctx, in)
	if err != nil {
		return delivery.Content{}, err
	}

	return delivery.Content{
		From:        from,
		Subject:     content.Subject,
		HTML:        content.HTML,
		Text:        content.Text,
		Headers:     headers,
		Attachments: in.Attachments,
	}, nil
}

func (s *Service) renderEmail(ctx context.Context, in Input, data map[string]any) (templates.Content, error) {
	content := templates.Content{Subject: in.Subject, HTML: in.HTML, Text: in.Text}
	if in.Template != "" {
		if content != (templates.Content{}) {
			return templates.Content{}, invalid("template cannot be used with subject, html or text")
		}

		render := s.templates.Render
		if in.Journey != nil {
			render = s.templates.RenderContact
		}

		var err error
		if content, err = render(ctx, in.Template, in.Locale, data); err != nil {
			return templates.Content{}, err
		}
	}

	if content.Subject == "" || content.HTML == "" && content.Text == "" {
		return templates.Content{}, invalid("subject and html or text are required")
	}

	return content, nil
}

func (s *Service) emailSender(ctx context.Context, in Input) (string, error) {
	stream, err := s.settings.Stream(ctx, in.Topic != "")
	if err != nil {
		return "", err
	}

	if stream.MailerID == nil {
		return "", invalid("no mailer is connected in the settings")
	}

	from := cmp.Or(in.From, stream.From)
	if from == "" {
		return "", invalid("from is missing and the settings have no default sender")
	}

	return from, nil
}

func (s *Service) reviewEmail(ctx context.Context, use Use, found *inspection) error {
	t, err := s.emailTemplate(ctx, use.Template)
	if err != nil {
		return err
	}

	s.inspectTemplate(t, use, found)
	return nil
}

func (s *Service) emailTemplate(ctx context.Context, name string) (templates.Template, error) {
	t, err := s.templates.Get(ctx, name)
	if errors.Is(err, templates.ErrNotFound) {
		return t, invalid("unknown template " + name)
	}

	return t, err
}

func validateWhatsApp(in Input) error {
	hasEmailText := in.From != "" || in.Subject != "" || in.HTML != ""
	hasEmailLists := len(in.Cc)+len(in.Bcc)+len(in.ReplyTo)+len(in.Headers)+len(in.Attachments) > 0
	switch {
	case (in.Template == "") == (in.Text == ""):
		return invalid("a WhatsApp message needs either template or text")
	case hasEmailText || hasEmailLists:
		return invalid("from, cc, bcc, reply_to, subject, html, headers and attachments are only for email")
	case in.Topic != "" && (in.ContactID == "" || len(in.To) > 0):
		return invalid("topic needs contact_id and cannot be used with to")
	}

	return nil
}

func whatsAppRecipient(contact db.Contact) Addresses {
	if contact.Phone == nil {
		return nil
	}

	return Addresses{*contact.Phone}
}

func whatsAppAddresses(in Input) ([]string, error) {
	if len(in.To) != 1 || !contacts.IsPhone(in.To[0]) {
		return nil, invalid("a WhatsApp message needs one phone number in E.164 format, e.g. +212600000000")
	}

	return in.To, nil
}

func (s *Service) composeWhatsApp(ctx context.Context, in Input, _ db.Contact, contactData map[string]any) (delivery.Content, error) {
	fillsLiquid := in.Journey != nil
	if in.Text != "" {
		return s.whatsapp.Write(ctx, in.To[0], in.Text, contactData, fillsLiquid)
	}

	return s.whatsapp.Render(ctx, in.Topic != "", in.Template, in.Locale, in.Data, contactData, fillsLiquid)
}

func (s *Service) reviewWhatsApp(ctx context.Context, use Use, found *inspection) error {
	if use.Text != "" {
		return s.reviewWhatsAppText(use, found)
	}

	if err := s.whatsapp.Check(ctx, use.Topic != "", use.Template, use.Data); err != nil {
		return err
	}

	for name, value := range use.Data {
		source, _ := value.(string)
		if s.templates.Parse(templates.Content{Subject: source}) != nil || hasOpenLiquid(source) {
			return invalid("the Liquid of " + name + " is not valid")
		}
	}

	return nil
}

func (s *Service) reviewWhatsAppText(use Use, found *inspection) error {
	if s.templates.Parse(templates.Content{Text: use.Text}) != nil || hasOpenLiquid(use.Text) {
		return invalid("the Liquid of the text is not valid")
	}

	found.checkVariables(use.Text, use, found.reporter(use.Step))
	return nil
}

func validatePush(in Input) error {
	hasText := in.From != "" || in.Subject != "" || in.HTML != "" || in.Text != ""
	hasLists := len(in.To)+len(in.Cc)+len(in.Bcc)+len(in.ReplyTo)+len(in.Headers)+len(in.Attachments) > 0
	switch {
	case in.ContactID == "" || (in.Template == "") == (in.Push == nil):
		return invalid("a push notification needs contact_id and either template or push")
	case in.Topic != "" && in.Template == "":
		return invalid("topic needs template")
	case hasText || hasLists:
		return invalid("to, from, cc, bcc, reply_to, subject, html, text, headers and attachments are not used for push")
	}

	return nil
}

func pushRecipient(contact db.Contact) Addresses { return Addresses{contact.ExternalID} }

func pushAddresses(in Input) ([]string, error) { return in.To, nil }

func (s *Service) composePush(ctx context.Context, in Input, contact db.Contact, contactData map[string]any) (delivery.Content, error) {
	content, err := s.renderPush(ctx, in, contactData)
	if err != nil {
		return delivery.Content{}, err
	}

	if err := s.push.CheckDevices(ctx, in.Topic != "", contact.ID); err != nil {
		return delivery.Content{}, err
	}

	return content.Pack()
}

func (s *Service) renderPush(ctx context.Context, in Input, contactData map[string]any) (push.PushContent, error) {
	if in.Push != nil {
		return *in.Push, push.CheckData(in.Push.Data)
	}

	t, err := s.push.CheckTemplate(ctx, in.Topic != "", in.Template)
	if err != nil {
		return push.PushContent{}, err
	}

	return s.push.Fill(ctx, s.push.Pick(t, in.Locale), merge(in.Data, contactData), in.Journey != nil)
}

func (s *Service) reviewPush(ctx context.Context, use Use, found *inspection) error {
	t, err := s.push.CheckTemplate(ctx, use.Topic != "", use.Template)
	if err != nil {
		return err
	}

	for _, locale := range slices.Sorted(maps.Keys(t.Locales)) {
		source := strings.Join(t.Locales[locale].Texts(), "\n")
		found.checkVariables(source, use, found.reporter(use.Step, locale))
	}

	return nil
}

func merge[V any](all ...map[string]V) map[string]V {
	out := map[string]V{}
	for _, m := range all {
		maps.Copy(out, m)
	}

	return out
}

package messages

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/settings"
)

const testPrefix = "[Test] "

type TestInput struct {
	PreviewInput
	To      Addresses `json:"to" doc:"Addresses on the email domains in the settings" example:"\"ada@example.com\""`
	From    string    `json:"from,omitempty" doc:"Defaults to the marketing sender when the email has 'unsubscribe_url' and to the transactional sender otherwise"`
	ReplyTo Addresses `json:"reply_to,omitempty"`
}

func (s *Service) SendTest(ctx context.Context, in TestInput) (Message, error) {
	content, stream, err := s.previewEmail(ctx, in.PreviewInput)
	if err != nil {
		return Message{}, err
	}

	all, err := s.settings.Get(ctx)
	if err != nil {
		return Message{}, err
	}

	from := in.From
	if stream == marketing {
		from = cmp.Or(in.From, all.Marketing.From)
	}

	prepared, err := s.Prepare(ctx, Input{
		Type:    cmp.Or(in.Template, "test"),
		To:      in.To,
		From:    from,
		ReplyTo: in.ReplyTo,
		Subject: testPrefix + content.Subject,
		HTML:    content.HTML,
		Text:    content.Text,
	})
	if err != nil {
		return Message{}, err
	}

	if err := checkDomains(all.Organization, prepared.message.Addresses...); err != nil {
		return Message{}, err
	}

	return s.createTest(ctx, prepared, stream)
}

func (s *Service) SendPushTest(ctx context.Context, in PushPreviewInput) (Message, error) {
	content, err := s.PreviewPush(ctx, in)
	if err != nil {
		return Message{}, err
	}

	contact, err := s.contacts.Find(ctx, in.ContactID)
	if err != nil {
		return Message{}, err
	}

	all, err := s.settings.Get(ctx)
	if err != nil {
		return Message{}, err
	}

	if contact.Email == nil {
		return Message{}, invalid("the contact has no email address")
	}

	if err := checkDomains(all.Organization, *contact.Email); err != nil {
		return Message{}, err
	}

	if err := s.push.CheckDevices(ctx, false, contact.ID); err != nil {
		return Message{}, err
	}

	content.Title = testPrefix + content.Title
	packed, err := content.Pack()
	if err != nil {
		return Message{}, err
	}

	to := Addresses{contact.ExternalID}
	prepared, err := newPrepared(Input{
		Channel:   delivery.Push,
		Type:      cmp.Or(in.Template, "test"),
		ContactID: contact.ExternalID,
		To:        to,
	}, contact, to, packed)
	if err != nil {
		return Message{}, err
	}

	return s.createTest(ctx, prepared, transactional)
}

func (s *Service) createTest(ctx context.Context, prepared *Prepared, stream string) (Message, error) {
	prepared.message.TestStream = &stream
	m, err := s.create(ctx, prepared)
	if err != nil {
		return Message{}, err
	}

	return toMessage(m)
}

func checkDomains(o settings.Organization, addresses ...string) error {
	if len(o.Domains) == 0 {
		return invalid("no email domain is set in the settings")
	}

	for _, address := range addresses {
		domain := address[strings.LastIndex(address, "@")+1:]
		if !slices.Contains(o.Domains, domain) {
			return invalid("the address " + address + " is not on an email domain of the organization")
		}
	}

	return nil
}

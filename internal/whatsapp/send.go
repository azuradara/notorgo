package whatsapp

import (
	"context"
	"encoding/json"
	"errors"
	"slices"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
)

func (s *Service) Send(ctx context.Context, m delivery.Message) (delivery.Receipt, error) {
	if m.Payload == nil {
		return s.sendText(ctx, m)
	}

	return s.sendTemplate(ctx, m)
}

func (s *Service) sendText(ctx context.Context, m delivery.Message) (delivery.Receipt, error) {
	number, err := s.windowNumber(ctx, m.To[0])
	if err != nil {
		return delivery.Receipt{}, delivery.AsRejected(err)
	}

	g, err := s.graph(number)
	if err != nil {
		return delivery.Receipt{}, err
	}

	id, err := g.send(ctx, number.PhoneNumberID, m)
	return delivery.Receipt{ProviderID: id}, err
}

func (s *Service) sendTemplate(ctx context.Context, m delivery.Message) (delivery.Receipt, error) {
	var message templateMessage
	if err := json.Unmarshal(m.Payload, &message); err != nil {
		return delivery.Receipt{}, err
	}

	number, rows, err := s.sendableTemplates(ctx, m.Marketing, message.Name)
	if err != nil {
		return delivery.Receipt{}, delivery.AsRejected(err)
	}

	language := message.Language.Code
	if !slices.ContainsFunc(rows, func(t db.WhatsappTemplate) bool { return t.Language == language }) {
		return delivery.Receipt{}, delivery.RejectedError{
			Err: errors.New("the WhatsApp template " + message.Name + " (" + language + ") was changed by Meta"),
		}
	}

	g, err := s.graph(number)
	if err != nil {
		return delivery.Receipt{}, err
	}

	if err := s.reserve(ctx, number, m.Marketing, m.To[0]); err != nil {
		return delivery.Receipt{}, err
	}

	id, err := g.send(ctx, number.PhoneNumberID, m)
	if refused, ok := errors.AsType[graphError](err); ok && refused.Code == codeOptedOut {
		if stopErr := s.Stop(ctx, m.To[0]); stopErr != nil {
			err = stopErr
		}
	}

	return delivery.Receipt{ProviderID: id}, err
}

package messages

import (
	"context"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
)

const manual = "manual"

type Suppression struct {
	Email     string    `json:"email,omitempty" example:"ada@example.com"`
	Phone     string    `json:"phone,omitempty" doc:"Set for WhatsApp"`
	Reason    string    `json:"reason" enum:"bounced,complained,manual,unsubscribed" doc:"'unsubscribed' is a phone number that stopped marketing messages on WhatsApp. It still gets messages without a topic" example:"bounced"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Service) Suppressions(ctx context.Context, channel, reason, search, after string, limit int32) (db.Page[Suppression], error) {
	rows, err := s.q.ListSuppressions(ctx, db.ListSuppressionsParams{
		Channel: channel,
		Reason:  db.Optional(reason),
		Search:  strings.ToLower(strings.TrimSpace(search)),
		After:   strings.ToLower(after),
		Lim:     limit + 1,
	})
	return db.NewPage(rows, err, limit, func(r db.Suppression) (Suppression, error) {
		return toSuppression(r), nil
	})
}

func (s *Service) Suppress(ctx context.Context, address string) (Suppression, error) {
	channel := channelOf(address)
	if channel == delivery.Email {
		var err error
		if address, err = contacts.NormalizeEmail(address); err != nil {
			return Suppression{}, err
		}
	}

	r, err := s.q.Suppress(ctx, db.SuppressParams{Channel: channel, Recipient: address, Reason: manual})
	return toSuppression(r), err
}

func (s *Service) Unsuppress(ctx context.Context, address string) error {
	n, err := s.q.Unsuppress(ctx, db.UnsuppressParams{
		Channel:   channelOf(address),
		Recipient: strings.ToLower(address),
	})
	return db.Found(n, err, huma.Error404NotFound("the recipient is not blocked"))
}

func channelOf(address string) string {
	if contacts.IsPhone(address) {
		return delivery.WhatsApp
	}

	return delivery.Email
}

func toSuppression(r db.Suppression) Suppression {
	out := Suppression{Reason: r.Reason, CreatedAt: r.CreatedAt}
	if r.Channel == delivery.WhatsApp {
		out.Phone = r.Recipient
	} else {
		out.Email = r.Recipient
	}

	return out
}

package consent

import (
	"cmp"
	"context"
	"errors"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/settings"
)

const (
	subscribed   = "subscribed"
	unsubscribed = "unsubscribed"
)

type Subscription struct {
	Topic      string     `json:"topic" example:"newsletter"`
	Subscribed bool       `json:"subscribed" example:"true"`
	Source     *string    `json:"source" doc:"Null when the contact made no choice" example:"signup_form"`
	UpdatedAt  *time.Time `json:"updated_at" doc:"Null when the contact made no choice" example:"2026-01-31T09:00:00Z"`
}

type Subscriptions struct {
	Channel            string         `json:"channel" enum:"email,whatsapp,push"`
	UnsubscribedAt     *time.Time     `json:"unsubscribed_at" doc:"Set when the contact unsubscribed from every topic, or stopped marketing messages on this channel"`
	UnsubscribedSource *string        `json:"unsubscribed_source"`
	Topics             []Subscription `json:"topics"`
}

type Change struct {
	Channel      string          `json:"channel,omitempty" enum:"email,whatsapp,push" doc:"The channel of the choices. Defaults to 'email'"`
	Unsubscribed *bool           `json:"unsubscribed,omitempty" doc:"Send true to unsubscribe the contact from every topic on all channels and false to undo it. With 'whatsapp' it only applies to the phone number on WhatsApp, and with 'push' it is refused"`
	Topics       map[string]bool `json:"topics,omitempty" doc:"Topic names with true for subscribed and false for unsubscribed" example:"{\"newsletter\":true}"`
	Source       string          `json:"source,omitempty" maxLength:"100" doc:"Where the choice was made, e.g. signup_form. Defaults to 'api'" example:"signup_form"`
}

type Service struct {
	pool     *pgxpool.Pool
	q        *db.Queries
	contacts *contacts.Service
	url      string
	locale   string
	settings *settings.Service
}

func NewService(
	pool *pgxpool.Pool,
	contactsSvc *contacts.Service,
	url, locale string,
	settingsSvc *settings.Service,
) *Service {
	return &Service{
		pool:     pool,
		q:        db.New(pool),
		contacts: contactsSvc,
		url:      strings.TrimSuffix(url, "/"),
		locale:   locale,
		settings: settingsSvc,
	}
}

func (s *Service) Get(ctx context.Context, contactID, channel string) (Subscriptions, error) {
	c, err := s.contacts.Find(ctx, contactID)
	if err != nil {
		return Subscriptions{}, err
	}

	rows, err := s.q.ContactTopics(ctx, db.ContactTopicsParams{ContactID: c.ID, Channel: channel})
	if err != nil {
		return Subscriptions{}, err
	}

	out := Subscriptions{
		Channel:            channel,
		UnsubscribedAt:     c.UnsubscribedAt,
		UnsubscribedSource: c.UnsubscribedSource,
		Topics:             make([]Subscription, len(rows)),
	}
	for i, row := range rows {
		out.Topics[i] = Subscription{
			Topic:      row.Name,
			Subscribed: row.Subscribed,
			Source:     row.Source,
			UpdatedAt:  row.UpdatedAt,
		}
	}

	if out.UnsubscribedAt == nil && channel == delivery.WhatsApp {
		out.UnsubscribedAt, err = s.optedOutAt(ctx, c)
		if err != nil {
			return Subscriptions{}, err
		}
	}

	return out, nil
}

func (s *Service) Update(ctx context.Context, contactID string, change Change) (Subscriptions, error) {
	c, err := s.contacts.Find(ctx, contactID)
	if err != nil {
		return Subscriptions{}, err
	}

	change.Source = cmp.Or(change.Source, "api")
	change.Channel = cmp.Or(change.Channel, delivery.Email)
	if change.Channel == delivery.Push && change.Unsubscribed != nil {
		return Subscriptions{}, huma.Error422UnprocessableEntity("unsubscribed cannot be used with push. Send the topics instead")
	}

	if err := s.save(ctx, c, change); err != nil {
		return Subscriptions{}, err
	}

	return s.Get(ctx, contactID, change.Channel)
}

func (s *Service) optedOutAt(ctx context.Context, c db.Contact) (*time.Time, error) {
	if c.Phone == nil {
		return nil, nil
	}

	at, err := s.q.OptedOut(ctx, db.OptedOutParams{Channel: delivery.WhatsApp, Recipient: *c.Phone})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	return &at, err
}

func (s *Service) save(ctx context.Context, c db.Contact, changes ...Change) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		for _, change := range changes {
			if err := saveUnsubscribed(ctx, q, c, change); err != nil {
				return err
			}

			if err := saveTopics(ctx, q, c, change); err != nil {
				return err
			}
		}

		return nil
	})
}

func saveUnsubscribed(ctx context.Context, q *db.Queries, c db.Contact, change Change) error {
	if change.Unsubscribed == nil {
		return nil
	}

	if change.Channel == delivery.WhatsApp {
		return saveOptOut(ctx, q, c, *change.Unsubscribed)
	}

	if *change.Unsubscribed {
		return q.Unsubscribe(ctx, db.UnsubscribeParams{ID: c.ID, Source: change.Source})
	}

	return q.Resubscribe(ctx, c.ID)
}

func saveOptOut(ctx context.Context, q *db.Queries, c db.Contact, optedOut bool) error {
	if c.Phone == nil {
		return huma.Error422UnprocessableEntity("the contact has no phone number")
	}

	if !optedOut {
		return q.EndOptOut(ctx, db.EndOptOutParams{Channel: delivery.WhatsApp, Recipient: *c.Phone})
	}

	if _, err := q.Suppress(ctx, db.SuppressParams{
		Channel:   delivery.WhatsApp,
		Recipient: *c.Phone,
		Reason:    unsubscribed,
	}); err != nil {
		return err
	}

	return q.CloseWhatsAppWindow(ctx, *c.Phone)
}

func saveTopics(ctx context.Context, q *db.Queries, c db.Contact, change Change) error {
	for topic, on := range change.Topics {
		n, err := q.SaveSubscription(ctx, db.SaveSubscriptionParams{
			ContactID:  c.ID,
			Channel:    change.Channel,
			Topic:      topic,
			Subscribed: on,
			Source:     change.Source,
		})
		if err != nil {
			return err
		}

		if n == 0 {
			return unknownTopic(topic)
		}
	}

	return nil
}

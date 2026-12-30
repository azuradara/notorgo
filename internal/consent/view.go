package consent

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/settings"
	"github.com/azuradara/notorgo/internal/templates"
)

type view struct {
	Text     text
	Sender   string
	Brand    settings.Brand
	Ink      string
	Email    string
	Topic    *choice
	Topics   []choice
	Stopped  bool
	Phone    string
	WhatsApp []choice
	Push     []choice
	Saved    bool
	Missing  bool
}

type choice struct {
	Name   string
	On     bool
	stored bool
	Label
}

func (s *Service) view(ctx context.Context, current settings.Settings, c db.Contact, topic string) (view, error) {
	lang := cmp.Or(contacts.Locale(c), s.locale)
	active := c.UnsubscribedAt == nil
	v := view{Text: text{Lang: lang}, Stopped: !active}
	if c.Email != nil {
		v.Email = maskEmail(*c.Email)
	}

	var err error
	v.Topics, err = s.choices(ctx, c, delivery.Email, lang, active)
	if err != nil {
		return v, err
	}

	i := slices.IndexFunc(v.Topics, func(t choice) bool { return t.Name == topic })
	if i >= 0 {
		v.Topic = &v.Topics[i]
	}

	hasDevice, err := s.hasDevice(ctx, current.Marketing.PushID, c)
	if err != nil {
		return v, err
	}

	if hasDevice {
		v.Push, err = s.choices(ctx, c, delivery.Push, lang, active)
		if err != nil {
			return v, err
		}
	}

	if c.Phone == nil || current.Marketing.WhatsAppID == nil {
		return v, nil
	}

	optedOutAt, err := s.optedOutAt(ctx, c)
	if err != nil {
		return v, err
	}

	v.Phone = maskPhone(*c.Phone)
	v.WhatsApp, err = s.choices(ctx, c, delivery.WhatsApp, lang, active && optedOutAt == nil)
	return v, err
}

func (s *Service) hasDevice(ctx context.Context, appID *int64, c db.Contact) (bool, error) {
	if appID == nil {
		return false, nil
	}

	devices, err := s.q.PushDevices(ctx, db.PushDevicesParams{AppID: *appID, ContactID: c.ID})
	return len(devices) > 0, err
}

func (s *Service) choices(ctx context.Context, c db.Contact, channel, lang string, active bool) ([]choice, error) {
	rows, err := s.q.ContactTopics(ctx, db.ContactTopicsParams{ContactID: c.ID, Channel: channel})
	return db.Try(rows, err, func(row db.ContactTopicsRow) (choice, error) {
		var labels map[string]Label
		err := json.Unmarshal(row.Locales, &labels)
		return choice{
			Name:   row.Name,
			On:     row.Subscribed && active,
			stored: row.Subscribed,
			Label:  templates.Pick(labels, lang, s.locale),
		}, err
	})
}

func maskEmail(address string) string {
	_, size := utf8.DecodeRuneInString(address)
	return address[:size] + "•••" + address[strings.LastIndex(address, "@"):]
}

func maskPhone(number string) string { return "•••" + number[len(number)-2:] }

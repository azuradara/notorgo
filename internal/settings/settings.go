package settings

import (
	"context"
	"errors"
	"net/mail"
	"net/url"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/locale"
)

const foreignKeyViolation = "23503"

type Stream struct {
	MailerID   *int64 `json:"mailer_id" doc:"The mailer that sends these messages"`
	WhatsAppID *int64 `json:"whatsapp_id" doc:"The WhatsApp number that sends these messages"`
	PushID     *int64 `json:"push_id" doc:"The push app that gets these messages"`
	From       string `json:"from" maxLength:"320" doc:"The sender of messages without from, e.g. Acme <hello@acme.test>"`
}

type Organization struct {
	Name     string   `json:"name" maxLength:"100" doc:"Shown in the dashboard and on the preferences page. It is 'organization.name' in a template" example:"Acme"`
	Address  string   `json:"address" maxLength:"300" doc:"The postal address. It is 'organization.address' in a template" example:"1 Example Street, Casablanca"`
	Timezone string   `json:"timezone" minLength:"1" maxLength:"64" doc:"IANA name, e.g. Africa/Casablanca. New journeys in the dashboard start with it" example:"Africa/Casablanca"`
	Domains  []string `json:"domains" maxItems:"20" doc:"Your own email domains, e.g. acme.com. Test emails are only sent to addresses on them" example:"[\"example.com\"]"`
}

type Settings struct {
	Organization   Organization `json:"organization"`
	Transactional  Stream       `json:"transactional" doc:"Messages without a topic"`
	Marketing      Stream       `json:"marketing" doc:"Messages with a topic"`
	Brand          Brand        `json:"brand" doc:"The look of the preferences page and of push previews, and the color of the icon"`
	UTM            UTM          `json:"utm"`
	BroadcastShare int32        `json:"broadcast_share" minimum:"1" maximum:"100" doc:"Percentage of the daily limit that broadcasts can use. On WhatsApp, the marketing messages of journeys are included"`
	MarketingGap   int32        `json:"marketing_gap_hours" minimum:"0" maximum:"168" doc:"Hours between two marketing emails to a contact. An email of a journey waits until they are over, and transactional emails and broadcasts do not wait. 0 turns it off" example:"24"`
	BodyDays       int32        `json:"body_days" minimum:"1" maximum:"3650" doc:"Message bodies are deleted after this number of days"`
	MessageDays    int32        `json:"message_days" minimum:"1" maximum:"3650" doc:"Messages are deleted after this number of days"`
}

type Service struct {
	q *db.Queries
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{db.New(pool)} }

func (s *Service) Get(ctx context.Context) (Settings, error) {
	row, err := s.q.Settings(ctx)
	return fromRow(row), err
}

func (s *Service) Stream(ctx context.Context, marketing bool) (Stream, error) {
	current, err := s.Get(ctx)
	if marketing {
		return current.Marketing, err
	}

	return current.Transactional, err
}

func (s *Service) Update(ctx context.Context, in Settings) (Settings, error) {
	if err := validate(in); err != nil {
		return Settings{}, err
	}

	domains, err := normalizeDomains(in.Organization.Domains)
	if err != nil {
		return Settings{}, err
	}

	row, err := s.q.UpdateSettings(ctx, db.UpdateSettingsParams{
		TransactionalMailer:   in.Transactional.MailerID,
		TransactionalFrom:     in.Transactional.From,
		TransactionalWhatsapp: in.Transactional.WhatsAppID,
		TransactionalPush:     in.Transactional.PushID,
		MarketingMailer:       in.Marketing.MailerID,
		MarketingFrom:         in.Marketing.From,
		MarketingWhatsapp:     in.Marketing.WhatsAppID,
		MarketingPush:         in.Marketing.PushID,
		BroadcastShare:        in.BroadcastShare,
		MarketingGapHours:     in.MarketingGap,
		BodyDays:              in.BodyDays,
		MessageDays:           in.MessageDays,
		LogoUrl:               in.Brand.LogoURL,
		DarkLogoUrl:           in.Brand.DarkLogoURL,
		BrandColor:            in.Brand.Color,
		OrganizationName:      strings.TrimSpace(in.Organization.Name),
		OrganizationAddress:   strings.TrimSpace(in.Organization.Address),
		Timezone:              in.Organization.Timezone,
		Domains:               domains,
		UtmEnabled:            in.UTM.Enabled,
		UtmSource:             strings.TrimSpace(in.UTM.Source),
		UtmMedium:             strings.TrimSpace(in.UTM.Medium),
	})
	if e, ok := errors.AsType[*pgconn.PgError](err); ok && e.Code == foreignKeyViolation {
		return Settings{}, huma.Error422UnprocessableEntity("unknown mailer, WhatsApp number or push app")
	}

	return fromRow(row), err
}

func validate(in Settings) error {
	if !validSender(in.Transactional.From) {
		return huma.Error422UnprocessableEntity("the transactional sender is not a valid email address")
	}

	if !validSender(in.Marketing.From) {
		return huma.Error422UnprocessableEntity("the marketing sender is not a valid email address")
	}

	if !validLogo(in.Brand.LogoURL) || !validLogo(in.Brand.DarkLogoURL) {
		return huma.Error422UnprocessableEntity("the logo is not a valid address, e.g. https://cdn.acme.test/logo.png")
	}

	return locale.CheckTimezone(in.Organization.Timezone)
}

func validSender(from string) bool {
	if from == "" {
		return true
	}

	_, err := mail.ParseAddress(from)
	return err == nil
}

func validLogo(address string) bool {
	if address == "" {
		return true
	}

	u, err := url.Parse(address)
	return err == nil && u.Host != "" && (u.Scheme == "https" || u.Scheme == "http")
}

func normalizeDomains(domains []string) ([]string, error) {
	out := make([]string, len(domains))
	for i, domain := range domains {
		address, err := contacts.NormalizeEmail("a@" + strings.TrimSpace(domain))
		if err != nil {
			return nil, huma.Error422UnprocessableEntity("invalid domain " + domain)
		}

		out[i] = strings.TrimPrefix(address, "a@")
	}

	return out, nil
}

func fromRow(row db.Setting) Settings {
	return Settings{
		Organization: Organization{
			Name:     row.OrganizationName,
			Address:  row.OrganizationAddress,
			Timezone: row.Timezone,
			Domains:  row.Domains,
		},
		Transactional: Stream{
			MailerID:   row.TransactionalMailer,
			WhatsAppID: row.TransactionalWhatsapp,
			PushID:     row.TransactionalPush,
			From:       row.TransactionalFrom,
		},
		Marketing: Stream{
			MailerID:   row.MarketingMailer,
			WhatsAppID: row.MarketingWhatsapp,
			PushID:     row.MarketingPush,
			From:       row.MarketingFrom,
		},
		Brand: Brand{
			LogoURL:     row.LogoUrl,
			DarkLogoURL: row.DarkLogoUrl,
			Color:       row.BrandColor,
		},
		UTM: UTM{
			Enabled: row.UtmEnabled,
			Source:  row.UtmSource,
			Medium:  row.UtmMedium,
		},
		BroadcastShare: row.BroadcastShare,
		MarketingGap:   row.MarketingGapHours,
		BodyDays:       row.BodyDays,
		MessageDays:    row.MessageDays,
	}
}

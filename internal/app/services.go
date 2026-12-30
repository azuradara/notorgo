package app

import (
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/azuradara/notorgo/internal/api"
	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/broadcasts"
	"github.com/azuradara/notorgo/internal/consent"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/images"
	"github.com/azuradara/notorgo/internal/imports"
	"github.com/azuradara/notorgo/internal/journeys"
	"github.com/azuradara/notorgo/internal/mailers"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/objects"
	"github.com/azuradara/notorgo/internal/push"
	"github.com/azuradara/notorgo/internal/segments"
	"github.com/azuradara/notorgo/internal/settings"
	"github.com/azuradara/notorgo/internal/templates"
	"github.com/azuradara/notorgo/internal/users"
	"github.com/azuradara/notorgo/internal/whatsapp"
)

func build(pool *pgxpool.Pool, jobs *river.Client[pgx.Tx], c Config) (api.Services, error) {
	settingsSvc := settings.NewService(pool)
	contactsSvc := contacts.NewService(pool, jobs)
	templatesSvc := templates.NewService(pool, c.Locale)
	segmentsSvc := segments.NewService(pool)
	consentSvc := consent.NewService(pool, contactsSvc, c.PublicURL, c.Locale, settingsSvc)

	whatsappSvc, err := whatsapp.NewService(pool, templatesSvc, c.SecretKey, c.AppURL, c.PublicURL, c.WhatsAppURL)
	if err != nil {
		return api.Services{}, err
	}

	pushSvc, err := push.NewService(pool, templatesSvc, c.SecretKey, c.FirebaseURL)
	if err != nil {
		return api.Services{}, err
	}

	mailersSvc, err := mailers.NewService(pool, settingsSvc, c.SecretKey, c.AppURL)
	if err != nil {
		return api.Services{}, err
	}

	imagesSvc, err := images.NewService(pool, c.SecretKey)
	if err != nil {
		return api.Services{}, err
	}

	importsSvc, err := imports.NewService(pool, jobs, imagesSvc, segmentsSvc, c.SecretKey)
	if err != nil {
		return api.Services{}, err
	}

	courier, err := journeys.NewCourier(pool, c.SecretKey)
	if err != nil {
		return api.Services{}, err
	}

	messagesSvc := messages.NewService(
		pool,
		jobs,
		contactsSvc,
		templatesSvc,
		consentSvc,
		settingsSvc,
		whatsappSvc,
		pushSvc,
	)
	broadcastsSvc := broadcasts.NewService(
		pool,
		jobs,
		segmentsSvc,
		templatesSvc,
		consentSvc,
		messagesSvc,
		settingsSvc,
		whatsappSvc,
		pushSvc,
	)

	usersSvc, err := users.NewService(pool, messagesSvc, c.AppURL)
	if err != nil {
		return api.Services{}, err
	}

	return api.Services{
		Auth:       auth.NewService(pool),
		Consent:    consentSvc,
		Contacts:   contactsSvc,
		Templates:  templatesSvc,
		Messages:   messagesSvc,
		Objects:    objects.NewService(pool, contactsSvc),
		Segments:   segmentsSvc,
		Users:      usersSvc,
		WhatsApp:   whatsappSvc,
		Push:       pushSvc,
		Broadcasts: broadcastsSvc,
		Images:     imagesSvc,
		Imports:    importsSvc,
		Journeys:   journeys.NewService(pool, messagesSvc, segmentsSvc),
		Courier:    courier,
		Mailers:    mailersSvc,
		Settings:   settingsSvc,
	}, nil
}

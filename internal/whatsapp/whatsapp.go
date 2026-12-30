package whatsapp

import (
	"context"
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/secret"
	"github.com/azuradara/notorgo/internal/templates"
)

const (
	Path = "/webhooks/whatsapp"

	retryAfter = 5 * time.Minute
)

type WebhookSetup struct {
	CallbackURL string `json:"callback_url"`
	VerifyToken string `json:"verify_token"`
}

type Service struct {
	pool      *pgxpool.Pool
	q         *db.Queries
	templates *templates.Service
	box       secret.Box
	graphURL  string
	publicURL string
	setup     WebhookSetup
}

func NewService(pool *pgxpool.Pool, templatesSvc *templates.Service, key, appURL, publicURL, graphURL string) (*Service, error) {
	box, err := secret.NewBox(key, "whatsapp")
	if err != nil {
		return nil, err
	}

	token, err := hkdf.Key(sha256.New, []byte(key), nil, "whatsapp webhook", 16)
	if err != nil {
		return nil, err
	}

	return &Service{
		pool:      pool,
		q:         db.New(pool),
		templates: templatesSvc,
		box:       box,
		graphURL:  graphURL,
		publicURL: strings.TrimSuffix(publicURL, "/"),
		setup: WebhookSetup{
			CallbackURL: strings.TrimSuffix(appURL, "/") + Path,
			VerifyToken: hex.EncodeToString(token),
		},
	}, nil
}

func (s *Service) Setup() WebhookSetup { return s.setup }

func (s *Service) Stop(ctx context.Context, phone string) error {
	_, err := s.q.Suppress(ctx, db.SuppressParams{
		Channel:   delivery.WhatsApp,
		Recipient: phone,
		Reason:    delivery.Unsubscribed,
	})
	return errors.Join(err, s.q.CloseWhatsAppWindow(ctx, phone))
}

func (s *Service) Resume(ctx context.Context, phone string) error {
	return s.q.EndOptOut(ctx, db.EndOptOutParams{Channel: delivery.WhatsApp, Recipient: phone})
}

func (s *Service) connect(ctx context.Context, marketing bool) (db.WhatsappNumber, graph, error) {
	number, err := s.number(ctx, marketing)
	if err != nil {
		return number, graph{}, err
	}

	g, err := s.graph(number)
	return number, g, err
}

func (s *Service) number(ctx context.Context, marketing bool) (db.WhatsappNumber, error) {
	number, err := s.q.WhatsAppNumberFor(ctx, marketing)
	return number, db.NoRows(err, delivery.ThrottledError{
		Err:  huma.Error422UnprocessableEntity("no " + streamName(marketing) + " WhatsApp number is selected in the settings"),
		Wait: retryAfter,
	})
}

func (s *Service) graph(number db.WhatsappNumber) (graph, error) {
	token, err := s.box.Open(number.Token)
	return graph{url: s.graphURL, token: token}, err
}

func streamName(marketing bool) string {
	if marketing {
		return "marketing"
	}

	return "transactional"
}

func unprocessable(err error) error {
	return huma.Error422UnprocessableEntity(err.Error())
}

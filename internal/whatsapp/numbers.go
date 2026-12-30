package whatsapp

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/azuradara/notorgo/internal/db"
)

var (
	ErrNotFound = huma.Error404NotFound("WhatsApp number not found")
	nonDigits   = regexp.MustCompile(`\D`)
)

type NumberConnection struct {
	Name          string `json:"name" minLength:"1" maxLength:"100"`
	PhoneNumberID string `json:"phone_number_id" pattern:"^[0-9]{1,32}$" patternDescription:"ID from WhatsApp Manager"`
	AccountID     string `json:"account_id" pattern:"^[0-9]{1,32}$" patternDescription:"ID from WhatsApp Manager" doc:"The ID of the WhatsApp Business account of the number"`
	AppID         string `json:"app_id" pattern:"^[0-9]{1,32}$" patternDescription:"ID of the Meta app" doc:"The example files of templates are uploaded to this Meta app"`
	Token         string `json:"token,omitempty" maxLength:"1024" doc:"The access token of a system user. The saved one is kept without it"`
	AppSecret     string `json:"app_secret,omitempty" maxLength:"1024" doc:"The secret of the Meta app, which signs the webhooks. The saved one is kept without it"`
	UnknownReply  string `json:"unknown_reply,omitempty" maxLength:"4096" doc:"The answer to people without a contact who write to this number. It is sent once in 24 hours to each person"`
}

type Number struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Phone         string    `json:"phone" example:"+212600000000"`
	PhoneNumberID string    `json:"phone_number_id"`
	AccountID     string    `json:"account_id"`
	AppID         string    `json:"app_id"`
	UnknownReply  string    `json:"unknown_reply"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type NumberStatus struct {
	Quality   string `json:"quality" doc:"GREEN, YELLOW, RED or UNKNOWN" example:"GREEN"`
	Limit     string `json:"limit" doc:"The contacts that all numbers of the business portfolio can reach in 24 hours" example:"TIER_2K"`
	Reached   int64  `json:"reached" doc:"The contacts that got a message from any number in the last 24 hours" example:"312"`
	Marketing string `json:"marketing" doc:"The status of the account in the Marketing Messages API" example:"ONBOARDED"`
}

func (s *Service) List(ctx context.Context) ([]Number, error) {
	rows, err := s.q.WhatsAppNumbers(ctx)
	return db.Map(rows, err, numberView)
}

func (s *Service) Create(ctx context.Context, input NumberConnection) (Number, error) {
	if input.Token == "" || input.AppSecret == "" {
		return Number{}, huma.Error422UnprocessableEntity("the access token and the app secret are required")
	}

	details, remote, err := s.check(ctx, input)
	if err != nil {
		return Number{}, err
	}

	return s.saveNumber(ctx, input.AccountID, remote, func(q *db.Queries) (db.WhatsappNumber, error) {
		return q.CreateWhatsAppNumber(ctx, db.CreateWhatsAppNumberParams{
			Name:           input.Name,
			Phone:          details.Phone,
			PhoneNumberID:  input.PhoneNumberID,
			AccountID:      input.AccountID,
			AppID:          input.AppID,
			Token:          s.box.Seal(input.Token),
			AppSecret:      s.box.Seal(input.AppSecret),
			Quality:        details.Quality,
			MessagingLimit: details.Limit,
			UnknownReply:   strings.TrimSpace(input.UnknownReply),
		})
	})
}

func (s *Service) Update(ctx context.Context, id int64, input NumberConnection) (Number, error) {
	row, err := s.q.WhatsAppNumber(ctx, id)
	if err != nil {
		return Number{}, db.NoRows(err, ErrNotFound)
	}

	input.Token, err = s.orSaved(input.Token, row.Token)
	if err != nil {
		return Number{}, err
	}

	input.AppSecret, err = s.orSaved(input.AppSecret, row.AppSecret)
	if err != nil {
		return Number{}, err
	}

	details, remote, err := s.check(ctx, input)
	if err != nil {
		return Number{}, err
	}

	return s.saveNumber(ctx, input.AccountID, remote, func(q *db.Queries) (db.WhatsappNumber, error) {
		return q.UpdateWhatsAppNumber(ctx, db.UpdateWhatsAppNumberParams{
			ID:             id,
			Name:           input.Name,
			Phone:          details.Phone,
			PhoneNumberID:  input.PhoneNumberID,
			AccountID:      input.AccountID,
			AppID:          input.AppID,
			Token:          s.box.Seal(input.Token),
			AppSecret:      s.box.Seal(input.AppSecret),
			Quality:        details.Quality,
			MessagingLimit: details.Limit,
			UnknownReply:   strings.TrimSpace(input.UnknownReply),
		})
	})
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	n, err := s.q.DeleteWhatsAppNumber(ctx, id)
	return db.Found(n, numberError(err), ErrNotFound)
}

func (s *Service) Status(ctx context.Context, id int64) (NumberStatus, error) {
	row, err := s.q.WhatsAppNumber(ctx, id)
	if err != nil {
		return NumberStatus{}, db.NoRows(err, ErrNotFound)
	}

	g, err := s.graph(row)
	if err != nil {
		return NumberStatus{}, err
	}

	details, err := g.number(ctx, row.PhoneNumberID)
	if err != nil {
		return NumberStatus{}, unprocessable(err)
	}

	onboarding, err := g.onboarding(ctx, row.AccountID)
	if err != nil {
		return NumberStatus{}, unprocessable(err)
	}

	reached, err := s.q.WhatsAppReached(ctx)
	return NumberStatus{
		Quality:   details.Quality,
		Limit:     details.Limit,
		Reached:   reached,
		Marketing: onboarding,
	}, err
}

func (s *Service) orSaved(value string, sealed []byte) (string, error) {
	if value != "" {
		return value, nil
	}

	return s.box.Open(sealed)
}

func (s *Service) check(ctx context.Context, input NumberConnection) (numberDetails, []remoteTemplate, error) {
	g := graph{url: s.graphURL, token: input.Token}
	details, err := g.number(ctx, input.PhoneNumberID)
	if err != nil {
		return details, nil, unprocessable(err)
	}

	found, err := g.hasNumber(ctx, input.AccountID, input.PhoneNumberID)
	if err != nil {
		return details, nil, unprocessable(err)
	}

	if !found {
		return details, nil, huma.Error422UnprocessableEntity("the number is not in this WhatsApp Business account")
	}

	remote, err := g.templates(ctx, input.AccountID)
	if err != nil {
		return details, nil, unprocessable(err)
	}

	if err := g.subscribe(ctx, input.AccountID); err != nil {
		return details, nil, unprocessable(err)
	}

	details.Phone = "+" + nonDigits.ReplaceAllString(details.Phone, "")
	return details, remote, nil
}

func (s *Service) saveNumber(ctx context.Context, account string, remote []remoteTemplate, write func(*db.Queries) (db.WhatsappNumber, error)) (Number, error) {
	var row db.WhatsappNumber
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		var err error
		row, err = write(q)
		if err != nil {
			return err
		}

		return replaceTemplates(ctx, q, account, remote)
	})
	return numberView(row), numberError(err)
}

func numberError(err error) error {
	if e, ok := errors.AsType[*pgconn.PgError](err); ok && strings.Contains(e.ConstraintName, "phone_number_id") {
		return huma.Error409Conflict("this WhatsApp number is already added")
	}

	err = db.Conflict(err, "a WhatsApp number with this name exists", "the WhatsApp number is used in the settings")
	return db.NoRows(err, ErrNotFound)
}

func numberView(row db.WhatsappNumber) Number {
	return Number{
		ID:            row.ID,
		Name:          row.Name,
		Phone:         row.Phone,
		PhoneNumberID: row.PhoneNumberID,
		AccountID:     row.AccountID,
		AppID:         row.AppID,
		UnknownReply:  row.UnknownReply,
		CreatedAt:     row.CreatedAt,
		UpdatedAt:     row.UpdatedAt,
	}
}

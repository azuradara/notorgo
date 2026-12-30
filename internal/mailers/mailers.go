package mailers

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/azuradara/notorgo/internal/amazon"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/email"
	"github.com/azuradara/notorgo/internal/secret"
	"github.com/azuradara/notorgo/internal/ses"
	"github.com/azuradara/notorgo/internal/settings"
)

const (
	providerTimeout = 20 * time.Second
	defaultRate     = 10
)

var ErrNotFound = huma.Error404NotFound("mailer not found")

type Config struct {
	SES  *ses.Config       `json:"ses,omitempty"`
	SMTP *email.SMTPConfig `json:"smtp,omitempty"`
}

func (c Config) drivers() []email.Driver {
	var drivers []email.Driver
	if c.SES != nil {
		drivers = append(drivers, c.SES)
	}

	if c.SMTP != nil {
		drivers = append(drivers, c.SMTP)
	}

	return drivers
}

func (c Config) driver() email.Driver { return c.drivers()[0] }

func (c Config) account() email.Account {
	if len(c.drivers()) == 0 {
		return email.Account{}
	}

	return c.driver().Account()
}

type Connection struct {
	Name string `json:"name" minLength:"1" maxLength:"100"`
	Config
	Secret    string `json:"secret,omitempty" maxLength:"1024" doc:"The SES secret access key or the SMTP password. The saved one is kept without it, as long as the server and the user stay the same"`
	PerSecond *int32 `json:"per_second,omitempty" minimum:"1" maximum:"10000" doc:"Emails per second. Defaults to the rate of the SES account, or 10 with SMTP"`
	Daily     *int32 `json:"daily,omitempty" minimum:"1" doc:"Emails in 24 hours. SES accounts also have their own limit"`
}

type Mailer struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Config
	PerSecond *int32    `json:"per_second"`
	Daily     *int32    `json:"daily"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Quota struct {
	Daily   int64 `json:"daily"`
	Sent    int64 `json:"sent" doc:"Emails sent in the last 24 hours"`
	Account bool  `json:"account" doc:"True for the limit of the SES account, which counts the emails of all its apps"`
}

type Status struct {
	PerSecond int64   `json:"per_second" doc:"The send rate in use"`
	Quotas    []Quota `json:"quotas"`
	Sandbox   bool    `json:"sandbox" doc:"The SES account can only send to verified addresses"`
	Paused    bool    `json:"paused" doc:"AWS stopped the SES account"`
	Events    string  `json:"events" enum:"connected,pending,missing,unknown,unavailable" doc:"Whether deliveries, bounces and complaints are received. They are unavailable with SMTP"`
	email.Tracking
}

type Service struct {
	q        *db.Queries
	settings *settings.Service
	box      secret.Box
	appURL   string
}

func NewService(pool *pgxpool.Pool, settingsSvc *settings.Service, key, appURL string) (*Service, error) {
	box, err := secret.NewBox(key, "mailers")
	return &Service{
		q:        db.New(pool),
		settings: settingsSvc,
		box:      box,
		appURL:   strings.TrimSuffix(appURL, "/"),
	}, err
}

func (s *Service) List(ctx context.Context) ([]Mailer, error) {
	rows, err := s.q.Mailers(ctx)
	return db.Try(rows, err, body)
}

func (s *Service) Create(ctx context.Context, in Connection) (Mailer, error) {
	config, err := s.check(ctx, in)
	if err != nil {
		return Mailer{}, err
	}

	row, err := s.q.CreateMailer(ctx, db.CreateMailerParams{
		Name:      in.Name,
		Config:    config,
		Secret:    s.box.Seal(in.Secret),
		PerSecond: in.PerSecond,
		Daily:     in.Daily,
	})
	if err != nil {
		return Mailer{}, refused(err)
	}

	return body(db.Mailer(row))
}

func (s *Service) Update(ctx context.Context, id int64, in Connection) (Mailer, error) {
	_, saved, secret, err := s.find(ctx, id)
	if err != nil {
		return Mailer{}, err
	}

	if in.Secret == "" && in.account() == saved.account() {
		in.Secret = secret
	}

	config, err := s.check(ctx, in)
	if err != nil {
		return Mailer{}, err
	}

	row, err := s.q.UpdateMailer(ctx, db.UpdateMailerParams{
		ID:        id,
		Name:      in.Name,
		Config:    config,
		Secret:    s.box.Seal(in.Secret),
		PerSecond: in.PerSecond,
		Daily:     in.Daily,
	})
	if err != nil {
		return Mailer{}, refused(err)
	}

	return body(row)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	n, err := s.q.DeleteMailer(ctx, id)
	return db.Found(n, refused(err), ErrNotFound)
}

func (s *Service) Status(ctx context.Context, id int64) (Status, error) {
	row, config, secret, err := s.find(ctx, id)
	if err != nil {
		return Status{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, providerTimeout)
	defer cancel()
	provider, err := config.driver().Connect(ctx, secret)
	if err != nil {
		return Status{}, unreachable(err)
	}

	account := email.Status{Events: email.Unavailable}
	if tracker, ok := provider.(email.Tracker); ok {
		account, err = tracker.Status(ctx, s.appURL)
		if err != nil {
			return Status{}, unreachable(err)
		}
	}

	limits, err := s.withOwnLimits(ctx, row, account.Limits)
	if err != nil {
		return Status{}, err
	}

	quotas := make([]Quota, len(limits.Quotas))
	for i, q := range limits.Quotas {
		quotas[i] = Quota(q)
	}

	return Status{
		PerSecond: limits.PerSecond,
		Quotas:    quotas,
		Sandbox:   account.Sandbox,
		Paused:    account.Paused,
		Events:    account.Events,
		Tracking:  account.Tracking,
	}, nil
}

func (s *Service) SendTest(ctx context.Context, id int64, to string) error {
	_, config, secret, err := s.find(ctx, id)
	if err != nil {
		return err
	}

	stream, err := s.settings.Stream(ctx, false)
	if err != nil {
		return err
	}

	if stream.From == "" {
		return huma.Error422UnprocessableEntity("the transactional sender is missing in the settings")
	}

	ctx, cancel := context.WithTimeout(ctx, providerTimeout)
	defer cancel()
	provider, err := config.driver().Connect(ctx, secret)
	if err != nil {
		return unreachable(err)
	}

	_, err = provider.Send(ctx, delivery.Message{
		To:      []string{to},
		From:    stream.From,
		Subject: "Test email",
		Text:    "This mailer works.",
	})
	if err != nil {
		return unreachable(err)
	}

	return nil
}

func (s *Service) Track(ctx context.Context, id int64, tracking email.Tracking) (Mailer, error) {
	row, config, secret, err := s.find(ctx, id)
	if err != nil {
		return Mailer{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, providerTimeout)
	defer cancel()
	provider, err := config.driver().Connect(ctx, secret)
	if err != nil {
		return Mailer{}, unreachable(err)
	}

	tracker, ok := provider.(email.Tracker)
	if !ok {
		return Mailer{}, huma.Error422UnprocessableEntity("events are not available with this mailer")
	}

	if err := tracker.Prepare(ctx, s.appURL, tracking); err != nil {
		return Mailer{}, unreachable(err)
	}

	raw, err := json.Marshal(config)
	if err != nil {
		return Mailer{}, err
	}

	row, err = s.q.SaveMailerConfig(ctx, db.SaveMailerConfigParams{ID: id, Config: raw, UpdatedAt: row.UpdatedAt})
	if err != nil {
		return Mailer{}, db.NoRows(err, huma.Error409Conflict("the mailer was changed at the same time"))
	}

	if err := tracker.Subscribe(ctx, s.appURL); err != nil {
		return Mailer{}, unreachable(err)
	}

	return body(row)
}

func (s *Service) check(ctx context.Context, in Connection) ([]byte, error) {
	if len(in.drivers()) != 1 {
		return nil, huma.Error422UnprocessableEntity("set either ses or smtp")
	}

	if (in.account().User == "") != (in.Secret == "") {
		return nil, huma.Error422UnprocessableEntity("the user or access key and its secret are needed together")
	}

	ctx, cancel := context.WithTimeout(ctx, providerTimeout)
	defer cancel()
	provider, err := in.driver().Connect(ctx, in.Secret)
	if err != nil {
		return nil, unreachable(err)
	}

	if err := provider.Check(ctx); err != nil {
		return nil, unreachable(err)
	}

	return json.Marshal(in.Config)
}

func (s *Service) find(ctx context.Context, id int64) (db.Mailer, Config, string, error) {
	row, err := s.q.Mailer(ctx, id)
	if err != nil {
		return row, Config{}, "", db.NoRows(err, ErrNotFound)
	}

	config, secret, err := s.open(row)
	return row, config, secret, err
}

func (s *Service) open(row db.Mailer) (Config, string, error) {
	var config Config
	if err := json.Unmarshal(row.Config, &config); err != nil {
		return config, "", err
	}

	secret, err := s.box.Open(row.Secret)
	return config, secret, err
}

func (s *Service) withOwnLimits(ctx context.Context, row db.Mailer, limits delivery.Limits) (delivery.Limits, error) {
	switch {
	case row.PerSecond != nil && limits.PerSecond > 0:
		limits.PerSecond = min(limits.PerSecond, int64(*row.PerSecond))
	case row.PerSecond != nil:
		limits.PerSecond = int64(*row.PerSecond)
	case limits.PerSecond == 0:
		limits.PerSecond = defaultRate
	}

	if row.Daily == nil {
		return limits, nil
	}

	sent, err := s.q.SentByMailer(ctx, row.ID)
	if err != nil {
		return delivery.Limits{}, err
	}

	limits.Quotas = append(limits.Quotas, delivery.Quota{Daily: int64(*row.Daily), Sent: sent})
	return limits, nil
}

func unreachable(err error) error {
	return huma.Error422UnprocessableEntity(amazon.Reason(err))
}

func refused(err error) error {
	err = db.Conflict(err, "a mailer with this name exists", "the mailer is used in the settings")
	return db.NoRows(err, ErrNotFound)
}

func body(row db.Mailer) (Mailer, error) {
	m := Mailer{
		ID:        row.ID,
		Name:      row.Name,
		PerSecond: row.PerSecond,
		Daily:     row.Daily,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
	err := json.Unmarshal(row.Config, &m.Config)
	return m, err
}

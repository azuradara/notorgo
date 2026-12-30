package contacts

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/azuradara/notorgo/internal/db"
)

var ErrNotFound = huma.Error404NotFound("contact not found")

type Ref struct {
	ID string `json:"id" minLength:"1" maxLength:"255" doc:"The ID of the user in your own system" example:"usr_1042"`
	Fields
}

type Contact struct {
	ID         string         `json:"id" example:"usr_1042"`
	Email      *string        `json:"email" example:"ada@example.com"`
	Phone      *string        `json:"phone" example:"+212600000000"`
	Locale     *string        `json:"locale" example:"en"`
	Attributes map[string]any `json:"attributes" example:"{\"name\":\"Ada\",\"plan\":\"pro\"}"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}

type ContactActivity struct {
	At      time.Time `json:"at"`
	Created int64     `json:"created" example:"42"`
}

type Service struct {
	pool *pgxpool.Pool
	q    *db.Queries
	jobs *river.Client[pgx.Tx]
}

func NewService(pool *pgxpool.Pool, jobs *river.Client[pgx.Tx]) *Service {
	return &Service{pool: pool, q: db.New(pool), jobs: jobs}
}

func (s *Service) Save(ctx context.Context, ref Ref) (Contact, error) {
	c, err := Save(ctx, s.q, ref)
	if err != nil {
		return Contact{}, err
	}

	return FromRow(c)
}

func (s *Service) Get(ctx context.Context, id string) (Contact, error) {
	c, err := s.Find(ctx, id)
	if err != nil {
		return Contact{}, err
	}

	return FromRow(c)
}

func (s *Service) Find(ctx context.Context, id string) (db.Contact, error) {
	c, err := s.q.ContactByExternalID(ctx, id)
	return c, db.NoRows(err, ErrNotFound)
}

func (s *Service) Attributes(ctx context.Context) ([]string, error) {
	return s.q.ContactAttributes(ctx)
}

func (s *Service) Created(ctx context.Context, days int, timezone string) ([]ContactActivity, error) {
	unit, since := db.Period(days)
	rows, err := s.q.ContactActivity(ctx, db.ContactActivityParams{Unit: unit, Timezone: timezone, Since: since})
	return db.Map(rows, db.Timezone(err), func(r db.ContactActivityRow) ContactActivity { return ContactActivity(r) })
}

func Save(ctx context.Context, q *db.Queries, ref Ref) (db.Contact, error) {
	if err := ref.Normalize(); err != nil {
		return db.Contact{}, huma.Error422UnprocessableEntity("contact "+ref.ID, err)
	}

	attributes, err := EncodeAttributes(ref.Attributes)
	if err != nil {
		return db.Contact{}, err
	}

	c, err := q.UpsertContact(ctx, db.UpsertContactParams{
		ExternalID: ref.ID,
		Email:      ref.Email,
		Phone:      ref.Phone,
		Locale:     ref.Locale,
		Attributes: attributes,
		CreatedAt:  ref.CreatedAt,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return q.ContactByExternalID(ctx, ref.ID)
	}

	return c, err
}

func FromRow(c db.Contact) (Contact, error) {
	contact := Contact{
		ID:        c.ExternalID,
		Email:     c.Email,
		Phone:     c.Phone,
		Locale:    c.Locale,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
	err := json.Unmarshal(c.Attributes, &contact.Attributes)
	return contact, err
}

func Variables(c db.Contact) (map[string]any, error) {
	variables := map[string]any{}
	if err := json.Unmarshal(c.Attributes, &variables); err != nil {
		return nil, err
	}

	variables["id"] = c.ExternalID
	for name, value := range map[string]*string{"email": c.Email, "phone": c.Phone, "locale": c.Locale} {
		delete(variables, name)
		if value != nil {
			variables[name] = *value
		}
	}

	return variables, nil
}

func Locale(c db.Contact) string {
	if c.Locale == nil {
		return ""
	}

	return *c.Locale
}

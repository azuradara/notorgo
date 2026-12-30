package objects

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
)

type ObjectFields struct {
	Attributes map[string]any `json:"attributes,omitempty" doc:"Attributes that are merged with the saved ones. 'name' is shown in the dashboard" example:"{\"name\":\"Acme\",\"plan\":\"pro\"}"`
	CreatedAt  *time.Time     `json:"created_at,omitempty" doc:"When the object was created in your own system. Defaults to the first time it is saved"`
	Contacts   *[]Member      `json:"contacts,omitempty" maxItems:"1000" doc:"The contacts who are related to the object. The saved relationships are replaced by this list, and are kept when it is left out"`
}

type ObjectInput struct {
	contacts.ObjectRef
	ObjectFields
}

type Object struct {
	contacts.ObjectRef
	Attributes map[string]any `json:"attributes" example:"{\"name\":\"Acme\",\"plan\":\"pro\"}"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}

type Service struct {
	pool     *pgxpool.Pool
	q        *db.Queries
	contacts *contacts.Service
}

func NewService(pool *pgxpool.Pool, contactsSvc *contacts.Service) *Service {
	return &Service{pool: pool, q: db.New(pool), contacts: contactsSvc}
}

func (s *Service) Save(ctx context.Context, inputs ...ObjectInput) error {
	sorted := slices.SortedStableFunc(slices.Values(inputs), func(a, b ObjectInput) int {
		return cmp.Or(cmp.Compare(a.Type, b.Type), cmp.Compare(a.ID, b.ID))
	})
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		objectIDs := make([]int64, len(sorted))
		var contactIDs []string
		for i, in := range sorted {
			id, err := saveObject(ctx, q, in)
			if err != nil {
				return err
			}

			objectIDs[i] = id
			if in.Contacts != nil {
				contactIDs = append(contactIDs, memberIDs(*in.Contacts)...)
			}
		}

		if len(contactIDs) > 0 {
			if err := q.AddContacts(ctx, contactIDs); err != nil {
				return err
			}
		}

		for i, in := range sorted {
			if in.Contacts == nil {
				continue
			}

			if err := replaceRelationships(ctx, q, objectIDs[i], *in.Contacts); err != nil {
				return err
			}
		}

		return nil
	})
}

func saveObject(ctx context.Context, q *db.Queries, in ObjectInput) (int64, error) {
	attributes, err := contacts.EncodeAttributes(in.Attributes)
	if err != nil {
		return 0, err
	}

	o, err := q.UpsertObject(ctx, db.UpsertObjectParams{
		Type:       in.Type,
		ExternalID: in.ID,
		Attributes: attributes,
		CreatedAt:  in.CreatedAt,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		o, err = q.Object(ctx, db.ObjectParams{Type: in.Type, ExternalID: in.ID})
	}

	return o.ID, db.UnknownType(err)
}

func (s *Service) Get(ctx context.Context, ref contacts.ObjectRef) (Object, error) {
	o, err := s.find(ctx, ref)
	if err != nil {
		return Object{}, err
	}

	return body(o)
}

func (s *Service) Delete(ctx context.Context, ref contacts.ObjectRef) error {
	n, err := s.q.DeleteObject(ctx, db.DeleteObjectParams{Type: ref.Type, ExternalID: ref.ID})
	return db.Found(n, err, contacts.ErrNoObject)
}

func (s *Service) List(ctx context.Context, kind, search, after string, limit int32) (db.Page[Object], error) {
	rows, err := s.q.ListObjects(ctx, db.ListObjectsParams{
		Type:   kind,
		Search: db.Optional(search),
		After:  db.Optional(after),
		Lim:    limit + 1,
	})
	return db.NewPage(rows, err, limit, body)
}

func (s *Service) find(ctx context.Context, ref contacts.ObjectRef) (db.Object, error) {
	o, err := s.q.Object(ctx, db.ObjectParams{Type: ref.Type, ExternalID: ref.ID})
	return o, db.NoRows(err, contacts.ErrNoObject)
}

func body(o db.Object) (Object, error) {
	object := Object{Type: o.Type, ID: o.ExternalID, CreatedAt: o.CreatedAt, UpdatedAt: o.UpdatedAt}
	err := json.Unmarshal(o.Attributes, &object.Attributes)
	return object, err
}

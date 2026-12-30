package objects

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
)

var ErrNoRelationship = huma.Error404NotFound("relationship not found")

type Member struct {
	ID         string         `json:"id" minLength:"1" maxLength:"255" doc:"The ID of a contact. The contact is created when the ID is new" example:"usr_1042"`
	Attributes map[string]any `json:"attributes,omitempty" doc:"Attributes of the relationship. They replace the saved ones" example:"{\"role\":\"admin\"}"`
}

type RelatedObject struct {
	Object
	Relationship map[string]any `json:"relationship" doc:"The attributes of the relationship" example:"{\"role\":\"admin\"}"`
}

type RelatedContact struct {
	contacts.EventContact
	Attributes map[string]any `json:"attributes" doc:"The attributes of the relationship" example:"{\"role\":\"admin\"}"`
	CreatedAt  time.Time      `json:"created_at" doc:"When the relationship was saved"`
}

func (s *Service) Relate(ctx context.Context, ref contacts.ObjectRef, member Member) error {
	o, err := s.find(ctx, ref)
	if err != nil {
		return err
	}

	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := q.AddContacts(ctx, []string{member.ID}); err != nil {
			return err
		}

		return saveRelationships(ctx, q, o.ID, []Member{member})
	})
}

func (s *Service) Unrelate(ctx context.Context, ref contacts.ObjectRef, contact string) error {
	n, err := s.q.DeleteRelationship(ctx, db.DeleteRelationshipParams{Type: ref.Type, ID: ref.ID, Contact: contact})
	return db.Found(n, err, ErrNoRelationship)
}

func (s *Service) Contacts(ctx context.Context, ref contacts.ObjectRef, after string, limit int32) (db.Page[RelatedContact], error) {
	o, err := s.find(ctx, ref)
	if err != nil {
		return db.Page[RelatedContact]{}, err
	}

	rows, err := s.q.ObjectContacts(ctx, db.ObjectContactsParams{ObjectID: o.ID, After: db.Optional(after), Lim: limit + 1})
	return db.NewPage(rows, err, limit, relatedContact)
}

func (s *Service) ListForContact(ctx context.Context, contact, kind, after string, limit int32) (db.Page[RelatedObject], error) {
	c, err := s.contacts.Find(ctx, contact)
	if err != nil {
		return db.Page[RelatedObject]{}, err
	}

	rows, err := s.q.ContactObjects(ctx, db.ContactObjectsParams{
		ContactID: c.ID,
		Type:      kind,
		After:     db.Optional(after),
		Lim:       limit + 1,
	})
	return db.NewPage(rows, err, limit, relatedObject)
}

func replaceRelationships(ctx context.Context, q *db.Queries, objectID int64, members []Member) error {
	err := q.KeepRelationships(ctx, db.KeepRelationshipsParams{ObjectID: objectID, Contacts: memberIDs(members)})
	if err != nil {
		return err
	}

	return saveRelationships(ctx, q, objectID, members)
}

func memberIDs(members []Member) []string {
	ids := make([]string, len(members))
	for i, m := range members {
		ids[i] = m.ID
	}

	return ids
}

func saveRelationships(ctx context.Context, q *db.Queries, objectID int64, members []Member) error {
	params := db.SaveRelationshipsParams{ObjectID: objectID}
	for _, m := range members {
		if slices.Contains(params.Contacts, m.ID) {
			return huma.Error422UnprocessableEntity("the contact " + m.ID + " is in the list twice")
		}

		attributes, err := contacts.EncodeAttributes(m.Attributes)
		if err != nil {
			return err
		}

		params.Contacts = append(params.Contacts, m.ID)
		params.Attributes = append(params.Attributes, attributes)
	}

	return q.SaveRelationships(ctx, params)
}

func relatedContact(r db.ObjectContactsRow) (RelatedContact, error) {
	contact := RelatedContact{ID: r.ExternalID, Email: r.Email, CreatedAt: r.CreatedAt}
	err := json.Unmarshal(r.Attributes, &contact.Attributes)
	return contact, err
}

func relatedObject(r db.ContactObjectsRow) (RelatedObject, error) {
	o, err := body(r.Object)
	if err != nil {
		return RelatedObject{}, err
	}

	related := RelatedObject{Object: o}
	err = json.Unmarshal(r.Relationship, &related.Relationship)
	return related, err
}

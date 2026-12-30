package segments

import (
	"context"
	"encoding/json"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
)

var (
	ErrNotFound  = huma.Error404NotFound("segment not found")
	errOtherKind = huma.Error409Conflict("a manual segment and a segment with conditions cannot be changed into each other")
	errNotManual = huma.Error409Conflict("the segment has conditions and is not a manual segment")
)

type Segment struct {
	Name       string     `json:"name" maxLength:"100" pattern:"^[a-z0-9_]+$" example:"active_customers"`
	Conditions *Condition `json:"conditions,omitempty" doc:"Left out for a manual segment, where contacts are added one by one"`
}

type Service struct {
	pool *pgxpool.Pool
	q    *db.Queries
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool, db.New(pool)}
}

func (s *Service) With(tx pgx.Tx) *Service { return &Service{s.pool, s.q.WithTx(tx)} }

func (s *Service) Save(ctx context.Context, in Segment) (Segment, error) {
	var conditions json.RawMessage
	if in.Conditions != nil {
		if _, _, err := s.compile(ctx, *in.Conditions, Everyone, []string{in.Name}, nil); err != nil {
			return in, err
		}

		var err error
		if conditions, err = json.Marshal(in.Conditions); err != nil {
			return in, err
		}
	}

	n, err := s.q.SaveSegment(ctx, db.SaveSegmentParams{Name: in.Name, Conditions: conditions})
	return in, db.Found(n, err, errOtherKind)
}

func (s *Service) Get(ctx context.Context, name string) (Segment, error) {
	row, err := s.q.Segment(ctx, name)
	if err != nil {
		return Segment{}, db.NoRows(err, ErrNotFound)
	}

	return fromRow(row)
}

func (s *Service) List(ctx context.Context) ([]Segment, error) {
	rows, err := s.q.ListSegments(ctx)
	return db.Try(rows, err, fromRow)
}

func (s *Service) Delete(ctx context.Context, name string) error {
	used, err := s.q.SegmentInUse(ctx, name)
	if err != nil {
		return err
	}

	if used {
		return huma.Error409Conflict("the segment is used in a journey or in another segment")
	}

	n, err := s.q.DeleteSegment(ctx, name)
	return db.Found(n, err, ErrNotFound)
}

func (s *Service) Add(ctx context.Context, name, contact string) error {
	segmentID, contactID, err := s.member(ctx, name, contact)
	if err != nil {
		return err
	}

	return s.q.AddSegmentContact(ctx, db.AddSegmentContactParams{SegmentID: segmentID, ContactID: contactID})
}

func (s *Service) Remove(ctx context.Context, name, contact string) error {
	segmentID, contactID, err := s.member(ctx, name, contact)
	if err != nil {
		return err
	}

	return s.q.RemoveSegmentContact(ctx, db.RemoveSegmentContactParams{SegmentID: segmentID, ContactID: contactID})
}

func (s *Service) member(ctx context.Context, name, contact string) (segmentID, contactID int64, err error) {
	segmentID, err = s.Manual(ctx, name)
	if err != nil {
		return 0, 0, err
	}

	row, err := s.q.ContactByExternalID(ctx, contact)
	return segmentID, row.ID, db.NoRows(err, contacts.ErrNotFound)
}

func (s *Service) Manual(ctx context.Context, name string) (int64, error) {
	row, err := s.q.Segment(ctx, name)
	if err != nil {
		return 0, db.NoRows(err, ErrNotFound)
	}

	if row.Conditions != nil {
		return 0, errNotManual
	}

	return row.ID, nil
}

func fromRow(row db.Segment) (Segment, error) {
	out := Segment{Name: row.Name}
	if row.Conditions == nil {
		return out, nil
	}

	err := json.Unmarshal(row.Conditions, &out.Conditions)
	return out, err
}

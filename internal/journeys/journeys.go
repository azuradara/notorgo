package journeys

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/segments"
)

const (
	active    = "active"
	completed = "completed"
	exited    = "exited"
)

var ErrNotFound = huma.Error404NotFound("journey not found")

type Plan struct {
	Name       string     `json:"name" minLength:"1" maxLength:"100" doc:"Shown in the dashboard" example:"Welcome"`
	Definition Definition `json:"definition"`
	Seen       *time.Time `json:"seen,omitempty" doc:"The 'updated_at' that you have. The change is refused when somebody else changed the journey after it"`
}

type Journey struct {
	ID          string     `json:"id" example:"019b1c1e-7d2a-7c1e-9b51-2f6f0c9d3a10"`
	Name        string     `json:"name" example:"Welcome"`
	Status      string     `json:"status" enum:"draft,active,stopped"`
	Definition  Definition `json:"definition"`
	Version     *int32     `json:"version" doc:"The published version. Null for a journey that was never published"`
	Changed     bool       `json:"changed" doc:"The definition differs from the published version"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	PublishedAt *time.Time `json:"published_at"`
}

type Service struct {
	pool     *pgxpool.Pool
	q        *db.Queries
	messages *messages.Service
	segments *segments.Service
}

func NewService(pool *pgxpool.Pool, messagesSvc *messages.Service, segmentsSvc *segments.Service) *Service {
	return &Service{
		pool:     pool,
		q:        db.New(pool),
		messages: messagesSvc,
		segments: segmentsSvc,
	}
}

func (s *Service) Create(ctx context.Context, plan Plan) (Journey, error) {
	definition, err := json.Marshal(plan.Definition)
	if err != nil {
		return Journey{}, err
	}

	row, err := s.q.CreateJourney(ctx, db.CreateJourneyParams{Name: plan.Name, Definition: definition})
	if err != nil {
		return Journey{}, err
	}

	return fromRow(row)
}

func (s *Service) Update(ctx context.Context, id string, plan Plan) (Journey, error) {
	definition, err := json.Marshal(plan.Definition)
	if err != nil {
		return Journey{}, err
	}

	row, err := s.q.UpdateJourney(ctx, db.UpdateJourneyParams{
		ID:         id,
		Name:       plan.Name,
		Definition: definition,
		Seen:       plan.Seen,
	})
	if errors.Is(err, pgx.ErrNoRows) && plan.Seen != nil {
		if _, err := s.q.Journey(ctx, id); err == nil {
			return Journey{}, huma.Error409Conflict("somebody else changed the journey")
		}
	}

	if err != nil {
		return Journey{}, db.NoRows(err, ErrNotFound)
	}

	return fromRow(row)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	n, err := s.q.DeleteJourney(ctx, id)
	if err != nil || n > 0 {
		return err
	}

	if _, err := s.q.Journey(ctx, id); err != nil {
		return db.NoRows(err, ErrNotFound)
	}

	return huma.Error409Conflict("the journey was published")
}

func (s *Service) List(ctx context.Context, after string, limit int32) (db.Page[Journey], error) {
	rows, err := s.q.ListJourneys(ctx, db.ListJourneysParams{After: db.Optional(after), Lim: limit + 1})
	return db.NewPage(rows, err, limit, fromRow)
}

func (s *Service) Stop(ctx context.Context, id string, cancelRuns bool) (Journey, error) {
	var row db.Journey
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		var err error
		if row, err = q.StopJourney(ctx, id); err != nil {
			return err
		}

		if !cancelRuns {
			return nil
		}

		return q.CancelJourneyRuns(ctx, id)
	})
	if err != nil {
		return Journey{}, s.whyNotPublished(ctx, id, err)
	}

	return fromRow(row)
}

func (s *Service) Discard(ctx context.Context, id string) (Journey, error) {
	row, err := s.q.DiscardJourneyChanges(ctx, id)
	if err != nil {
		return Journey{}, s.whyNotPublished(ctx, id, err)
	}

	return fromRow(row)
}

func (s *Service) whyNotPublished(ctx context.Context, id string, err error) error {
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	if _, err := s.q.Journey(ctx, id); err != nil {
		return db.NoRows(err, ErrNotFound)
	}

	return huma.Error409Conflict("the journey was never published")
}

func fromRow(row db.Journey) (Journey, error) {
	out := Journey{
		ID:          row.ID,
		Name:        row.Name,
		Status:      row.Status,
		Version:     row.Version,
		Changed:     row.Changed,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		PublishedAt: row.PublishedAt,
	}
	err := json.Unmarshal(row.Definition, &out.Definition)
	return out, err
}

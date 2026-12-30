package journeys

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/segments"
)

type Listener struct {
	river.WorkerDefaults[contacts.Tracked]
	pool     *pgxpool.Pool
	q        *db.Queries
	segments *segments.Service
}

func NewListener(pool *pgxpool.Pool, segmentsSvc *segments.Service) *Listener {
	return &Listener{pool: pool, q: db.New(pool), segments: segmentsSvc}
}

func (*Listener) Timeout(*river.Job[contacts.Tracked]) time.Duration { return 10 * time.Minute }

func (l *Listener) Work(ctx context.Context, job *river.Job[contacts.Tracked]) error {
	for _, id := range job.Args.EventIDs {
		event, err := l.q.Event(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}

		if err != nil {
			return err
		}

		wakeErr := l.wakeRuns(ctx, event)
		startErr := l.startRuns(ctx, event)
		if err := errors.Join(wakeErr, startErr); err != nil {
			return err
		}
	}

	return nil
}

func (l *Listener) wakeRuns(ctx context.Context, event db.Event) error {
	runs, err := l.q.RunsForEvent(ctx, db.RunsForEventParams{ContactID: event.ContactID, GoalDays: maxGoalDays})
	if err != nil {
		return err
	}

	jobs := river.ClientFromContext[pgx.Tx](ctx)
	for _, run := range runs {
		d, err := parseDefinition(run.Definition)
		if err != nil {
			return err
		}

		if !d.listensTo(event.Name) {
			continue
		}

		if _, err := jobs.Insert(ctx, Advance{run.ID}, nil); err != nil {
			return err
		}
	}

	return nil
}

func (l *Listener) startRuns(ctx context.Context, event db.Event) error {
	versions, err := l.q.JourneysForEvent(ctx, db.JourneysForEventParams{Event: event.Name, ObjectID: event.ObjectID})
	if err != nil {
		return err
	}

	for _, version := range versions {
		d, err := parseDefinition(version.Definition)
		if err != nil {
			return err
		}

		trigger := event
		if d.Object == "" {
			trigger.ObjectID = nil
		}

		ok, err := l.triggers(ctx, d, trigger)
		if err != nil {
			return err
		}

		if !ok {
			continue
		}

		if err := l.startRun(ctx, version, d, trigger); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
	}

	return nil
}

func (l *Listener) triggers(ctx context.Context, d Definition, event db.Event) (bool, error) {
	return l.segments.Matches(ctx, event.ContactID, event.ObjectID, d.Trigger.started(&event.ID))
}

func (l *Listener) startRun(ctx context.Context, version db.JourneyVersion, d Definition, event db.Event) error {
	return pgx.BeginFunc(ctx, l.pool, func(tx pgx.Tx) error {
		q := l.q.WithTx(tx)
		if _, err := q.LockActiveJourney(ctx, db.LockActiveJourneyParams{
			ID:      version.JourneyID,
			Version: &version.Version,
		}); err != nil {
			return err
		}

		allowed, err := mayEnter(ctx, q, version.JourneyID, d, event)
		if err != nil || !allowed {
			return err
		}

		firstStep := d.Steps[0].ID
		id, err := q.CreateRun(ctx, db.CreateRunParams{
			JourneyID: version.JourneyID,
			Version:   version.Version,
			ContactID: event.ContactID,
			EventID:   &event.ID,
			ObjectID:  event.ObjectID,
			Step:      firstStep,
		})
		if err != nil {
			return err
		}

		if err := q.EnterStep(ctx, db.EnterStepParams{RunID: id, Step: firstStep, JourneyID: version.JourneyID}); err != nil {
			return err
		}

		if err := closeReachedGoals(ctx, tx, l.segments, d, []string{id}); err != nil {
			return err
		}

		_, err = river.ClientFromContext[pgx.Tx](ctx).InsertTx(ctx, tx, Advance{id}, nil)
		return err
	})
}

func mayEnter(ctx context.Context, q *db.Queries, journeyID string, d Definition, event db.Event) (bool, error) {
	frequency := d.frequency()
	if frequency == always {
		return true, nil
	}

	if err := q.LockContact(ctx, event.ContactID); err != nil {
		return false, err
	}

	lastEntry, err := q.LastRun(ctx, db.LastRunParams{
		ContactID: event.ContactID,
		JourneyID: journeyID,
		ObjectID:  event.ObjectID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return true, nil
	}

	if err != nil || frequency == once {
		return false, err
	}

	return time.Since(lastEntry) >= time.Duration(d.Frequency.Days)*24*time.Hour, nil
}

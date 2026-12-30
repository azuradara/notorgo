package messages

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
)

const EventQueue = "message_events"

type EventJob struct{ delivery.Event }

func (EventJob) Kind() string { return "record_event" }

func (EventJob) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: EventQueue} }

type Recorder struct {
	river.WorkerDefaults[EventJob]
	Messages *Service
}

func (r *Recorder) Work(ctx context.Context, job *river.Job[EventJob]) error {
	return r.Messages.RecordEvent(ctx, job.Args.Event)
}

func (s *Service) QueueEvents(ctx context.Context, events []delivery.Event) error {
	jobs := make([]river.InsertManyParams, len(events))
	for i, e := range events {
		jobs[i] = river.InsertManyParams{Args: EventJob{e}}
	}

	_, err := s.jobs.InsertMany(ctx, jobs)
	return err
}

func (s *Service) RecordEvent(ctx context.Context, e delivery.Event) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		created, err := q.CreateMessageEvent(ctx, db.CreateMessageEventParams{
			MessageID:  e.MessageID,
			Type:       e.Type,
			Recipient:  e.Recipient,
			Detail:     e.Detail,
			Bot:        e.Bot,
			OccurredAt: e.OccurredAt,
		})
		if err != nil {
			return err
		}

		if created == 0 || e.Bot {
			return nil
		}

		if e.Suppress {
			_, err := q.Suppress(ctx, db.SuppressParams{
				Channel:   delivery.Email,
				Recipient: e.Recipient,
				Reason:    e.Type,
			})
			if err != nil {
				return err
			}
		}

		m, err := q.ApplyMessageEvent(ctx, db.ApplyMessageEventParams{
			ID:         e.MessageID,
			Type:       e.Type,
			Recipient:  e.Recipient,
			Detail:     e.Detail,
			OccurredAt: e.OccurredAt,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}

		if err != nil {
			return err
		}

		countStatus(m.Channel, m.Type, e.Type)
		return nil
	})
}

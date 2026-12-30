package broadcasts

import (
	"context"
	"errors"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/segments"
	"github.com/azuradara/notorgo/internal/templates"
)

const (
	queuedSeconds = 30
	maxBatch      = 10_000
	feedInterval  = 10 * time.Second
	pauseInterval = 5 * time.Minute
)

type Feed struct {
	BroadcastID string `json:"broadcast_id"`
}

func (Feed) Kind() string { return "feed_broadcast" }

type Feeder struct {
	river.WorkerDefaults[Feed]
	*Service
	senders map[string]delivery.Sender
}

func NewFeeder(s *Service, senders map[string]delivery.Sender) *Feeder {
	return &Feeder{Service: s, senders: senders}
}

func (*Feeder) Timeout(*river.Job[Feed]) time.Duration { return 10 * time.Minute }

func (f *Feeder) Work(ctx context.Context, job *river.Job[Feed]) error {
	b, err := f.q.Broadcast(ctx, job.Args.BroadcastID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}

	if err != nil {
		return err
	}

	isCurrent := b.JobID != nil && *b.JobID == job.ID
	if !isCurrent {
		return nil
	}

	switch b.Status {
	case scheduled:
		err := f.start(ctx, b)
		if refused, ok := errors.AsType[huma.StatusError](err); ok {
			return f.q.FailBroadcast(ctx, db.FailBroadcastParams{ID: b.ID, JobID: job.ID, Error: refused.Error()})
		}

		if err != nil {
			return err
		}

		return f.feed(ctx, b)
	case sending:
		return f.feed(ctx, b)
	case cancelled:
		return f.q.DeleteBroadcastContacts(ctx, b.ID)
	}

	return nil
}

func (f *Feeder) start(ctx context.Context, b db.Broadcast) error {
	channel := f.channels[b.Channel]
	if err := channel.checkReady(ctx, b); err != nil {
		return err
	}

	locales, err := channel.templateLocales(ctx, b)
	if err != nil {
		return err
	}

	query, args, err := f.audience(ctx, b)
	if err != nil {
		return err
	}

	args = append(args, b.ID)
	insert := "INSERT INTO broadcast_contacts (broadcast_id, contact_id) SELECT " +
		segments.Placeholder(len(args)) + "::uuid, a.id FROM (" + query + ") a"
	return pgx.BeginFunc(ctx, f.pool, func(tx pgx.Tx) error {
		q := f.q.WithTx(tx)
		if err := saveLocales(ctx, q, b.ID, locales); err != nil {
			return err
		}

		inserted, err := tx.Exec(ctx, insert, args...)
		if err != nil {
			return err
		}

		recipients := inserted.RowsAffected()
		if channel.checkLimit != nil {
			if err := channel.checkLimit(ctx, q, recipients, true); err != nil {
				return err
			}
		}

		if err := f.composeFirst(ctx, q, b, locales); err != nil {
			return err
		}

		started, err := q.StartBroadcast(ctx, db.StartBroadcastParams{
			ID:         b.ID,
			JobID:      *b.JobID,
			Recipients: int32(recipients),
		})
		return db.Found(started, err, errors.New("the broadcast changed while it was started"))
	})
}

func saveLocales(ctx context.Context, q *db.Queries, broadcastID string, locales map[string]db.BroadcastLocale) error {
	for name, template := range locales {
		err := q.SaveBroadcastLocale(ctx, db.SaveBroadcastLocaleParams{
			BroadcastID: broadcastID,
			Locale:      name,
			Subject:     template.Subject,
			Html:        template.Html,
			Text:        template.Text,
			Push:        template.Push,
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func (f *Feeder) composeFirst(ctx context.Context, q *db.Queries, b db.Broadcast, locales map[string]db.BroadcastLocale) error {
	if len(locales) == 0 {
		return nil
	}

	contact, err := q.FirstBroadcastContact(ctx, b.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}

	if err != nil {
		return err
	}

	contact.Token = "preview"
	template := templates.Pick(locales, contacts.Locale(contact), f.templates.DefaultLocale())
	_, err = f.channels[b.Channel].compose(ctx, b, contact, template)
	return err
}

func (f *Feeder) feed(ctx context.Context, b db.Broadcast) error {
	progress, err := f.q.BroadcastProgress(ctx, b.ID)
	if err != nil {
		return err
	}

	if !progress.Remaining {
		if progress.Untried > 0 {
			return river.JobSnooze(feedInterval)
		}

		return f.finish(ctx, b)
	}

	err = f.channels[b.Channel].checkReady(ctx, b)
	if refused, ok := errors.AsType[huma.StatusError](err); ok {
		return f.wait(ctx, b, refused.Error())
	}

	if err != nil {
		return err
	}

	limits, err := f.senders[b.Channel].Limits(ctx)
	if throttled, ok := errors.AsType[delivery.ThrottledError](err); ok {
		return f.wait(ctx, b, throttled.Error())
	}

	if err != nil {
		return err
	}

	all, err := f.settings.Get(ctx)
	if err != nil {
		return err
	}

	count := queuedSeconds*limits.PerSecond - progress.Queued
	if len(limits.Quotas) > 0 {
		left := limits.Left(int64(all.BroadcastShare)) - progress.QueuedAll
		if left <= 0 && progress.Queued == 0 {
			return f.wait(ctx, b, "waiting for the daily sending limit")
		}

		count = min(count, left)
	}

	if count > 0 {
		if err := f.createMessages(ctx, b, int32(min(count, maxBatch))); err != nil {
			return err
		}
	}

	return river.JobSnooze(feedInterval)
}

func (f *Feeder) finish(ctx context.Context, b db.Broadcast) error {
	finished, err := f.q.FinishBroadcast(ctx, b.ID)
	if err != nil {
		return err
	}

	if finished == 0 {
		return nil
	}

	return f.q.DeleteBroadcastContacts(ctx, b.ID)
}

func (f *Feeder) wait(ctx context.Context, b db.Broadcast, reason string) error {
	return errors.Join(
		river.JobSnooze(pauseInterval),
		f.q.NoteBroadcast(ctx, db.NoteBroadcastParams{ID: b.ID, Error: &reason}),
	)
}

func (f *Feeder) createMessages(ctx context.Context, b db.Broadcast, limit int32) error {
	jobs := river.ClientFromContext[pgx.Tx](ctx)
	return pgx.BeginFunc(ctx, f.pool, func(tx pgx.Tx) error {
		q := f.q.WithTx(tx)
		ids, err := q.CreateBroadcastMessages(ctx, db.CreateBroadcastMessagesParams{
			ID:    b.ID,
			JobID: *b.JobID,
			Lim:   limit,
		})
		if err != nil {
			return err
		}

		if len(ids) == 0 {
			return nil
		}

		batch := make([]river.InsertManyParams, len(ids))
		for i, id := range ids {
			batch[i] = river.InsertManyParams{
				Args:       messages.Job{MessageID: id},
				InsertOpts: &river.InsertOpts{Queue: messages.BroadcastQueue},
			}
		}

		if _, err := jobs.InsertManyFastTx(ctx, tx, batch); err != nil {
			return err
		}

		return q.NoteBroadcast(ctx, db.NoteBroadcastParams{ID: b.ID})
	})
}

func (f *Feeder) Compose(ctx context.Context, m db.Message) (delivery.Content, error) {
	b, err := f.q.Broadcast(ctx, *m.BroadcastID)
	if err != nil {
		return delivery.Content{}, err
	}

	contact, err := f.q.ContactByID(ctx, *m.ContactID)
	if err != nil {
		return delivery.Content{}, err
	}

	template, err := f.q.BroadcastContent(ctx, db.BroadcastContentParams{
		BroadcastID: b.ID,
		Locales:     f.templates.Locales(contacts.Locale(contact)),
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return delivery.Content{}, err
	}

	content, err := f.channels[b.Channel].compose(ctx, b, contact, template)
	return content, delivery.AsRejected(err)
}

package messages

import (
	"context"
	"errors"
	"time"

	"github.com/riverqueue/river"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/settings"
)

type Purge struct{}

func (Purge) Kind() string { return "purge" }

type PurgeWorker struct {
	river.WorkerDefaults[Purge]
	Q        *db.Queries
	Settings *settings.Service
}

func (*PurgeWorker) Timeout(*river.Job[Purge]) time.Duration { return time.Hour }

func (w *PurgeWorker) Work(ctx context.Context, _ *river.Job[Purge]) error {
	keep, err := w.Settings.Get(ctx)
	if err != nil {
		return err
	}

	return errors.Join(
		w.Q.DeleteEventIDs(ctx),
		w.Q.DeleteExpiredLogins(ctx),
		w.Q.DeleteOldDevices(ctx),
		w.Q.DeleteOldBodies(ctx, keep.BodyDays),
		w.Q.DeleteOldMessages(ctx, keep.MessageDays),
	)
}

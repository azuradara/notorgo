package app

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/azuradara/notorgo/internal/api"
	"github.com/azuradara/notorgo/internal/broadcasts"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/imports"
	"github.com/azuradara/notorgo/internal/journeys"
	"github.com/azuradara/notorgo/internal/mailers"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/server"
	"github.com/azuradara/notorgo/internal/whatsapp"
)

var queues = map[string]river.QueueConfig{
	river.QueueDefault:      {MaxWorkers: 5},
	messages.Queue:          {MaxWorkers: 50},
	messages.BroadcastQueue: {MaxWorkers: 50},
	messages.EventQueue:     {MaxWorkers: 50},
	contacts.Queue:          {MaxWorkers: 5},
	journeys.Queue:          {MaxWorkers: 10},
	journeys.WebhookQueue:   {MaxWorkers: 20},
	imports.Queue:           {MaxWorkers: 2},
}

func Work(ctx context.Context, c Config, pool *pgxpool.Pool) error {
	svc, err := build(pool, nil, c)
	if err != nil {
		return err
	}

	jobs, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Logger:  slog.Default(),
		Workers: newWorkers(pool, svc),
		Queues:  queues,
		PeriodicJobs: []*river.PeriodicJob{
			every(24*time.Hour, messages.Purge{}),
			every(24*time.Hour, imports.Purge{}),
			every(time.Minute, journeys.Sweep{}),
			every(10*time.Minute, whatsapp.SyncJob{}),
		},
	})
	if err != nil {
		return err
	}

	if err := jobs.Start(context.WithoutCancel(ctx)); err != nil {
		return err
	}

	err = server.Listen(ctx, c.Metrics, promhttp.Handler())
	stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	return errors.Join(err, jobs.Stop(stopCtx))
}

func newWorkers(pool *pgxpool.Pool, svc api.Services) *river.Workers {
	senders := map[string]delivery.Sender{
		delivery.Email:    mailers.NewRouter(svc.Mailers),
		delivery.WhatsApp: svc.WhatsApp,
		delivery.Push:     svc.Push,
	}
	feeder := broadcasts.NewFeeder(svc.Broadcasts, senders)

	workers := river.NewWorkers()
	river.AddWorker(workers, messages.NewWorker(pool, senders, feeder))
	river.AddWorker(workers, &messages.Recorder{Messages: svc.Messages})
	river.AddWorker(workers, &messages.PurgeWorker{Q: db.New(pool), Settings: svc.Settings})
	river.AddWorker(workers, feeder)
	river.AddWorker(workers, journeys.NewListener(pool, svc.Segments))
	river.AddWorker(workers, journeys.NewRunner(pool, svc.Segments, svc.Messages, svc.Contacts, svc.Templates))
	river.AddWorker(workers, journeys.NewSweeper(pool, svc.Segments))
	river.AddWorker(workers, svc.Courier)
	river.AddWorker(workers, &imports.Worker{Service: svc.Imports})
	river.AddWorker(workers, &imports.Purger{Service: svc.Imports})
	river.AddWorker(workers, &whatsapp.SyncWorker{Service: svc.WhatsApp})
	return workers
}

func every(interval time.Duration, args river.JobArgs) *river.PeriodicJob {
	return river.NewPeriodicJob(
		river.PeriodicInterval(interval),
		func() (river.JobArgs, *river.InsertOpts) { return args, nil },
		&river.PeriodicJobOpts{RunOnStart: true},
	)
}

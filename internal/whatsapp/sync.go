package whatsapp

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/azuradara/notorgo/internal/db"
)

type SyncJob struct{}

func (SyncJob) Kind() string { return "sync_whatsapp" }

func (SyncJob) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: 1} }

type SyncWorker struct {
	river.WorkerDefaults[SyncJob]
	Service *Service
}

func (w *SyncWorker) Work(ctx context.Context, _ *river.Job[SyncJob]) error {
	return w.Service.Sync(ctx)
}

func (s *Service) Sync(ctx context.Context) error {
	numbers, err := s.q.WhatsAppNumbers(ctx)
	if err != nil {
		return err
	}

	accounts := map[string]db.WhatsappNumber{}
	for _, number := range numbers {
		accounts[number.AccountID] = number
		err = errors.Join(err, s.syncLimit(ctx, number))
	}

	for _, number := range accounts {
		err = errors.Join(err, s.syncTemplates(ctx, number))
	}

	return errors.Join(err, s.q.ForgetWhatsAppReach(ctx), s.q.ForgetWhatsAppWindows(ctx))
}

func (s *Service) syncLimit(ctx context.Context, number db.WhatsappNumber) error {
	g, err := s.graph(number)
	if err != nil {
		return err
	}

	details, err := g.number(ctx, number.PhoneNumberID)
	if err != nil {
		return unprocessable(err)
	}

	return s.q.SaveWhatsAppLimit(ctx, db.SaveWhatsAppLimitParams{
		ID:             number.ID,
		Quality:        details.Quality,
		MessagingLimit: details.Limit,
	})
}

func (s *Service) syncTemplates(ctx context.Context, number db.WhatsappNumber) error {
	g, err := s.graph(number)
	if err != nil {
		return err
	}

	remote, err := g.templates(ctx, number.AccountID)
	if err != nil {
		return unprocessable(err)
	}

	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return replaceTemplates(ctx, s.q.WithTx(tx), number.AccountID, remote)
	})
}

func replaceTemplates(ctx context.Context, q *db.Queries, account string, remote []remoteTemplate) error {
	kept := make([]string, len(remote))
	for i, t := range remote {
		kept[i] = t.Name + " " + t.Language
	}

	if err := q.DeleteWhatsAppTemplates(ctx, db.DeleteWhatsAppTemplatesParams{AccountID: account, Kept: kept}); err != nil {
		return err
	}

	for _, t := range remote {
		if err := q.CreateWhatsAppTemplate(ctx, t.params(account)); err != nil {
			return err
		}
	}

	return nil
}

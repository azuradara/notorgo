package whatsapp

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
)

const (
	perSecond = 40
	unlimited = 1 << 40
)

func (s *Service) Limits(ctx context.Context) (delivery.Limits, error) {
	number, err := s.number(ctx, true)
	if err != nil {
		return delivery.Limits{}, err
	}

	limit, err := marketingLimit(number)
	if err != nil {
		return delivery.Limits{}, err
	}

	reached, err := s.q.WhatsAppReached(ctx)
	return delivery.Limits{
		PerSecond: perSecond,
		Quotas:    []delivery.Quota{{Daily: limit, Sent: reached}},
	}, err
}

func (s *Service) CheckLimit(ctx context.Context, q *db.Queries, recipients int64, now bool) error {
	if err := q.LockWhatsAppReach(ctx); err != nil {
		return err
	}

	number, err := s.number(ctx, true)
	if err != nil {
		return err
	}

	left, err := s.allowed(ctx, number, true)
	if throttled, ok := errors.AsType[delivery.ThrottledError](err); ok {
		return huma.Error409Conflict(throttled.Error())
	}

	if err != nil {
		return err
	}

	period := "in 24 hours"
	if now {
		taken, err := q.WhatsAppTaken(ctx)
		if err != nil {
			return err
		}

		left = max(0, left-taken)
		period = "more now"
	}

	if recipients > left {
		return huma.Error409Conflict(fmt.Sprintf("the audience has %d contacts and WhatsApp broadcasts can reach %d %s", recipients, left, period))
	}

	return nil
}

func (s *Service) reserve(ctx context.Context, number db.WhatsappNumber, marketing bool, phone string) error {
	allowed, err := s.allowed(ctx, number, marketing)
	if err != nil {
		return err
	}

	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := q.LockWhatsAppReach(ctx); err != nil {
			return err
		}

		saved, err := q.SaveWhatsAppReach(ctx, db.SaveWhatsAppReachParams{Phone: phone, Allowed: allowed})
		if err != nil {
			return err
		}

		if saved == 0 {
			return delivery.ThrottledError{Err: errors.New("waiting for the daily limit of WhatsApp"), Wait: retryAfter}
		}

		return nil
	})
}

func (s *Service) allowed(ctx context.Context, number db.WhatsappNumber, marketing bool) (int64, error) {
	if !marketing {
		return cmp.Or(parseLimit(number.MessagingLimit), unlimited), nil
	}

	limit, err := marketingLimit(number)
	if err != nil {
		return 0, err
	}

	settings, err := s.q.Settings(ctx)
	return limit * int64(settings.BroadcastShare) / 100, err
}

func marketingLimit(number db.WhatsappNumber) (int64, error) {
	limit := parseLimit(number.MessagingLimit)
	if limit == 0 {
		return 0, delivery.ThrottledError{Err: errors.New("the messaging limit of the WhatsApp number is not known"), Wait: retryAfter}
	}

	if number.Quality == "RED" {
		return 0, delivery.ThrottledError{Err: errors.New("the quality of the WhatsApp number is low"), Wait: retryAfter}
	}

	return limit, nil
}

func parseLimit(tier string) int64 {
	if tier == "TIER_UNLIMITED" {
		return unlimited
	}

	digits := strings.Replace(strings.TrimPrefix(tier, "TIER_"), "K", "000", 1)
	limit, _ := strconv.ParseInt(digits, 10, 64)
	return limit
}

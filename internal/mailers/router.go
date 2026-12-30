package mailers

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/time/rate"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/email"
)

const (
	refreshInterval = 10 * time.Second
	throttleWait    = 5 * time.Minute
)

type Router struct {
	*Service
	mu     sync.Mutex
	routes map[int64]*route
}

type route struct {
	mu        sync.Mutex
	provider  email.Provider
	savedAt   time.Time
	checkedAt time.Time
	limits    delivery.Limits
	err       error
	rate      *rate.Limiter
	bulk      chan struct{}
}

func NewRouter(s *Service) *Router { return &Router{Service: s, routes: map[int64]*route{}} }

func (r *Router) Limits(ctx context.Context) (delivery.Limits, error) {
	_, current, err := r.route(ctx, true)
	if err != nil {
		return delivery.Limits{}, err
	}

	current.mu.Lock()
	defer current.mu.Unlock()
	return delivery.Limits{PerSecond: current.limits.PerSecond, Quotas: slices.Clone(current.limits.Quotas)}, nil
}

func (r *Router) Send(ctx context.Context, m delivery.Message) (delivery.Receipt, error) {
	mailerID, current, err := r.route(ctx, m.Marketing)
	if err != nil {
		return delivery.Receipt{}, err
	}

	recipients := int64(len(m.To) + len(m.Cc) + len(m.Bcc))
	provider, ok := current.reserve(recipients)
	if !ok {
		return delivery.Receipt{}, delivery.ThrottledError{
			Err:  errors.New("waiting for the daily limit of the mailer"),
			Wait: throttleWait,
		}
	}

	if err := current.wait(ctx, m.Bulk, recipients); err != nil {
		return delivery.Receipt{}, err
	}

	providerID, err := provider.Send(ctx, m)
	return delivery.Receipt{ProviderID: providerID, MailerID: &mailerID}, err
}

func (r *Router) route(ctx context.Context, marketing bool) (int64, *route, error) {
	row, err := r.q.MailerFor(ctx, marketing)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil, delivery.ThrottledError{Err: errors.New("no mailer is connected"), Wait: throttleWait}
	}

	if err != nil {
		return 0, nil, err
	}

	r.mu.Lock()
	current := r.routes[row.ID]
	if current == nil {
		current = &route{rate: rate.NewLimiter(1, 1), bulk: make(chan struct{}, 1)}
		r.routes[row.ID] = current
	}

	r.mu.Unlock()
	return row.ID, current, r.refresh(ctx, current, row)
}

func (r *Router) refresh(ctx context.Context, current *route, row db.Mailer) error {
	current.mu.Lock()
	defer current.mu.Unlock()
	unchanged := current.savedAt.Equal(row.UpdatedAt)
	if unchanged && time.Since(current.checkedAt) < refreshInterval {
		return current.err
	}

	ctx, cancel := context.WithTimeout(ctx, providerTimeout)
	defer cancel()
	if !unchanged {
		config, secret, err := r.open(row)
		if err != nil {
			return err
		}

		current.provider, err = config.driver().Connect(ctx, secret)
		if err != nil {
			return err
		}
	}

	limits, err := current.provider.Limits(ctx)
	if err == nil {
		limits, err = r.withOwnLimits(ctx, row, limits)
	}

	current.checkedAt = time.Now()
	if err != nil && unchanged && current.err == nil {
		slog.Warn("the limits of a mailer cannot be read", "mailer", row.Name, "err", err)
		return nil
	}

	current.savedAt = row.UpdatedAt
	current.limits = limits
	current.err = err
	if err != nil {
		return err
	}

	current.rate.SetLimit(rate.Limit(limits.PerSecond))
	return nil
}

func (r *route) reserve(recipients int64) (email.Provider, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.limits.Left(100) < recipients {
		return nil, false
	}

	for i := range r.limits.Quotas {
		r.limits.Quotas[i].Sent += recipients
	}

	return r.provider, true
}

func (r *route) wait(ctx context.Context, bulk bool, recipients int64) error {
	if bulk {
		select {
		case r.bulk <- struct{}{}:
			defer func() { <-r.bulk }()
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	for range recipients {
		if err := r.rate.Wait(ctx); err != nil {
			return err
		}
	}

	return nil
}

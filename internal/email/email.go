package email

import (
	"context"

	"github.com/azuradara/notorgo/internal/delivery"
)

const (
	Connected   = "connected"
	Pending     = "pending"
	Missing     = "missing"
	Unknown     = "unknown"
	Unavailable = "unavailable"
)

type Account struct {
	Server, User string
}

type Driver interface {
	Account() Account
	Connect(ctx context.Context, secret string) (Provider, error)
}

type Provider interface {
	Send(ctx context.Context, m delivery.Message) (string, error)
	Limits(ctx context.Context) (delivery.Limits, error)
	Check(ctx context.Context) error
}

type Tracking struct {
	Opens  bool   `json:"opens"`
	Clicks bool   `json:"clicks"`
	Domain string `json:"tracking_domain,omitempty" maxLength:"253" pattern:"^(([a-z0-9]([a-z0-9-]*[a-z0-9])?\\.)+[a-z]{2,})?$" patternDescription:"domain such as links.acme.com" doc:"The domain of tracked links and opens. It must be on a verified domain of SES and answer over https. Defaults to a domain of AWS"`
}

type Status struct {
	Limits  delivery.Limits
	Sandbox bool
	Paused  bool
	Events  string
	Tracking
}

type Tracker interface {
	Status(ctx context.Context, url string) (Status, error)
	Prepare(ctx context.Context, url string, t Tracking) error
	Subscribe(ctx context.Context, url string) error
}

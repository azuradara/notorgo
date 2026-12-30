package push

import "context"

type notification struct {
	Title string
	Body  string
	Image string
	Sound string
	Data  map[string]string
}

type gateway interface {
	Check(ctx context.Context) error
	Send(ctx context.Context, token string, n notification) (string, error)
}

type unregisteredError struct{ error }

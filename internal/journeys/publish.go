package journeys

import (
	"cmp"
	"context"
	"errors"
	"net/mail"
	"reflect"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/segments"
)

func (s *Service) Publish(ctx context.Context, id string) (Journey, error) {
	row, err := s.q.Journey(ctx, id)
	if err != nil {
		return Journey{}, db.NoRows(err, ErrNotFound)
	}

	d, err := parseDefinition(row.Definition)
	if err != nil {
		return Journey{}, err
	}

	if err := s.checkPublish(ctx, d); err != nil {
		return Journey{}, err
	}

	activate, err := s.triggerRestarts(ctx, row, d)
	if err != nil {
		return Journey{}, err
	}

	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		var err error
		row, err = q.PublishJourney(ctx, db.PublishJourneyParams{ID: id, UpdatedAt: row.UpdatedAt, Activate: activate})
		if err != nil {
			return db.NoRows(err, huma.Error409Conflict("the journey was changed at the same time"))
		}

		if err := q.SaveJourneyVersion(ctx, db.SaveJourneyVersionParams{
			JourneyID:  id,
			Version:    *row.Version,
			Definition: row.Definition,
		}); err != nil {
			return err
		}

		if !activate || d.Trigger.Match == nil {
			return nil
		}

		if d.Trigger.Match.Existing {
			return q.ForgetMatches(ctx, id)
		}

		_, err = newMatches(ctx, tx, s.segments, id, d)
		return err
	})
	if err != nil {
		return Journey{}, err
	}

	return fromRow(row)
}

func (s *Service) triggerRestarts(ctx context.Context, row db.Journey, d Definition) (bool, error) {
	if row.Status != active {
		return true, nil
	}

	version, err := s.q.JourneyVersion(ctx, db.JourneyVersionParams{JourneyID: row.ID, Version: *row.Version})
	if err != nil {
		return false, err
	}

	published, err := parseDefinition(version.Definition)
	if err != nil {
		return false, err
	}

	return published.Object != d.Object ||
		published.Timezone != d.Timezone ||
		published.ContactTimezone != d.ContactTimezone ||
		!reflect.DeepEqual(published.Trigger, d.Trigger), nil
}

type publishCheck struct {
	service    *Service
	definition Definition
	nodes      map[string]node
}

func (s *Service) checkPublish(ctx context.Context, d Definition) error {
	if err := d.check(); err != nil {
		return huma.Error422UnprocessableEntity(err.Error())
	}

	if d.Object != "" {
		if _, err := s.q.ObjectType(ctx, d.Object); err != nil {
			return db.NoRows(err, huma.Error422UnprocessableEntity("unknown object type "+d.Object))
		}
	}

	check := publishCheck{service: s, definition: d, nodes: d.nodes()}
	if err := check.trigger(ctx); err != nil {
		return err
	}

	if err := check.conditions(ctx, "exit", d.Exit, segments.Run); err != nil {
		return err
	}

	if d.Goal != nil {
		if err := check.conditions(ctx, "goal", new(d.Goal.condition()), segments.Run); err != nil {
			return err
		}
	}

	return d.walk(func(n node, _ int) error { return check.step(ctx, n) })
}

func (c publishCheck) trigger(ctx context.Context) error {
	scope := segments.Contact
	if c.definition.Object != "" {
		scope = segments.Pair
	}

	conditions := c.definition.Trigger.Conditions
	if c.definition.Trigger.Event != nil {
		conditions = new(c.definition.Trigger.started(nil))
	}

	return c.conditions(ctx, "trigger", conditions, scope)
}

func (c publishCheck) conditions(
	ctx context.Context, place string, condition *segments.Condition, scope segments.Scope,
) error {
	if condition == nil {
		return nil
	}

	for part := range condition.All() {
		if part.Event != nil && len(part.Event.Same) > 0 && c.definition.Trigger.Event == nil {
			return huma.Error422UnprocessableEntity(place + ": same needs a journey that starts with an event")
		}

		if part.Object != nil && part.Object.Current && part.Object.Type != c.definition.Object {
			return huma.Error422UnprocessableEntity(place + ": current needs the object type of the journey")
		}

		if part.Message != nil && part.Message.Step != "" && !c.nodes[part.Message.Step].sends() {
			return huma.Error422UnprocessableEntity(place + ": there is no message step " + part.Message.Step)
		}
	}

	_, _, err := c.service.segments.Compile(ctx, *condition, scope)
	return withPlace(place, err)
}

func (c publishCheck) step(ctx context.Context, n node) error {
	place := "step " + n.ID
	if err := c.conditions(ctx, place, n.OnlyIf, segments.Run); err != nil {
		return err
	}

	switch {
	case n.WaitUntil != nil:
		return c.paths(ctx, place, n.WaitUntil.Paths)
	case n.Branch != nil:
		return c.paths(ctx, place, n.Branch.Paths)
	case n.Membership != nil:
		_, err := c.service.segments.Manual(ctx, n.Membership.Segment)
		return withPlace(place, err)
	case n.sends():
		return c.message(ctx, place, n)
	}

	return nil
}

func (c publishCheck) paths(ctx context.Context, place string, paths []Path) error {
	for _, p := range paths {
		if p.Conditions == nil {
			return huma.Error422UnprocessableEntity(place + ": the path " + cmp.Or(p.Name, p.ID) + " has no conditions")
		}
	}

	return c.conditions(ctx, place, new(anyOf(paths)), segments.Run)
}

func (c publishCheck) message(ctx context.Context, place string, n node) error {
	input, _ := n.message()
	for _, address := range append(messages.Addresses{input.From}, input.ReplyTo...) {
		if address == "" {
			continue
		}

		if _, err := mail.ParseAddress(address); err != nil {
			return huma.Error422UnprocessableEntity(place + ": invalid email address " + address)
		}
	}

	return withPlace(place, c.service.messages.CheckUse(ctx, c.definition.messageUse(n)))
}

func withPlace(place string, err error) error {
	if refused, ok := errors.AsType[huma.StatusError](err); ok {
		return huma.Error422UnprocessableEntity(place + ": " + refused.Error())
	}

	return err
}

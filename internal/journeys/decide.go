package journeys

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"regexp"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/templates"
)

var singleField = regexp.MustCompile(`^\s*\{\{\s*(\w+)\.([\w-]+)\s*\}\}\s*$`)

type decision struct {
	wakeAt     time.Time
	next       string
	outcome    string
	exitReason string
	message    *messages.Prepared
	webhook    *Delivery
	failure    string
}

func (r *Runner) decide(ctx context.Context, s runState) (decision, error) {
	reason, err := r.exitReason(ctx, s)
	if err != nil || reason != "" {
		return decision{exitReason: reason}, err
	}

	skip, err := r.skips(ctx, s)
	if err != nil {
		return decision{}, err
	}

	if skip {
		return decision{next: s.step.next, outcome: skipped}, nil
	}

	return r.run(ctx, s)
}

func (r *Runner) exitReason(ctx context.Context, s runState) (string, error) {
	if s.definition.Object != "" && !s.Related {
		return "relationship", nil
	}

	if s.definition.Exit == nil {
		return "", nil
	}

	ok, err := r.matches(ctx, s, sinceStart(*s.definition.Exit))
	if err != nil || !ok {
		return "", err
	}

	return "conditions", nil
}

func (r *Runner) skips(ctx context.Context, s runState) (bool, error) {
	waiting := s.JourneyRun.WakeAt != nil
	if s.step.OnlyIf == nil || waiting && !s.step.sends() {
		return false, nil
	}

	ok, err := r.matches(ctx, s, *s.step.OnlyIf)
	return !ok, err
}

func (r *Runner) run(ctx context.Context, s runState) (decision, error) {
	step := s.step
	switch {
	case step.sends():
		return r.send(ctx, s)
	case step.Update != nil:
		return r.updateContact(ctx, s)
	case step.Membership != nil:
		return r.changeMembership(ctx, s)
	case step.Webhook != nil:
		delivery, err := newDelivery(s)
		return decision{next: step.next, webhook: delivery}, err
	case step.Wait != nil:
		return s.wait(), nil
	case step.Window != nil:
		return s.waitForWindow(), nil
	case step.WaitUntil != nil:
		return r.waitUntil(ctx, s)
	case step.Branch != nil:
		path, err := r.firstMatch(ctx, s, step.Branch.Paths)
		return step.enter(cmp.Or(path, elsePath)), err
	case step.Split != nil:
		return s.split(), nil
	case step.Exit != nil:
		return decision{}, nil
	}

	return decision{next: step.next}, nil
}

func (r *Runner) send(ctx context.Context, s runState) (decision, error) {
	heldUntil, err := s.heldUntil(ctx, r.q)
	if err != nil || !heldUntil.IsZero() {
		return decision{wakeAt: heldUntil}, err
	}

	input, _ := s.step.message()
	input.ContactID = s.Contact.ExternalID
	input.UTM = s.definition.UTM
	input.Journey = &messages.Journey{
		ID:    s.JourneyRun.JourneyID,
		RunID: s.JourneyRun.ID,
		Step:  s.step.ID,
		Name:  s.Journey,
		Data:  s.variables(),
	}

	message, err := r.messages.Prepare(ctx, input)
	if refused, ok := errors.AsType[huma.StatusError](err); ok {
		return decision{next: s.step.next, failure: refused.Error()}, nil
	}

	return decision{next: s.step.next, message: message}, err
}

func (s runState) heldUntil(ctx context.Context, q *db.Queries) (time.Time, error) {
	input, rightAway := s.step.message()
	if input.Topic == "" || rightAway {
		return time.Time{}, nil
	}

	at, err := q.HeldUntil(ctx, s.JourneyRun.ContactID)
	return at, db.NoRows(err, nil)
}

func (r *Runner) updateContact(ctx context.Context, s runState) (decision, error) {
	variables := s.variables()
	attributes := maps.Clone(s.step.Update.Attributes)
	for name, value := range attributes {
		text, ok := value.(string)
		if !ok {
			continue
		}

		filled, err := r.fill(ctx, text, variables)
		if err != nil {
			return decision{next: s.step.next, failure: name + ": " + err.Error()}, nil
		}

		attributes[name] = filled
	}

	_, err := r.contacts.Save(ctx, contacts.Ref{ID: s.Contact.ExternalID, Attributes: attributes})
	return decision{next: s.step.next}, err
}

func (r *Runner) fill(ctx context.Context, text string, variables map[string]any) (any, error) {
	if field := singleField.FindStringSubmatch(text); field != nil {
		switch record := variables[field[1]].(type) {
		case map[string]any:
			return record[field[2]], nil
		case templates.Record:
			return record[field[2]], nil
		}
	}

	if !strings.Contains(text, "{") {
		return text, nil
	}

	filled, err := r.templates.FillContact(ctx, templates.Content{Subject: text}, variables)
	return filled.Subject, err
}

func (r *Runner) changeMembership(ctx context.Context, s runState) (decision, error) {
	change := r.segments.Add
	if s.step.Membership.Action == "remove" {
		change = r.segments.Remove
	}

	err := change(ctx, s.step.Membership.Segment, s.Contact.ExternalID)
	return decision{next: s.step.next}, err
}

func (s runState) timerEnded() bool {
	return s.JourneyRun.WakeAt != nil && !time.Now().Before(*s.JourneyRun.WakeAt)
}

func (s runState) sleepUntil(at time.Time) decision {
	if s.JourneyRun.WakeAt != nil {
		at = *s.JourneyRun.WakeAt
	}

	return decision{wakeAt: at}
}

func (s runState) wait() decision {
	if s.timerEnded() {
		return decision{next: s.step.next}
	}

	return s.sleepUntil(time.Now().Add(s.step.Wait.length()))
}

func (s runState) waitForWindow() decision {
	if s.timerEnded() {
		return decision{next: s.step.next}
	}

	now := time.Now().In(s.definition.location(s.contact))
	opens := s.step.Window.opens(now)
	if !opens.After(now) {
		return decision{next: s.step.next}
	}

	return s.sleepUntil(opens)
}

func (r *Runner) waitUntil(ctx context.Context, s runState) (decision, error) {
	ended := s.timerEnded()
	path, err := r.firstMatch(ctx, s, s.step.WaitUntil.Paths)
	if err != nil {
		return decision{}, err
	}

	if path != "" {
		return s.step.enter(path), nil
	}

	if ended {
		return s.step.enter(elsePath), nil
	}

	return s.sleepUntil(time.Now().Add(s.step.WaitUntil.Max.length())), nil
}

func (r *Runner) firstMatch(ctx context.Context, s runState, paths []Path) (string, error) {
	for _, p := range paths {
		ok, err := r.matches(ctx, s, *p.Conditions)
		if err != nil {
			return "", err
		}

		if ok {
			return p.ID, nil
		}
	}

	return "", nil
}

func (s runState) split() decision {
	key := s.JourneyRun.ID
	if s.step.Split.Same {
		key = s.JourneyRun.JourneyID + s.Contact.ExternalID
	}

	return s.step.enter(s.step.Split.pick(key + s.step.ID))
}

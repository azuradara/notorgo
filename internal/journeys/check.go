package journeys

import (
	"errors"
	"fmt"
	"slices"

	"github.com/azuradara/notorgo/internal/locale"
	"github.com/azuradara/notorgo/internal/segments"
)

const (
	maxSteps  = 100
	maxLevels = 10
)

var fixedAttributes = []string{"", "id", "email", "phone", "locale", "created_at"}

func (d Definition) check() error {
	if err := d.Trigger.check(); err != nil {
		return err
	}

	switch {
	case d.Trigger.Date != nil && d.Frequency.Type != "":
		return errors.New("frequency is not used for a date. Set repeat")
	case d.Frequency.Type == interval && d.Frequency.Days == 0:
		return errors.New("frequency needs days for interval")
	case len(d.Steps) == 0:
		return errors.New("the journey has no steps")
	}

	if err := locale.CheckTimezone(d.Timezone); err != nil {
		return err
	}

	return d.checkSteps()
}

func (t Trigger) check() error {
	switch {
	case !segments.ExactlyOne(t.Event != nil, t.Match != nil, t.Date != nil):
		return errors.New("the trigger needs exactly one of event, match and date")
	case t.Match != nil && t.Conditions == nil:
		return errors.New("the trigger has no conditions")
	case t.Date != nil && t.Date.Attribute == "":
		return errors.New("the trigger has no attribute")
	}

	return nil
}

func (d Definition) checkSteps() error {
	seen := map[string]bool{}
	return d.walk(func(n node, level int) error {
		switch {
		case seen[n.ID]:
			return fmt.Errorf("the step ID %s is used twice", n.ID)
		case level > maxLevels:
			return fmt.Errorf("the steps are nested more than %d levels", maxLevels)
		case len(seen) == maxSteps:
			return fmt.Errorf("the journey has more than %d steps", maxSteps)
		}

		seen[n.ID] = true
		if err := n.check(); err != nil {
			return fmt.Errorf("step %s: %w", n.ID, err)
		}

		return nil
	})
}

func (s Step) check() error {
	if !segments.ExactlyOne(
		s.Send != nil,
		s.WhatsApp != nil,
		s.Reply != nil,
		s.Push != nil,
		s.Wait != nil,
		s.Window != nil,
		s.WaitUntil != nil,
		s.Branch != nil,
		s.Split != nil,
		s.Update != nil,
		s.Membership != nil,
		s.Webhook != nil,
		s.Exit != nil,
	) {
		return errors.New("a step needs exactly one of send, whatsapp, reply, push, wait, window, wait_until, branch, split, update, membership, webhook and exit")
	}

	if err := s.checkPathIDs(); err != nil {
		return err
	}

	switch {
	case s.Wait != nil:
		return s.Wait.check()
	case s.Window != nil:
		return s.Window.check()
	case s.WaitUntil != nil:
		return s.WaitUntil.check()
	case s.Branch != nil:
		return s.Branch.check()
	case s.Split != nil:
		return s.Split.check()
	case s.Update != nil:
		return s.Update.check()
	case s.Webhook != nil:
		return s.Webhook.check()
	}

	return nil
}

func (s Step) checkPathIDs() error {
	seen := map[string]bool{skipped: true}
	for _, r := range s.routes() {
		if seen[r.id] {
			return fmt.Errorf("the path ID %s is used twice or reserved", r.id)
		}

		seen[r.id] = true
	}

	return nil
}

func (w WaitUntil) check() error {
	if len(w.Paths) == 0 {
		return errors.New("there is nothing to wait for")
	}

	return w.Max.check()
}

func (b Branch) check() error {
	if len(b.Paths) == 0 {
		return errors.New("a branch needs a path")
	}

	return nil
}

func (s Split) check() error {
	total := 0
	for _, p := range s.Paths {
		total += p.Percent
	}

	if total != 100 {
		return fmt.Errorf("the paths add up to %d%% instead of 100%%", total)
	}

	return nil
}

func (u Update) check() error {
	if len(u.Attributes) == 0 {
		return errors.New("there is no attribute to change")
	}

	for name := range u.Attributes {
		if slices.Contains(fixedAttributes, name) {
			return fmt.Errorf("the attribute %q cannot be changed", name)
		}
	}

	return nil
}

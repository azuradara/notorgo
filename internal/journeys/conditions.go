package journeys

import (
	"cmp"
	"slices"

	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/segments"
)

const runTables = "journey_runs r JOIN contacts c ON c.id = r.contact_id LEFT JOIN events t ON t.id = r.event_id LEFT JOIN objects o ON o.id = r.object_id LEFT JOIN relationships l ON l.object_id = r.object_id AND l.contact_id = r.contact_id"

const maxGoalDays = 90

func (g Goal) days() int { return cmp.Or(g.Days, 7) }

func (g Goal) needsEngagement() bool {
	return g.After == delivery.Opened || g.After == delivery.Clicked
}

func (g Goal) condition() segments.Condition {
	if !g.needsEngagement() {
		return sinceStart(g.Conditions)
	}

	engaged := segments.Condition{
		Message: &segments.MessageFilter{Did: g.After, InLastDays: g.days(), SameRun: true},
	}
	reached := changeEvents(g.Conditions, func(e *segments.EventFilter) {
		e.SinceStart = true
		e.After = g.After
		e.AfterDays = g.days()
	})
	return segments.Condition{And: []segments.Condition{engaged, reached}}
}

func (t Trigger) started(eventID *int64) segments.Condition {
	event := segments.Condition{
		Event: &segments.EventFilter{Name: t.Event.Name, Where: t.Event.Where, Only: eventID},
	}
	if t.Conditions == nil {
		return event
	}

	return segments.Condition{And: []segments.Condition{event, *t.Conditions}}
}

func sinceStart(c segments.Condition) segments.Condition {
	return changeEvents(c, func(e *segments.EventFilter) { e.SinceStart = true })
}

func changeEvents(c segments.Condition, change func(*segments.EventFilter)) segments.Condition {
	if c.Event != nil {
		event := *c.Event
		change(&event)
		c.Event = &event
	}

	if c.Not != nil {
		c.Not = new(changeEvents(*c.Not, change))
	}

	if c.Object != nil && c.Object.Conditions != nil {
		object := *c.Object
		object.Conditions = new(changeEvents(*object.Conditions, change))
		c.Object = &object
	}

	c.And = slices.Clone(c.And)
	for i, child := range c.And {
		c.And[i] = changeEvents(child, change)
	}

	c.Or = slices.Clone(c.Or)
	for i, child := range c.Or {
		c.Or[i] = changeEvents(child, change)
	}

	return c
}

func anyOf(paths []Path) segments.Condition {
	var out segments.Condition
	for _, p := range paths {
		out.Or = append(out.Or, *p.Conditions)
	}

	return out
}

func onlyEvents(c segments.Condition) bool {
	for part := range c.All() {
		switch {
		case part.Not != nil, part.Attribute != nil, part.Object != nil, part.Segment != "", part.Message != nil, part.Device != nil:
			return false
		case part.Event != nil && (part.Event.InLastDays > 0 || part.Event.AtMost > 0):
			return false
		}
	}

	return true
}

func (d Definition) listensTo(event string) bool {
	if d.Exit != nil && dependsOn(*d.Exit, event) {
		return true
	}

	if d.Goal != nil && dependsOn(d.Goal.Conditions, event) {
		return true
	}

	for _, n := range d.nodes() {
		if n.WaitUntil != nil && dependsOn(anyOf(n.WaitUntil.Paths), event) {
			return true
		}
	}

	return false
}

func dependsOn(c segments.Condition, event string) bool {
	for part := range c.All() {
		if part.Segment != "" || part.Event != nil && part.Event.Name == event {
			return true
		}
	}

	return false
}

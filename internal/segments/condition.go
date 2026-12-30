package segments

import (
	"encoding/json"
	"iter"

	"github.com/danielgtaylor/huma/v2"
)

type Condition struct {
	And       []Condition    `json:"and,omitempty" doc:"All of these match"`
	Or        []Condition    `json:"or,omitempty" doc:"At least one of these matches"`
	Not       *Condition     `json:"not,omitempty" doc:"This does not match"`
	Attribute *Filter        `json:"attribute,omitempty" doc:"An attribute of the contact, or 'email', 'phone', 'locale' or 'created_at'"`
	Event     *EventFilter   `json:"event,omitempty" doc:"The contact did this. Put it in 'not' for contacts who never did"`
	Segment   string         `json:"segment,omitempty" maxLength:"100" doc:"The contact is in this saved segment"`
	Message   *MessageFilter `json:"message,omitempty" doc:"The contact got, opened or clicked a message"`
	Device    *DeviceFilter  `json:"device,omitempty" doc:"The contact has your app on a device that gets push notifications. Put it in 'not' for contacts without one"`
	Object    *ObjectFilter  `json:"object,omitempty" doc:"The contact is related to an object that matches. Put it in 'not' for contacts without one"`
	Related   *Filter        `json:"relationship,omitempty" doc:"Only in 'object'. An attribute of the relationship"`
	saved     *Condition
	manual    *int64
}

type ObjectFilter struct {
	Type       string     `json:"type" maxLength:"50" doc:"The name of an object type" example:"company"`
	AtLeast    int        `json:"at_least,omitempty" minimum:"1" default:"1" doc:"How many objects match"`
	AtMost     int        `json:"at_most,omitempty" minimum:"1"`
	Current    bool       `json:"current,omitempty" doc:"Only in a journey with 'object'. Checks the object of the run instead of any object of the contact"`
	Conditions *Condition `json:"conditions,omitempty" doc:"All conditions are checked on the same object. 'attribute' is an attribute of the object or 'created_at', and 'event' is an event with the object, from any contact. 'segment', 'message', 'device' and 'object' cannot be used"`
}

type Filter struct {
	Name     string `json:"name" maxLength:"255" doc:"Name of the attribute or of the data field" example:"plan"`
	Operator string `json:"operator" enum:"eq,gt,gte,lt,lte,in,contains,exists,before,after,in_last_days,in_next_days,more_than_days_ago"`
	Value    any    `json:"value,omitempty" doc:"A list for 'in'. A date like 2026-01-31 or a time in ISO 8601 for 'before' and 'after'. A number of days for 'in_last_days', 'in_next_days' and 'more_than_days_ago'. Leave it out for 'exists'" example:"\"pro\""`
}

type EventFilter struct {
	Name       string   `json:"name" maxLength:"100" example:"order_placed"`
	AtLeast    int      `json:"at_least,omitempty" minimum:"1" default:"1" doc:"How many times"`
	AtMost     int      `json:"at_most,omitempty" minimum:"1"`
	InLastDays int      `json:"in_last_days,omitempty" minimum:"1" maximum:"3650" doc:"Defaults to all time" example:"30"`
	Where      []Filter `json:"where,omitempty" doc:"Filters on the data of the event. All of them match"`
	SinceStart bool     `json:"since_start,omitempty" doc:"Only in a journey. Counts events since the start of the run"`
	Same       []string `json:"same,omitempty" maxItems:"10" doc:"Only in a journey that starts with an event. Fields with the same value as in that event, e.g. order_id"`
	Only       *int64   `json:"-"`
	After      string   `json:"-"`
	AfterDays  int      `json:"-"`
}

type MessageFilter struct {
	Did        string `json:"did" enum:"sent,delivered,opened,clicked"`
	Type       string `json:"type,omitempty" maxLength:"100" doc:"The message type, which is the template name by default. Defaults to every message"`
	Step       string `json:"step,omitempty" maxLength:"50" doc:"Only in a journey. The ID of a step in the same run that sends a message"`
	InLastDays int    `json:"in_last_days,omitempty" minimum:"1" maximum:"3650" doc:"Defaults to all time"`
	SameRun    bool   `json:"-"`
}

type DeviceFilter struct {
	Platform   string `json:"platform,omitempty" enum:"android,ios" doc:"Defaults to both"`
	InLastDays int    `json:"in_last_days,omitempty" minimum:"1" maximum:"3650" doc:"The app was opened on it in this number of days. Devices are deleted 270 days after the last time"`
}

func (Condition) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	s.Examples = []any{json.RawMessage(`{"and":[{"attribute":{"name":"plan","operator":"eq","value":"pro"}},{"event":{"name":"order_placed","in_last_days":30}}]}`)}
	return s
}

func (c Condition) All() iter.Seq[Condition] {
	return func(yield func(Condition) bool) { c.walk(yield) }
}

func (c Condition) walk(yield func(Condition) bool) bool {
	if !yield(c) {
		return false
	}

	for _, list := range [][]Condition{c.And, c.Or} {
		for _, child := range list {
			if !child.walk(yield) {
				return false
			}
		}
	}

	if c.Not != nil && !c.Not.walk(yield) {
		return false
	}

	if c.Object != nil && c.Object.Conditions != nil {
		return c.Object.Conditions.walk(yield)
	}

	return true
}

func ExactlyOne(set ...bool) bool {
	n := 0
	for _, ok := range set {
		if ok {
			n++
		}
	}

	return n == 1
}

package journeys

import (
	"encoding/json"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/segments"
	"github.com/azuradara/notorgo/internal/settings"
)

const (
	always   = "always"
	once     = "once"
	interval = "interval"
	monthly  = "monthly"
	yearly   = "yearly"
)

type Definition struct {
	Object          string              `json:"object,omitempty" maxLength:"50" doc:"The name of an object type. The journey is then run for each object of a contact, and an event starts it only when its 'object' has this type and is related to the contact. The run ends when the contact is no longer related to the object. By default, a journey is run for the contact" example:""`
	Trigger         Trigger             `json:"trigger"`
	Frequency       Frequency           `json:"frequency,omitempty"`
	Exit            *segments.Condition `json:"exit,omitempty" doc:"The contact leaves when these conditions match. Only events since the start of the run count"`
	Goal            *Goal               `json:"goal,omitempty"`
	Timezone        string              `json:"timezone,omitempty" maxLength:"64" doc:"IANA name for windows and dates, e.g. Africa/Casablanca. Defaults to UTC"`
	ContactTimezone bool                `json:"contact_timezone,omitempty" doc:"Use the 'timezone' attribute of the contact when it is a valid IANA name"`
	UTM             settings.Tags       `json:"utm,omitzero" doc:"The UTM tags of the links in emails with a topic"`
	Steps           []Step              `json:"steps" maxItems:"100" doc:"The contact goes through them in order"`
}

type Trigger struct {
	Event      *EventTrigger       `json:"event,omitempty" doc:"The journey starts when a contact does this"`
	Match      *MatchTrigger       `json:"match,omitempty" doc:"The journey starts when a contact starts to match conditions. Checked every minute"`
	Date       *DateTrigger        `json:"date,omitempty" doc:"The journey starts on a date that is an attribute of the contact, or of the object in a journey with 'object'. Checked every minute"`
	Conditions *segments.Condition `json:"conditions,omitempty" doc:"Conditions on the contact. Required for 'match'"`
}

type EventTrigger struct {
	Name  string            `json:"name" maxLength:"100" example:"sign_up"`
	Where []segments.Filter `json:"where,omitempty" doc:"Filters on the data of the event. All of them match"`
}

type MatchTrigger struct {
	Existing bool `json:"existing,omitempty" doc:"Contacts who match when the journey is published enter too"`
}

type DateTrigger struct {
	Attribute string `json:"attribute" maxLength:"255" doc:"'created_at' or an attribute with a date like 2027-01-31 or a time in ISO 8601. Only its date is used"`
	Days      int    `json:"days,omitempty" minimum:"-365" maximum:"365" doc:"Days after the date. Negative for days before it"`
	Time      string `json:"time,omitempty" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$" default:"09:00" doc:"In the timezone of the journey"`
	Repeat    string `json:"repeat,omitempty" enum:"once,monthly,yearly" default:"once"`
}

type Frequency struct {
	Type string `json:"type,omitempty" enum:"always,once,interval" doc:"How often a contact can enter, counted for each object in a journey with 'object'. Defaults to 'always' for an event, and a run is then started for every event, even while another run is active. Defaults to 'once' for 'match', and with 'always' a contact enters each time they start to match again. Not used for 'date'. With 'once' and 'interval', a step with a 'topic' is also skipped when another contact with the same email address or phone number already got its message"`
	Days int    `json:"days,omitempty" minimum:"1" maximum:"3650" doc:"Days between two entries for 'interval'"`
}

type Goal struct {
	Conditions segments.Condition `json:"conditions" doc:"Only events since the start of the run count. A contact who matches at the start is not counted"`
	After      string             `json:"after,omitempty" enum:"sent,opened,clicked" doc:"Defaults to 'sent'. With 'opened' or 'clicked', only contacts who opened or clicked a message of the run count, and only their events after it"`
	Days       int                `json:"days,omitempty" minimum:"1" maximum:"90" default:"7" doc:"The goal counts within this many days of the last message, or of the start when no message was sent. With 'opened' or 'clicked', the days start at the first open or click of a message"`
}

type Step struct {
	ID         string              `json:"id" maxLength:"50" pattern:"^[a-z0-9_]+$" doc:"The numbers of the step are kept under this ID"`
	Name       string              `json:"name,omitempty" maxLength:"100" doc:"Shown in the dashboard"`
	OnlyIf     *segments.Condition `json:"only_if,omitempty" doc:"Contacts who do not match skip this step"`
	Send       *Send               `json:"send,omitempty"`
	WhatsApp   *WhatsApp           `json:"whatsapp,omitempty" doc:"Send a WhatsApp message"`
	Reply      *Reply              `json:"reply,omitempty" doc:"Send text to a contact who wrote on WhatsApp"`
	Push       *Push               `json:"push,omitempty" doc:"Send a push notification to every device of the contact"`
	Wait       *Wait               `json:"wait,omitempty"`
	Window     *Window             `json:"window,omitempty" doc:"Wait for certain days and hours"`
	WaitUntil  *WaitUntil          `json:"wait_until,omitempty" doc:"Wait until the conditions of a path match"`
	Branch     *Branch             `json:"branch,omitempty" doc:"Take the first path that matches"`
	Split      *Split              `json:"split,omitempty" doc:"Take a random path"`
	Update     *Update             `json:"update,omitempty" doc:"Change the contact"`
	Membership *Membership         `json:"membership,omitempty" doc:"Add the contact to a manual segment or remove the contact from it"`
	Webhook    *Webhook            `json:"webhook,omitempty" doc:"Send a signed POST request with the contact and the event. The contact goes on without a wait for the answer"`
	Exit       *Exit               `json:"exit,omitempty" doc:"End the journey here"`
}

type Send struct {
	Template  string             `json:"template" doc:"The template can use 'contact' and 'event', which has the data of the event that started the journey. In a journey with 'object', it can also use 'relationship' and the object by the name of its type, e.g. 'company.name'. A missing attribute is empty, and a missing field of 'event' is an error" example:"welcome"`
	Topic     string             `json:"topic,omitempty" doc:"Required for marketing. The message is only sent to subscribers, and the template can use 'unsubscribe_url'"`
	Data      map[string]any     `json:"data,omitempty" doc:"More values for the template"`
	From      string             `json:"from,omitempty" doc:"Defaults to the sender in the settings"`
	ReplyTo   messages.Addresses `json:"reply_to,omitempty"`
	RightAway bool               `json:"right_away,omitempty" doc:"Do not wait for 'marketing_gap_hours' in the settings. The next message still waits after this one"`
}

type WhatsApp struct {
	Template  string         `json:"template" doc:"An approved template of the WhatsApp Business account" example:"first_steps"`
	Topic     string         `json:"topic,omitempty" doc:"Required for a marketing template. The message is only sent to subscribers"`
	Data      map[string]any `json:"data,omitempty" doc:"A value for each variable of the template. A text can use Liquid with 'contact', 'event' and 'preferences_url'" example:"{\"name\":\"{{ contact.name | default: 'there' }}\"}"`
	RightAway bool           `json:"right_away,omitempty" doc:"Do not wait for 'marketing_gap_hours' in the settings. The next message still waits after this one"`
}

type Reply struct {
	Text string `json:"text" minLength:"1" maxLength:"4096" doc:"It is only sent within 24 hours of the last WhatsApp message of the contact, from the number they wrote to. It can use Liquid with the same values as the template of 'send', except 'unsubscribe_url'" example:"Thanks {{ contact.name }}, your plan is active."`
}

type Push struct {
	Template  string         `json:"template" doc:"A push template. It can use the same values as the template of 'send', except 'unsubscribe_url'" example:"first_steps"`
	Topic     string         `json:"topic,omitempty" doc:"Required for marketing. The notification is only sent to subscribers"`
	Data      map[string]any `json:"data,omitempty" doc:"More values for the template"`
	RightAway bool           `json:"right_away,omitempty" doc:"Do not wait for 'marketing_gap_hours' in the settings. The next message still waits after this one"`
}

type WaitUntil struct {
	Paths []Path   `json:"paths" maxItems:"20" doc:"The first path that matches is taken"`
	Max   Duration `json:"max" doc:"The longest time to wait"`
	Else  []Step   `json:"else,omitempty" doc:"The path when the time runs out"`
}

type Branch struct {
	Paths []Path `json:"paths" maxItems:"20" doc:"The first path that matches is taken"`
	Else  []Step `json:"else,omitempty" doc:"The path when no other path matches"`
}

type Path struct {
	ID         string              `json:"id" maxLength:"50" pattern:"^[a-z0-9_]+$" doc:"Unique in the step. The numbers of the path are kept under this ID"`
	Name       string              `json:"name,omitempty" maxLength:"100"`
	Conditions *segments.Condition `json:"conditions,omitempty"`
	Steps      []Step              `json:"steps,omitempty" doc:"The contact goes on after the parent step at the end of these, except after an exit step"`
}

type Split struct {
	Paths []Cohort `json:"paths" maxItems:"20" doc:"The percentages add up to 100"`
	Same  bool     `json:"same,omitempty" doc:"A contact who enters again takes the same path"`
}

type Cohort struct {
	ID      string `json:"id" maxLength:"50" pattern:"^[a-z0-9_]+$" doc:"Unique in the step. The numbers of the path are kept under this ID"`
	Name    string `json:"name,omitempty" maxLength:"100"`
	Percent int    `json:"percent" minimum:"0" maximum:"100"`
	Steps   []Step `json:"steps,omitempty" doc:"The contact goes on after the parent step at the end of these, except after an exit step"`
}

type Membership struct {
	Segment string `json:"segment" maxLength:"100" doc:"The name of a manual segment" example:"beta_testers"`
	Action  string `json:"action" enum:"add,remove"`
}

type Update struct {
	Attributes map[string]any `json:"attributes" maxProperties:"50" doc:"Liquid with 'contact' and 'event' can be used in a text. The type of the value is kept when the text is only '{{ event.x }}' or '{{ contact.x }}'"`
}

type Exit struct{}

func (Definition) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	s.Examples = []any{json.RawMessage(`{"trigger":{"event":{"name":"sign_up"}},"steps":[{"id":"welcome","send":{"template":"welcome","topic":"onboarding"}},{"id":"wait_2_days","wait":{"amount":2,"unit":"days"}},{"id":"first_steps","send":{"template":"first_steps","topic":"onboarding"}}]}`)}
	return s
}

func parseDefinition(raw json.RawMessage) (Definition, error) {
	var d Definition
	err := json.Unmarshal(raw, &d)
	return d, err
}

func (d Definition) frequency() string {
	switch {
	case d.Frequency.Type != "":
		return d.Frequency.Type
	case d.Trigger.Match != nil:
		return once
	}

	return always
}

func (d Definition) location(attributes map[string]any) *time.Location {
	if name, ok := attributes["timezone"].(string); ok && d.ContactTimezone && name != "" {
		if zone, err := time.LoadLocation(name); err == nil {
			return zone
		}
	}

	zone, _ := time.LoadLocation(d.Timezone)
	return zone
}

func (s Step) sends() bool {
	return s.Send != nil || s.WhatsApp != nil || s.Reply != nil || s.Push != nil
}

func (s Step) message() (input messages.Input, rightAway bool) {
	switch {
	case s.WhatsApp != nil:
		return messages.Input{
			Channel:  delivery.WhatsApp,
			Template: s.WhatsApp.Template,
			Topic:    s.WhatsApp.Topic,
			Data:     s.WhatsApp.Data,
		}, s.WhatsApp.RightAway
	case s.Reply != nil:
		return messages.Input{
			Channel: delivery.WhatsApp,
			Type:    "reply",
			Text:    s.Reply.Text,
		}, false
	case s.Push != nil:
		return messages.Input{
			Channel:  delivery.Push,
			Template: s.Push.Template,
			Topic:    s.Push.Topic,
			Data:     s.Push.Data,
		}, s.Push.RightAway
	case s.Send != nil:
		return messages.Input{
			Channel:  delivery.Email,
			Template: s.Send.Template,
			Topic:    s.Send.Topic,
			Data:     s.Send.Data,
			From:     s.Send.From,
			ReplyTo:  s.Send.ReplyTo,
		}, s.Send.RightAway
	}

	return messages.Input{}, false
}

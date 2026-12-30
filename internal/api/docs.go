package api

import (
	"reflect"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

var (
	sections = []*huma.Tag{
		{Name: "Messages", Description: "A message is one email, one WhatsApp message or one push notification. A message with a `topic` is marketing and is only sent to contacts who are subscribed to it."},
		{Name: "Templates", Description: "A template is an email in one or more languages. Values are filled in with Liquid."},
		{Name: "WhatsApp", Description: "WhatsApp templates are saved on Meta and can be used once Meta approves them. A marketing template is only used with a `topic`, and a utility template only without one. A WhatsApp message from a contact is saved as the event `whatsapp_reply`, and it can be answered with `text` for 24 hours."},
		{Name: "Push", Description: "A push notification is sent through Firebase to every device of a contact. Your server registers the devices with the token from the app."},
		{Name: "Images", Description: "Images for emails are stored in the bucket that is connected in the settings."},
		{Name: "Contacts", Description: "A contact is a user of your own app and has the ID that you use there."},
		{Name: "Objects", Description: "An object is a thing that contacts share, e.g. a company or a project. You choose the types, and a contact can be related to any number of objects. The relationship has its own attributes, e.g. a role."},
		{Name: "Events", Description: "An event is something a contact did. It can be used to start a journey and in the conditions of a segment."},
		{Name: "Segments", Description: "A segment is a list of conditions, and the contacts who match are looked up each time the segment is used. A manual segment has no conditions and holds the contacts that you add to it."},
		{Name: "Topics", Description: "Contacts subscribe to topics and unsubscribe from them on the preferences page."},
		{Name: "Blocked recipients", Description: "No message is sent to a blocked address. An address is blocked after a hard bounce or a spam report, or by hand. A phone number that opted out on WhatsApp has the reason `unsubscribed` and gets no marketing messages."},
		{Name: "Broadcasts", Description: "A broadcast is one email, WhatsApp message or push notification to the contacts of a segment who are subscribed to a topic."},
		{Name: "Journeys", Description: "A journey is a series of steps that contacts go through after an event, on a date or when they match conditions."},
		{Name: "Settings", Description: "Only users with the role `admin` can change the settings, in the dashboard."},
	}
	sectionOf = map[string]string{
		"messages":     "Messages",
		"templates":    "Templates",
		"images":       "Images",
		"contacts":     "Contacts",
		"attributes":   "Contacts",
		"objects":      "Objects",
		"object-types": "Objects",
		"events":       "Events",
		"event-names":  "Events",
		"segments":     "Segments",
		"topics":       "Topics",
		"suppressions": "Blocked recipients",
		"broadcasts":   "Broadcasts",
		"journeys":     "Journeys",
		"journey-runs": "Journeys",
		"whatsapp":     "WhatsApp",
		"push":         "Push",
		"devices":      "Push",
		"organization": "Settings",
		"utm":          "Settings",
	}
)

func about(summary, description string) option {
	return func(o *huma.Operation) {
		resource := strings.Split(o.Path, "/")[2]
		o.Summary = summary
		o.Description = description
		o.Tags = []string{sectionOf[resource]}
	}
}

func hidden(o *huma.Operation) { o.Hidden = true }

func shown(values map[string]any) option {
	return func(o *huma.Operation) { o.Extensions = map[string]any{"x-shown": values} }
}

func orderProperties(registry huma.Registry) {
	for name, schema := range registry.Map() {
		var properties []string
		for _, field := range reflect.VisibleFields(registry.TypeFromRef("#/components/schemas/" + name)) {
			property, _, _ := strings.Cut(field.Tag.Get("json"), ",")
			if schema.Properties[property] != nil {
				properties = append(properties, property)
			}
		}

		schema.Extensions = map[string]any{"x-order": properties}
	}
}

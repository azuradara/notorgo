package ses

import (
	"encoding/json"
	"net/mail"
	"slices"
	"strings"
	"time"

	"github.com/azuradara/notorgo/internal/delivery"
)

var suppressedSubTypes = []string{
	"Suppressed",
	"OnAccountSuppressionList",
	"OnTenantSuppressionList",
	"EmailValidationSuppressed",
}

type recipient struct {
	Email      string `json:"emailAddress"`
	Diagnostic string `json:"diagnosticCode"`
}

type event struct {
	EventType string `json:"eventType"`
	Mail      struct {
		Timestamp time.Time           `json:"timestamp"`
		Tags      map[string][]string `json:"tags"`
	} `json:"mail"`
	Delivery struct {
		Timestamp    time.Time `json:"timestamp"`
		SMTPResponse string    `json:"smtpResponse"`
		Recipients   []string  `json:"recipients"`
	} `json:"delivery"`
	Bounce struct {
		Timestamp  time.Time   `json:"timestamp"`
		Type       string      `json:"bounceType"`
		SubType    string      `json:"bounceSubType"`
		Recipients []recipient `json:"bouncedRecipients"`
	} `json:"bounce"`
	Complaint struct {
		Timestamp  time.Time   `json:"timestamp"`
		Type       string      `json:"complaintFeedbackType"`
		SubType    string      `json:"complaintSubType"`
		Recipients []recipient `json:"complainedRecipients"`
	} `json:"complaint"`
	Open struct {
		Timestamp time.Time `json:"timestamp"`
		Bot       string    `json:"isBotEvent"`
	} `json:"open"`
	Click struct {
		Timestamp time.Time `json:"timestamp"`
		Link      string    `json:"link"`
		Bot       string    `json:"isBotEvent"`
	} `json:"click"`
	Delay struct {
		Timestamp  time.Time   `json:"timestamp"`
		Type       string      `json:"delayType"`
		Recipients []recipient `json:"delayedRecipients"`
	} `json:"deliveryDelay"`
	Reject struct {
		Reason string `json:"reason"`
	} `json:"reject"`
}

func parse(message string) ([]delivery.Event, error) {
	if !strings.HasPrefix(message, "{") {
		return nil, nil
	}

	var e event
	if err := json.Unmarshal([]byte(message), &e); err != nil {
		return nil, err
	}

	ids := e.Mail.Tags[messageTag]
	if len(ids) == 0 {
		return nil, nil
	}

	converted, recipients := e.convert()
	if converted.Type == "" {
		return nil, nil
	}

	converted.MessageID = ids[0]
	if len(recipients) == 0 {
		converted.Suppress = false
		return []delivery.Event{converted}, nil
	}

	events := make([]delivery.Event, len(recipients))
	for i, r := range recipients {
		events[i] = converted
		events[i].Recipient = r.address()
		if r.Diagnostic != "" && e.EventType == "Bounce" {
			events[i].Detail += ": " + r.Diagnostic
		}
	}

	return events, nil
}

func (e event) convert() (delivery.Event, []recipient) {
	switch e.EventType {
	case "Delivery":
		return e.delivered()
	case "Bounce":
		return e.bounced()
	case "Complaint":
		return e.complained()
	case "Open":
		return delivery.Event{
			Type:       delivery.Opened,
			OccurredAt: e.Open.Timestamp,
			Bot:        e.Open.Bot == "Likely",
		}, nil
	case "Click":
		return delivery.Event{
			Type:       delivery.Clicked,
			OccurredAt: e.Click.Timestamp,
			Detail:     withoutQuery(e.Click.Link),
			Bot:        e.Click.Bot == "Likely",
		}, nil
	case "DeliveryDelay":
		return delivery.Event{
			Type:       delivery.Delayed,
			OccurredAt: e.Delay.Timestamp,
			Detail:     e.Delay.Type,
		}, e.Delay.Recipients
	case "Reject":
		return delivery.Event{
			Type:       delivery.Failed,
			OccurredAt: e.Mail.Timestamp,
			Detail:     e.Reject.Reason,
		}, nil
	}

	return delivery.Event{}, nil
}

func (e event) delivered() (delivery.Event, []recipient) {
	recipients := make([]recipient, len(e.Delivery.Recipients))
	for i, address := range e.Delivery.Recipients {
		recipients[i] = recipient{Email: address}
	}

	return delivery.Event{
		Type:       delivery.Delivered,
		OccurredAt: e.Delivery.Timestamp,
		Detail:     e.Delivery.SMTPResponse,
	}, recipients
}

func (e event) bounced() (delivery.Event, []recipient) {
	if e.Bounce.SubType == "AutoReply" {
		return delivery.Event{}, nil
	}

	bounced := delivery.Event{
		Type:       delivery.Bounced,
		OccurredAt: e.Bounce.Timestamp,
		Detail:     e.Bounce.Type + " " + e.Bounce.SubType,
		Suppress:   e.Bounce.Type == "Permanent",
	}
	if slices.Contains(suppressedSubTypes, e.Bounce.SubType) {
		bounced.Type = delivery.Suppressed
		bounced.Suppress = false
	}

	return bounced, e.Bounce.Recipients
}

func (e event) complained() (delivery.Event, []recipient) {
	if e.Complaint.Type == "not-spam" {
		return delivery.Event{}, nil
	}

	complained := delivery.Event{
		Type:       delivery.Complained,
		OccurredAt: e.Complaint.Timestamp,
		Detail:     e.Complaint.Type,
		Suppress:   len(e.Complaint.Recipients) == 1,
	}
	if slices.Contains(suppressedSubTypes, e.Complaint.SubType) {
		complained.Type = delivery.Suppressed
		complained.Detail = e.Complaint.SubType
		complained.Suppress = false
	}

	return complained, e.Complaint.Recipients
}

func (r recipient) address() string {
	if parsed, err := mail.ParseAddress(r.Email); err == nil {
		return strings.ToLower(parsed.Address)
	}

	return strings.ToLower(r.Email)
}

func withoutQuery(link string) string {
	if i := strings.IndexAny(link, "?#"); i >= 0 {
		return link[:i]
	}

	return link
}

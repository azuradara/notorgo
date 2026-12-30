package messages

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/azuradara/notorgo/internal/consent"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/push"
	"github.com/azuradara/notorgo/internal/settings"
	"github.com/azuradara/notorgo/internal/templates"
	"github.com/azuradara/notorgo/internal/whatsapp"
)

const (
	Scheduled = "scheduled"
	Queued    = "queued"
	Cancelled = "cancelled"
	Paused    = "paused"

	transactional = "transactional"
	marketing     = "marketing"
)

var ErrNotFound = huma.Error404NotFound("message not found")

type Message struct {
	ID          string                 `json:"id" example:"019b1c1e-7d2a-7c1e-9b51-2f6f0c9d3a10"`
	Channel     string                 `json:"channel" example:"email"`
	Type        string                 `json:"type" doc:"Defaults to the template name" example:"order_shipped"`
	From        string                 `json:"from" example:"Acme <hello@example.com>"`
	To          []string               `json:"to" doc:"Email addresses, one phone number for WhatsApp or one contact ID for push" example:"[\"ada@example.com\"]"`
	Cc          []string               `json:"cc"`
	Bcc         []string               `json:"bcc"`
	ReplyTo     []string               `json:"reply_to"`
	Topic       *string                `json:"topic" doc:"Set for marketing messages"`
	BroadcastID *string                `json:"broadcast_id"`
	JourneyID   *string                `json:"journey_id"`
	Test        bool                   `json:"test" doc:"True for a test, which is left out of the stats"`
	Subject     string                 `json:"subject" example:"Order 1042 is on its way"`
	Metadata    map[string]string      `json:"metadata" example:"{\"order_id\":\"1042\"}"`
	Contact     *contacts.EventContact `json:"contact,omitempty" doc:"Returned when you list or get messages, and left out when the recipient is not a contact. For an email sent without 'contact_id', it is the contact with that address when there is exactly one"`
	Status      string                 `json:"status" enum:"scheduled,queued,sent,delivered,bounced,complained,failed,suppressed,cancelled" example:"queued"`
	Error       *string                `json:"error" doc:"Why the message was not sent"`
	CreatedAt   time.Time              `json:"created_at"`
	SendAt      *time.Time             `json:"send_at"`
	SentAt      *time.Time             `json:"sent_at"`
	DeliveredAt *time.Time             `json:"delivered_at"`
	OpenedAt    *time.Time             `json:"opened_at"`
	ClickedAt   *time.Time             `json:"clicked_at"`
}

type Detail struct {
	Message
	HTML        *string           `json:"html" doc:"Null once the body is deleted" example:"<p>Hi Ada, your order is on its way.</p>"`
	Text        *string           `json:"text" doc:"Null once the body is deleted" example:"Hi Ada, your order is on its way."`
	Push        *push.PushContent `json:"push,omitempty" doc:"The notification of a push message. Left out once the body is deleted"`
	Headers     map[string]string `json:"headers" doc:"Empty once the body is deleted"`
	Attachments []File            `json:"attachments" doc:"Empty once the body is deleted"`
	Events      []DeliveryEvent   `json:"events"`
}

type File struct {
	Filename    string `json:"filename" example:"invoice.pdf"`
	ContentType string `json:"content_type" example:"application/pdf"`
	ContentID   string `json:"content_id"`
	Size        int32  `json:"size" doc:"In bytes" example:"48210"`
}

type DeliveryEvent struct {
	Type       string    `json:"type" example:"delivered"`
	Recipient  string    `json:"recipient" doc:"Empty for opens and clicks, since the recipient is not known. The token of the device for push" example:"ada@example.com"`
	Detail     string    `json:"detail" doc:"The reason of a bounce, the address of the link that was clicked or the device"`
	Bot        bool      `json:"bot" doc:"True for an open or a click by a mail scanner, which is left out of the stats"`
	OccurredAt time.Time `json:"occurred_at"`
}

type Filter struct {
	Type      string `query:"type" json:"type,omitempty"`
	Status    string `query:"status" json:"status,omitempty" enum:"scheduled,queued,sent,delivered,bounced,complained,failed,suppressed,cancelled"`
	Channel   string `query:"channel" json:"channel,omitempty" enum:"email,whatsapp,push"`
	Recipient string `query:"recipient" json:"recipient,omitempty" doc:"A value in 'to', 'cc' or 'bcc'"`
	Contact   string `query:"contact" json:"contact,omitempty" maxLength:"255" doc:"Contact ID. Messages without a contact are found by its current email address"`
	Metadata  string `query:"metadata" json:"metadata,omitempty" pattern:"^[A-Za-z0-9_-]+:" doc:"One key and its value, e.g. order_id:1042"`
	Broadcast string `query:"broadcast" json:"broadcast,omitempty" pattern:"^[0-9a-f-]{36}$" doc:"Broadcast ID"`
	Journey   string `query:"journey" json:"journey,omitempty" pattern:"^[0-9a-f-]{36}$" doc:"Journey ID"`
	Source    string `query:"source" json:"source,omitempty" enum:"api,broadcast,journey,test" doc:"What created the message"`
	After     string `query:"after" json:"after,omitempty" pattern:"^[0-9a-f-]{36}$" doc:"The ID of the last message of the previous page"`
	Limit     int32  `query:"limit" json:"limit,omitempty" minimum:"1" maximum:"100" default:"50"`
}

type Service struct {
	pool      *pgxpool.Pool
	q         *db.Queries
	jobs      *river.Client[pgx.Tx]
	contacts  *contacts.Service
	templates *templates.Service
	consent   *consent.Service
	settings  *settings.Service
	whatsapp  *whatsapp.Service
	push      *push.Service
	channels  map[string]channel
}

func NewService(
	pool *pgxpool.Pool,
	jobs *river.Client[pgx.Tx],
	contactsSvc *contacts.Service,
	templatesSvc *templates.Service,
	consentSvc *consent.Service,
	settingsSvc *settings.Service,
	whatsappSvc *whatsapp.Service,
	pushSvc *push.Service,
) *Service {
	s := &Service{
		pool:      pool,
		q:         db.New(pool),
		jobs:      jobs,
		contacts:  contactsSvc,
		templates: templatesSvc,
		consent:   consentSvc,
		settings:  settingsSvc,
		whatsapp:  whatsappSvc,
		push:      pushSvc,
	}
	s.channels = s.newChannels()
	return s
}

func (s *Service) List(ctx context.Context, f Filter) (db.Page[Message], error) {
	if f.Limit == 0 {
		f.Limit = 50
	}

	params := db.ListMessagesParams{
		Type:        db.Optional(f.Type),
		Status:      db.Optional(f.Status),
		Channel:     db.Optional(f.Channel),
		Recipient:   db.Optional(strings.ToLower(f.Recipient)),
		BroadcastID: db.Optional(f.Broadcast),
		JourneyID:   db.Optional(f.Journey),
		Source:      db.Optional(f.Source),
		After:       db.Optional(f.After),
		Lim:         f.Limit + 1,
	}
	if f.Contact != "" {
		contact, err := s.contacts.Find(ctx, f.Contact)
		if err != nil {
			return db.Page[Message]{}, err
		}

		params.ContactID = &contact.ID
		params.ContactEmail = contact.Email
	}

	if key, value, ok := strings.Cut(f.Metadata, ":"); ok {
		metadata, err := jsonObject(map[string]string{key: value})
		if err != nil {
			return db.Page[Message]{}, err
		}

		params.Metadata = metadata
	}

	rows, err := s.q.ListMessages(ctx, params)
	if err != nil {
		return db.Page[Message]{}, err
	}

	found, err := s.findContacts(ctx, rows...)
	return db.NewPage(rows, err, f.Limit, found.message)
}

func (s *Service) Get(ctx context.Context, id string) (Detail, error) {
	m, err := s.q.Message(ctx, id)
	if err != nil {
		return Detail{}, db.NoRows(err, ErrNotFound)
	}

	events, err := s.q.MessageEvents(ctx, id)
	if err != nil {
		return Detail{}, err
	}

	found, err := s.findContacts(ctx, m)
	if err != nil {
		return Detail{}, err
	}

	message, err := found.message(m)
	if err != nil {
		return Detail{}, err
	}

	out := Detail{
		Message:     message,
		Headers:     map[string]string{},
		Attachments: []File{},
		Events:      make([]DeliveryEvent, len(events)),
	}
	for i, e := range events {
		out.Events[i] = DeliveryEvent{
			Type:       e.Type,
			Recipient:  e.Recipient,
			Detail:     e.Detail,
			Bot:        e.Bot,
			OccurredAt: e.OccurredAt,
		}
	}

	body, err := s.q.MessageBody(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}

	if err != nil {
		return Detail{}, err
	}

	if !body.Keep {
		return out, nil
	}

	if err := s.addBody(ctx, &out, body); err != nil {
		return Detail{}, err
	}

	return out, nil
}

func (s *Service) addBody(ctx context.Context, out *Detail, body db.MessageBody) error {
	files, err := s.q.ListAttachments(ctx, out.ID)
	if err != nil {
		return err
	}

	for _, f := range files {
		out.Attachments = append(out.Attachments, File(f))
	}

	if out.Channel == delivery.Push {
		if err := json.Unmarshal(body.Template, &out.Push); err != nil {
			return err
		}
	}

	out.HTML = &body.Html
	out.Text = &body.Text
	return json.Unmarshal(body.Headers, &out.Headers)
}

type messageContacts struct {
	byID    map[int64]*contacts.EventContact
	byEmail map[string]*contacts.EventContact
}

func (s *Service) findContacts(ctx context.Context, rows ...db.Message) (messageContacts, error) {
	ids := make([]int64, 0, len(rows))
	emails := make([]string, 0, len(rows))
	for _, m := range rows {
		if m.ContactID != nil {
			ids = append(ids, *m.ContactID)
		} else if email := onlyEmail(m); email != "" {
			emails = append(emails, email)
		}
	}

	matches, err := s.q.MessageContacts(ctx, db.MessageContactsParams{Ids: ids, Emails: emails})
	if err != nil {
		return messageContacts{}, err
	}

	found := messageContacts{
		byID:    make(map[int64]*contacts.EventContact, len(matches)),
		byEmail: make(map[string]*contacts.EventContact, len(matches)),
	}
	for _, c := range matches {
		contact := &contacts.EventContact{ID: c.ExternalID, Email: c.Email}
		found.byID[c.ID] = contact
		if c.Email == nil {
			continue
		}

		if _, shared := found.byEmail[*c.Email]; shared {
			contact = nil
		}

		found.byEmail[*c.Email] = contact
	}

	return found, nil
}

func (found messageContacts) message(m db.Message) (Message, error) {
	out, err := toMessage(m)
	if m.ContactID != nil {
		out.Contact = found.byID[*m.ContactID]
	} else {
		out.Contact = found.byEmail[onlyEmail(m)]
	}

	return out, err
}

func onlyEmail(m db.Message) string {
	if m.Channel == delivery.Email && len(m.Recipients) == 1 {
		return m.Addresses[0]
	}

	return ""
}

func toMessage(m db.Message) (Message, error) {
	out := Message{
		ID:          m.ID,
		Channel:     m.Channel,
		Type:        m.Type,
		From:        m.Sender,
		To:          m.Recipients,
		Cc:          m.Cc,
		Bcc:         m.Bcc,
		ReplyTo:     m.ReplyTo,
		Topic:       m.Topic,
		BroadcastID: m.BroadcastID,
		JourneyID:   m.JourneyID,
		Test:        m.TestStream != nil,
		Subject:     m.Subject,
		Status:      m.Status,
		Error:       m.Error,
		CreatedAt:   m.CreatedAt,
		SendAt:      m.SendAt,
		SentAt:      m.SentAt,
		DeliveredAt: m.DeliveredAt,
		OpenedAt:    m.OpenedAt,
		ClickedAt:   m.ClickedAt,
	}
	err := json.Unmarshal(m.Metadata, &out.Metadata)
	return out, err
}

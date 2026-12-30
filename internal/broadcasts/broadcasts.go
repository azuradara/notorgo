package broadcasts

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/azuradara/notorgo/internal/consent"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/push"
	"github.com/azuradara/notorgo/internal/segments"
	"github.com/azuradara/notorgo/internal/settings"
	"github.com/azuradara/notorgo/internal/templates"
	"github.com/azuradara/notorgo/internal/whatsapp"
)

const (
	draft     = "draft"
	scheduled = "scheduled"
	sending   = "sending"
	paused    = messages.Paused
	cancelled = messages.Cancelled
)

var ErrNotFound = huma.Error404NotFound("broadcast not found")

type Draft struct {
	Name     string             `json:"name" minLength:"1" maxLength:"100" doc:"Shown in the dashboard" example:"January newsletter"`
	Channel  string             `json:"channel,omitempty" enum:"email,whatsapp,push" default:"email"`
	Segment  string             `json:"segment" doc:"Name of a saved segment" example:"active_customers"`
	Topic    string             `json:"topic" minLength:"1" doc:"Only contacts who are subscribed to this topic get the broadcast" example:"newsletter"`
	Template string             `json:"template" doc:"The template can use 'unsubscribe_url', 'preferences_url' and 'contact', which has the attributes, 'id', 'email', 'phone' and 'locale'. A missing attribute is empty. On WhatsApp it is a marketing template, and 'unsubscribe_url' is only for email" example:"monthly_news"`
	Data     map[string]any     `json:"data,omitempty" doc:"More values for the template. They are the same for every contact. On WhatsApp there is one for each variable, and it can use Liquid with 'contact' and 'preferences_url'"`
	From     string             `json:"from,omitempty" doc:"Only for email. Defaults to the sender in the settings"`
	ReplyTo  messages.Addresses `json:"reply_to,omitempty"`
	UTM      settings.Tags      `json:"utm,omitzero"`
}

type Broadcast struct {
	ID         string         `json:"id" example:"019b1c1e-7d2a-7c1e-9b51-2f6f0c9d3a10"`
	Name       string         `json:"name" example:"January newsletter"`
	Channel    string         `json:"channel" enum:"email,whatsapp,push"`
	Segment    string         `json:"segment" example:"active_customers"`
	Topic      string         `json:"topic" example:"newsletter"`
	Template   string         `json:"template" example:"monthly_news"`
	Data       map[string]any `json:"data"`
	From       string         `json:"from" example:"Acme <news@example.com>"`
	ReplyTo    []string       `json:"reply_to"`
	UTM        settings.Tags  `json:"utm"`
	Status     string         `json:"status" enum:"draft,scheduled,sending,paused,sent,cancelled,failed"`
	Error      *string        `json:"error" doc:"Why the broadcast failed or waits"`
	Recipients *int32         `json:"recipients" doc:"Null until sending starts"`
	CreatedAt  time.Time      `json:"created_at"`
	SendAt     *time.Time     `json:"send_at"`
	StartedAt  *time.Time     `json:"started_at"`
	FinishedAt *time.Time     `json:"finished_at"`
}

type Report struct {
	Broadcast
	Stats messages.Counts `json:"stats"`
}

type Filter struct {
	Channel string `query:"channel" enum:"email,whatsapp,push" doc:"Only broadcasts on this channel"`
	Sort    string `query:"sort" enum:"name,contacts,sent,delivered,opened,clicked,failed,send_at" doc:"Newest first by default. \"delivered\" is the share of sent messages, \"opened\" and \"clicked\" are shares of delivered messages, and \"sent\" and \"failed\" are shares of the contacts"`
	Order   string `query:"order" enum:"asc,desc" default:"desc" doc:"Only with a sort"`
	After   string `query:"after" format:"uuid" doc:"The ID of the last broadcast of the previous page"`
	Limit   int32  `query:"limit" minimum:"1" maximum:"100" default:"50"`
}

type Service struct {
	pool      *pgxpool.Pool
	q         *db.Queries
	jobs      *river.Client[pgx.Tx]
	segments  *segments.Service
	templates *templates.Service
	consent   *consent.Service
	messages  *messages.Service
	settings  *settings.Service
	whatsapp  *whatsapp.Service
	push      *push.Service
	channels  map[string]channel
}

func NewService(
	pool *pgxpool.Pool,
	jobs *river.Client[pgx.Tx],
	segmentsSvc *segments.Service,
	templatesSvc *templates.Service,
	consentSvc *consent.Service,
	messagesSvc *messages.Service,
	settingsSvc *settings.Service,
	whatsappSvc *whatsapp.Service,
	pushSvc *push.Service,
) *Service {
	s := &Service{
		pool:      pool,
		q:         db.New(pool),
		jobs:      jobs,
		segments:  segmentsSvc,
		templates: templatesSvc,
		consent:   consentSvc,
		messages:  messagesSvc,
		settings:  settingsSvc,
		whatsapp:  whatsappSvc,
		push:      pushSvc,
	}
	s.channels = s.newChannels()
	return s
}

func (s *Service) Create(ctx context.Context, in Draft) (Broadcast, error) {
	data, utm, err := s.prepare(ctx, &in)
	if err != nil {
		return Broadcast{}, err
	}

	b, err := s.q.CreateBroadcast(ctx, db.CreateBroadcastParams{
		Name:     in.Name,
		Segment:  in.Segment,
		Topic:    in.Topic,
		Template: in.Template,
		Data:     data,
		Sender:   in.From,
		ReplyTo:  in.ReplyTo,
		Utm:      utm,
		Channel:  in.Channel,
	})
	if err != nil {
		return Broadcast{}, err
	}

	return toBroadcast(b)
}

func (s *Service) Update(ctx context.Context, id string, in Draft) (Broadcast, error) {
	data, utm, err := s.prepare(ctx, &in)
	if err != nil {
		return Broadcast{}, err
	}

	b, err := s.q.UpdateBroadcast(ctx, db.UpdateBroadcastParams{
		ID:       id,
		Name:     in.Name,
		Segment:  in.Segment,
		Topic:    in.Topic,
		Template: in.Template,
		Data:     data,
		Sender:   in.From,
		ReplyTo:  in.ReplyTo,
		Utm:      utm,
		Channel:  in.Channel,
	})
	if err != nil {
		return Broadcast{}, s.explainNoRows(ctx, id, err)
	}

	return toBroadcast(b)
}

func (s *Service) prepare(ctx context.Context, in *Draft) (data, utm json.RawMessage, err error) {
	in.Channel = cmp.Or(in.Channel, delivery.Email)
	in.ReplyTo = append(messages.Addresses{}, in.ReplyTo...)
	if in.Data == nil {
		in.Data = map[string]any{}
	}

	_, err = s.segments.Get(ctx, in.Segment)
	if errors.Is(err, segments.ErrNotFound) {
		return nil, nil, huma.Error422UnprocessableEntity("unknown segment " + in.Segment)
	}

	if err != nil {
		return nil, nil, err
	}

	if err := s.consent.CheckTopic(ctx, in.Topic); err != nil {
		return nil, nil, err
	}

	if err := s.channels[in.Channel].validate(ctx, in); err != nil {
		return nil, nil, err
	}

	if data, err = json.Marshal(in.Data); err != nil {
		return nil, nil, err
	}

	utm, err = json.Marshal(in.UTM)
	return data, utm, err
}

func (s *Service) Delete(ctx context.Context, id string) error {
	n, err := s.q.DeleteBroadcast(ctx, id)
	if err != nil {
		return err
	}

	if n == 0 {
		return s.explainNoRows(ctx, id, pgx.ErrNoRows)
	}

	return nil
}

func (s *Service) List(ctx context.Context, f Filter) (db.Page[Broadcast], error) {
	rows, err := s.q.ListBroadcasts(ctx, db.ListBroadcastsParams{
		Channel:   db.Optional(f.Channel),
		Sort:      f.Sort,
		Ascending: f.Order == "asc",
		After:     db.Optional(f.After),
		Lim:       f.Limit + 1,
	})
	return db.NewPage(rows, err, f.Limit, toBroadcast)
}

func (s *Service) Get(ctx context.Context, id string) (Report, error) {
	row, err := s.find(ctx, id)
	if err != nil {
		return Report{}, err
	}

	stats, err := s.q.BroadcastStats(ctx, id)
	if err != nil {
		return Report{}, err
	}

	b, err := toBroadcast(row)
	return Report{Broadcast: b, Stats: messages.Counts(stats)}, err
}

func (s *Service) find(ctx context.Context, id string) (db.Broadcast, error) {
	b, err := s.q.Broadcast(ctx, id)
	return b, db.NoRows(err, ErrNotFound)
}

func (s *Service) explainNoRows(ctx context.Context, id string, err error) error {
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	b, err := s.find(ctx, id)
	if err != nil {
		return err
	}

	return huma.Error409Conflict("the broadcast is " + b.Status)
}

func toBroadcast(b db.Broadcast) (Broadcast, error) {
	out := Broadcast{
		ID:         b.ID,
		Name:       b.Name,
		Channel:    b.Channel,
		Segment:    b.Segment,
		Topic:      b.Topic,
		Template:   b.Template,
		From:       b.Sender,
		ReplyTo:    b.ReplyTo,
		Status:     b.Status,
		Error:      b.Error,
		Recipients: b.Recipients,
		CreatedAt:  b.CreatedAt,
		SendAt:     b.SendAt,
		StartedAt:  b.StartedAt,
		FinishedAt: b.FinishedAt,
	}
	if err := json.Unmarshal(b.Data, &out.Data); err != nil {
		return out, err
	}

	err := json.Unmarshal(b.Utm, &out.UTM)
	return out, err
}

package whatsapp

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
)

const UnknownReply = "unknown_number_reply"

var (
	stopWords = []string{
		"stop", "stop promotions", "stopall", "unsubscribe",
		"arret", "arrêt", "désabonner", "se désabonner",
		"توقف", "إيقاف", "ايقاف", "إلغاء الاشتراك", "الغاء الاشتراك",
	}
	startWords = []string{
		"start", "unstop",
		"démarrer", "demarrer", "reprendre", "s'abonner", "se réabonner",
		"ابدأ", "ابدا", "استئناف",
	}
	replyTypes = []string{
		"text", "button", "form", "image", "video", "audio", "document", "sticker", "location", "contacts",
	}
)

type inboundMessage struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Phone     string `json:"from"`
	UserID    string `json:"from_user_id"`
	Timestamp string `json:"timestamp"`
	Context   struct {
		ID string `json:"id"`
	} `json:"context"`
	Text struct {
		Body string `json:"body"`
	} `json:"text"`
	Button struct {
		Text string `json:"text"`
	} `json:"button"`
	Interactive struct {
		Form *struct {
			Answers string `json:"response_json"`
		} `json:"nfm_reply"`
	} `json:"interactive"`
	Image    inboundMedia `json:"image"`
	Video    inboundMedia `json:"video"`
	Document inboundMedia `json:"document"`
}

type inboundMedia struct {
	Caption string `json:"caption"`
}

func (m inboundMessage) kind() string {
	if m.Interactive.Form != nil {
		return "form"
	}

	return m.Type
}

func (m inboundMessage) text() string {
	return cmp.Or(m.Button.Text, m.Text.Body, m.Image.Caption, m.Video.Caption, m.Document.Caption)
}

func (m inboundMessage) keyword() string {
	word := strings.ToLower(strings.Trim(m.text(), " \t\r\n.!"))
	return strings.ReplaceAll(word, "’", "'")
}

func (m inboundMessage) formAnswers() map[string]any {
	if m.Interactive.Form == nil {
		return nil
	}

	var answers map[string]any
	if err := json.Unmarshal([]byte(m.Interactive.Form.Answers), &answers); err != nil {
		slog.Warn("the answers of a whatsapp form were not read", "err", err)
	}

	delete(answers, "flow_token")
	return answers
}

func (h *Webhook) receive(ctx context.Context, phoneNumberID string, m inboundMessage) (*contacts.EventInput, error) {
	s := h.Service
	phone, err := s.phone(ctx, m.Phone, m.UserID)
	if err != nil || phone == "" {
		return nil, err
	}

	keyword := m.keyword()
	if slices.Contains(stopWords, keyword) {
		return nil, s.Stop(ctx, phone)
	}

	if slices.Contains(startWords, keyword) {
		return nil, s.Resume(ctx, phone)
	}

	if !slices.Contains(replyTypes, m.kind()) {
		return nil, nil
	}

	sentAt := parseTime(m.Timestamp)
	opened, err := s.q.OpenWhatsAppWindow(ctx, db.OpenWhatsAppWindowParams{
		Phone:         phone,
		OpenedAt:      sentAt,
		PhoneNumberID: phoneNumberID,
	})
	if err != nil || opened == 0 {
		return nil, err
	}

	answered, err := s.q.AnsweredWhatsApp(ctx, db.AnsweredWhatsAppParams{
		Phone:     phone,
		Answered:  db.Optional(m.Context.ID),
		RepliedAt: sentAt,
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	contact, err := s.q.WhatsAppContact(ctx, db.WhatsAppContactParams{ID: answered.ContactID, Phone: phone})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, h.replyToUnknown(ctx, phone)
	}

	if err != nil {
		return nil, err
	}

	return replyEvent(contact, m, answered, sentAt), nil
}

func replyEvent(contact string, m inboundMessage, answered db.AnsweredWhatsAppRow, sentAt time.Time) *contacts.EventInput {
	data := map[string]any{"type": m.kind(), "text": m.text()}
	for name, answer := range m.formAnswers() {
		data["answer_"+name] = answer
	}

	about := map[string]*string{
		"message_id":   &answered.ID,
		"message_type": &answered.Type,
		"journey":      answered.Journey,
		"step":         answered.JourneyStep,
		"broadcast":    answered.Broadcast,
	}
	for name, value := range about {
		if value != nil && *value != "" {
			data[name] = *value
		}
	}

	return &contacts.EventInput{
		ID:         new("whatsapp:" + m.ID),
		Contact:    contacts.Ref{ID: contact},
		Name:       "whatsapp_reply",
		Data:       data,
		OccurredAt: &sentAt,
	}
}

func (h *Webhook) replyToUnknown(ctx context.Context, phone string) error {
	text, err := h.Service.q.UnknownReply(ctx, db.UnknownReplyParams{Phone: phone, Type: UnknownReply})
	if err != nil {
		return db.NoRows(err, nil)
	}

	return h.Reply(ctx, phone, text)
}

func (s *Service) Write(ctx context.Context, phone, text string, data map[string]any, liquid bool) (delivery.Content, error) {
	number, err := s.windowNumber(ctx, phone)
	if err != nil {
		return delivery.Content{}, err
	}

	if liquid {
		if err := s.templates.FillTexts(ctx, data, true, &text); err != nil {
			return delivery.Content{}, unprocessable(err)
		}
	}

	text = strings.TrimSpace(text)
	if text == "" {
		return delivery.Content{}, huma.Error422UnprocessableEntity("the text is empty")
	}

	if utf8.RuneCountInString(text) > 4096 {
		return delivery.Content{}, huma.Error422UnprocessableEntity("the text is longer than 4096 characters")
	}

	return delivery.Content{From: number.Phone, Subject: text, Text: text}, nil
}

func (s *Service) windowNumber(ctx context.Context, phone string) (db.WhatsappNumber, error) {
	number, err := s.q.WhatsAppWindow(ctx, phone)
	return number, db.NoRows(err, huma.Error422UnprocessableEntity("the contact sent no WhatsApp message in the last 24 hours"))
}

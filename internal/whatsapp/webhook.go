package whatsapp

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
)

var (
	messageID       = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)
	eventTypes      = map[string]string{"delivered": delivery.Delivered, "read": delivery.Opened, "failed": delivery.Failed}
	templateChanges = []string{"message_template_status_update", "template_category_update"}
)

type notification struct {
	Entry []struct {
		ID      string `json:"id"`
		Changes []struct {
			Field string `json:"field"`
			Value change `json:"value"`
		} `json:"changes"`
	} `json:"entry"`
}

type change struct {
	Statuses []messageStatus `json:"statuses"`
	Metadata struct {
		PhoneNumberID string `json:"phone_number_id"`
	} `json:"metadata"`
	Messages    []inboundMessage `json:"messages"`
	Preferences []userPreference `json:"user_preferences"`
}

type messageStatus struct {
	Status    string       `json:"status"`
	Timestamp string       `json:"timestamp"`
	Phone     string       `json:"recipient_id"`
	UserID    string       `json:"recipient_user_id"`
	MessageID string       `json:"biz_opaque_callback_data"`
	Errors    []graphError `json:"errors"`
}

type userPreference struct {
	Phone    string `json:"wa_id"`
	UserID   string `json:"user_id"`
	Category string `json:"category"`
	Value    string `json:"value"`
}

type Webhook struct {
	Service *Service
	Queue   func(ctx context.Context, events []delivery.Event) error
	Track   func(ctx context.Context, events ...contacts.EventInput) error
	Reply   func(ctx context.Context, phone, text string) error
}

func (h *Webhook) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		h.verify(w, r)
		return
	}

	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<20))
	if err != nil {
		http.Error(w, "invalid notification", http.StatusBadRequest)
		return
	}

	ok, err := h.Service.signed(r.Context(), b, r.Header.Get("X-Hub-Signature-256"))
	if err != nil {
		slog.Error("whatsapp signature check failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if !ok {
		http.Error(w, "invalid signature", http.StatusForbidden)
		return
	}

	var n notification
	if err := json.Unmarshal(b, &n); err != nil {
		http.Error(w, "invalid notification", http.StatusBadRequest)
		return
	}

	if err := h.handle(r.Context(), n); err != nil {
		slog.Error("whatsapp notification failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}

func (h *Webhook) verify(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	token := h.Service.setup.VerifyToken
	if subtle.ConstantTimeCompare([]byte(query.Get("hub.verify_token")), []byte(token)) != 1 {
		http.Error(w, "invalid verify token", http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	_, _ = io.WriteString(w, query.Get("hub.challenge"))
}

func (s *Service) signed(ctx context.Context, body []byte, signature string) (bool, error) {
	got, err := hex.DecodeString(strings.TrimPrefix(signature, "sha256="))
	if err != nil {
		return false, nil
	}

	numbers, err := s.q.WhatsAppNumbers(ctx)
	if err != nil {
		return false, err
	}

	for _, number := range numbers {
		secret, err := s.box.Open(number.AppSecret)
		if err != nil {
			return false, err
		}

		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write(body)
		if hmac.Equal(got, mac.Sum(nil)) {
			return true, nil
		}
	}

	return false, nil
}

func (h *Webhook) handle(ctx context.Context, n notification) error {
	var events []delivery.Event
	var replies []contacts.EventInput
	for _, entry := range n.Entry {
		for _, c := range entry.Changes {
			if slices.Contains(templateChanges, c.Field) {
				h.Service.refreshTemplates(ctx, entry.ID)
				continue
			}

			changeEvents, err := h.Service.applyStatuses(ctx, c.Value.Statuses)
			if err != nil {
				return err
			}

			if err := h.Service.applyPreferences(ctx, c.Value.Preferences); err != nil {
				return err
			}

			changeReplies, err := h.receiveAll(ctx, c.Value)
			if err != nil {
				return err
			}

			events = append(events, changeEvents...)
			replies = append(replies, changeReplies...)
		}
	}

	if len(replies) > 0 {
		if err := h.Track(ctx, replies...); err != nil {
			return err
		}
	}

	if len(events) > 0 {
		return h.Queue(ctx, events)
	}

	return nil
}

func (s *Service) refreshTemplates(ctx context.Context, account string) {
	numbers, err := s.q.WhatsAppNumbers(ctx)
	i := slices.IndexFunc(numbers, func(n db.WhatsappNumber) bool { return n.AccountID == account })
	if i >= 0 {
		err = s.syncTemplates(ctx, numbers[i])
	}

	if err != nil {
		slog.Warn("whatsapp templates were not read", "err", err)
	}
}

func (s *Service) applyStatuses(ctx context.Context, statuses []messageStatus) ([]delivery.Event, error) {
	var events []delivery.Event
	for _, status := range statuses {
		if status.Phone != "" && status.UserID != "" {
			err := s.q.SaveWhatsAppUser(ctx, db.SaveWhatsAppUserParams{UserID: status.UserID, Phone: "+" + status.Phone})
			if err != nil {
				return nil, err
			}
		}

		event := delivery.Event{
			MessageID:  status.MessageID,
			Type:       eventTypes[status.Status],
			OccurredAt: parseTime(status.Timestamp),
		}
		if len(status.Errors) > 0 {
			failure := status.Errors[0]
			event.Detail = failure.Error()
			if failure.Code == codeOptedOut {
				if err := s.changeOptOut(ctx, status.Phone, status.UserID, s.Stop); err != nil {
					return nil, err
				}
			}
		}

		if messageID.MatchString(status.MessageID) && event.Type != "" {
			events = append(events, event)
		}
	}

	return events, nil
}

func (s *Service) applyPreferences(ctx context.Context, preferences []userPreference) error {
	for _, p := range preferences {
		if p.Category != "marketing_messages" {
			continue
		}

		var err error
		switch p.Value {
		case "stop":
			err = s.changeOptOut(ctx, p.Phone, p.UserID, s.Stop)
		case "resume":
			err = s.changeOptOut(ctx, p.Phone, p.UserID, s.Resume)
		}

		if err != nil {
			return err
		}
	}

	return nil
}

func (s *Service) changeOptOut(ctx context.Context, phone, user string, apply func(context.Context, string) error) error {
	phone, err := s.phone(ctx, phone, user)
	if err != nil || phone == "" {
		return err
	}

	return apply(ctx, phone)
}

func (s *Service) phone(ctx context.Context, phone, user string) (string, error) {
	if phone != "" {
		return "+" + phone, nil
	}

	phone, err := s.q.WhatsAppUserPhone(ctx, user)
	if errors.Is(err, pgx.ErrNoRows) {
		slog.Warn("a whatsapp notification came from an unknown user", "user", user)
		return "", nil
	}

	return phone, err
}

func (h *Webhook) receiveAll(ctx context.Context, c change) ([]contacts.EventInput, error) {
	var replies []contacts.EventInput
	for _, m := range c.Messages {
		reply, err := h.receive(ctx, c.Metadata.PhoneNumberID, m)
		if err != nil {
			return nil, err
		}

		if reply != nil {
			replies = append(replies, *reply)
		}
	}

	return replies, nil
}

func parseTime(timestamp string) time.Time {
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return time.Now()
	}

	return time.Unix(seconds, 0)
}

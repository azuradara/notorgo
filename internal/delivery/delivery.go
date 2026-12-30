package delivery

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"time"
	"unicode"

	"github.com/danielgtaylor/huma/v2"
)

const (
	Email    = "email"
	WhatsApp = "whatsapp"
	Push     = "push"

	Sent       = "sent"
	Delivered  = "delivered"
	Delayed    = "delayed"
	Opened     = "opened"
	Clicked    = "clicked"
	Bounced    = "bounced"
	Complained = "complained"
	Failed     = "failed"
	Suppressed = "suppressed"

	Unsubscribed = "unsubscribed"
)

type Attachment struct {
	Filename    string `json:"filename" maxLength:"255"`
	Content     []byte `json:"content" doc:"The file in Base64"`
	ContentType string `json:"content_type,omitempty" doc:"It is found from the extension of 'filename' when it is empty"`
	ContentID   string `json:"content_id,omitempty" maxLength:"78" doc:"Set it to show the file inside the HTML with an img that has src=cid:<content_id>"`
}

type Link struct{ Code, URL string }

type Content struct {
	From        string
	Subject     string
	HTML        string
	Text        string
	Headers     map[string]string
	Attachments []Attachment
	Payload     json.RawMessage
	Links       []Link
}

type Message struct {
	ID        string
	ContactID *int64
	To        []string
	Cc        []string
	Bcc       []string
	ReplyTo   []string
	Bulk      bool
	Marketing bool
	Content
}

type Event struct {
	MessageID  string    `json:"message_id"`
	Type       string    `json:"type"`
	Recipient  string    `json:"recipient,omitempty"`
	Detail     string    `json:"detail,omitempty"`
	Suppress   bool      `json:"suppress,omitempty"`
	Bot        bool      `json:"bot,omitempty"`
	OccurredAt time.Time `json:"occurred_at"`
}

type Receipt struct {
	ProviderID string
	MailerID   *int64
	Events     []Event
}

type Sender interface {
	Send(ctx context.Context, m Message) (Receipt, error)
	Limits(ctx context.Context) (Limits, error)
}

type Quota struct {
	Daily   int64
	Sent    int64
	Account bool
}

type Limits struct {
	PerSecond int64
	Quotas    []Quota
}

func (l Limits) Left(share int64) int64 {
	left := int64(math.MaxInt64)
	for _, q := range l.Quotas {
		left = min(left, q.Daily*share/100-q.Sent)
	}

	return left
}

type RejectedError struct {
	Err error
}

func (e RejectedError) Error() string { return e.Err.Error() }

func (e RejectedError) Unwrap() error { return e.Err }

type ThrottledError struct {
	Err  error
	Wait time.Duration
}

func (e ThrottledError) Error() string { return e.Err.Error() }

func (e ThrottledError) Unwrap() error { return e.Err }

func AsRejected(err error) error {
	if _, ok := errors.AsType[ThrottledError](err); ok {
		return err
	}

	if refused, ok := errors.AsType[huma.StatusError](err); ok {
		return RejectedError{refused}
	}

	return err
}

func OneLine(s string) string {
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }), " ")
}

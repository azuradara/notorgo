package messages

import (
	"cmp"
	"encoding/json"
	"mime"
	"net/mail"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/push"
	"github.com/azuradara/notorgo/internal/settings"
)

const (
	MaxBytes      = 10 << 20
	maxRecipients = 50
	maxHeaders    = 15
	maxMetadata   = 50
	maxDelay      = 30 * 24 * time.Hour
)

var (
	headerName  = regexp.MustCompile(`^[A-Za-z0-9_-]{1,126}$`)
	headerValue = regexp.MustCompile(`^[ -~]{1,869}$`)
	metadataKey = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)
	contentID   = regexp.MustCompile(`^[!-;=?-~]{1,78}$`)

	reservedHeaders = []string{
		"from", "sender", "to", "cc", "bcc", "reply-to", "subject", "date",
		"message-id", "mime-version", "return-path", "received", "dkim-signature",
	}
)

type Journey struct {
	ID    string
	RunID string
	Step  string
	Name  string
	Data  map[string]any
}

type Input struct {
	Channel     string                `json:"channel,omitempty" enum:"email,whatsapp,push" doc:"Defaults to 'email'. A WhatsApp message needs one phone number and either an approved template from your WhatsApp Business account or 'text'. A push notification needs 'contact_id' and either a push template or 'push', and is sent to every device of the contact"`
	Key         string                `json:"-"`
	Journey     *Journey              `json:"-"`
	Type        string                `json:"type,omitempty" maxLength:"100" doc:"Groups messages in the log and the stats, e.g. invoice_paid. Defaults to the template name"`
	ContactID   string                `json:"contact_id,omitempty" doc:"The email address or the phone number and the locale of the contact are used when 'to' and 'locale' are empty" example:"usr_1042"`
	To          Addresses             `json:"to,omitempty" example:"\"Ada <ada@example.com>\""`
	Cc          Addresses             `json:"cc,omitempty"`
	Bcc         Addresses             `json:"bcc,omitempty"`
	From        string                `json:"from,omitempty" doc:"Defaults to the sender in the settings"`
	ReplyTo     Addresses             `json:"reply_to,omitempty"`
	Template    string                `json:"template,omitempty" doc:"Name of a saved template. Leave it empty to send 'subject', 'html' and 'text' as they are" example:"order_shipped"`
	Locale      string                `json:"locale,omitempty" doc:"Language of the template, e.g. fr or fr-MA. Defaults to the locale of the contact"`
	Data        map[string]any        `json:"data,omitempty" doc:"Values for the template. Every variable of the template is required, and an empty one is sent as null" example:"{\"name\":\"Ada\",\"order_id\":\"1042\"}"`
	Subject     string                `json:"subject,omitempty" maxLength:"998"`
	HTML        string                `json:"html,omitempty" doc:"The text version is made from it when 'text' is empty"`
	Text        string                `json:"text,omitempty" doc:"With the channel 'whatsapp', the text is sent without a template. The recipient must have sent you a WhatsApp message in the last 24 hours"`
	Push        *push.PushContent     `json:"push,omitempty" doc:"With the channel 'push', the notification is sent as it is without a template. Liquid is not filled in"`
	Headers     map[string]string     `json:"headers,omitempty" doc:"Custom email headers, up to 15"`
	Attachments []delivery.Attachment `json:"attachments,omitempty"`
	Topic       string                `json:"topic,omitempty" doc:"Required for marketing. The message is only sent when the contact is subscribed to this topic. 'contact_id' and 'template' are then required, and the template can use 'unsubscribe_url'"`
	UTM         settings.Tags         `json:"utm,omitzero" doc:"The UTM tags of the links in a message with a topic"`
	Metadata    map[string]string     `json:"metadata,omitempty" doc:"Your own values, e.g. an order ID. Messages can be filtered by them, and they are not sent to the recipient" example:"{\"order_id\":\"1042\"}"`
	SendAt      *time.Time            `json:"send_at,omitempty" doc:"Up to 30 days ahead. The message can be cancelled until then"`
	KeepBody    *bool                 `json:"keep_body,omitempty" doc:"Set to false for a body with secrets, e.g. a sign-in link. It is deleted once the message is sent, but the links of a WhatsApp message are kept, because they are opened through this server. Defaults to true"`
}

type Addresses []string

func (a *Addresses) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '"' {
		*a = Addresses{""}
		return json.Unmarshal(b, &(*a)[0])
	}

	return json.Unmarshal(b, (*[]string)(a))
}

func (Addresses) Schema(huma.Registry) *huma.Schema {
	one := &huma.Schema{Type: huma.TypeString}
	return &huma.Schema{
		Description: "One email address or a list, as ada@example.com or Ada <ada@example.com>. For WhatsApp, one phone number in E.164 format. Not used for push",
		OneOf:       []*huma.Schema{one, {Type: huma.TypeArray, Items: one}},
	}
}

func (in *Input) checkLimits() error {
	switch {
	case in.Push != nil && in.Channel != delivery.Push:
		return invalid("push is only for the channel push")
	case in.SendAt != nil && time.Until(*in.SendAt) > maxDelay:
		return invalid("send_at is more than 30 days ahead")
	case len(in.Metadata) > maxMetadata:
		return invalid("more than 50 metadata keys")
	}

	for key, value := range in.Metadata {
		if !metadataKey.MatchString(key) || len(value) > 500 {
			return invalid("invalid metadata " + key)
		}
	}

	return nil
}

func (in *Input) parseRecipients() ([]string, error) {
	if in.From != "" {
		if _, err := mail.ParseAddress(in.From); err != nil {
			return nil, invalid("from is not a valid email address")
		}
	}

	to, err := parseAddresses("to", in.To)
	if err != nil {
		return nil, err
	}

	cc, err := parseAddresses("cc", in.Cc)
	if err != nil {
		return nil, err
	}

	bcc, err := parseAddresses("bcc", in.Bcc)
	if err != nil {
		return nil, err
	}

	if _, err := parseAddresses("reply_to", in.ReplyTo); err != nil {
		return nil, err
	}

	addresses := slices.Concat(to, cc, bcc)
	switch {
	case in.Topic != "" && (in.Template == "" || in.ContactID == ""):
		return nil, invalid("topic needs contact_id and template")
	case len(in.To) == 0:
		return nil, invalid("no email address to send to")
	case len(addresses) > maxRecipients:
		return nil, invalid("more than 50 recipients in to, cc and bcc")
	case len(in.ReplyTo) > maxRecipients:
		return nil, invalid("more than 50 addresses in reply_to")
	}

	return addresses, nil
}

func parseAddresses(field string, list Addresses) ([]string, error) {
	parsed := make([]string, len(list))
	for i, value := range list {
		a, err := mail.ParseAddress(value)
		if err != nil {
			return nil, huma.Error422UnprocessableEntity("validation failed", &huma.ErrorDetail{
				Message:  field + " has an invalid email address",
				Location: "body." + field,
				Value:    value,
			})
		}

		parsed[i] = strings.ToLower(a.Address)
	}

	return parsed, nil
}

func (in *Input) checkHeaders() error {
	if len(in.Headers) > maxHeaders {
		return invalid("more than 15 headers")
	}

	for name, value := range in.Headers {
		if in.reservesHeader(name) {
			return invalid("the header " + name + " is reserved")
		}

		if !headerName.MatchString(name) || !headerValue.MatchString(value) {
			return invalid("invalid header " + name)
		}
	}

	return nil
}

func (in *Input) reservesHeader(name string) bool {
	lower := strings.ToLower(name)
	if in.Topic != "" && strings.HasPrefix(lower, "list-unsubscribe") {
		return true
	}

	return slices.Contains(reservedHeaders, lower) ||
		strings.HasPrefix(lower, "content-") ||
		strings.HasPrefix(lower, "x-ses-")
}

func normalizeAttachment(a *delivery.Attachment) error {
	if a.Filename == "" || len(a.Filename) > 255 || strings.ContainsAny(a.Filename, "/\\\r\n\x00") {
		return invalid("invalid attachment filename")
	}

	if len(a.Content) == 0 {
		return invalid("the attachment " + a.Filename + " is empty")
	}

	if a.ContentID != "" && !contentID.MatchString(a.ContentID) {
		return invalid("the attachment " + a.Filename + " has an invalid content_id")
	}

	a.ContentType = cmp.Or(a.ContentType, mime.TypeByExtension(path.Ext(a.Filename)), "application/octet-stream")
	if _, _, err := mime.ParseMediaType(a.ContentType); err != nil || len(a.ContentType) > 78 {
		return invalid("the attachment " + a.Filename + " has an invalid content_type")
	}

	return nil
}

func invalid(message string) error { return huma.Error422UnprocessableEntity(message) }

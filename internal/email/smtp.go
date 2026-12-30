package email

import (
	"bytes"
	"context"
	"errors"

	"github.com/wneessen/go-mail"

	"github.com/azuradara/notorgo/internal/delivery"
)

const (
	TLS  = "tls"
	None = "none"
)

type SMTPConfig struct {
	Host       string `json:"host" minLength:"1" maxLength:"255"`
	Port       int    `json:"port" minimum:"1" maximum:"65535"`
	Username   string `json:"username,omitempty" maxLength:"255"`
	Encryption string `json:"encryption" enum:"starttls,tls,none"`
}

func (c SMTPConfig) Account() Account { return Account{Server: c.Host, User: c.Username} }

type smtp struct {
	client *mail.Client
}

func (c SMTPConfig) Connect(_ context.Context, password string) (Provider, error) {
	opts := []mail.Option{mail.WithTLSPolicy(mail.TLSMandatory)}
	switch c.Encryption {
	case TLS:
		opts = append(opts, mail.WithSSL())
	case None:
		opts = append(opts, mail.WithTLSPolicy(mail.NoTLS))
	}

	if c.Username != "" {
		auth := mail.SMTPAuthAutoDiscover
		if c.Encryption == None {
			auth = mail.SMTPAuthPlainNoEnc
		}

		opts = append(opts, mail.WithSMTPAuth(auth), mail.WithUsername(c.Username), mail.WithPassword(password))
	}

	client, err := mail.NewClient(c.Host, append(opts, mail.WithPort(c.Port))...)
	return &smtp{client}, err
}

func (*smtp) Limits(context.Context) (delivery.Limits, error) { return delivery.Limits{}, nil }

func (s *smtp) Check(ctx context.Context) error {
	if err := s.client.DialWithContext(ctx); err != nil {
		return err
	}

	return s.client.Close()
}

func (s *smtp) Send(ctx context.Context, m delivery.Message) (string, error) {
	msg, err := newMail(m)
	if err != nil {
		return "", delivery.RejectedError{Err: err}
	}

	err = s.client.DialAndSendWithContext(ctx, msg)
	if failed, ok := errors.AsType[*mail.SendError](err); ok && failed.ErrorCode() >= 500 {
		return "", delivery.RejectedError{Err: err}
	}

	return msg.GetMessageID(), err
}

func newMail(m delivery.Message) (*mail.Msg, error) {
	msg := mail.NewMsg()
	if err := errors.Join(msg.From(m.From), msg.To(m.To...), msg.Cc(m.Cc...), msg.Bcc(m.Bcc...)); err != nil {
		return nil, err
	}

	if len(m.ReplyTo) > 0 {
		if err := msg.SetAddrHeader(mail.HeaderReplyTo, m.ReplyTo...); err != nil {
			return nil, err
		}
	}

	for name, value := range m.Headers {
		msg.SetGenHeader(mail.Header(name), value)
	}

	for _, a := range m.Attachments {
		if err := attach(msg, a); err != nil {
			return nil, err
		}
	}

	msg.Subject(m.Subject)
	msg.SetMessageID()
	switch {
	case m.Text == "":
		msg.SetBodyString(mail.TypeTextHTML, m.HTML)
	case m.HTML == "":
		msg.SetBodyString(mail.TypeTextPlain, m.Text)
	default:
		msg.SetBodyString(mail.TypeTextPlain, m.Text)
		msg.AddAlternativeString(mail.TypeTextHTML, m.HTML)
	}

	return msg, nil
}

func attach(msg *mail.Msg, a delivery.Attachment) error {
	content := bytes.NewReader(a.Content)
	contentType := mail.WithFileContentType(mail.ContentType(a.ContentType))
	if a.ContentID == "" {
		return msg.AttachReader(a.Filename, content, contentType)
	}

	return msg.EmbedReader(a.Filename, content, contentType, mail.WithFileContentID("<"+a.ContentID+">"))
}

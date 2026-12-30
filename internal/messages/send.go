package messages

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"maps"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/whatsapp"
)

func (s *Service) Send(ctx context.Context, in Input) (Message, error) {
	raw, err := json.Marshal(in)
	if err != nil {
		return Message{}, err
	}

	hash := sha256.Sum256(raw)
	request := hash[:]
	if in.Key != "" {
		earlier, err := s.replay(ctx, in.Key, request)
		if !errors.Is(err, pgx.ErrNoRows) {
			return earlier, err
		}
	}

	prepared, err := s.Prepare(ctx, in)
	if err != nil {
		return Message{}, err
	}

	prepared.message.Request = request
	m, err := s.create(ctx, prepared)
	if in.Key != "" && errors.Is(err, pgx.ErrNoRows) {
		return s.replay(ctx, in.Key, request)
	}

	if err != nil {
		return Message{}, err
	}

	return toMessage(m)
}

func (s *Service) ReplyUnknown(ctx context.Context, phone, text string) error {
	today := time.Now().UTC().Format(time.DateOnly)
	_, err := s.Send(ctx, Input{
		Channel: delivery.WhatsApp,
		Type:    whatsapp.UnknownReply,
		To:      Addresses{phone},
		Text:    text,
		Key:     whatsapp.UnknownReply + ":" + phone + ":" + today,
	})
	return err
}

func (s *Service) Cancel(ctx context.Context, id string) (Message, error) {
	var m db.Message
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		var err error
		if m, err = q.Cancel(ctx, id); err != nil {
			return err
		}

		return q.DropMessageBody(ctx, id)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		if _, err := s.q.Message(ctx, id); err != nil {
			return Message{}, db.NoRows(err, ErrNotFound)
		}

		return Message{}, huma.Error409Conflict("the message is not scheduled")
	}

	if err != nil {
		return Message{}, err
	}

	countStatus(m.Channel, m.Type, Cancelled)
	return toMessage(m)
}

func (s *Service) replay(ctx context.Context, key string, request []byte) (Message, error) {
	m, err := s.q.MessageByKey(ctx, &key)
	if err != nil {
		return Message{}, err
	}

	if !bytes.Equal(m.Request, request) {
		return Message{}, huma.Error409Conflict("the idempotency key was used with a different request")
	}

	return toMessage(m)
}

func (s *Service) create(ctx context.Context, prepared *Prepared) (db.Message, error) {
	var m db.Message
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		m, err = prepared.Create(ctx, tx, s.jobs)
		return err
	})
	return m, err
}

type Prepared struct {
	message  db.CreateMessageParams
	content  delivery.Content
	keepBody bool
	job      *river.InsertOpts
}

func (s *Service) Prepare(ctx context.Context, in Input) (*Prepared, error) {
	in.Channel = cmp.Or(in.Channel, delivery.Email)
	channel := s.channels[in.Channel]
	if err := channel.validate(in); err != nil {
		return nil, err
	}

	if err := in.checkLimits(); err != nil {
		return nil, err
	}

	contact, data, err := s.contactData(ctx, in)
	if err != nil {
		return nil, err
	}

	in.Locale = cmp.Or(in.Locale, contacts.Locale(contact))
	if len(in.To) == 0 {
		in.To = channel.recipient(contact)
	}

	addresses, err := channel.addresses(in)
	if err != nil {
		return nil, err
	}

	content, err := channel.compose(ctx, in, contact, data)
	if err != nil {
		return nil, err
	}

	return newPrepared(in, contact, addresses, content)
}

func (s *Service) contactData(ctx context.Context, in Input) (db.Contact, map[string]any, error) {
	data := map[string]any{}
	if in.ContactID == "" {
		return db.Contact{}, data, nil
	}

	contact, err := s.contacts.Find(ctx, in.ContactID)
	if err != nil {
		return db.Contact{}, nil, err
	}

	if in.Topic != "" {
		if err := s.consent.CheckTopic(ctx, in.Topic); err != nil {
			return db.Contact{}, nil, err
		}
	}

	data["preferences_url"] = s.consent.Preferences(contact)
	if in.Journey != nil {
		maps.Copy(data, in.Journey.Data)
	}

	return contact, data, nil
}

func newPrepared(in Input, contact db.Contact, addresses []string, content delivery.Content) (*Prepared, error) {
	metadata, err := jsonObject(in.Metadata)
	if err != nil {
		return nil, err
	}

	prepared := &Prepared{
		message: db.CreateMessageParams{
			Key:        db.Optional(in.Key),
			Request:    []byte{},
			Channel:    in.Channel,
			Type:       cmp.Or(in.Type, in.Template),
			Sender:     content.From,
			Recipients: stringList(in.To),
			Cc:         stringList(in.Cc),
			Bcc:        stringList(in.Bcc),
			Addresses:  addresses,
			ReplyTo:    stringList(in.ReplyTo),
			Subject:    delivery.OneLine(content.Subject),
			Metadata:   metadata,
			Status:     Queued,
			SendAt:     in.SendAt,
			Topic:      db.Optional(in.Topic),
		},
		content:  content,
		keepBody: in.KeepBody == nil || *in.KeepBody,
		job:      &river.InsertOpts{},
	}
	if in.SendAt != nil && in.SendAt.After(time.Now()) {
		prepared.message.Status = Scheduled
		prepared.job.ScheduledAt = *in.SendAt
	}

	if in.ContactID == "" {
		return prepared, nil
	}

	prepared.message.ContactID = &contact.ID
	if in.Journey != nil {
		prepared.message.JourneyID = &in.Journey.ID
		prepared.message.JourneyRunID = &in.Journey.RunID
		prepared.message.JourneyStep = &in.Journey.Step
		prepared.job.Priority = 2
	}

	return prepared, nil
}

func (p *Prepared) Address() string { return p.message.Addresses[0] }

func (p *Prepared) Create(ctx context.Context, tx pgx.Tx, jobs *river.Client[pgx.Tx]) (db.Message, error) {
	q := db.New(tx)
	m, err := q.CreateMessage(ctx, p.message)
	if err != nil {
		return m, err
	}

	if err := saveContent(ctx, q, m.ID, p.content, p.keepBody); err != nil {
		return m, err
	}

	_, err = jobs.InsertTx(ctx, tx, Job{MessageID: m.ID}, p.job)
	return m, err
}

func saveContent(ctx context.Context, q *db.Queries, messageID string, c delivery.Content, keep bool) error {
	headers, err := jsonObject(c.Headers)
	if err != nil {
		return err
	}

	err = q.CreateMessageBody(ctx, db.CreateMessageBodyParams{
		MessageID: messageID,
		Html:      c.HTML,
		Text:      c.Text,
		Headers:   headers,
		Keep:      keep,
		Template:  c.Payload,
	})
	if err != nil {
		return err
	}

	for i, a := range c.Attachments {
		err := q.CreateAttachment(ctx, db.CreateAttachmentParams{
			MessageID:   messageID,
			Position:    int32(i),
			Filename:    a.Filename,
			ContentType: a.ContentType,
			ContentID:   a.ContentID,
			Content:     a.Content,
		})
		if err != nil {
			return err
		}
	}

	for _, l := range c.Links {
		err := q.CreateLink(ctx, db.CreateLinkParams{Code: l.Code, MessageID: &messageID, Url: l.URL})
		if err != nil {
			return err
		}
	}

	return nil
}

func jsonObject(m map[string]string) (json.RawMessage, error) {
	if m == nil {
		m = map[string]string{}
	}

	return json.Marshal(m)
}

func stringList(a Addresses) []string { return append([]string{}, a...) }

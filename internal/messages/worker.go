package messages

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/k3a/html2text"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/riverqueue/river"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
)

const (
	Queue          = "messages"
	BroadcastQueue = "broadcasts"
)

var (
	statusTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "notorgo_messages_total",
		Help: "Messages by channel, type and status.",
	}, []string{"channel", "type", "status"})
	sendSeconds = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "notorgo_message_send_seconds",
		Help:    "Time from the request to the provider, without broadcasts.",
		Buckets: prometheus.ExponentialBuckets(0.05, 3, 12),
	})
)

func countStatus(channel, messageType, status string) {
	statusTotal.WithLabelValues(channel, messageType, status).Inc()
}

type Job struct {
	MessageID string `json:"message_id"`
}

func (Job) Kind() string { return "send_message" }

func (Job) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: Queue, MaxAttempts: 14}
}

type Composer interface {
	Compose(ctx context.Context, m db.Message) (delivery.Content, error)
}

type Worker struct {
	river.WorkerDefaults[Job]
	pool     *pgxpool.Pool
	q        *db.Queries
	senders  map[string]delivery.Sender
	composer Composer
}

func NewWorker(pool *pgxpool.Pool, senders map[string]delivery.Sender, composer Composer) *Worker {
	return &Worker{pool: pool, q: db.New(pool), senders: senders, composer: composer}
}

func (*Worker) Timeout(*river.Job[Job]) time.Duration { return 5 * time.Minute }

func (w *Worker) Work(ctx context.Context, job *river.Job[Job]) error {
	m, err := w.q.Message(ctx, job.Args.MessageID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}

	if err != nil {
		return err
	}

	switch m.Status {
	case Queued:
	case Scheduled:
		released, err := w.q.Release(ctx, m.ID)
		if err != nil {
			return err
		}

		if released == 0 {
			return nil
		}
	default:
		return nil
	}

	if m.BroadcastID != nil {
		status, err := w.q.BroadcastStatus(ctx, *m.BroadcastID)
		if err != nil {
			return err
		}

		switch status {
		case Paused:
			return river.JobSnooze(30*time.Second + rand.N(time.Minute))
		case Cancelled:
			return w.stop(ctx, m, Cancelled, "the broadcast was cancelled", nil)
		}
	}

	if m.Topic != nil {
		subscribed, err := w.subscribed(ctx, m)
		if err != nil {
			return err
		}

		if !subscribed {
			return w.stop(ctx, m, delivery.Suppressed, "unsubscribed", nil)
		}
	}

	return w.send(ctx, job, m)
}

func (w *Worker) subscribed(ctx context.Context, m db.Message) (bool, error) {
	if m.ContactID == nil {
		return false, nil
	}

	return w.q.Subscribed(ctx, db.SubscribedParams{ContactID: *m.ContactID, Channel: m.Channel, Topic: *m.Topic})
}

func (w *Worker) send(ctx context.Context, job *river.Job[Job], m db.Message) error {
	blocked, err := w.q.Suppressed(ctx, db.SuppressedParams{
		Channel:   m.Channel,
		Addresses: m.Addresses,
		Marketing: m.Topic != nil,
	})
	if err != nil {
		return err
	}

	out := withoutBlocked(m, blocked)
	if len(out.To) == 0 {
		reason := blocked[0].Reason
		if reason != delivery.Unsubscribed {
			reason = "blocked: " + reason
		}

		return w.stop(ctx, m, delivery.Suppressed, reason, blocked)
	}

	out.Content, err = w.content(ctx, m)
	if err != nil {
		return w.fail(ctx, job, m, err)
	}

	receipt, sendErr := w.senders[m.Channel].Send(ctx, out)
	for _, e := range receipt.Events {
		_, err := w.q.CreateMessageEvent(context.WithoutCancel(ctx), db.CreateMessageEventParams{
			MessageID:  m.ID,
			Type:       e.Type,
			Recipient:  e.Recipient,
			Detail:     e.Detail,
			OccurredAt: time.Now(),
		})
		if err != nil {
			return err
		}
	}

	if sendErr != nil {
		return w.fail(ctx, job, m, sendErr)
	}

	return w.markSent(context.WithoutCancel(ctx), m, out.Subject, receipt, blocked)
}

func withoutBlocked(m db.Message, blocked []db.Suppression) delivery.Message {
	ccStart := len(m.Recipients)
	bccStart := ccStart + len(m.Cc)
	isMarketingTest := m.TestStream != nil && *m.TestStream == marketing
	return delivery.Message{
		ID:        m.ID,
		ContactID: m.ContactID,
		To:        allowed(m.Recipients, m.Addresses[:ccStart], blocked),
		Cc:        allowed(m.Cc, m.Addresses[ccStart:bccStart], blocked),
		Bcc:       allowed(m.Bcc, m.Addresses[bccStart:], blocked),
		ReplyTo:   m.ReplyTo,
		Bulk:      m.BroadcastID != nil,
		Marketing: m.Topic != nil || isMarketingTest,
	}
}

func allowed(recipients, addresses []string, blocked []db.Suppression) []string {
	var out []string
	for i, recipient := range recipients {
		isBlocked := slices.ContainsFunc(blocked, func(b db.Suppression) bool { return b.Recipient == addresses[i] })
		if !isBlocked {
			out = append(out, recipient)
		}
	}

	return out
}

func (w *Worker) content(ctx context.Context, m db.Message) (delivery.Content, error) {
	content, err := w.savedContent(ctx, m)
	if errors.Is(err, pgx.ErrNoRows) && m.BroadcastID != nil {
		content, err = w.compose(ctx, m)
	}

	if err != nil {
		return delivery.Content{}, err
	}

	content.Subject = delivery.OneLine(content.Subject)
	if content.Text == "" {
		content.Text = html2text.HTML2TextWithOptions(
			content.HTML,
			html2text.WithUnixLineBreaks(),
			html2text.WithLinksInnerText(),
		)
	}

	return content, nil
}

func (w *Worker) savedContent(ctx context.Context, m db.Message) (delivery.Content, error) {
	body, err := w.q.MessageBody(ctx, m.ID)
	if err != nil {
		return delivery.Content{}, err
	}

	files, err := w.q.Attachments(ctx, m.ID)
	if err != nil {
		return delivery.Content{}, err
	}

	content := delivery.Content{
		From:    m.Sender,
		Subject: m.Subject,
		HTML:    body.Html,
		Text:    body.Text,
		Payload: body.Template,
	}
	for _, f := range files {
		content.Attachments = append(content.Attachments, delivery.Attachment{
			Filename:    f.Filename,
			Content:     f.Content,
			ContentType: f.ContentType,
			ContentID:   f.ContentID,
		})
	}

	err = json.Unmarshal(body.Headers, &content.Headers)
	return content, err
}

func (w *Worker) compose(ctx context.Context, m db.Message) (delivery.Content, error) {
	content, err := w.composer.Compose(ctx, m)
	if err != nil || content.Payload == nil {
		return content, err
	}

	err = pgx.BeginFunc(ctx, w.pool, func(tx pgx.Tx) error {
		q := w.q.WithTx(tx)
		err := q.SaveComposed(ctx, db.SaveComposedParams{
			ID:      m.ID,
			Sender:  content.From,
			Subject: delivery.OneLine(content.Subject),
		})
		if err != nil {
			return err
		}

		return saveContent(ctx, q, m.ID, content, true)
	})
	return content, err
}

func (w *Worker) fail(ctx context.Context, job *river.Job[Job], m db.Message, err error) error {
	if throttled, ok := errors.AsType[delivery.ThrottledError](err); ok {
		return errors.Join(
			river.JobSnooze(throttled.Wait+rand.N(time.Minute)),
			w.q.RecordError(ctx, db.RecordErrorParams{ID: m.ID, Error: new(throttled.Error())}),
		)
	}

	ctx = context.WithoutCancel(ctx)
	_, rejected := errors.AsType[delivery.RejectedError](err)
	if rejected || job.Attempt >= job.MaxAttempts {
		return errors.Join(river.JobCancel(err), w.stop(ctx, m, delivery.Failed, err.Error(), nil))
	}

	return errors.Join(err, w.q.RecordError(ctx, db.RecordErrorParams{ID: m.ID, Error: new(err.Error())}))
}

func (w *Worker) markSent(ctx context.Context, m db.Message, subject string, receipt delivery.Receipt, blocked []db.Suppression) error {
	due := m.CreatedAt
	if m.SendAt != nil && m.SendAt.After(due) {
		due = *m.SendAt
	}

	if m.BroadcastID == nil {
		sendSeconds.Observe(time.Since(due).Seconds())
	}

	countStatus(m.Channel, m.Type, delivery.Sent)
	return pgx.BeginFunc(ctx, w.pool, func(tx pgx.Tx) error {
		q := w.q.WithTx(tx)
		err := q.MarkSent(ctx, db.MarkSentParams{
			ID:         m.ID,
			ProviderID: &receipt.ProviderID,
			Subject:    subject,
			MailerID:   receipt.MailerID,
		})
		if err != nil {
			return err
		}

		return closeMessage(ctx, q, m.ID, blocked)
	})
}

func (w *Worker) stop(ctx context.Context, m db.Message, status, reason string, blocked []db.Suppression) error {
	countStatus(m.Channel, m.Type, status)
	return pgx.BeginFunc(ctx, w.pool, func(tx pgx.Tx) error {
		q := w.q.WithTx(tx)
		if err := q.MarkStopped(ctx, db.MarkStoppedParams{ID: m.ID, Status: status, Error: &reason}); err != nil {
			return err
		}

		return closeMessage(ctx, q, m.ID, blocked)
	})
}

func closeMessage(ctx context.Context, q *db.Queries, id string, blocked []db.Suppression) error {
	for _, b := range blocked {
		_, err := q.CreateMessageEvent(ctx, db.CreateMessageEventParams{
			MessageID:  id,
			Type:       delivery.Suppressed,
			Recipient:  b.Recipient,
			Detail:     b.Reason,
			OccurredAt: time.Now(),
		})
		if err != nil {
			return err
		}
	}

	return q.DropMessageBody(ctx, id)
}

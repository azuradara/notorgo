package journeys

import (
	"bytes"
	"context"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/links"
)

const (
	WebhookQueue    = "webhooks"
	webhookAttempts = 12
	webhookTimeout  = 15 * time.Second
)

type Webhook struct {
	URL string `json:"url" maxLength:"2000" doc:"A public https address. Liquid is not available in it" example:"https://example.com/hooks/journeys"`
}

func (w Webhook) check() error {
	u, err := url.Parse(w.URL)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" {
		return errors.New("the webhook needs an https address")
	}

	if u.User != nil {
		return errors.New("the webhook address has a username or a password")
	}

	if ip, err := netip.ParseAddr(u.Hostname()); err == nil && !links.IsPublic(ip) {
		return errors.New("the webhook address is not public")
	}

	return nil
}

type Delivery struct {
	RunID   string          `json:"run_id"`
	Step    string          `json:"step"`
	URL     string          `json:"url"`
	Payload json.RawMessage `json:"payload"`
}

func (Delivery) Kind() string { return "deliver_webhook" }

func (Delivery) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: WebhookQueue, MaxAttempts: webhookAttempts}
}

type webhookPayload struct {
	Type      string      `json:"type"`
	Timestamp time.Time   `json:"timestamp"`
	Data      webhookData `json:"data"`
}

type webhookData struct {
	Journey namedRef       `json:"journey"`
	Step    namedRef       `json:"step"`
	RunID   string         `json:"run_id"`
	Contact map[string]any `json:"contact"`
	Event   map[string]any `json:"event"`
	Object  *webhookObject `json:"object,omitempty"`
}

type namedRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type webhookObject struct {
	contacts.ObjectRef
	Attributes   map[string]any `json:"attributes"`
	Relationship map[string]any `json:"relationship"`
}

func newDelivery(s runState) (*Delivery, error) {
	data := webhookData{
		Journey: namedRef{ID: s.JourneyRun.JourneyID, Name: s.Journey},
		Step:    namedRef{ID: s.step.ID, Name: s.step.Name},
		RunID:   s.JourneyRun.ID,
		Contact: s.contact,
		Event:   s.event,
	}
	if s.Object != nil {
		data.Object = &webhookObject{
			ObjectRef:    contacts.ObjectRef{Type: *s.ObjectType, ID: *s.Object},
			Relationship: s.relationship,
		}
		if err := json.Unmarshal(s.ObjectAttributes, &data.Object.Attributes); err != nil {
			return nil, err
		}
	}

	payload, err := json.Marshal(webhookPayload{
		Type:      "journey.step_reached",
		Timestamp: time.Now().UTC(),
		Data:      data,
	})
	return &Delivery{
		RunID:   s.JourneyRun.ID,
		Step:    s.step.ID,
		URL:     s.step.Webhook.URL,
		Payload: payload,
	}, err
}

type Courier struct {
	river.WorkerDefaults[Delivery]
	Client *http.Client
	q      *db.Queries
	key    []byte
}

func NewCourier(pool *pgxpool.Pool, secretKey string) (*Courier, error) {
	key, err := hkdf.Key(sha256.New, []byte(secretKey), nil, "journey webhooks", 32)
	if err != nil {
		return nil, err
	}

	client := &http.Client{
		Timeout:       webhookTimeout,
		Transport:     links.Transport,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return &Courier{Client: client, q: db.New(pool), key: key}, nil
}

func (c *Courier) Secret() string { return "whsec_" + base64.StdEncoding.EncodeToString(c.key) }

func (*Courier) Timeout(*river.Job[Delivery]) time.Duration { return 2 * webhookTimeout }

func (c *Courier) Work(ctx context.Context, job *river.Job[Delivery]) error {
	retry, err := c.deliver(ctx, job.Args)
	if err == nil || ctx.Err() != nil {
		return err
	}

	if retry && job.Attempt < job.MaxAttempts {
		return err
	}

	return c.q.FailStep(ctx, db.FailStepParams{
		RunID: job.Args.RunID,
		Step:  job.Args.Step,
		Error: new(err.Error()),
	})
}

func (c *Courier) deliver(ctx context.Context, d Delivery) (retry bool, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.URL, bytes.NewReader(d.Payload))
	if err != nil {
		return false, err
	}

	id := d.RunID + "_" + d.Step
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "notorgo")
	req.Header.Set("Webhook-Id", id)
	req.Header.Set("Webhook-Timestamp", timestamp)
	req.Header.Set("Webhook-Signature", c.sign(id, timestamp, d.Payload))

	res, err := c.Client.Do(req)
	if errors.Is(err, links.ErrPrivate) {
		return false, errors.New("the webhook address is not public")
	}

	if err != nil {
		return true, fmt.Errorf("no answer from the webhook address: %w", errors.Unwrap(err))
	}

	_ = res.Body.Close()
	if res.StatusCode >= 200 && res.StatusCode < 300 {
		return false, nil
	}

	return retryable(res.StatusCode), fmt.Errorf("the webhook address answered with %d", res.StatusCode)
}

func (c *Courier) sign(id, timestamp string, payload []byte) string {
	mac := hmac.New(sha256.New, c.key)
	_, _ = fmt.Fprintf(mac, "%s.%s.%s", id, timestamp, payload)
	return "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func retryable(status int) bool {
	switch status {
	case http.StatusRequestTimeout, http.StatusConflict, http.StatusTooManyRequests:
		return true
	}

	return status >= http.StatusInternalServerError
}

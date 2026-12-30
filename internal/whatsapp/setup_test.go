package whatsapp_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/azuradara/notorgo/internal/consent"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db/dbtest"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/settings"
	"github.com/azuradara/notorgo/internal/templates"
	"github.com/azuradara/notorgo/internal/whatsapp"
)

const (
	appSecret = "lantern"
	ada       = "+212600000001"

	firstTemplatesPage = `{
		"data": [
			{
				"name": "order_shipped", "language": "en_US", "category": %[1]q, "status": "APPROVED",
				"components": [
					{"type": "HEADER", "format": "TEXT", "text": "Order {{1}}"},
					{"type": "BODY", "text": "Hi {{name}}, it left. Bye {{name}}"},
					{"type": "BUTTONS", "buttons": [
						{"type": "QUICK_REPLY", "text": "Thanks"},
						{"type": "URL", "text": "Track", "url": "https://acme.test/{{1}}"}
					]}
				]
			},
			{
				"name": "order_shipped", "language": "fr", "category": %[1]q, "status": "PENDING",
				"components": [{"type": "BODY", "text": "Bonjour"}]
			}
		],
		"paging": {"next": "more", "cursors": {"after": "next"}}
	}`
	lastTemplatesPage = `{
		"data": [
			{
				"name": "promo", "language": "fr", "category": "MARKETING", "status": "APPROVED",
				"components": [{"type": "HEADER", "format": "IMAGE"}, {"type": "BODY", "text": "Promo {{1}}"}]
			},
			{"name": "code", "language": "en", "category": "AUTHENTICATION", "status": "APPROVED", "components": []}
		]
	}`
)

type call struct {
	path string
	body map[string]any
}

type fakeMeta struct {
	category string
	limit    string
	quality  string
	refuse   string
	editor   func(w http.ResponseWriter, r *http.Request) bool

	lock sync.Mutex
	sent []call
}

func (m *fakeMeta) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	reply := func(format string, args ...any) { _, _ = fmt.Fprintf(w, format, args...) }
	switch {
	case m.editor != nil && m.editor(w, r):
	case r.Header.Get("Authorization") != "Bearer token":
		w.WriteHeader(http.StatusUnauthorized)
		reply(`{"error":{"message":"Invalid token","code":190}}`)
	case r.URL.Path == "/10" || r.URL.Path == "/20":
		reply(
			`{"display_phone_number":"+212 5 00-00-00-%s","quality_rating":%q,"whatsapp_business_manager_messaging_limit":%q}`,
			r.URL.Path[1:], m.quality, m.limit,
		)
	case strings.HasSuffix(r.URL.Path, "/phone_numbers"):
		reply(`{"data":[{"id":"10"},{"id":"20"}]}`)
	case strings.HasSuffix(r.URL.Path, "/message_templates") && r.URL.Query().Get("after") == "":
		reply(firstTemplatesPage, m.category)
	case strings.HasSuffix(r.URL.Path, "/message_templates"):
		reply(lastTemplatesPage)
	case strings.HasSuffix(r.URL.Path, "/subscribed_apps"):
		reply(`{"success":true}`)
	case m.refuse != "":
		w.WriteHeader(http.StatusBadRequest)
		reply("%s", m.refuse)
	default:
		m.record(r)
		reply(`{"messages":[{"id":"wamid.1"}]}`)
	}
}

func (m *fakeMeta) record(r *http.Request) {
	c := call{path: r.URL.Path}
	_ = json.NewDecoder(r.Body).Decode(&c.body)
	m.lock.Lock()
	defer m.lock.Unlock()
	m.sent = append(m.sent, c)
}

type fixture struct {
	pool     *pgxpool.Pool
	meta     *fakeMeta
	metaURL  string
	whatsapp *whatsapp.Service
	messages *messages.Service
	consent  *consent.Service
	contacts *contacts.Service
}

func setup(t *testing.T) fixture {
	t.Helper()
	pool := dbtest.New(t)
	meta := &fakeMeta{category: "UTILITY", limit: "TIER_2K", quality: "GREEN"}
	server := httptest.NewServer(meta)
	t.Cleanup(server.Close)

	templatesSvc := templates.NewService(pool, "en")
	whatsappSvc, err := whatsapp.NewService(
		pool,
		templatesSvc,
		"0123456789abcdef0123456789abcdef",
		"https://notorgo.acme.test",
		"https://go.acme.test",
		server.URL,
	)
	if err != nil {
		t.Fatal(err)
	}

	jobs := dbtest.Jobs(t, pool)
	settingsSvc := settings.NewService(pool)
	contactsSvc := contacts.NewService(pool, jobs)
	consentSvc := consent.NewService(pool, contactsSvc, "http://acme.test", "en", settingsSvc)
	f := fixture{
		pool:     pool,
		meta:     meta,
		metaURL:  server.URL,
		whatsapp: whatsappSvc,
		messages: messages.NewService(pool, jobs, contactsSvc, templatesSvc, consentSvc, settingsSvc, whatsappSvc, nil),
		consent:  consentSvc,
		contacts: contactsSvc,
	}

	if _, err := contactsSvc.Save(t.Context(), contacts.Ref{ID: "usr_1", Phone: new(ada), Locale: new("fr-MA")}); err != nil {
		t.Fatal(err)
	}

	f.saveTopic(t, "news", "News")
	f.connectNumbers(t, settingsSvc)
	return f
}

func (f fixture) saveTopic(t *testing.T, name, title string) {
	t.Helper()
	if _, err := f.consent.SaveTopic(t.Context(), consent.Topic{
		Name:    name,
		Default: "subscribed",
		Locales: map[string]consent.Label{"en": {Title: title}},
	}); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) connectNumbers(t *testing.T, settingsSvc *settings.Service) {
	t.Helper()
	all, err := settingsSvc.Get(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	all.Transactional.WhatsAppID = f.connectNumber(t, "10")
	all.Marketing.WhatsAppID = f.connectNumber(t, "20")
	all.Organization.Timezone = "UTC"
	if _, err := settingsSvc.Update(t.Context(), all); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) connectNumber(t *testing.T, id string) *int64 {
	t.Helper()
	number, err := f.whatsapp.Create(t.Context(), whatsapp.NumberConnection{
		Name:          id,
		PhoneNumberID: id,
		AccountID:     "1",
		AppID:         "5",
		Token:         "token",
		AppSecret:     appSecret,
	})
	if err != nil || number.Phone != "+2125000000"+id {
		t.Fatalf("got %+v, %v", number, err)
	}

	return &number.ID
}

func (f fixture) sync(t *testing.T) {
	t.Helper()
	if err := f.whatsapp.Sync(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) startJobs(t *testing.T, workers *river.Workers, queues ...string) (stop func()) {
	t.Helper()
	configs := map[string]river.QueueConfig{}
	for _, queue := range queues {
		configs[queue] = river.QueueConfig{MaxWorkers: 5}
	}

	client, err := river.NewClient(riverpgxv5.New(f.pool), &river.Config{
		Workers:  workers,
		Queues:   configs,
		TestOnly: true,
		Logger:   slog.New(slog.DiscardHandler),
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := client.Start(t.Context()); err != nil {
		t.Fatal(err)
	}

	return func() { _ = client.Stop(context.WithoutCancel(t.Context())) }
}

func waitFor[T any](t *testing.T, get func(context.Context, string) (T, error), id string, done func(T) bool) T {
	t.Helper()
	var got T
	for range 800 {
		var err error
		got, err = get(t.Context(), id)
		if err != nil {
			t.Fatal(err)
		}

		if done(got) {
			return got
		}

		time.Sleep(25 * time.Millisecond)
	}

	t.Fatalf("%s was not handled: %+v", id, got)
	return got
}

func (f fixture) work(t *testing.T, id string, done func(messages.Detail) bool) messages.Detail {
	t.Helper()
	workers := river.NewWorkers()
	river.AddWorker(workers, messages.NewWorker(f.pool, map[string]delivery.Sender{delivery.WhatsApp: f.whatsapp}, nil))
	river.AddWorker(workers, &messages.Recorder{Messages: f.messages})
	defer f.startJobs(t, workers, messages.Queue, messages.EventQueue)()
	return waitFor(t, f.messages.Get, id, done)
}

func (f fixture) send(t *testing.T, input messages.Input, status, reason string) messages.Detail {
	t.Helper()
	input.Channel = delivery.WhatsApp
	m, err := f.messages.Send(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}

	got := f.work(t, m.ID, func(d messages.Detail) bool { return d.Status != messages.Queued })
	if got.Status != status {
		t.Fatalf("got %+v, error %v", got.Message, got.Error)
	}

	if status != delivery.Sent && (got.Error == nil || !strings.Contains(*got.Error, reason)) {
		t.Fatalf("got %+v, error %v", got.Message, got.Error)
	}

	return got
}

func (f fixture) webhook(t *testing.T, body, secret string, want int) {
	t.Helper()
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(body))
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhooks/whatsapp", strings.NewReader(body))
	r.Header.Set("X-Hub-Signature-256", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	w := httptest.NewRecorder()
	h := &whatsapp.Webhook{
		Service: f.whatsapp,
		Queue:   f.messages.QueueEvents,
		Track:   f.contacts.Track,
		Reply:   f.messages.ReplyUnknown,
	}
	h.ServeHTTP(w, r)
	if w.Code != want {
		t.Fatalf("got %d, want %d for %s", w.Code, want, body)
	}
}

func change(field, value string) string {
	return fmt.Sprintf(`{"object":"whatsapp_business_account","entry":[{"id":"1","changes":[{"field":%q,"value":%s}]}]}`, field, value)
}

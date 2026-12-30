package push_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/azuradara/notorgo/internal/broadcasts"
	"github.com/azuradara/notorgo/internal/consent"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db/dbtest"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/push"
	"github.com/azuradara/notorgo/internal/segments"
	"github.com/azuradara/notorgo/internal/settings"
	"github.com/azuradara/notorgo/internal/templates"
)

type notification struct {
	Token        string            `json:"token"`
	Notification map[string]string `json:"notification"`
	Data         map[string]string `json:"data"`
	Android      struct {
		Notification map[string]string `json:"notification"`
	} `json:"android"`
	APNs struct {
		Payload struct {
			APS map[string]any `json:"aps"`
		} `json:"payload"`
	} `json:"apns"`
}

type fakeFirebase struct {
	lock    sync.Mutex
	sent    []notification
	answers map[string]string
}

func (f *fakeFirebase) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/token" {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"access_token":"lantern","token_type":"Bearer","expires_in":3600}`)
		return
	}

	var request struct {
		DryRun  bool         `json:"validate_only"`
		Message notification `json:"message"`
	}
	_ = json.NewDecoder(r.Body).Decode(&request)
	f.lock.Lock()
	defer f.lock.Unlock()
	answer := f.answers[request.Message.Token]
	switch {
	case r.Header.Get("Authorization") != "Bearer lantern" || r.URL.Path != "/v1/projects/acme-mobile/messages:send":
		w.WriteHeader(http.StatusForbidden)
	case request.DryRun:
	case answer == "UNREGISTERED":
		w.WriteHeader(http.StatusNotFound)
	case answer == "INVALID_ARGUMENT":
		w.WriteHeader(http.StatusBadRequest)
	case answer == "UNAVAILABLE":
		delete(f.answers, request.Message.Token)
		w.WriteHeader(http.StatusServiceUnavailable)
	default:
		f.sent = append(f.sent, request.Message)
	}

	const format = `{"name":"projects/acme-mobile/messages/1","error":{"message":%[1]q,"details":[{"errorCode":%[1]q}]}}`
	_, _ = fmt.Fprintf(w, format, answer)
}

type fixture struct {
	pool     *pgxpool.Pool
	firebase *fakeFirebase
	push     *push.Service
	messages *messages.Service
	contacts *contacts.Service
	consent  *consent.Service
}

func setup(t *testing.T) fixture {
	t.Helper()
	pool := dbtest.New(t)
	firebase := &fakeFirebase{answers: map[string]string{}}
	server := httptest.NewServer(firebase)
	t.Cleanup(server.Close)

	templatesSvc := templates.NewService(pool, "en")
	pushSvc, err := push.NewService(pool, templatesSvc, strings.Repeat("a", 32), server.URL)
	if err != nil {
		t.Fatal(err)
	}

	jobs := dbtest.Jobs(t, pool)
	settingsSvc := settings.NewService(pool)
	contactsSvc := contacts.NewService(pool, jobs)
	consentSvc := consent.NewService(pool, contactsSvc, "http://acme.test", "en", settingsSvc)
	f := fixture{
		pool:     pool,
		firebase: firebase,
		push:     pushSvc,
		messages: messages.NewService(pool, jobs, contactsSvc, templatesSvc, consentSvc, settingsSvc, nil, pushSvc),
		contacts: contactsSvc,
		consent:  consentSvc,
	}

	if err := pushSvc.Create(t.Context(), push.PushAppInput{
		ServiceAccount: serviceAccount(t, server.URL+"/token"),
		Sound:          "chime.wav",
		Data: map[string]string{
			"type": "{% if link != '' %}page{% endif %}",
			"url":  "{{ link }}",
		},
	}); err != nil {
		t.Fatal(err)
	}

	f.saveTemplate(t, "order_shipped", map[string]push.PushContent{
		"en": {Title: "Order {{ order_id }}", Body: "It left"},
		"fr": {
			Title: "Commande {{ order_id }}",
			Body:  "Elle est partie",
			Link:  "https://acme.test/orders/{{ order_id }}",
			Data:  map[string]string{"order": "{{ order_id }}"},
		},
	})
	if _, err := contactsSvc.Save(t.Context(), contacts.Ref{ID: "usr_1", Locale: new("fr-MA")}); err != nil {
		t.Fatal(err)
	}

	return f
}

func serviceAccount(t *testing.T, tokenURL string) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	block := pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}
	account, err := json.Marshal(map[string]string{
		"project_id":   "acme-mobile",
		"client_email": "push@acme.test",
		"token_uri":    tokenURL,
		"private_key":  string(pem.EncodeToMemory(&block)),
	})
	if err != nil {
		t.Fatal(err)
	}

	return string(account)
}

func (f fixture) saveTemplate(t *testing.T, name string, locales map[string]push.PushContent) {
	t.Helper()
	if _, err := f.push.SaveTemplate(t.Context(), push.PushTemplateInput{Name: name, Locales: locales}); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) register(t *testing.T, contact string, tokens ...string) {
	t.Helper()
	for _, token := range tokens {
		if err := f.push.Register(t.Context(), push.DeviceInput{
			Token:      token,
			ContactID:  contact,
			Platform:   "android",
			AppVersion: "4.2.0",
		}); err != nil {
			t.Fatal(err)
		}
	}
}

func (f fixture) tokens(t *testing.T, contact string) string {
	t.Helper()
	c, err := f.contacts.Find(t.Context(), contact)
	if err != nil {
		t.Fatal(err)
	}

	devices, err := f.push.Devices(t.Context(), c.ID)
	if err != nil {
		t.Fatal(err)
	}

	names := make([]string, len(devices))
	for i, d := range devices {
		names[i] = d.Token
	}

	return strings.Join(names, " ")
}

func (f fixture) startJobs(t *testing.T, workers *river.Workers, queue string) (stop func()) {
	t.Helper()
	client, err := river.NewClient(riverpgxv5.New(f.pool), &river.Config{
		Workers:  workers,
		Queues:   map[string]river.QueueConfig{queue: {MaxWorkers: 1}},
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
	for range 200 {
		var err error
		got, err = get(t.Context(), id)
		if err != nil {
			t.Fatal(err)
		}

		if done(got) {
			return got
		}

		time.Sleep(50 * time.Millisecond)
	}

	t.Fatalf("%s was not handled: %+v", id, got)
	return got
}

func orderShipped() messages.Input {
	return messages.Input{
		Channel:   delivery.Push,
		ContactID: "usr_1",
		Template:  "order_shipped",
		Data:      map[string]any{"order_id": "1042"},
	}
}

func (f fixture) send(t *testing.T, input messages.Input) messages.Detail {
	t.Helper()
	m, err := f.messages.Send(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}

	workers := river.NewWorkers()
	river.AddWorker(workers, messages.NewWorker(f.pool, map[string]delivery.Sender{delivery.Push: f.push}, nil))
	defer f.startJobs(t, workers, messages.Queue)()
	return waitFor(t, f.messages.Get, m.ID, func(d messages.Detail) bool { return d.Status != messages.Queued })
}

func TestSend(t *testing.T) {
	f := setup(t)
	f.register(t, "usr_1", "old", "phone", "tablet")
	f.firebase.answers["old"] = "UNREGISTERED"
	f.firebase.answers["tablet"] = "INVALID_ARGUMENT"
	m := f.send(t, orderShipped())
	if m.Status != delivery.Sent || m.Subject != "Commande 1042" || len(m.Events) != 3 {
		t.Fatalf("got %+v", m)
	}

	if m.Push == nil || m.Push.Title != "Commande 1042" {
		t.Fatalf("got the content %+v", m.Push)
	}

	if len(f.firebase.sent) != 1 {
		t.Fatalf("got %+v", f.firebase.sent)
	}

	got := f.firebase.sent[0]
	if got.Token != "phone" || got.Notification["title"] != "Commande 1042" || got.Notification["body"] != "Elle est partie" {
		t.Errorf("got %+v", got)
	}

	iosSound := got.APNs.Payload.APS["sound"]
	androidSound := got.Android.Notification["sound"]
	if iosSound != "chime.wav" || androidSound != "chime" {
		t.Errorf("got the sounds %v and %s", iosSound, androidSound)
	}

	link := "https://acme.test/orders/1042"
	for key, want := range map[string]string{
		"type":       "page",
		"url":        link,
		"link":       link,
		"order":      "1042",
		"message_id": m.ID,
	} {
		if got.Data[key] != want {
			t.Errorf("%s: got %q, want %q", key, got.Data[key], want)
		}
	}

	if left := f.tokens(t, "usr_1"); left != "tablet phone" {
		t.Errorf("got the devices %s", left)
	}
}

func TestSendContent(t *testing.T) {
	f := setup(t)
	f.register(t, "usr_1", "phone")
	content := push.PushContent{
		Title: "50% off {{ now }}",
		Link:  "https://acme.test/orders/1042",
		Data:  map[string]string{"order": "{{ 1042 }}", "type": "order"},
	}
	m := f.send(t, messages.Input{Channel: delivery.Push, ContactID: "usr_1", Type: "order_shipped", Push: &content})
	if m.Status != delivery.Sent || m.Type != "order_shipped" || m.Subject != content.Title {
		t.Fatalf("got %+v", m)
	}

	if !reflect.DeepEqual(m.Push, &content) {
		t.Fatalf("got the content %+v", m.Push)
	}

	got := f.firebase.sent[0]
	if got.Notification["title"] != content.Title {
		t.Errorf("got %+v", got)
	}

	if got.Data["order"] != "{{ 1042 }}" || got.Data["type"] != "order" || got.Data["url"] != content.Link {
		t.Errorf("got the data %+v", got.Data)
	}

	reserved := push.PushContent{Title: "Hi", Data: map[string]string{"from": "me"}}
	for want, input := range map[string]messages.Input{
		"a push notification needs contact_id and either template or push": {
			Channel: delivery.Push, ContactID: "usr_1", Template: "order_shipped", Push: &content,
		},
		"topic needs template": {
			Channel: delivery.Push, ContactID: "usr_1", Topic: "offers", Push: &content,
		},
		"push is only for the channel push": {
			To: messages.Addresses{"ada@acme.test"}, Subject: "Hi", Text: "Hi", Push: &content,
		},
		`the data key "from" is empty or reserved`: {
			Channel: delivery.Push, ContactID: "usr_1", Push: &reserved,
		},
	} {
		if _, err := f.messages.Send(t.Context(), input); err == nil || err.Error() != want {
			t.Errorf("got %v, want %s", err, want)
		}
	}
}

func TestSendAgain(t *testing.T) {
	f := setup(t)
	f.register(t, "usr_1", "phone")
	f.firebase.answers["phone"] = "UNAVAILABLE"
	if m := f.send(t, orderShipped()); m.Status != delivery.Sent || len(m.Events) != 1 {
		t.Errorf("got %+v", m)
	}
}

func TestSendRefused(t *testing.T) {
	f := setup(t)
	f.register(t, "usr_1", "phone")
	f.firebase.answers["phone"] = "UNREGISTERED"
	if m := f.send(t, orderShipped()); m.Status != delivery.Failed || m.Error == nil || *m.Error != "UNREGISTERED" {
		t.Errorf("got %+v", m)
	}

	_, err := f.messages.Send(t.Context(), orderShipped())
	if refused, ok := errors.AsType[huma.StatusError](err); !ok || refused.GetStatus() != http.StatusGone {
		t.Errorf("got %v", err)
	}
}

func TestTestPush(t *testing.T) {
	f := setup(t)
	f.register(t, "usr_1", "phone")
	if _, err := f.pool.Exec(t.Context(), "UPDATE settings SET domains = '{acme.test}'"); err != nil {
		t.Fatal(err)
	}

	input := messages.PushPreviewInput{
		Template:  "order_shipped",
		ContactID: "usr_1",
		Data:      map[string]any{"order_id": "1042"},
	}
	useAddress := func(address string) {
		t.Helper()
		if _, err := f.contacts.Save(t.Context(), contacts.Ref{ID: "usr_1", Email: &address}); err != nil {
			t.Fatal(err)
		}
	}

	useAddress("ada@example.test")
	want := "the address ada@example.test is not on an email domain of the organization"
	if m, err := f.messages.SendPushTest(t.Context(), input); err == nil || err.Error() != want {
		t.Errorf("got %+v, %v", m, err)
	}

	useAddress("ada@acme.test")
	if m, err := f.messages.SendPushTest(t.Context(), input); err != nil || m.Subject != "[Test] Commande 1042" {
		t.Errorf("got %+v, %v", m, err)
	}
}

func (f fixture) broadcasts(t *testing.T) *broadcasts.Service {
	t.Helper()
	segmentsSvc := segments.NewService(f.pool)
	if _, err := segmentsSvc.Save(t.Context(), segments.Segment{
		Name: "all",
		Conditions: &segments.Condition{
			Attribute: &segments.Filter{Name: "created_at", Operator: "exists"},
		},
	}); err != nil {
		t.Fatal(err)
	}

	return broadcasts.NewService(
		f.pool,
		dbtest.Jobs(t, f.pool),
		segmentsSvc,
		templates.NewService(f.pool, "en"),
		f.consent,
		f.messages,
		settings.NewService(f.pool),
		nil,
		f.push,
	)
}

func TestBroadcast(t *testing.T) {
	f := setup(t)
	service := f.broadcasts(t)
	saveSale := func(body string) {
		t.Helper()
		f.saveTemplate(t, "sale", map[string]push.PushContent{
			"en": {Title: "{{ contact.name | default: 'Hi' }}", Body: body},
			"fr": {Title: "Soldes", Body: body},
		})
	}
	saveSale("{{ offer }}")
	for _, id := range []string{"usr_2", "usr_3", "usr_4"} {
		contact := contacts.Ref{ID: id, Attributes: map[string]any{"name": "Ada"}}
		if _, err := f.contacts.Save(t.Context(), contact); err != nil {
			t.Fatal(err)
		}
	}

	f.register(t, "usr_1", "phone", "tablet")
	f.register(t, "usr_2", "second")
	f.register(t, "usr_3", "third")
	if _, err := f.consent.SaveTopic(t.Context(), consent.Topic{
		Name:    "offers",
		Default: "subscribed",
		Locales: map[string]consent.Label{"en": {Title: "Offers"}},
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := f.pool.Exec(t.Context(), `
		INSERT INTO subscriptions (contact_id, channel, topic, subscribed, source)
		SELECT id, 'push', 'offers', false, 'api' FROM contacts WHERE external_id = 'usr_3'`,
	); err != nil {
		t.Fatal(err)
	}

	b, err := service.Create(t.Context(), broadcasts.Draft{
		Name:     "Sale",
		Channel:  delivery.Push,
		Segment:  "all",
		Topic:    "offers",
		Template: "sale",
		Data:     map[string]any{"offer": "20% off"},
	})
	if err != nil {
		t.Fatal(err)
	}

	preview, err := service.Preview(t.Context(), b.ID)
	if err != nil || preview.Recipients != 2 || preview.ContactID != "usr_1" {
		t.Fatalf("got %+v, %v", preview, err)
	}

	if preview.Push.Title != "Soldes" || preview.Push.Body != "20% off" {
		t.Fatalf("got the content %+v", preview.Push)
	}

	if _, err := service.Send(t.Context(), b.ID, nil); err != nil {
		t.Fatal(err)
	}

	senders := map[string]delivery.Sender{delivery.Push: f.push}
	feeder := broadcasts.NewFeeder(service, senders)
	workers := river.NewWorkers()
	river.AddWorker(workers, feeder)
	river.AddWorker(workers, messages.NewWorker(f.pool, senders, feeder))
	run := func(queue string, done func(broadcasts.Report) bool) {
		t.Helper()
		defer f.startJobs(t, workers, queue)()
		waitFor(t, service.Get, b.ID, done)
	}
	run(river.QueueDefault, func(r broadcasts.Report) bool { return r.Stats.Queued == 2 })
	saveSale("changed")
	run(messages.BroadcastQueue, func(r broadcasts.Report) bool { return r.Stats.Sent == 2 })
	if len(f.firebase.sent) != 3 {
		t.Fatalf("got %+v", f.firebase.sent)
	}

	titles := map[string]string{"phone": "Soldes", "tablet": "Soldes", "second": "Ada"}
	for _, n := range f.firebase.sent {
		if n.Notification["title"] != titles[n.Token] || n.Notification["body"] != "20% off" {
			t.Errorf("got %+v", n)
		}
	}

	page, err := f.messages.List(t.Context(), messages.Filter{Broadcast: b.ID})
	if err != nil || len(page.Data) != 2 {
		t.Fatalf("got %+v, %v", page, err)
	}

	if first := page.Data[0]; first.Subject == "" || !strings.HasPrefix(first.To[0], "usr_") {
		t.Errorf("got %+v", first)
	}
}

func TestDevices(t *testing.T) {
	f := setup(t)
	f.register(t, "usr_1", "phone")
	f.register(t, "usr_2", "phone")
	old := push.DeviceInput{
		Token:     "phone",
		ContactID: "usr_1",
		Platform:  "ios",
		SeenAt:    new(time.Now().Add(-time.Hour)),
	}
	if err := f.push.Register(t.Context(), old, old); err != nil {
		t.Fatal(err)
	}

	if first, second := f.tokens(t, "usr_1"), f.tokens(t, "usr_2"); first != "" || second != "phone" {
		t.Errorf("got %q and %q", first, second)
	}

	old.ProjectID = "other"
	if err := f.push.Register(t.Context(), old); err == nil {
		t.Error("a device of an unknown project was saved")
	}
}

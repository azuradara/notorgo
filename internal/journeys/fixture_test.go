package journeys_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/azuradara/notorgo/internal/consent"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db/dbtest"
	"github.com/azuradara/notorgo/internal/journeys"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/objects"
	"github.com/azuradara/notorgo/internal/segments"
	"github.com/azuradara/notorgo/internal/settings"
	"github.com/azuradara/notorgo/internal/templates"
	"github.com/azuradara/notorgo/internal/whatsapp"
)

const secretKey = "0123456789abcdef0123456789abcdef"

type fixture struct {
	*journeys.Service
	pool        *pgxpool.Pool
	jobs        *river.Client[pgx.Tx]
	courier     *journeys.Courier
	contactsSvc *contacts.Service
	messagesSvc *messages.Service
	objectsSvc  *objects.Service
	segmentsSvc *segments.Service
}

func setup(t *testing.T) fixture {
	t.Helper()
	pool := dbtest.New(t)
	jobs := dbtest.Jobs(t, pool)
	contactsSvc := contacts.NewService(pool, jobs)
	segmentsSvc := segments.NewService(pool)
	settingsSvc := settings.NewService(pool)
	templatesSvc := templates.NewService(pool, "en")
	consentSvc := consent.NewService(pool, contactsSvc, "http://acme.test", "en", settingsSvc)
	whatsappSvc, err := whatsapp.NewService(pool, templatesSvc, secretKey, "http://acme.test", "https://go.acme.test", "")
	if err != nil {
		t.Fatal(err)
	}

	messagesSvc := messages.NewService(pool, jobs, contactsSvc, templatesSvc, consentSvc, settingsSvc, whatsappSvc, nil)
	saveTopic(t, consentSvc)
	saveTemplates(t, templatesSvc)
	courier, err := journeys.NewCourier(pool, secretKey)
	if err != nil {
		t.Fatal(err)
	}

	workers := river.NewWorkers()
	river.AddWorker(workers, courier)
	river.AddWorker(workers, messages.NewWorker(pool, nil, nil))
	river.AddWorker(workers, journeys.NewListener(pool, segmentsSvc))
	river.AddWorker(workers, journeys.NewRunner(pool, segmentsSvc, messagesSvc, contactsSvc, templatesSvc))
	river.AddWorker(workers, journeys.NewSweeper(pool, segmentsSvc))
	startWorkers(t, pool, workers)
	return fixture{
		Service:     journeys.NewService(pool, messagesSvc, segmentsSvc),
		pool:        pool,
		jobs:        jobs,
		courier:     courier,
		contactsSvc: contactsSvc,
		messagesSvc: messagesSvc,
		objectsSvc:  objects.NewService(pool, contactsSvc),
		segmentsSvc: segmentsSvc,
	}
}

func saveTopic(t *testing.T, consentSvc *consent.Service) {
	t.Helper()
	if _, err := consentSvc.SaveTopic(t.Context(), consent.Topic{
		Name:    "tips",
		Default: "subscribed",
		Locales: map[string]consent.Label{"en": {Title: "Tips"}},
	}); err != nil {
		t.Fatal(err)
	}
}

func saveTemplates(t *testing.T, templatesSvc *templates.Service) {
	t.Helper()
	for name, html := range map[string]string{
		"welcome":  "{{ contact.name | default: 'You' }} {{ event.store_id }} {{ unsubscribe_url }}",
		"reminder": "{{ event.store_id }}",
		"broken":   `<a href="#">Shop</a>`,
	} {
		if _, err := templatesSvc.Save(t.Context(), templates.Template{
			Name:    name,
			Locales: map[string]templates.Content{"en": {Subject: name, HTML: html}},
		}); err != nil {
			t.Fatal(err)
		}
	}
}

func startWorkers(t *testing.T, pool *pgxpool.Pool, workers *river.Workers) {
	t.Helper()
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Workers:           workers,
		TestOnly:          true,
		Logger:            slog.New(slog.DiscardHandler),
		FetchPollInterval: 50 * time.Millisecond,
		FetchCooldown:     10 * time.Millisecond,
		Queues: map[string]river.QueueConfig{
			contacts.Queue:        {MaxWorkers: 4},
			journeys.Queue:        {MaxWorkers: 4},
			journeys.WebhookQueue: {MaxWorkers: 4},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := client.Start(t.Context()); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = client.StopAndCancel(context.WithoutCancel(t.Context())) })
}

func (f fixture) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := f.pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

func parse(t *testing.T, definition string) journeys.Definition {
	t.Helper()
	var out journeys.Definition
	if err := json.Unmarshal([]byte(definition), &out); err != nil {
		t.Fatal(err)
	}

	return out
}

func (f fixture) create(t *testing.T, definition string) string {
	t.Helper()
	j, err := f.Create(t.Context(), journeys.Plan{Name: "Activation", Definition: parse(t, definition)})
	if err != nil {
		t.Fatal(err)
	}

	return j.ID
}

func (f fixture) update(t *testing.T, id, definition string) journeys.Journey {
	t.Helper()
	j, err := f.Update(t.Context(), id, journeys.Plan{Name: "Activation", Definition: parse(t, definition)})
	if err != nil {
		t.Fatal(err)
	}

	return j
}

func (f fixture) publish(t *testing.T, definition string) string {
	t.Helper()
	id := f.create(t, definition)
	if _, err := f.Publish(t.Context(), id); err != nil {
		t.Fatal(err)
	}

	return id
}

func (f fixture) republish(t *testing.T, id, definition string) journeys.Journey {
	t.Helper()
	f.update(t, id, definition)
	j, err := f.Publish(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return j
}

func event(contact, name, store string) contacts.EventInput {
	return contacts.EventInput{
		Contact: contacts.Ref{ID: contact, Fields: contacts.Fields{Email: new(contact + "@example.test")}},
		Name:    name,
		Data:    map[string]any{"store_id": store},
	}
}

func events(name string, contactIDs ...string) []contacts.EventInput {
	out := make([]contacts.EventInput, len(contactIDs))
	for i, id := range contactIDs {
		out[i] = event(id, name, "a")
	}

	return out
}

func (f fixture) track(t *testing.T, events ...contacts.EventInput) {
	t.Helper()
	for _, e := range events {
		if err := f.contactsSvc.Track(t.Context(), e); err != nil {
			t.Fatal(err)
		}
	}

	f.settle(t)
}

func (f fixture) settle(t *testing.T) {
	t.Helper()
	const unfinished = `SELECT EXISTS (SELECT 1 FROM river_job WHERE kind <> 'send_message'
		AND (state IN ('available', 'running', 'retryable') OR state = 'scheduled' AND scheduled_at < now()))`
	for range 400 {
		var busy bool
		if err := f.pool.QueryRow(t.Context(), unfinished).Scan(&busy); err != nil {
			t.Fatal(err)
		}

		if !busy {
			return
		}

		time.Sleep(10 * time.Millisecond)
	}

	var stuck string
	_ = f.pool.QueryRow(t.Context(), `SELECT coalesce(string_agg(kind || ' ' || state || ' ' || attempt || ' ' || coalesce(errors[1] ->> 'error', ''), '; '), '')
		FROM river_job WHERE kind <> 'send_message' AND state <> 'completed'`).Scan(&stuck)
	t.Fatal("the jobs did not finish: " + stuck)
}

func (f fixture) skip(t *testing.T) {
	t.Helper()
	f.exec(t, "UPDATE journey_runs SET wake_at = now() WHERE wake_at IS NOT NULL")
	f.exec(t, "UPDATE river_job SET scheduled_at = now(), state = 'available' WHERE state = 'scheduled' AND kind = 'advance_journey'")
	f.settle(t)
}

func (f fixture) sweep(t *testing.T) {
	t.Helper()
	if _, err := f.jobs.Insert(t.Context(), journeys.Sweep{}, nil); err != nil {
		t.Fatal(err)
	}

	f.settle(t)
}

func (f fixture) save(t *testing.T, id string, attributes map[string]any) {
	t.Helper()
	ref := contacts.Ref{ID: id, Email: new(id + "@example.test"), Attributes: attributes}
	if _, err := f.contactsSvc.Save(t.Context(), ref); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) saveSegment(t *testing.T, name string, conditions *segments.Condition) {
	t.Helper()
	if _, err := f.segmentsSvc.Save(t.Context(), segments.Segment{Name: name, Conditions: conditions}); err != nil {
		t.Fatal(err)
	}
}

func planIs(value string) *segments.Condition {
	return &segments.Condition{Attribute: &segments.Filter{Name: "plan", Operator: "eq", Value: value}}
}

func (f fixture) runs(t *testing.T, id, contact string) []journeys.RunDetail {
	t.Helper()
	page, err := f.Runs(t.Context(), id, journeys.RunFilter{Limit: 50, Contact: contact})
	if err != nil {
		t.Fatal(err)
	}

	out := make([]journeys.RunDetail, len(page.Data))
	for i, r := range page.Data {
		if out[i], err = f.Run(t.Context(), r.ID); err != nil {
			t.Fatal(err)
		}
	}

	return out
}

func trail(r journeys.RunDetail) string {
	steps := make([]string, len(r.Steps))
	for i, s := range r.Steps {
		steps[i] = s.Step
	}

	return r.Status + ": " + strings.Join(steps, " ")
}

func (f fixture) trails(t *testing.T, id string) string {
	t.Helper()
	runs := f.runs(t, id, "")
	out := make([]string, len(runs))
	for i, r := range runs {
		out[i] = r.ContactID + " " + trail(r)
	}

	slices.Sort(out)
	return strings.Join(out, ", ")
}

package whatsapp_test

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/riverqueue/river"

	"github.com/azuradara/notorgo/internal/broadcasts"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db/dbtest"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/segments"
	"github.com/azuradara/notorgo/internal/settings"
	"github.com/azuradara/notorgo/internal/templates"
)

func (f fixture) broadcasts(t *testing.T) *broadcasts.Service {
	t.Helper()
	segmentsSvc := segments.NewService(f.pool)
	if _, err := segmentsSvc.Save(t.Context(), segments.Segment{
		Name: "pro",
		Conditions: &segments.Condition{
			Attribute: &segments.Filter{Name: "plan", Operator: "eq", Value: "pro"},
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
		f.whatsapp,
		nil,
	)
}

func TestBroadcast(t *testing.T) {
	f := setup(t)
	service := f.broadcasts(t)
	for i := range 6 {
		if _, err := f.contacts.Save(t.Context(), contacts.Ref{
			ID:         fmt.Sprintf("pro_%d", i),
			Phone:      new(fmt.Sprintf("+21261000000%d", i%5)),
			Attributes: map[string]any{"plan": "pro", "name": fmt.Sprintf("Ada %d", i)},
		}); err != nil {
			t.Fatal(err)
		}
	}

	f.saveTopic(t, "offers", "Offers")
	if err := f.whatsapp.Stop(t.Context(), "+212610000004"); err != nil {
		t.Fatal(err)
	}

	limit := func(tier string) {
		t.Helper()
		f.meta.limit = tier
		f.sync(t)
	}
	draft := func() string {
		t.Helper()
		b, err := service.Create(t.Context(), broadcasts.Draft{
			Name:     "Offer",
			Channel:  delivery.WhatsApp,
			Segment:  "pro",
			Topic:    "offers",
			Template: "promo",
			Data: map[string]any{
				"header": "https://acme.test/a.png",
				"1":      "for {{ contact.name }} at https://acme.test/sale",
			},
		})
		if err != nil {
			t.Fatal(err)
		}

		return b.ID
	}
	run := func(id, status string) broadcasts.Report {
		t.Helper()
		senders := map[string]delivery.Sender{delivery.WhatsApp: f.whatsapp}
		feeder := broadcasts.NewFeeder(service, senders)
		workers := river.NewWorkers()
		river.AddWorker(workers, feeder)
		river.AddWorker(workers, messages.NewWorker(f.pool, senders, feeder))
		defer f.startJobs(t, workers, river.QueueDefault, messages.BroadcastQueue)()
		return waitFor(t, service.Get, id, func(b broadcasts.Report) bool { return b.Status == status })
	}

	limit("TIER_4")
	id := draft()
	want := "the audience has 4 contacts and WhatsApp broadcasts can reach 3 in 24 hours"
	if _, err := service.Send(t.Context(), id, nil); err == nil || !strings.HasSuffix(err.Error(), "can reach 3 more now") {
		t.Fatalf("got %v", err)
	}

	if _, err := service.Send(t.Context(), id, new(time.Now().Add(time.Hour))); err == nil || err.Error() != want {
		t.Fatalf("got %v", err)
	}

	check, err := service.Check(t.Context(), id)
	if err != nil || len(check.Issues) != 1 || check.Issues[0].Level != "error" || check.Issues[0].Text != want {
		t.Fatalf("got %+v, %v", check, err)
	}

	limit("TIER_10")
	preview, err := service.Preview(t.Context(), id)
	if err != nil || preview.Recipients != 4 || preview.Phone != "+212610000000" {
		t.Fatalf("got %+v, %v", preview, err)
	}

	if !strings.Contains(preview.Text, "Promo for Ada 0 at https://go.acme.test/l/") {
		t.Fatalf("got %q", preview.Text)
	}

	if _, err := service.Send(t.Context(), id, nil); err != nil {
		t.Fatal(err)
	}

	if err := f.whatsapp.DeleteTemplate(t.Context(), "promo", "fr"); err == nil || !strings.Contains(err.Error(), "used in") {
		t.Fatalf("got %v", err)
	}

	limit("TIER_4")
	failed := run(id, "failed")
	if !strings.HasSuffix(*failed.Error, "can reach 3 more now") || failed.Recipients != nil || len(f.meta.sent) != 0 {
		t.Fatalf("got %+v", failed)
	}

	limit("TIER_10")
	id = draft()
	if _, err := service.Send(t.Context(), id, nil); err != nil {
		t.Fatal(err)
	}

	for state, waits := range map[string]bool{"PAUSED": true, "REJECTED": false} {
		if _, err := f.pool.Exec(t.Context(), `UPDATE whatsapp_templates SET status = $1 WHERE name = 'promo'`, state); err != nil {
			t.Fatal(err)
		}

		_, err := f.whatsapp.Send(t.Context(), marketingMessage(ada))
		if _, ok := errors.AsType[delivery.ThrottledError](err); err == nil || ok != waits {
			t.Fatalf("got %v for %s", err, state)
		}
	}

	limit("TIER_10")
	sent := run(id, "sent")
	if sent.Stats.Sent != 4 || len(f.meta.sent) != 4 || !strings.HasSuffix(f.meta.sent[0].path, "/marketing_messages") {
		t.Fatalf("got %+v with %v", sent, f.meta.sent)
	}

	page, err := f.messages.List(t.Context(), messages.Filter{Broadcast: id})
	if err != nil || len(page.Data) != 4 {
		t.Fatalf("got %+v, %v", page, err)
	}

	m, err := f.messages.Get(t.Context(), page.Data[0].ID)
	if err != nil || m.Text == nil || m.From == "" {
		t.Fatalf("got %+v, %v", m, err)
	}

	code := regexp.MustCompile(`/l/(\w+)`).FindStringSubmatch(*m.Text)[1]
	if w := f.open(http.MethodGet, code, "Mozilla/5.0"); w.Header().Get("Location") != "https://acme.test/sale" {
		t.Fatalf("got %s", w.Header().Get("Location"))
	}

	if _, err := service.Send(t.Context(), draft(), nil); err != nil {
		t.Fatal(err)
	}

	if _, err := service.Send(t.Context(), draft(), nil); err != nil {
		t.Fatal(err)
	}

	limit("TIER_8")
	id = draft()
	if _, err := service.Send(t.Context(), id, nil); err == nil || !strings.HasSuffix(err.Error(), "can reach 2 more now") {
		t.Fatalf("got %v", err)
	}

	check, err = service.Check(t.Context(), id)
	if err != nil || len(check.Issues) < 1 || check.Issues[0].Level != "warning" {
		t.Fatalf("got %+v, %v", check, err)
	}

	if _, err := service.Send(t.Context(), id, new(time.Now().Add(time.Hour))); err != nil {
		t.Fatal(err)
	}
}

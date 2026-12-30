package broadcasts_test

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/azuradara/notorgo/internal/broadcasts"
	"github.com/azuradara/notorgo/internal/consent"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db/dbtest"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/segments"
	"github.com/azuradara/notorgo/internal/settings"
	"github.com/azuradara/notorgo/internal/templates"
)

type provider struct {
	sync.Mutex
	limits delivery.Limits
	before func(delivery.Message)
	sent   []delivery.Message
}

func (p *provider) Limits(context.Context) (delivery.Limits, error) { return p.limits, nil }

func (p *provider) Send(_ context.Context, m delivery.Message) (delivery.Receipt, error) {
	if p.before != nil {
		p.before(m)
	}

	p.Lock()
	defer p.Unlock()
	p.sent = append(p.sent, m)
	return delivery.Receipt{ProviderID: m.ID}, nil
}

type fixture struct {
	pool      *pgxpool.Pool
	contacts  *contacts.Service
	templates *templates.Service
	segments  *segments.Service
	consent   *consent.Service
	messages  *messages.Service
	*broadcasts.Service
}

func setup(t *testing.T) fixture {
	t.Helper()
	pool := dbtest.New(t)
	jobs := dbtest.Jobs(t, pool)
	settingsSvc := settings.NewService(pool)
	f := fixture{
		pool:      pool,
		contacts:  contacts.NewService(pool, jobs),
		templates: templates.NewService(pool, "en"),
		segments:  segments.NewService(pool),
	}
	f.consent = consent.NewService(pool, f.contacts, "http://acme.test", "en", settingsSvc)
	f.messages = messages.NewService(pool, jobs, f.contacts, f.templates, f.consent, settingsSvc, nil, nil)
	f.Service = broadcasts.NewService(
		pool,
		jobs,
		f.segments,
		f.templates,
		f.consent,
		f.messages,
		settingsSvc,
		nil,
		nil,
	)

	for i := range 6 {
		f.contact(t, i, map[string]any{"plan": "pro", "name": fmt.Sprintf("Ada %d", i)})
	}

	_, err := f.segments.Save(t.Context(), segments.Segment{
		Name: "pro",
		Conditions: &segments.Condition{
			Attribute: &segments.Filter{Name: "plan", Operator: "eq", Value: "pro"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = f.consent.SaveTopic(t.Context(), consent.Topic{
		Name:    "news",
		Default: "subscribed",
		Locales: map[string]consent.Label{"en": {Title: "News"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	f.template(t, "{% comment %}{{ old }}{% endcomment %}"+
		"{% assign shown = offer %}"+
		"{% for part in contact.parts %}{{ part }}{% endfor %}"+
		"{{ contact.name | default: 'You' }} {{ shown }} {{ unsubscribe_url }}")
	return f
}

func (f fixture) contact(t *testing.T, i int, attributes map[string]any) {
	t.Helper()
	address := fmt.Sprintf("ada%d@example.test", i%10)
	ref := contacts.Ref{ID: fmt.Sprintf("usr_%d", i), Email: &address, Attributes: attributes}
	if _, err := f.contacts.Save(t.Context(), ref); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) template(t *testing.T, html string) {
	t.Helper()
	_, err := f.templates.Save(t.Context(), templates.Template{
		Name:    "offer",
		Locales: map[string]templates.Content{"en": {Subject: "Hi {{ contact.name }}", HTML: html}},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func (f fixture) draft(t *testing.T) string {
	t.Helper()
	b, err := f.Create(t.Context(), broadcasts.Draft{
		Name:     "Offer",
		Segment:  "pro",
		Topic:    "news",
		Template: "offer",
		Data:     map[string]any{"offer": "A<B"},
	})
	if err != nil {
		t.Fatal(err)
	}

	return b.ID
}

func (f fixture) send(t *testing.T, id string) {
	t.Helper()
	if _, err := f.Send(t.Context(), id, nil); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := f.pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) run(t *testing.T, p *provider, done func(broadcasts.Report) bool, id string) broadcasts.Report {
	t.Helper()
	senders := map[string]delivery.Sender{delivery.Email: p}
	feeder := broadcasts.NewFeeder(f.Service, senders)
	workers := river.NewWorkers()
	river.AddWorker(workers, feeder)
	river.AddWorker(workers, messages.NewWorker(f.pool, senders, feeder))
	jobs, err := river.NewClient(riverpgxv5.New(f.pool), &river.Config{
		Workers: workers,
		Queues: map[string]river.QueueConfig{
			river.QueueDefault:      {MaxWorkers: 2},
			messages.BroadcastQueue: {MaxWorkers: 1},
		},
		TestOnly: true,
		Logger:   slog.New(slog.DiscardHandler),
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := jobs.Start(t.Context()); err != nil {
		t.Fatal(err)
	}

	defer func() { _ = jobs.Stop(context.WithoutCancel(t.Context())) }()

	for range 800 {
		b, err := f.Get(t.Context(), id)
		if err != nil {
			t.Fatal(err)
		}

		if done(b) {
			return b
		}

		f.exec(t, `UPDATE river_job SET scheduled_at = now(), state = 'available'
			WHERE state IN ('scheduled', 'retryable') AND kind = 'feed_broadcast'`)
		time.Sleep(25 * time.Millisecond)
	}

	t.Fatal("the broadcast did not get there")
	return broadcasts.Report{}
}

func status(want string) func(broadcasts.Report) bool {
	return func(b broadcasts.Report) bool { return b.Status == want }
}

func TestAudience(t *testing.T) {
	f := setup(t)
	f.contact(t, 7, map[string]any{"plan": "free", "name": "Bob"})
	f.contact(t, 10, map[string]any{"plan": "pro", "name": "Ada 0 again"})
	f.contact(t, 11, map[string]any{"plan": "pro", "name": "Ada 1 again"})
	for id, change := range map[string]consent.Change{
		"usr_11": {Topics: map[string]bool{"news": false}},
		"usr_2":  {Unsubscribed: new(true)},
		"usr_3":  {Topics: map[string]bool{"news": false}},
	} {
		if _, err := f.consent.Update(t.Context(), id, change); err != nil {
			t.Fatal(err)
		}
	}

	id := f.draft(t)
	preview, err := f.Preview(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	if preview.Recipients != 3 || preview.ContactID != "usr_0" {
		t.Fatalf("got %+v", preview)
	}

	if preview.Subject != "Hi Ada 0" || !strings.Contains(preview.HTML, "/preferences/preview?") {
		t.Fatalf("got %+v", preview)
	}

	f.send(t, id)
	p := &provider{limits: delivery.Limits{PerSecond: 1}}
	b := f.run(t, p, status("sent"), id)
	if *b.Recipients != 3 || b.Stats.Sent != 3 || len(p.sent) != 3 {
		t.Fatalf("got %+v, sent %d", b, len(p.sent))
	}

	for _, m := range p.sent {
		number := strings.TrimPrefix(m.Subject, "Hi Ada ")
		if m.To[0] != "ada"+number+"@example.test" || m.Headers["List-Unsubscribe"] == "" || !m.Bulk {
			t.Errorf("got %+v", m)
		}

		if !strings.HasPrefix(m.HTML, "Ada "+number+" A&lt;B http://acme.test/preferences/") {
			t.Errorf("got %+v", m)
		}
	}

	page, err := f.messages.List(t.Context(), messages.Filter{Broadcast: id})
	if err != nil || len(page.Data) != 3 || !strings.HasPrefix(page.Data[0].Subject, "Hi Ada") {
		t.Fatalf("got %+v %v", page, err)
	}
}

func TestSendTest(t *testing.T) {
	f := setup(t)
	f.exec(t, "UPDATE settings SET domains = '{example.test}'")

	id := f.draft(t)
	for contact, want := range map[string]string{"": "[Test] Hi Ada 0", "usr_3": "[Test] Hi Ada 3"} {
		m, err := f.SendTest(t.Context(), id, contact, messages.Addresses{"grace@example.test"})
		if err != nil || m.Subject != want || !m.Test || m.BroadcastID != nil {
			t.Errorf("%q: got %+v %v", contact, m, err)
		}
	}
}

func TestContentIsFixed(t *testing.T) {
	f := setup(t)
	f.contact(t, 6, map[string]any{"plan": "pro"})
	id := f.draft(t)
	f.send(t, id)
	p := &provider{
		limits: delivery.Limits{PerSecond: 1},
		before: func(delivery.Message) { f.template(t, "changed {{ unsubscribe_url }}") },
	}
	b := f.run(t, p, status("sent"), id)
	if b.Stats.Sent != 7 || !strings.HasPrefix(p.sent[6].HTML, "You A") {
		t.Fatalf("got %+v %+v", b.Stats, p.sent[6])
	}

	for _, m := range p.sent {
		if strings.HasPrefix(m.HTML, "changed") {
			t.Fatal("a template change reached a broadcast that was sending")
		}
	}
}

func TestPauseAndCancel(t *testing.T) {
	f := setup(t)
	id := f.draft(t)
	if _, err := f.Pause(t.Context(), id); err == nil {
		t.Fatal("a draft was paused")
	}

	if _, err := f.Send(t.Context(), id, new(time.Now().Add(time.Hour))); err != nil {
		t.Fatal(err)
	}

	if b, err := f.Cancel(t.Context(), id); err != nil || b.Status != "draft" || b.SendAt != nil {
		t.Fatalf("got %+v %v", b, err)
	}

	f.send(t, id)
	pause := sync.OnceFunc(func() {
		if _, err := f.Pause(t.Context(), id); err != nil {
			t.Error(err)
		}
	})
	p := &provider{limits: delivery.Limits{PerSecond: 1}, before: func(delivery.Message) { pause() }}
	b := f.run(t, p, func(b broadcasts.Report) bool {
		return b.Status == "paused" && b.Stats.Sent == 1
	}, id)
	if b.Stats.Queued != 5 {
		t.Fatalf("got %+v", b.Stats)
	}

	change := broadcasts.Draft{Name: "a", Segment: "pro", Topic: "news", Template: "offer"}
	if _, err := f.Update(t.Context(), id, change); err == nil {
		t.Fatal("a paused broadcast was changed")
	}

	if _, err := f.Resume(t.Context(), id); err != nil {
		t.Fatal(err)
	}

	if _, err := f.Cancel(t.Context(), id); err != nil {
		t.Fatal(err)
	}

	f.exec(t, "UPDATE river_job SET scheduled_at = now(), state = 'available' WHERE state = 'scheduled'")
	b = f.run(t, p, func(b broadcasts.Report) bool {
		return b.Status == "cancelled" && b.Stats.Queued == 0
	}, id)
	if b.Stats.Sent != 1 || len(p.sent) != 1 {
		t.Fatalf("got %+v", b.Stats)
	}
}

func TestDailyLimit(t *testing.T) {
	f := setup(t)
	id := f.draft(t)
	f.send(t, id)
	p := &provider{limits: delivery.Limits{
		PerSecond: 10,
		Quotas:    []delivery.Quota{{Daily: 100, Sent: 78}},
	}}
	f.run(t, p, func(b broadcasts.Report) bool { return b.Stats.Sent == 2 }, id)
	p.limits.Quotas[0].Sent = 80
	b := f.run(t, p, func(b broadcasts.Report) bool { return b.Error != nil }, id)
	if b.Status != "sending" || b.Stats.Sent != 2 || b.Stats.Queued != 0 {
		t.Fatalf("got %+v", b)
	}

	p.limits.Quotas[0].Sent = 10
	b = f.run(t, p, status("sent"), id)
	if b.Stats.Sent != 6 || b.Error != nil {
		t.Fatalf("got %+v", b)
	}
}

func TestChangedTemplate(t *testing.T) {
	f := setup(t)
	for html, want := range map[string]string{
		"{{ price }} {{ unsubscribe_url }}":                 "price",
		"{% if discount %}{% endif %}{{ unsubscribe_url }}": "discount",
		"{{ contact.name }}":                                "no unsubscribe_url",
	} {
		f.template(t, "{{ unsubscribe_url }}")
		id := f.draft(t)
		f.template(t, html)
		if _, err := f.Preview(t.Context(), id); err == nil {
			t.Fatal("the preview has no error")
		}

		if _, err := f.Send(t.Context(), id, nil); err == nil {
			t.Fatal("a broken template was sent")
		}

		f.template(t, "{{ unsubscribe_url }}")
		f.send(t, id)
		f.template(t, html)
		p := &provider{}
		b := f.run(t, p, status("failed"), id)
		if b.Error == nil || !strings.Contains(*b.Error, want) {
			t.Fatalf("got %+v", b)
		}

		if b.Recipients != nil || len(p.sent) != 0 {
			t.Fatalf("got %+v, sent %d", b, len(p.sent))
		}
	}
}

func TestMissingSegment(t *testing.T) {
	f := setup(t)
	id := f.draft(t)
	f.send(t, id)
	if err := f.segments.Delete(t.Context(), "pro"); err != nil {
		t.Fatal(err)
	}

	if b := f.run(t, &provider{}, status("failed"), id); b.Error == nil || *b.Error != "segment not found" {
		t.Fatalf("got %+v", b)
	}
}

func TestList(t *testing.T) {
	f := setup(t)
	ids := map[string]string{}
	for _, b := range []struct {
		name     string
		channel  string
		contacts int
	}{
		{"Beta", "email", 1},
		{"alpha", "email", 3},
		{"Gamma", "email", 2},
		{"Push", "push", 4},
		{"Draft", "email", 0},
	} {
		id := f.draft(t)
		ids[id] = b.name
		f.exec(t, "UPDATE broadcasts SET name = $2, channel = $3, recipients = nullif($4, 0) WHERE id = $1",
			id, b.name, b.channel, b.contacts)
		if b.contacts == 0 {
			continue
		}

		f.exec(t, `INSERT INTO messages (request, channel, type, sender, reply_to, subject, broadcast_id, sent_at, delivered_at, opened_at)
			SELECT '', $2, 'offer', '', '{}', '', $1, now(),
				CASE WHEN $2 = 'email' THEN now() END,
				CASE WHEN $2 = 'email' AND i <= $3 THEN now() END
			FROM generate_series(1, 4) i`, id, b.channel, b.contacts)
	}

	for _, c := range []struct {
		filter broadcasts.Filter
		want   string
	}{
		{broadcasts.Filter{Sort: "opened"}, "alpha Gamma Beta Draft Push"},
		{broadcasts.Filter{Sort: "opened", Order: "asc"}, "Beta Gamma alpha Draft Push"},
		{broadcasts.Filter{Sort: "contacts", Channel: "email"}, "alpha Gamma Beta Draft"},
		{broadcasts.Filter{Sort: "name", Order: "asc"}, "alpha Beta Draft Gamma Push"},
		{broadcasts.Filter{Sort: "delivered", Order: "asc"}, "Gamma alpha Beta Draft Push"},
		{broadcasts.Filter{Channel: "push"}, "Push"},
	} {
		var names []string
		c.filter.Limit = 1
		for more := true; more; {
			page, err := f.List(t.Context(), c.filter)
			if err != nil {
				t.Fatal(err)
			}

			for _, b := range page.Data {
				names = append(names, ids[b.ID])
				c.filter.After = b.ID
			}

			more = page.HasMore
		}

		if got := strings.Join(names, " "); got != c.want {
			t.Errorf("%+v: got %q, want %q", c.filter, got, c.want)
		}
	}
}

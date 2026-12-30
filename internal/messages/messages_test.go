package messages_test

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/azuradara/notorgo/internal/consent"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/db/dbtest"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/settings"
	"github.com/azuradara/notorgo/internal/templates"
)

type sender func(delivery.Message) error

func (send sender) Send(_ context.Context, m delivery.Message) (delivery.Receipt, error) {
	return delivery.Receipt{ProviderID: "provider-1", MailerID: new(int64(1))}, send(m)
}

func (sender) Limits(context.Context) (delivery.Limits, error) { return delivery.Limits{}, nil }

func accept(delivery.Message) error { return nil }

type fixture struct {
	pool      *pgxpool.Pool
	contacts  *contacts.Service
	templates *templates.Service
	consent   *consent.Service
	*messages.Service
}

func setupEmpty(t *testing.T) fixture {
	t.Helper()
	pool := dbtest.New(t)
	jobs := dbtest.Jobs(t, pool)
	settingsSvc := settings.NewService(pool)
	f := fixture{
		pool:      pool,
		contacts:  contacts.NewService(pool, jobs),
		templates: templates.NewService(pool, "en"),
	}
	f.consent = consent.NewService(pool, f.contacts, "http://acme.test", "en", settingsSvc)
	f.Service = messages.NewService(pool, jobs, f.contacts, f.templates, f.consent, settingsSvc, nil, nil)
	return f
}

func setup(t *testing.T) fixture {
	t.Helper()
	f := setupEmpty(t)
	f.saveContact(t, contacts.Ref{ID: "usr_1", Email: new("ada@example.test"), Locale: new("fr")})
	f.saveTemplate(t, "invoice_paid", map[string]templates.Content{
		"en": {Subject: "Paid", HTML: "{{ total }}"},
		"fr": {Subject: "Payée", HTML: "{{ total }}"},
	})
	return f
}

func (f fixture) saveContact(t *testing.T, ref contacts.Ref) {
	t.Helper()
	if _, err := f.contacts.Save(t.Context(), ref); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) saveTemplate(t *testing.T, name string, locales map[string]templates.Content) {
	t.Helper()
	if _, err := f.templates.Save(t.Context(), templates.Template{Name: name, Locales: locales}); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) exec(t *testing.T, sql string) {
	t.Helper()
	if _, err := f.pool.Exec(t.Context(), sql); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) send(t *testing.T, in messages.Input) messages.Message {
	t.Helper()
	m, err := f.Send(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}

	return m
}

func (f fixture) get(t *testing.T, id string) messages.Detail {
	t.Helper()
	m, err := f.Get(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return m
}

func (f fixture) list(t *testing.T, filter messages.Filter) db.Page[messages.Message] {
	t.Helper()
	page, err := f.List(t.Context(), filter)
	if err != nil {
		t.Fatal(err)
	}

	return page
}

func (f fixture) suppressions(t *testing.T, reason, search, after string, limit int32) db.Page[messages.Suppression] {
	t.Helper()
	page, err := f.Suppressions(t.Context(), "email", reason, search, after, limit)
	if err != nil {
		t.Fatal(err)
	}

	return page
}

func (f fixture) work(t *testing.T, id string, send sender, done func(messages.Detail) bool) messages.Detail {
	t.Helper()
	workers := river.NewWorkers()
	river.AddWorker(workers, messages.NewWorker(f.pool, map[string]delivery.Sender{delivery.Email: send}, nil))
	river.AddWorker(workers, &messages.Recorder{Messages: f.Service})
	jobs, err := river.NewClient(riverpgxv5.New(f.pool), &river.Config{
		Workers: workers,
		Queues: map[string]river.QueueConfig{
			messages.Queue:      {MaxWorkers: 5},
			messages.EventQueue: {MaxWorkers: 5},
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

	for range 200 {
		m := f.get(t, id)
		if done(m) {
			return m
		}

		time.Sleep(25 * time.Millisecond)
	}

	t.Fatal("the message was not handled")
	return messages.Detail{}
}

func hasStatus(status string) func(messages.Detail) bool {
	return func(m messages.Detail) bool { return m.Status == status }
}

func hasError(m messages.Detail) bool { return m.Error != nil }

func TestSend(t *testing.T) {
	f := setup(t)
	in := messages.Input{
		Key:       "inv_1",
		ReplyTo:   messages.Addresses{"help@acme.test"},
		ContactID: "usr_1",
		Template:  "invoice_paid",
		Data:      map[string]any{"total": 12},
	}
	m := f.send(t, in)
	if again := f.send(t, in); again.ID != m.ID {
		t.Fatal("the same key created two messages")
	}

	changed := in
	changed.Data = map[string]any{"total": 13}
	if _, err := f.Send(t.Context(), changed); err == nil {
		t.Fatal("the key was reused with a different request")
	}

	sent := 0
	got := f.work(t, m.ID, func(e delivery.Message) error {
		sent++
		if e.ID != m.ID || e.Subject != "Payée" || e.HTML != "12" {
			t.Errorf("got the wrong content: %+v", e)
		}

		if e.From != "Acme <hello@acme.test>" ||
			!slices.Equal(e.To, []string{"ada@example.test"}) ||
			!slices.Equal(e.ReplyTo, []string{"help@acme.test"}) {
			t.Errorf("got the wrong addresses: %+v", e)
		}

		return nil
	}, hasStatus(delivery.Sent))
	if sent != 1 || got.Type != "invoice_paid" || got.SentAt == nil || got.HTML == nil {
		t.Fatalf("sent %d, got %+v", sent, got)
	}
}

func TestSubjectIsOneLine(t *testing.T) {
	f := setup(t)
	m := f.send(t, messages.Input{
		To:      messages.Addresses{"ada@example.test"},
		Subject: "Hi Ada\r\nBcc: eve@example.test\x1b\u0085 !",
		Text:    "a",
	})
	f.work(t, m.ID, func(e delivery.Message) error {
		if e.Subject != "Hi Ada Bcc: eve@example.test !" {
			t.Errorf("got %q", e.Subject)
		}

		return nil
	}, hasStatus(delivery.Sent))
}

func TestContactMessages(t *testing.T) {
	f := setupEmpty(t)
	save := func(id, email string) {
		t.Helper()
		f.saveContact(t, contacts.Ref{ID: id, Email: &email})
	}
	save("usr_1", "ada@example.test")
	before := f.send(t, messages.Input{ContactID: "usr_1", Subject: "a", Text: "b"})
	save("usr_1", "ada@acme.test")
	save("usr_2", "ada@acme.test")
	f.send(t, messages.Input{ContactID: "usr_2", Subject: "a", Text: "b"})
	f.send(t, messages.Input{To: messages.Addresses{"ada@example.test"}, Subject: "a", Text: "b"})
	after := f.send(t, messages.Input{To: messages.Addresses{"ada@acme.test"}, Subject: "a", Text: "b"})
	if after.Contact != nil {
		t.Fatalf("got the contact %+v for a new message", after.Contact)
	}

	p := f.list(t, messages.Filter{Contact: "usr_1"})
	if len(p.Data) != 2 || p.Data[0].ID != after.ID || p.Data[1].ID != before.ID {
		t.Fatalf("got %+v", p)
	}

	if p.Data[1].Contact == nil {
		t.Fatal("the listed message has no contact")
	}

	contact := f.get(t, before.ID).Contact
	if contact == nil || contact.ID != "usr_1" || *contact.Email != "ada@acme.test" {
		t.Fatalf("got the wrong contact: %+v", contact)
	}

	if p.Data[0].Contact != nil {
		t.Fatalf("got %+v for an address of two contacts", p.Data[0].Contact)
	}

	save("usr_2", "eve@acme.test")
	contact = f.get(t, after.ID).Contact
	if contact == nil || contact.ID != "usr_1" {
		t.Fatalf("got the wrong contact for an address: %+v", contact)
	}
}

func TestBodyIsDropped(t *testing.T) {
	f := setup(t)
	m := f.send(t, messages.Input{
		Type:     "sign_in",
		To:       messages.Addresses{"ada@example.test"},
		Subject:  "Sign in",
		Text:     "secret link",
		KeepBody: new(false),
	})
	if d := f.get(t, m.ID); d.Text != nil {
		t.Fatalf("the body is readable while queued: %+v", d)
	}

	f.work(t, m.ID, func(e delivery.Message) error {
		if e.Text != "secret link" {
			t.Errorf("got %q", e.Text)
		}

		return nil
	}, hasStatus(delivery.Sent))

	var bodies int
	if err := f.pool.QueryRow(t.Context(), "select count(*) from message_bodies").Scan(&bodies); err != nil {
		t.Fatal(err)
	}

	if bodies != 0 {
		t.Fatalf("%d bodies left", bodies)
	}
}

func TestFailures(t *testing.T) {
	f := setup(t)
	in := messages.Input{Type: "alert", To: messages.Addresses{"ada@example.test"}, Subject: "a", Text: "b"}

	rejected := f.send(t, in)
	calls := 0
	d := f.work(t, rejected.ID, func(delivery.Message) error {
		calls++
		return delivery.RejectedError{Err: errors.New("not verified")}
	}, hasStatus(delivery.Failed))
	if calls != 1 || *d.Error != "not verified" {
		t.Fatalf("%d calls, got %+v", calls, d)
	}

	retried := f.send(t, in)
	d = f.work(t, retried.ID, func(delivery.Message) error {
		return errors.New("quota exceeded")
	}, hasError)
	if d.Status != messages.Queued {
		t.Fatalf("got %+v", d)
	}

	throttled := f.send(t, in)
	f.work(t, throttled.ID, func(delivery.Message) error {
		return delivery.ThrottledError{Err: errors.New("rate exceeded"), Wait: 10 * time.Second}
	}, hasError)
	time.Sleep(200 * time.Millisecond)

	states := map[string]string{}
	rows, err := f.pool.Query(t.Context(), "select args->>'message_id', state::text from river_job")
	if err != nil {
		t.Fatal(err)
	}

	for rows.Next() {
		var id, state string
		if err := rows.Scan(&id, &state); err != nil {
			t.Fatal(err)
		}

		states[id] = state
	}

	willRetry := states[retried.ID] == "retryable" || states[retried.ID] == "available"
	if states[throttled.ID] != "scheduled" || states[rejected.ID] != "cancelled" || !willRetry {
		t.Fatalf("got %v", states)
	}
}

func TestQueue(t *testing.T) {
	f := setup(t)
	m := f.send(t, messages.Input{Type: "alert", To: messages.Addresses{"ada@example.test"}, Subject: "a", Text: "b"})
	f.work(t, m.ID, accept, func(d messages.Detail) bool { return d.SentAt != nil })
	at := time.Now().UTC().Truncate(time.Millisecond)
	err := f.QueueEvents(t.Context(), []delivery.Event{{
		MessageID:  m.ID,
		Type:       delivery.Bounced,
		Recipient:  "ada@example.test",
		Detail:     "550",
		Suppress:   true,
		OccurredAt: at,
	}})
	if err != nil {
		t.Fatal(err)
	}

	d := f.work(t, m.ID, accept, hasStatus(delivery.Bounced))
	if e := d.Events[len(d.Events)-1]; e.Recipient != "ada@example.test" || e.Detail != "550" || !e.OccurredAt.Equal(at) {
		t.Fatalf("got %+v", e)
	}
}

func TestRecord(t *testing.T) {
	f := setup(t)
	in := messages.Input{Type: "alert", To: messages.Addresses{"ada@example.test"}, Subject: "a", Text: "b"}
	m := f.send(t, in)
	at := time.Now().UTC().Truncate(time.Millisecond)
	record := func(e delivery.Event) {
		t.Helper()
		e.MessageID = m.ID
		if err := f.RecordEvent(t.Context(), e); err != nil {
			t.Fatal(err)
		}
	}

	record(delivery.Event{Type: delivery.Clicked, Bot: true, OccurredAt: at.Add(time.Second)})
	record(delivery.Event{Type: delivery.Opened, OccurredAt: at.Add(time.Second)})
	record(delivery.Event{Type: delivery.Delivered, OccurredAt: at})
	record(delivery.Event{Type: delivery.Delivered, OccurredAt: at})
	d := f.get(t, m.ID)
	if d.Status != delivery.Delivered || !d.DeliveredAt.Equal(at) || len(d.Events) != 3 {
		t.Fatalf("got %+v", d)
	}

	if d.OpenedAt == nil || d.ClickedAt != nil {
		t.Fatalf("got %+v", d)
	}

	record(delivery.Event{
		Type:       delivery.Bounced,
		Detail:     "550 " + rand.Text() + strings.Repeat(rand.Text(), 200),
		Recipient:  "ada@example.test",
		Suppress:   true,
		OccurredAt: at.Add(time.Minute),
	})
	next := f.send(t, in)
	d = f.work(t, next.ID, func(delivery.Message) error {
		t.Error("sent to a suppressed address")
		return nil
	}, hasStatus(delivery.Suppressed))
	if d.SentAt != nil {
		t.Fatalf("got %+v", d)
	}

	stats, err := f.Stats(t.Context(), 7, "")
	if err != nil {
		t.Fatal(err)
	}

	if len(stats) != 1 || stats[0].Total != 2 {
		t.Fatalf("got %+v", stats)
	}

	if stats[0].Bounced != 1 || stats[0].Suppressed != 1 || stats[0].Delivered != 1 {
		t.Fatalf("got %+v", stats)
	}

	for source, want := range map[string]int{"api": 1, "journey": 0, "broadcast": 0} {
		if stats, err := f.Stats(t.Context(), 7, source); err != nil || len(stats) != want {
			t.Fatalf("got %+v for %s, %v", stats, source, err)
		}
	}

	activity, err := f.Activity(t.Context(), 1, "Asia/Kolkata", "", "")
	if err != nil {
		t.Fatal(err)
	}

	last := activity[len(activity)-1]
	if len(activity) != 25 || last.Bounced != 1 || last.Suppressed != 1 || last.At.Minute() != 30 {
		t.Fatalf("got %+v", activity)
	}

	if _, err := f.Activity(t.Context(), 1, "Mars/Olympus", "", ""); err == nil {
		t.Fatal("accepted an unknown timezone")
	}

	for source, want := range map[string]int{"broadcast": 0, "api": 2} {
		if p := f.list(t, messages.Filter{Source: source}); len(p.Data) != want {
			t.Fatalf("got %+v for %s", p, source)
		}
	}

	p := f.suppressions(t, "", "DA@exam", "", 50)
	if len(p.Data) != 1 || p.Data[0].Email != "ada@example.test" || p.HasMore {
		t.Fatalf("got %+v", p)
	}

	if err := f.Unsuppress(t.Context(), "Ada@example.test"); err != nil {
		t.Fatal(err)
	}

	record(delivery.Event{
		Type:       delivery.Complained,
		Recipient:  "ada@example.test",
		Suppress:   true,
		OccurredAt: at.Add(time.Hour),
	})
	if err := f.Unsuppress(t.Context(), "ada@example.test"); err != nil {
		t.Fatal("a complaint did not suppress the recipient")
	}

	m.ID = "01890000-0000-7000-8000-000000000000"
	record(delivery.Event{Type: delivery.Delivered, OccurredAt: at})
}

func TestList(t *testing.T) {
	f := setup(t)
	var ids []string
	for _, to := range []string{"a@example.test", "b@example.test", "a@example.test"} {
		m := f.send(t, messages.Input{Type: "alert", To: messages.Addresses{to}, Subject: "a", Text: "b"})
		ids = append(ids, m.ID)
	}

	for _, c := range []struct {
		filter messages.Filter
		want   []string
		more   bool
	}{
		{messages.Filter{}, []string{ids[2], ids[1], ids[0]}, false},
		{messages.Filter{Recipient: "A@example.test"}, []string{ids[2], ids[0]}, false},
		{messages.Filter{After: ids[2], Limit: 1}, []string{ids[1]}, true},
		{messages.Filter{Status: delivery.Failed}, nil, false},
	} {
		page := f.list(t, c.filter)
		var got []string
		for _, m := range page.Data {
			got = append(got, m.ID)
		}

		if !slices.Equal(got, c.want) || page.HasMore != c.more {
			t.Errorf("%+v: got %v, more %v", c.filter, got, page.HasMore)
		}
	}
}

func TestRecipients(t *testing.T) {
	f := setup(t)
	if _, err := f.Suppress(t.Context(), "Audit@acme.test"); err != nil {
		t.Fatal(err)
	}

	m := f.send(t, messages.Input{
		From:     "متجر <shop@acme.test>",
		To:       messages.Addresses{"Ada <Ada@example.test>"},
		Cc:       messages.Addresses{"partners@acme.test"},
		Bcc:      messages.Addresses{"audit@acme.test"},
		Subject:  "a",
		HTML:     `<img src="cid:logo">`,
		Headers:  map[string]string{"X-Entity-Ref-ID": "1"},
		Metadata: map[string]string{"order_id": "1042"},
		Attachments: []delivery.Attachment{
			{Filename: "invoice.pdf", Content: []byte("pdf")},
			{Filename: "logo.png", Content: []byte("png"), ContentID: "logo"},
		},
	})
	d := f.work(t, m.ID, func(e delivery.Message) error {
		if !slices.Equal(e.To, []string{"Ada <Ada@example.test>"}) {
			t.Errorf("to = %v", e.To)
		}

		if !slices.Equal(e.Cc, []string{"partners@acme.test"}) || len(e.Bcc) != 0 {
			t.Errorf("cc = %v, bcc = %v", e.Cc, e.Bcc)
		}

		if e.Headers["X-Entity-Ref-ID"] != "1" {
			t.Errorf("headers = %v", e.Headers)
		}

		if len(e.Attachments) != 2 ||
			e.Attachments[0].ContentType != "application/pdf" ||
			string(e.Attachments[1].Content) != "png" {
			t.Errorf("attachments = %+v", e.Attachments)
		}

		return nil
	}, hasStatus(delivery.Sent))
	if len(d.Events) != 1 || d.Events[0].Recipient != "audit@acme.test" {
		t.Fatalf("events = %+v", d.Events)
	}

	if len(d.Attachments) != 2 || d.Attachments[0].Size != 3 || d.Metadata["order_id"] != "1042" {
		t.Fatalf("got %+v", d)
	}

	for _, e := range []delivery.Event{
		{Type: delivery.Bounced, Recipient: "partners@acme.test", Suppress: true},
		{Type: delivery.Delivered, Recipient: "ada@example.test"},
	} {
		e.MessageID = m.ID
		e.OccurredAt = time.Now()
		if err := f.RecordEvent(t.Context(), e); err != nil {
			t.Fatal(err)
		}
	}

	d = f.get(t, m.ID)
	if d.Status != delivery.Delivered || d.Error != nil || len(d.Events) != 3 {
		t.Fatalf("a bounced cc changed the status: %+v", d)
	}

	p := f.suppressions(t, "", "", "", 1)
	if len(p.Data) != 1 || p.Data[0].Email != "partners@acme.test" || !p.HasMore {
		t.Fatalf("the newest one is not first: %+v", p)
	}

	p = f.suppressions(t, "", "", "partners@acme.test", 50)
	if len(p.Data) != 1 || p.Data[0].Email == "partners@acme.test" || p.HasMore {
		t.Fatalf("got the wrong second page: %+v", p)
	}

	if p := f.suppressions(t, "complained", "partners", "", 50); len(p.Data) != 0 {
		t.Fatalf("the reason is ignored: %+v", p)
	}

	for filter, want := range map[string]int{"order_id:1042": 1, "order_id:1": 0} {
		p := f.list(t, messages.Filter{Metadata: filter, Recipient: "partners@acme.test"})
		if len(p.Data) != want {
			t.Errorf("%s: got %+v", filter, p)
		}
	}
}

func TestInvalid(t *testing.T) {
	f := setup(t)
	many := make(messages.Addresses, 50)
	for i := range many {
		many[i] = "ada@example.test"
	}

	for name, change := range map[string]func(*messages.Input){
		"recipients":      func(in *messages.Input) { in.Cc = many },
		"cc":              func(in *messages.Input) { in.Cc = messages.Addresses{"ada"} },
		"from":            func(in *messages.Input) { in.From = "ada@example.test\r\nBcc: eve@example.test" },
		"reserved header": func(in *messages.Input) { in.Headers = map[string]string{"BCC": "eve@example.test"} },
		"header value":    func(in *messages.Input) { in.Headers = map[string]string{"X-A": "a\r\nBcc: eve@example.test"} },
		"metadata key":    func(in *messages.Input) { in.Metadata = map[string]string{"order id": "1"} },
		"send_at":         func(in *messages.Input) { in.SendAt = new(time.Now().AddDate(0, 0, 31)) },
		"filename": func(in *messages.Input) {
			in.Attachments = []delivery.Attachment{{Filename: "a/b", Content: []byte("a")}}
		},
		"empty file": func(in *messages.Input) { in.Attachments = []delivery.Attachment{{Filename: "a.pdf"}} },
	} {
		in := messages.Input{To: messages.Addresses{"ada@example.test"}, Subject: "a", Text: "b"}
		change(&in)
		if _, err := f.Send(t.Context(), in); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestSchedule(t *testing.T) {
	f := setup(t)
	in := messages.Input{
		To:      messages.Addresses{"ada@example.test"},
		Subject: "a",
		Text:    "b",
		SendAt:  new(time.Now().Add(time.Hour)),
	}
	cancelled := f.send(t, in)
	m := f.send(t, in)
	if got, err := f.Cancel(t.Context(), cancelled.ID); err != nil || got.Status != messages.Cancelled {
		t.Fatalf("got %+v %v", got, err)
	}

	f.exec(t, "update river_job set state = 'available', scheduled_at = now()")

	calls := 0
	f.work(t, m.ID, func(e delivery.Message) error {
		calls++
		if e.ID != m.ID {
			t.Error("a cancelled message was sent")
		}

		return nil
	}, hasStatus(delivery.Sent))
	if _, err := f.Cancel(t.Context(), m.ID); err == nil || calls != 1 {
		t.Fatalf("a sent message was cancelled, %d calls", calls)
	}
}

func TestTopic(t *testing.T) {
	f := setupEmpty(t)
	f.saveContact(t, contacts.Ref{ID: "usr_1", Email: new("ada@example.test")})
	for name, content := range map[string]templates.Content{
		"news":    {Subject: "News", HTML: "{{ unsubscribe_url }}"},
		"no_link": {Subject: "News", HTML: "News"},
		"receipt": {Subject: "Receipt", HTML: "{{ preferences_url }}"},
	} {
		f.saveTemplate(t, name, map[string]templates.Content{"en": content})
	}

	_, err := f.consent.SaveTopic(t.Context(), consent.Topic{
		Name:    "product",
		Default: "subscribed",
		Locales: map[string]consent.Label{"en": {Title: "Product"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	receipt := f.send(t, messages.Input{ContactID: "usr_1", Template: "receipt"})
	f.work(t, receipt.ID, func(e delivery.Message) error {
		if !strings.HasPrefix(e.HTML, "http://acme.test/preferences/") || strings.Contains(e.HTML, "topic") {
			t.Errorf("got %+v", e)
		}

		if e.Headers["List-Unsubscribe"] != "" {
			t.Errorf("headers = %v", e.Headers)
		}

		return nil
	}, hasStatus(delivery.Sent))

	for _, bad := range []messages.Input{
		{ContactID: "usr_1", Template: "news", Topic: "nope"},
		{ContactID: "usr_1", Template: "no_link", Topic: "product"},
		{ContactID: "usr_1", Template: "receipt", Topic: "product"},
		{To: messages.Addresses{"ada@example.test"}, Template: "receipt"},
		{To: messages.Addresses{"ada@example.test"}, Template: "news", Topic: "product"},
		{ContactID: "usr_1", Subject: "a", Text: "b", Topic: "product"},
		{ContactID: "usr_1", Template: "news", Topic: "product", Cc: messages.Addresses{"bob@example.test"}},
		{
			ContactID: "usr_1",
			Template:  "news",
			Topic:     "product",
			Headers:   map[string]string{"list-unsubscribe": "<https://acme.test>"},
		},
	} {
		if _, err := f.Send(t.Context(), bad); err == nil {
			t.Errorf("accepted %+v", bad)
		}
	}

	news := messages.Input{ContactID: "usr_1", Template: "news", Topic: "product"}
	f.work(t, f.send(t, news).ID, func(e delivery.Message) error {
		if !strings.HasPrefix(e.HTML, "http://acme.test/preferences/") {
			t.Errorf("got %+v", e)
		}

		if e.Headers["List-Unsubscribe"] != "<"+e.HTML+">" ||
			e.Headers["List-Unsubscribe-Post"] != "List-Unsubscribe=One-Click" {
			t.Errorf("headers = %v", e.Headers)
		}

		return nil
	}, hasStatus(delivery.Sent))

	f.saveContact(t, contacts.Ref{ID: "usr_2", Email: new("ada@example.test")})
	for _, c := range []struct {
		contact string
		change  consent.Change
	}{
		{"usr_2", consent.Change{Topics: map[string]bool{"product": false}}},
		{"usr_2", consent.Change{Unsubscribed: new(true), Topics: map[string]bool{"product": true}}},
		{"usr_1", consent.Change{Topics: map[string]bool{"product": false}}},
		{"usr_1", consent.Change{Unsubscribed: new(true), Topics: map[string]bool{"product": true}}},
	} {
		m := f.send(t, news)
		if _, err := f.consent.Update(t.Context(), c.contact, c.change); err != nil {
			t.Fatal(err)
		}

		got := f.work(t, m.ID, func(delivery.Message) error {
			t.Error("sent to an unsubscribed contact")
			return nil
		}, hasStatus(delivery.Suppressed))
		if *got.Error != "unsubscribed" {
			t.Fatalf("got %+v", got)
		}

		resubscribe := consent.Change{Unsubscribed: new(false), Topics: map[string]bool{"product": true}}
		if _, err := f.consent.Update(t.Context(), c.contact, resubscribe); err != nil {
			t.Fatal(err)
		}
	}
}

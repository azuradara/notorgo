package journeys_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/templates"
	"github.com/azuradara/notorgo/internal/whatsapp"
)

func TestMessageError(t *testing.T) {
	f := setup(t)
	id := f.publish(t, example)
	created := event("ada", "store_created", "a")
	created.Contact.Email = nil
	f.track(t, created)
	runs := f.runs(t, id, "ada")
	if len(runs) != 1 || trail(runs[0]) != "active: welcome activated" {
		t.Fatalf("got %+v", runs)
	}

	if got := runs[0].Steps[0].Error; got == nil || *got != "no email address to send to" {
		t.Errorf("got %+v", runs[0].Steps[0])
	}
}

func TestMarketingGap(t *testing.T) {
	f := setup(t)
	f.exec(t, "UPDATE settings SET marketing_gap_hours = 24")

	const tips = `{"trigger":{"event":{"name":"order"}},"exit":{"event":{"name":"refund"}},"steps":[{"id":"tips","send":{"template":"welcome","topic":"tips"}%s}]}`
	const unpaid = `,"only_if":{"not":{"event":{"name":"paid"}}}`
	first := f.publish(t, fmt.Sprintf(tips, unpaid))
	second := f.publish(t, fmt.Sprintf(tips, unpaid))
	f.publish(t, `{"trigger":{"event":{"name":"order"}},"steps":[{"id":"receipt","send":{"template":"reminder"}}]}`)
	f.publish(t, `{"trigger":{"event":{"name":"alert"}},"steps":[{"id":"now","send":{"template":"welcome","topic":"tips","right_away":true}}]}`)
	contactIDs := []string{"ada", "bob", "cleo", "dan"}
	f.track(t, events("order", contactIDs...)...)
	count := func(contact, template string) int {
		t.Helper()
		page, err := f.messagesSvc.List(t.Context(), messages.Filter{Recipient: contact + "@example.test", Type: template})
		if err != nil {
			t.Fatal(err)
		}

		return len(page.Data)
	}
	want := func(contact string, marketing int) {
		t.Helper()
		if got := count(contact, "welcome"); got != marketing {
			t.Errorf("%s got %d marketing emails, want %d", contact, got, marketing)
		}
	}
	for _, id := range contactIDs {
		want(id, 1)
		if got := count(id, "reminder"); got != 1 {
			t.Errorf("%s got %d receipts", id, got)
		}
	}

	f.track(t, event("bob", "paid", "a"), event("cleo", "refund", "a"), event("dan", "alert", "a"))
	want("dan", 2)
	f.skip(t)
	want("ada", 1)

	f.exec(t, "UPDATE messages SET created_at = now() - interval '25 hours' WHERE contact_id IN (SELECT id FROM contacts WHERE external_id <> 'dan')")
	f.skip(t)
	want("ada", 2)
	want("bob", 1)
	want("cleo", 1)
	want("dan", 2)
	for contact, trails := range map[string]string{
		"ada":  "completed: tips completed: tips",
		"bob":  "completed: tips completed: tips",
		"cleo": "completed: tips exited: tips",
		"dan":  "active: tips completed: tips",
	} {
		got := []string{trail(f.runs(t, first, contact)[0]), trail(f.runs(t, second, contact)[0])}
		slices.Sort(got)
		if strings.Join(got, " ") != trails {
			t.Errorf("%s: got %v, want %s", contact, got, trails)
		}
	}
}

func TestSharedAddress(t *testing.T) {
	f := setup(t)
	journey := func(frequency string) string {
		return f.publish(t, `{"trigger":{"event":{"name":"order"}},"frequency":`+frequency+`,"steps":[{"id":"tips","send":{"template":"welcome","topic":"tips"}},{"id":"receipt","send":{"template":"reminder"}}]}`)
	}
	ids := []string{
		journey(`{"type":"once"}`),
		journey(`{"type":"interval","days":7}`),
		journey(`{"type":"always"}`),
	}
	order := func(contact, email string) {
		t.Helper()
		e := event(contact, "order", "a")
		e.Contact.Email = &email
		if err := f.contactsSvc.Track(t.Context(), e); err != nil {
			t.Fatal(err)
		}
	}
	want := func(step string, counts ...int) {
		t.Helper()
		f.settle(t)
		for i, id := range ids {
			page, err := f.messagesSvc.List(t.Context(), messages.Filter{
				Journey:   id,
				Type:      "welcome",
				Recipient: "shared@example.test",
			})
			if err != nil || len(page.Data) != counts[i] {
				t.Errorf("%s, journey %d: got %d messages, %v, want %d", step, i, len(page.Data), err, counts[i])
			}
		}
	}

	for _, contact := range []string{"ada", "bob", "cleo"} {
		order(contact, "shared@example.test")
	}

	order("dan", "dan@example.test")
	want("together", 1, 1, 3)
	everyone := "ada completed: tips receipt, bob completed: tips receipt, cleo completed: tips receipt, dan completed: tips receipt"
	if got := f.trails(t, ids[0]); got != everyone {
		t.Errorf("got %q", got)
	}

	j, err := f.Get(t.Context(), ids[0])
	if err != nil || j.Steps["tips"].Skipped != 2 || j.Steps["tips"].Errors != 0 || j.Steps["receipt"].Skipped != 0 {
		t.Errorf("got %+v, %v", j.Steps, err)
	}

	f.exec(t, "UPDATE messages SET created_at = now() - interval '8 days'")
	order("eve", "shared@example.test")
	want("8 days later", 1, 2, 4)

	f.exec(t, "UPDATE messages SET status = 'suppressed'")
	order("fay", "shared@example.test")
	want("after a suppressed message", 2, 3, 5)
}

func TestWhatsApp(t *testing.T) {
	f := setup(t)
	for _, q := range []string{
		`INSERT INTO whatsapp_numbers (name, phone, phone_number_id, account_id, token, app_secret) VALUES ('a', '+212500000000', '1', '1', '', ''), ('b', '+212500000001', '2', '1', '', '')`,
		`UPDATE settings SET marketing_gap_hours = 24, transactional_whatsapp = (SELECT id FROM whatsapp_numbers WHERE name = 'a'), marketing_whatsapp = (SELECT id FROM whatsapp_numbers WHERE name = 'b')`,
		`INSERT INTO whatsapp_templates (account_id, name, language, category, status, components) VALUES
			('1', 'promo', 'en', 'MARKETING', 'APPROVED', '[{"type":"BODY","text":"Hi {{name}}"}]'), ('1', 'receipt', 'en', 'UTILITY', 'APPROVED', '[{"type":"BODY","text":"Order {{1}}"}]')`,
	} {
		f.exec(t, q)
	}

	const flow = `{"trigger":{"event":{"name":"order"}},"steps":[
		{"id":"promo","whatsapp":{"template":"promo"%s,"data":{"name":"{{ contact.name | default: 'you' }}"}}},
		{"id":"receipt","whatsapp":{"template":"receipt","data":{"1":"{{ event.store_id }}"}}},
		{"id":"mail","send":{"template":"welcome","topic":"tips"}}
	]}`
	id := f.create(t, fmt.Sprintf(flow, ""))
	if _, err := f.Publish(t.Context(), id); err == nil || !strings.Contains(err.Error(), "category marketing") {
		t.Fatalf("got %v", err)
	}

	valid := fmt.Sprintf(flow, `,"topic":"tips"`)
	f.update(t, id, strings.Replace(valid, "{{ event.store_id }}", "{{ event.store_id", 1))
	if _, err := f.Publish(t.Context(), id); err == nil || !strings.Contains(err.Error(), "the Liquid of 1 is not valid") {
		t.Fatalf("got %v", err)
	}

	f.publish(t, valid)
	whatsappSvc, err := whatsapp.NewService(
		f.pool, templates.NewService(f.pool, "en"), secretKey, "http://acme.test", "https://go.acme.test", "http://localhost:1",
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := whatsappSvc.DeleteTemplate(t.Context(), "promo", "en"); err == nil || !strings.Contains(err.Error(), "used in a journey") {
		t.Fatalf("got %v", err)
	}

	order := event("ada", "order", "a")
	order.Contact.Phone = new("+212600000001")
	f.track(t, order)
	page, err := f.messagesSvc.List(t.Context(), messages.Filter{Contact: "ada"})
	if err != nil || len(page.Data) != 2 {
		t.Fatalf("got %+v, %v", page, err)
	}

	for i, want := range []string{"+212500000000 Order a", "+212500000001 Hi you"} {
		m, err := f.messagesSvc.Get(t.Context(), page.Data[i].ID)
		if err != nil || m.From+" "+*m.Text != want {
			t.Fatalf("got %+v, %v, want %s", m, err, want)
		}
	}
}

package messages_test

import (
	"testing"

	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/messages"
)

func TestSendTest(t *testing.T) {
	f := setup(t)
	f.exec(t, "UPDATE settings SET marketing_from = 'Acme news <news@acme.test>', domains = '{example.test}'")
	f.exec(t, "INSERT INTO object_types (name, label) VALUES ('company', 'Companies')")
	f.exec(t, `INSERT INTO objects (type, external_id, attributes) VALUES ('company', 'globex', '{"name":"Globex"}')`)
	f.exec(t, `INSERT INTO relationships (contact_id, object_id, attributes)
		SELECT c.id, o.id, '{"role":"owner"}' FROM contacts c, objects o WHERE c.external_id = 'usr_1'`)

	to := messages.Addresses{"grace@example.test"}
	for name, c := range map[string]struct {
		in   messages.PreviewInput
		want delivery.Message
	}{
		"template": {
			in:   messages.PreviewInput{Template: "invoice_paid", ContactID: "usr_1", Data: map[string]any{"total": 12}},
			want: delivery.Message{From: "Acme <hello@acme.test>", Subject: "[Test] Payée", HTML: "12"},
		},
		"content": {
			in: messages.PreviewInput{
				Subject:   "Hi {{ contact.email }}",
				HTML:      "{{ unsubscribe_url }}",
				ContactID: "usr_1",
			},
			want: delivery.Message{
				From:      "Acme news <news@acme.test>",
				Subject:   "[Test] Hi ada@example.test",
				HTML:      "http://acme.test/preferences/preview?topic=preview",
				Marketing: true,
			},
		},
		"object": {
			in: messages.PreviewInput{
				Subject:   "{{ company.name }}",
				HTML:      "{{ company.id }} {{ company.missing }}{{ relationship.role }}",
				ContactID: "usr_1",
			},
			want: delivery.Message{From: "Acme <hello@acme.test>", Subject: "[Test] Globex", HTML: "globex owner"},
		},
		"example contact": {
			in: messages.PreviewInput{
				Subject: "Hi {{ contact.email }}",
				HTML:    "{{ contact.first_name | default: 'you' }}",
			},
			want: delivery.Message{From: "Acme <hello@acme.test>", Subject: "[Test] Hi ada@example.test", HTML: "you"},
		},
	} {
		m, err := f.SendTest(t.Context(), messages.TestInput{PreviewInput: c.in, To: to})
		if err != nil {
			t.Fatal(name, err)
		}

		f.work(t, m.ID, func(e delivery.Message) error {
			if e.To[0] != to[0] || e.From != c.want.From || len(e.Headers) > 0 {
				t.Errorf("%s: got %+v", name, e)
			}

			if e.Subject != c.want.Subject || e.HTML != c.want.HTML || e.Marketing != c.want.Marketing {
				t.Errorf("%s: got %+v", name, e)
			}

			return nil
		}, hasStatus(delivery.Sent))
	}

	for _, address := range []string{"grace@acme.test", "grace@mail.example.test", "grace@notexample.test"} {
		in := messages.TestInput{Subject: "a", Text: "b", To: messages.Addresses{to[0], address}}
		if _, err := f.SendTest(t.Context(), in); err == nil {
			t.Errorf("a test was sent to %s", address)
		}
	}

	if stats, err := f.Stats(t.Context(), 1, ""); err != nil || len(stats) != 0 {
		t.Errorf("tests are in the stats: %+v %v", stats, err)
	}

	for source, want := range map[string]int{"test": 4, "api": 0} {
		if page := f.list(t, messages.Filter{Source: source}); len(page.Data) != want {
			t.Errorf("%s: got %d messages", source, len(page.Data))
		}
	}
}

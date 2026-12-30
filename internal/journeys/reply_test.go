package journeys_test

import (
	"strings"
	"testing"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/segments"
)

func TestReply(t *testing.T) {
	f := setup(t)
	for _, q := range []string{
		`INSERT INTO whatsapp_numbers (name, phone, phone_number_id, account_id, token, app_secret) VALUES ('a', '+212500000000', '1', '1', '', '')`,
		`UPDATE settings SET marketing_whatsapp = (SELECT id FROM whatsapp_numbers)`,
		`INSERT INTO whatsapp_templates (account_id, name, language, category, status, components) VALUES ('1', 'offer', 'en', 'MARKETING', 'APPROVED', '[{"type":"BODY","text":"Come back?"}]')`,
		`INSERT INTO whatsapp_windows (phone, number_id, opened_at) SELECT '+212600000001', id, now() FROM whatsapp_numbers`,
	} {
		f.exec(t, q)
	}

	const flow = `{"trigger":{"event":{"name":"left"}},"steps":[
		{"id":"offer","whatsapp":{"template":"offer","topic":"tips"}},
		{"id":"answer","wait_until":{"max":{"amount":3,"unit":"days"},"paths":[
			{"id":"yes","conditions":{"event":{"name":"whatsapp_reply","where":[{"name":"text","operator":"eq","value":"Yes"},{"name":"step","operator":"eq","value":"offer"}]}},"steps":[
				{"id":"won","update":{"attributes":{"winback":"accepted"}}},
				{"id":"thanks","reply":{"text":"Welcome back {{ contact.name | default: 'you' }}"}}]},
			{"id":"no","conditions":{"event":{"name":"whatsapp_reply"}},"steps":[{"id":"lost","update":{"attributes":{"winback":"declined"}}}]}]}}]}`
	broken := f.create(t, strings.Replace(flow, "'you' }}", "'you'", 1))
	if _, err := f.Publish(t.Context(), broken); err == nil || !strings.Contains(err.Error(), "the Liquid of the text is not valid") {
		t.Fatalf("got %v", err)
	}

	id := f.publish(t, flow)
	for contact, phone := range map[string]string{"ada": "+212600000001", "bob": "+212600000002", "cleo": "+212600000003"} {
		left := event(contact, "left", "a")
		left.Contact.Phone = &phone
		f.track(t, left)
	}

	reply := func(contact, text string) contacts.EventInput {
		return contacts.EventInput{
			Contact: contacts.Ref{ID: contact},
			Name:    "whatsapp_reply",
			Data:    map[string]any{"text": text, "step": "offer"},
		}
	}
	f.track(t, reply("ada", "Yes"), reply("bob", "No, thanks"))
	if got := f.trails(t, id); got != "ada completed: offer answer won thanks, bob completed: offer answer lost, cleo active: offer answer" {
		t.Fatalf("got %s", got)
	}

	page, err := f.messagesSvc.List(t.Context(), messages.Filter{Contact: "ada", Type: "reply"})
	if err != nil || len(page.Data) != 1 || page.Data[0].Subject != "Welcome back you" {
		t.Fatalf("got %+v, %v", page, err)
	}

	accepted := segments.Condition{Attribute: &segments.Filter{Name: "winback", Operator: "eq", Value: "accepted"}}
	won, err := f.segmentsSvc.Preview(t.Context(), segments.Query{Conditions: &accepted})
	if err != nil || won.Count != 1 {
		t.Fatalf("got %+v, %v", won, err)
	}
}

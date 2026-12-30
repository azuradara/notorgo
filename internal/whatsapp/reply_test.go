package whatsapp_test

import (
	"fmt"
	"maps"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/azuradara/notorgo/internal/consent"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/whatsapp"
)

func inbound(id, number, content string, sentAt time.Time) string {
	return inboundFrom("212600000001", id, number, content, sentAt)
}

func inboundFrom(phone, id, number, content string, sentAt time.Time) string {
	const format = `{"metadata":{"phone_number_id":%q},"messages":[{"id":%q,"from":%q,"timestamp":"%d",%s}]}`
	return change("messages", fmt.Sprintf(format, number, id, phone, sentAt.Unix(), content))
}

func textContent(body string) string { return fmt.Sprintf(`"type":"text","text":{"body":%q}`, body) }

func TestReplies(t *testing.T) {
	f := setup(t)
	replies := func() []contacts.Event {
		t.Helper()
		list, err := f.contacts.Events(t.Context(), "usr_1", "whatsapp_reply", 10)
		if err != nil {
			t.Fatal(err)
		}

		return list
	}
	answer := messages.Input{Channel: delivery.WhatsApp, ContactID: "usr_1", Text: "Your plan is active."}
	refused := func(reason string) {
		t.Helper()
		if _, err := f.messages.Send(t.Context(), answer); err == nil || !strings.Contains(err.Error(), reason) {
			t.Fatalf("got %v", err)
		}
	}
	now := time.Now()

	refused("no WhatsApp message in the last 24 hours")
	f.webhook(t, inbound("in.0", "99", textContent("Hello"), now), appSecret, http.StatusOK)
	refused("no WhatsApp message in the last 24 hours")

	first := f.send(t, promo, delivery.Sent, "")
	f.send(t, shipped, delivery.Sent, "")
	if _, err := f.pool.Exec(t.Context(), "UPDATE messages SET provider_id = 'wamid.promo' WHERE id = $1", first.ID); err != nil {
		t.Fatal(err)
	}

	button := `"type":"button","context":{"id":"wamid.promo"},"button":{"text":"Yes, please","payload":"Yes, please"}`
	tap := inbound("in.1", "20", button, now)
	f.webhook(t, tap, appSecret, http.StatusOK)
	f.webhook(t, tap, appSecret, http.StatusOK)
	got := replies()
	want := map[string]any{"type": "button", "text": "Yes, please", "message_id": first.ID, "message_type": "promo"}
	if len(got) != 1 || !maps.Equal(got[0].Data, want) {
		t.Fatalf("got %+v, want %v", got, want)
	}

	for i, c := range []struct{ content, answered string }{
		{textContent("When?"), "order_shipped"},
		{`"context":{"id":"wamid.unknown"},` + textContent("Who?"), ""},
		{`"type":"image","image":{"caption":"Look"}`, "order_shipped"},
	} {
		sentAt := now.Add(time.Duration(i+1) * time.Second)
		f.webhook(t, inbound(fmt.Sprintf("in.%d", i+2), "20", c.content, sentAt), appSecret, http.StatusOK)
		got := replies()
		if kind, _ := got[0].Data["message_type"].(string); len(got) != i+2 || kind != c.answered {
			t.Fatalf("got %+v for %s", got, c.content)
		}
	}

	f.webhook(t, inbound("in.9", "20", `"type":"reaction","reaction":{"emoji":"+"}`, now), appSecret, http.StatusOK)
	if got := replies(); len(got) != 4 {
		t.Fatalf("got %+v", got)
	}

	form := `"type":"interactive","interactive":{"type":"nfm_reply","nfm_reply":{"name":"flow","body":"Sent",` +
		`"response_json":"{\"flow_token\":\"unused\",\"city\":\"Rabat\"}"}}`
	f.webhook(t, inbound("in.14", "20", form, now.Add(time.Minute)), appSecret, http.StatusOK)
	if data := replies()[0].Data; data["type"] != "form" || data["answer_city"] != "Rabat" || data["answer_flow_token"] != nil {
		t.Fatalf("got %+v", data)
	}

	f.send(t, answer, delivery.Sent, "")
	last := f.meta.sent[len(f.meta.sent)-1]
	text, _ := last.body["text"].(map[string]any)
	if last.path != "/20/messages" || last.body["type"] != "text" || text["body"] != answer.Text {
		t.Fatalf("got %+v", last)
	}

	f.webhook(t, inbound("in.10", "20", textContent("arrêt"), now), appSecret, http.StatusOK)
	refused("no WhatsApp message in the last 24 hours")
	f.send(t, promo, delivery.Suppressed, "unsubscribed")
	f.webhook(t, inbound("in.11", "20", textContent("S’abonner"), now), appSecret, http.StatusOK)
	f.send(t, promo, delivery.Sent, "")

	f.webhook(t, inbound("in.13", "20", textContent("Hi"), now), appSecret, http.StatusOK)
	f.send(t, answer, delivery.Sent, "")
	change := consent.Change{Channel: "whatsapp", Unsubscribed: new(true)}
	if _, err := f.consent.Update(t.Context(), "usr_1", change); err != nil {
		t.Fatal(err)
	}

	refused("no WhatsApp message in the last 24 hours")
	f.webhook(t, inbound("in.12", "20", textContent("Old"), now.Add(-25*time.Hour)), appSecret, http.StatusOK)
	refused("no WhatsApp message in the last 24 hours")
}

func TestUnknownNumbers(t *testing.T) {
	f := setup(t)
	const from = "212600000077"
	write := func(id, body string, sentAt time.Time) {
		t.Helper()
		f.webhook(t, inboundFrom(from, id, "20", textContent(body), sentAt), appSecret, http.StatusOK)
	}
	replies := func(want int) []messages.Message {
		t.Helper()
		page, err := f.messages.List(t.Context(), messages.Filter{Type: whatsapp.UnknownReply})
		if err != nil || len(page.Data) != want {
			t.Fatalf("got %+v, %v, want %d replies", page.Data, err, want)
		}

		return page.Data
	}
	now := time.Now()
	write("in.1", "Hello", now)
	replies(0)

	numbers, err := f.whatsapp.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	number, err := f.whatsapp.Update(t.Context(), numbers[1].ID, whatsapp.NumberConnection{
		Name:          numbers[1].Name,
		PhoneNumberID: numbers[1].PhoneNumberID,
		AccountID:     numbers[1].AccountID,
		AppID:         numbers[1].AppID,
		UnknownReply:  " Write to help@acme.test. ",
	})
	if err != nil || number.PhoneNumberID != "20" || number.UnknownReply != "Write to help@acme.test." {
		t.Fatalf("got %+v, %v", number, err)
	}

	write("in.2", "stop", now)
	write("in.3", "start", now)
	write("in.4", "Old", now.Add(-25*time.Hour))
	f.webhook(t, inbound("in.5", "20", textContent("Hello"), now), appSecret, http.StatusOK)
	replies(0)

	var both sync.WaitGroup
	for _, id := range []string{"in.6", "in.7"} {
		both.Go(func() { write(id, "Hello", now) })
	}

	both.Wait()
	write("in.8", "Anyone?", now)
	first := replies(1)[0]
	if first.To[0] != "+"+from || first.From != number.Phone || first.Contact != nil {
		t.Fatalf("got %+v", first)
	}

	f.work(t, first.ID, func(d messages.Detail) bool { return d.Status == delivery.Sent })
	last := f.meta.sent[len(f.meta.sent)-1]
	text, _ := last.body["text"].(map[string]any)
	if last.path != "/20/messages" || text["body"] != number.UnknownReply {
		t.Fatalf("got %+v", last)
	}

	yesterday := "UPDATE messages SET created_at = created_at - interval '25 hours', key = 'yesterday'"
	if _, err := f.pool.Exec(t.Context(), yesterday); err != nil {
		t.Fatal(err)
	}

	write("in.9", "Hello again", now)
	replies(2)
	var contacts int
	if err := f.pool.QueryRow(t.Context(), "SELECT count(*) FROM contacts").Scan(&contacts); err != nil || contacts != 1 {
		t.Fatalf("got %d contacts, %v", contacts, err)
	}
}

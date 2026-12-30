package whatsapp_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/azuradara/notorgo/internal/consent"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/messages"
)

func TestOptOut(t *testing.T) {
	f := setup(t)
	reply := func(text string) string {
		return change("messages", `{"messages":[{"from":"212600000001","type":"text","text":{"body":"`+text+`"}}]}`)
	}
	f.webhook(t, reply("STOP"), "other", http.StatusForbidden)
	f.webhook(t, reply("please do not stop"), appSecret, http.StatusOK)
	f.send(t, promo, delivery.Sent, "")

	f.webhook(t, reply("Stop."), appSecret, http.StatusOK)
	f.send(t, promo, delivery.Suppressed, "unsubscribed")
	f.send(t, shipped, delivery.Sent, "")
	if s, err := f.consent.Get(t.Context(), "usr_1", "whatsapp"); err != nil || s.UnsubscribedAt == nil {
		t.Fatalf("got %+v, %v", s, err)
	}

	if s, err := f.consent.Get(t.Context(), "usr_1", "email"); err != nil || s.UnsubscribedAt != nil {
		t.Fatalf("got %+v, %v", s, err)
	}

	f.webhook(t, reply("START"), appSecret, http.StatusOK)
	got := f.send(t, promo, delivery.Sent, "")
	status := func(name, more string) string {
		const format = `{"statuses":[{"id":"wamid.1","status":%q,"timestamp":"1798000000","recipient_id":"212600000001",` +
			`"recipient_user_id":"MA.1","biz_opaque_callback_data":%q%s}]}`
		return change("messages", fmt.Sprintf(format, name, got.ID, more))
	}
	f.webhook(t, status("read", ""), appSecret, http.StatusOK)
	read := f.work(t, got.ID, func(d messages.Detail) bool { return d.OpenedAt != nil })
	if read.Status != delivery.Delivered || read.DeliveredAt == nil {
		t.Fatalf("got %+v", read.Message)
	}

	prefer := func(value string) string {
		const format = `{"user_preferences":[{"user_id":"MA.1","category":"marketing_messages","value":%q,"timestamp":1798000000}]}`
		return change("user_preferences", fmt.Sprintf(format, value))
	}
	f.webhook(t, prefer("stop"), appSecret, http.StatusOK)
	f.send(t, promo, delivery.Suppressed, "unsubscribed")
	f.webhook(t, prefer("resume"), appSecret, http.StatusOK)
	got = f.send(t, promo, delivery.Sent, "")

	stopped := `,"errors":[{"code":131050,"title":"Stopped","error_data":{"details":"The recipient stopped marketing messages."}}]`
	f.webhook(t, status("failed", stopped), appSecret, http.StatusOK)
	failed := f.work(t, got.ID, func(d messages.Detail) bool { return d.Status == delivery.Failed })
	if *failed.Error != "The recipient stopped marketing messages. (131050)" {
		t.Fatalf("got %s", *failed.Error)
	}

	f.send(t, promo, delivery.Suppressed, "unsubscribed")
	if _, err := f.consent.Update(t.Context(), "usr_1", consent.Change{
		Channel:      "whatsapp",
		Unsubscribed: new(false),
		Topics:       map[string]bool{"news": true},
	}); err != nil {
		t.Fatal(err)
	}

	f.meta.refuse = `{"error":{"message":"Stopped","code":131050}}`
	f.send(t, promo, delivery.Failed, "131050")
	f.meta.refuse = ""
	f.send(t, promo, delivery.Suppressed, "unsubscribed")
	f.webhook(t, reply("unstop"), appSecret, http.StatusOK)
	f.send(t, promo, delivery.Sent, "")
	if _, err := f.contacts.Save(t.Context(), contacts.Ref{ID: "usr_2", Phone: new(ada)}); err != nil {
		t.Fatal(err)
	}

	if _, err := f.consent.Update(t.Context(), "usr_2", consent.Change{
		Channel: "whatsapp",
		Topics:  map[string]bool{"news": false},
	}); err != nil {
		t.Fatal(err)
	}

	f.send(t, promo, delivery.Suppressed, "unsubscribed")
	if _, err := f.messages.Suppress(t.Context(), ada); err != nil {
		t.Fatal(err)
	}

	f.send(t, shipped, delivery.Suppressed, "blocked: manual")
}

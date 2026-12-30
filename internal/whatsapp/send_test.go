package whatsapp_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/messages"
)

var (
	shipped = messages.Input{
		ContactID: "usr_1",
		Template:  "order_shipped",
		Data:      map[string]any{"header": 1042, "name": "Ada\n Lovelace", "button_2": "t/1042"},
	}
	promo = messages.Input{
		ContactID: "usr_1",
		Template:  "promo",
		Topic:     "news",
		Data:      map[string]any{"header": "https://acme.test/a.png", "1": "{{ contact.id }}"},
	}
)

func TestSplit(t *testing.T) {
	f := setup(t)
	list, err := f.whatsapp.Templates(t.Context())
	if err != nil || len(list) != 3 || list[0].Marketing || !list[2].Marketing {
		t.Fatalf("got %+v, %v", list, err)
	}

	if variables := fmt.Sprint(list[0].Variables); variables != "[button_2 header name]" {
		t.Fatalf("got the variables %s", variables)
	}

	got := f.send(t, shipped, delivery.Sent, "")
	call := f.meta.sent[0]
	if call.path != "/10/messages" || call.body["to"] != ada || call.body["biz_opaque_callback_data"] != got.ID {
		t.Fatalf("got %+v", call)
	}

	want := `{"components":[` +
		`{"parameters":[{"text":"1042","type":"text"}],"type":"header"},` +
		`{"parameters":[{"parameter_name":"name","text":"Ada Lovelace","type":"text"}],"type":"body"},` +
		`{"index":"1","parameters":[{"text":"t/1042","type":"text"}],"sub_type":"url","type":"button"}` +
		`],"language":{"code":"en_US"},"name":"order_shipped"}`
	if body, err := json.Marshal(call.body["template"]); err != nil || string(body) != want {
		t.Fatalf("got %s, %v", body, err)
	}

	text := "Order 1042\n\nHi Ada Lovelace, it left. Bye Ada Lovelace\n\n[Thanks]\n\n[Track] https://acme.test/t/1042"
	if got.Channel != "whatsapp" || *got.Text != text {
		t.Fatalf("got %+v with %q", got.Message, *got.Text)
	}

	got = f.send(t, promo, delivery.Sent, "")
	if f.meta.sent[1].path != "/20/marketing_messages" || !strings.HasSuffix(*got.Text, "Promo {{ contact.id }}") {
		t.Fatalf("got %+v with %q", f.meta.sent[1], *got.Text)
	}

	for want, input := range map[string]messages.Input{
		"is in the category marketing and cannot be used for a transactional message": {
			ContactID: "usr_1", Template: "promo", Data: promo.Data,
		},
		"is in the category utility and cannot be used for a marketing message": {
			ContactID: "usr_1", Template: "order_shipped", Topic: "news", Data: shipped.Data,
		},
		"is in the category authentication": {
			ContactID: "usr_1", Template: "code",
		},
		"button_2 is missing in data": {
			ContactID: "usr_1", Template: "order_shipped", Data: map[string]any{"header": 1, "name": "Ada"},
		},
		"name is empty": {
			ContactID: "usr_1", Template: "order_shipped", Data: map[string]any{"header": 1, "name": " ", "button_2": "x"},
		},
		"needs one phone number": {
			To: messages.Addresses{"ada@example.test"}, Template: "order_shipped", Data: shipped.Data,
		},
		"only for email": {
			ContactID: "usr_1", Template: "order_shipped", Subject: "Hi",
		},
	} {
		input.Channel = delivery.WhatsApp
		if _, err := f.messages.Send(t.Context(), input); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("got %v, want %s", err, want)
		}
	}

	shipped := shipped
	shipped.Channel = delivery.WhatsApp
	m, err := f.messages.Send(t.Context(), shipped)
	if err != nil {
		t.Fatal(err)
	}

	f.meta.category = "MARKETING"
	f.sync(t)

	moved := f.work(t, m.ID, func(d messages.Detail) bool { return d.Status != messages.Queued })
	if moved.Status != delivery.Failed || !strings.Contains(*moved.Error, "is in the category marketing") {
		t.Fatalf("got %+v", moved.Message)
	}

	if len(f.meta.sent) != 2 {
		t.Fatalf("got %+v after %d calls", moved.Message, len(f.meta.sent))
	}

	for channel, want := range map[string]int{"": 3, "email": 0, delivery.WhatsApp: 3} {
		page, err := f.messages.List(t.Context(), messages.Filter{Channel: channel})
		if err != nil || len(page.Data) != want {
			t.Fatalf("got %d messages for %q, %v", len(page.Data), channel, err)
		}

		rows, err := f.messages.Activity(t.Context(), 1, "UTC", "", channel)
		if err != nil {
			t.Fatal(err)
		}

		if last := rows[len(rows)-1]; last.Sent+last.Failed != int64(want) {
			t.Fatalf("got %+v for %q", last, channel)
		}
	}
}

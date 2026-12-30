package whatsapp_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/whatsapp"
)

func (f fixture) open(method, code, agent string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "/l/"+code, nil)
	r.SetPathValue("code", code)
	r.Header.Set("User-Agent", agent)
	w := httptest.NewRecorder()
	(&whatsapp.Redirect{Service: f.whatsapp, Queue: f.messages.QueueEvents}).ServeHTTP(w, r)
	return w
}

func TestLinks(t *testing.T) {
	f := setup(t)
	if _, err := f.pool.Exec(t.Context(), `
		INSERT INTO whatsapp_templates (account_id, name, language, category, status, components, links)
		VALUES ('1', 'paid', 'en', 'UTILITY', 'APPROVED', $1, $2)`,
		`[
			{"type": "BODY", "text": "See {{1}}"},
			{"type": "BUTTONS", "buttons": [
				{"type": "URL", "text": "Open", "url": "https://old.acme.test/l/{{1}}"},
				{"type": "URL", "text": "Help", "url": "https://acme.test/help"}
			]}
		]`,
		`[{"url": "https://acme.test/orders/{{1}}?a=b"}, {"url": "https://acme.test/changed"}]`,
	); err != nil {
		t.Fatal(err)
	}

	m := f.send(t, messages.Input{
		ContactID: "usr_1",
		Template:  "paid",
		Data: map[string]any{
			"1":        "https://acme.test/faq. Or https://go.acme.test/preferences/a",
			"button_1": "1042",
		},
	}, delivery.Sent, "")
	parts, _ := json.Marshal(f.meta.sent[0].body["template"])
	sentText := regexp.MustCompile(`"text":"(?:https://go\.acme\.test/l/)?([a-z2-7]{12})(?:\. Or https://go\.acme\.test/preferences/a)?"`)
	codes := sentText.FindAllStringSubmatch(string(parts), -1)
	if len(codes) != 2 {
		t.Fatalf("got %s", parts)
	}

	if !strings.Contains(*m.Text, "[Open] https://acme.test/orders/1042?a=b") || !strings.Contains(*m.Text, "[Help] https://acme.test/help") {
		t.Fatalf("got %q", *m.Text)
	}

	textCode := codes[0][1]
	buttonCode := codes[1][1]
	if w := f.open(http.MethodGet, textCode, "WhatsApp/2.24 A"); w.Header().Get("Location") != "https://acme.test/faq" {
		t.Fatalf("got %s", w.Header().Get("Location"))
	}

	if w := f.open(http.MethodHead, buttonCode, ""); w.Code != http.StatusFound {
		t.Fatalf("got %d", w.Code)
	}

	m = f.work(t, m.ID, func(d messages.Detail) bool { return len(d.Events) == 2 })
	if !m.Events[0].Bot || !m.Events[1].Bot || m.ClickedAt != nil {
		t.Fatalf("got %+v", m)
	}

	if w := f.open(http.MethodGet, buttonCode, "Mozilla/5.0"); w.Header().Get("Location") != "https://acme.test/orders/1042?a=b" {
		t.Fatalf("got %s", w.Header().Get("Location"))
	}

	m = f.work(t, m.ID, func(d messages.Detail) bool { return d.ClickedAt != nil })
	if e := m.Events[2]; e.Type != delivery.Clicked || e.Detail != "https://acme.test/orders/1042" || e.Bot {
		t.Fatalf("got %+v", e)
	}

	if w := f.open(http.MethodGet, "missing", ""); w.Code != http.StatusNotFound {
		t.Fatalf("got %d", w.Code)
	}
}

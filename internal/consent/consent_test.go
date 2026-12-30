package consent_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/azuradara/notorgo/internal/consent"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db/dbtest"
	"github.com/azuradara/notorgo/internal/settings"
)

const contactID = "usr_1"

const addMarketingNumber = `
	WITH number AS (
		INSERT INTO whatsapp_numbers (name, phone, phone_number_id, account_id, token, app_secret)
		VALUES ('a', '+212500000000', '1', '1', '', '')
		RETURNING whatsapp_numbers.id AS number_id
	)
	UPDATE settings SET marketing_whatsapp = number_id FROM number`

type preferences struct {
	pool     *pgxpool.Pool
	contacts *contacts.Service
	settings *settings.Service
	consent  *consent.Service
	mux      *http.ServeMux
	token    string
}

func newPreferences(t *testing.T) *preferences {
	t.Helper()
	pool := dbtest.New(t)
	contactsSvc := contacts.NewService(pool, dbtest.Jobs(t, pool))
	settingsSvc := settings.NewService(pool)
	consentSvc := consent.NewService(pool, contactsSvc, "", "en", settingsSvc)

	ada := contacts.Ref{ID: contactID, Email: new("ada@example.test"), Locale: new("ar-MA")}
	if _, err := contactsSvc.Save(t.Context(), ada); err != nil {
		t.Fatal(err)
	}

	contact, err := contactsSvc.Find(t.Context(), contactID)
	if err != nil {
		t.Fatal(err)
	}

	page, err := consentSvc.Page()
	if err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/preferences/{token}", page)
	return &preferences{
		pool:     pool,
		contacts: contactsSvc,
		settings: settingsSvc,
		consent:  consentSvc,
		mux:      mux,
		token:    contact.Token,
	}
}

func (p *preferences) saveTopic(t *testing.T, name, state, title string) error {
	t.Helper()
	_, err := p.consent.SaveTopic(t.Context(), consent.Topic{
		Name:    name,
		Default: state,
		Locales: map[string]consent.Label{"en": {Title: title}},
	})
	return err
}

func (p *preferences) request(t *testing.T, method, path string, form url.Values, want int) string {
	t.Helper()
	body := strings.NewReader(form.Encode())
	r := httptest.NewRequestWithContext(t.Context(), method, "/preferences/"+path, body)
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	p.mux.ServeHTTP(w, r)
	if w.Code != want {
		t.Fatalf("%s %s: got %d, want %d", method, path, w.Code, want)
	}

	return w.Body.String()
}

func (p *preferences) get(t *testing.T, query string) string {
	t.Helper()
	return p.request(t, http.MethodGet, p.token+query, nil, http.StatusOK)
}

func (p *preferences) post(t *testing.T, query string, form url.Values) {
	t.Helper()
	p.request(t, http.MethodPost, p.token+query, form, http.StatusOK)
}

func (p *preferences) checkEmail(t *testing.T, unsubscribed bool, topics map[string]string) {
	t.Helper()
	got, err := p.consent.Get(t.Context(), contactID, "email")
	if err != nil {
		t.Fatal(err)
	}

	if (got.UnsubscribedAt != nil) != unsubscribed {
		t.Fatalf("got %+v", got)
	}

	for _, topic := range got.Topics {
		state := "off"
		if topic.Subscribed {
			state = "on"
		}

		if topic.Source != nil {
			state += " " + *topic.Source
		}

		if state != topics[topic.Topic] {
			t.Fatalf("%s: got %q, want %q", topic.Topic, state, topics[topic.Topic])
		}
	}
}

func (p *preferences) checkWhatsApp(t *testing.T, stopped bool, topics string) {
	t.Helper()
	got, err := p.consent.Get(t.Context(), contactID, "whatsapp")
	if err != nil {
		t.Fatal(err)
	}

	var on []string
	for _, topic := range got.Topics {
		if topic.Subscribed {
			on = append(on, topic.Topic)
		}
	}

	if (got.UnsubscribedAt != nil) != stopped || strings.Join(on, " ") != topics {
		t.Fatalf("got %+v", got)
	}
}

func checkPage(t *testing.T, page string, present, absent []string) {
	t.Helper()
	for _, text := range present {
		if !strings.Contains(page, text) {
			t.Fatalf("%s is missing in %s", text, page)
		}
	}

	for _, text := range absent {
		if strings.Contains(page, text) {
			t.Fatalf("%s is in %s", text, page)
		}
	}
}

func TestPreferences(t *testing.T) {
	p := newPreferences(t)
	for name, state := range map[string]string{
		"news":     "subscribed",
		"tips":     "subscribed",
		"partners": "unsubscribed",
	} {
		if err := p.saveTopic(t, name, state, "The "+name); err != nil {
			t.Fatal(err)
		}
	}

	if err := p.saveTopic(t, "news", "unsubscribed", "News"); err == nil {
		t.Fatal("the default was changed")
	}

	p.request(t, http.MethodGet, "nope", nil, http.StatusNotFound)
	checkPage(t, p.get(t, "?topic=news"), []string{`dir="rtl"`, "The news", "a•••@example.test"}, []string{"ada@"})

	p.post(t, "?topic=news", nil)
	p.checkEmail(t, false, map[string]string{"news": "on", "tips": "on", "partners": "off"})

	p.post(t, "?topic=news", url.Values{"List-Unsubscribe": {"One-Click"}})
	p.checkEmail(t, false, map[string]string{"news": "off one_click", "tips": "on", "partners": "off"})

	p.post(t, "", url.Values{"action": {"all"}})
	p.checkEmail(t, true, map[string]string{"news": "off one_click", "tips": "on", "partners": "off"})
	checkPage(t, p.get(t, ""), nil, []string{" checked"})

	p.post(t, "", url.Values{"action": {"save"}, "topic_partners": {"on"}})
	saved := map[string]string{
		"news":     "off one_click",
		"tips":     "off preferences_page",
		"partners": "on preferences_page",
	}
	p.checkEmail(t, false, saved)

	current, err := p.settings.Get(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	current.Brand = settings.Brand{LogoURL: "javascript:alert(1)"}
	if _, err := p.settings.Update(t.Context(), current); err == nil {
		t.Fatal("the logo was accepted")
	}

	current.Brand = settings.Brand{
		LogoURL:     "https://cdn.acme.test/logo.png",
		DarkLogoURL: "https://cdn.acme.test/dark.png",
		Color:       "#ffd400",
	}
	if _, err := p.settings.Update(t.Context(), current); err != nil {
		t.Fatal(err)
	}

	current.Organization = settings.Organization{Name: "Acme Inc", Timezone: "Africa/Casablanca"}
	if _, err := p.settings.Update(t.Context(), current); err != nil {
		t.Fatal(err)
	}

	checkPage(t, p.get(t, ""), []string{
		`--brand: #ffd400; --ink: #000000;`,
		`src="https://cdn.acme.test/logo.png" alt="Acme Inc"`,
		`<source srcset="https://cdn.acme.test/dark.png"`,
	}, nil)

	if _, err := p.pool.Exec(t.Context(), addMarketingNumber); err != nil {
		t.Fatal(err)
	}

	checkPage(t, p.get(t, ""), nil, []string{"WhatsApp"})
	if _, err := p.contacts.Save(t.Context(), contacts.Ref{ID: contactID, Phone: new("+212600000001")}); err != nil {
		t.Fatal(err)
	}

	checkPage(t, p.get(t, ""), []string{
		`name="whatsapp_news" checked`,
		`name="topic_partners" checked`,
		"•••01",
	}, []string{"+212"})

	stop := consent.Change{Channel: "whatsapp", Unsubscribed: new(true)}
	if _, err := p.consent.Update(t.Context(), contactID, stop); err != nil {
		t.Fatal(err)
	}

	p.checkWhatsApp(t, true, "news tips")
	checkPage(t, p.get(t, ""), []string{`name="topic_partners" checked`}, []string{`name="whatsapp_news" checked`})

	p.post(t, "", url.Values{"action": {"save"}, "topic_partners": {"on"}})
	p.checkWhatsApp(t, true, "news tips")

	p.post(t, "", url.Values{"action": {"save"}, "topic_partners": {"on"}, "whatsapp_tips": {"on"}})
	p.checkWhatsApp(t, false, "tips")
	p.checkEmail(t, false, saved)

	p.post(t, "", url.Values{"action": {"all"}})
	p.checkWhatsApp(t, true, "tips")
}

func TestReturnToOneTopic(t *testing.T) {
	for field, want := range map[string]struct {
		email    map[string]string
		whatsapp string
	}{
		"topic_news":    {map[string]string{"news": "on", "tips": "off preferences_page"}, ""},
		"whatsapp_news": {map[string]string{"news": "off preferences_page", "tips": "off preferences_page"}, "news"},
	} {
		p := newPreferences(t)
		for _, name := range []string{"news", "tips"} {
			if err := p.saveTopic(t, name, "subscribed", name); err != nil {
				t.Fatal(err)
			}
		}

		if _, err := p.pool.Exec(t.Context(), addMarketingNumber); err != nil {
			t.Fatal(err)
		}

		if _, err := p.contacts.Save(t.Context(), contacts.Ref{ID: contactID, Phone: new("+212600000001")}); err != nil {
			t.Fatal(err)
		}

		p.post(t, "", url.Values{"action": {"all"}})
		p.post(t, "", url.Values{"action": {"save"}, field: {"on"}})
		p.checkEmail(t, false, want.email)
		p.checkWhatsApp(t, false, want.whatsapp)
	}
}

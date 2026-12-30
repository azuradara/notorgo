package api_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/azuradara/notorgo/internal/api"
	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/broadcasts"
	"github.com/azuradara/notorgo/internal/consent"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db/dbtest"
	"github.com/azuradara/notorgo/internal/mailers"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/segments"
	"github.com/azuradara/notorgo/internal/settings"
	"github.com/azuradara/notorgo/internal/templates"
	"github.com/azuradara/notorgo/internal/users"
)

const sender = `{"mailer_id":1,"whatsapp_id":null,"push_id":null,"from":"Acme <hello@acme.test>"}`

type browser struct {
	url    string
	client *http.Client
}

func newBrowser(t *testing.T, url string) *browser {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}

	return &browser{url: url, client: &http.Client{Jar: jar}}
}

func (b *browser) do(t *testing.T, method, path, body string, want int) map[string]any {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, b.url+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}

	req.Header.Set("Content-Type", "application/json")
	res, err := b.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = res.Body.Close() }()

	content, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}

	if res.StatusCode != want {
		t.Fatalf("%s %s: got %d %s, want %d", method, path, res.StatusCode, content, want)
	}

	var out map[string]any
	_ = json.Unmarshal(content, &out)
	return out
}

func newServer(t *testing.T, pool *pgxpool.Pool) (string, *users.Service) {
	t.Helper()
	contactsSvc := contacts.NewService(pool, dbtest.Jobs(t, pool))
	templatesSvc := templates.NewService(pool, "en")
	settingsSvc := settings.NewService(pool)
	consentSvc := consent.NewService(pool, contactsSvc, "http://acme.test", "en", settingsSvc)
	messagesSvc := messages.NewService(
		pool,
		dbtest.Jobs(t, pool),
		contactsSvc,
		templatesSvc,
		consentSvc,
		settingsSvc,
		nil,
		nil,
	)
	usersSvc, err := users.NewService(pool, messagesSvc, "http://acme.test/")
	if err != nil {
		t.Fatal(err)
	}

	mailersSvc, err := mailers.NewService(pool, settingsSvc, strings.Repeat("x", 32), "http://acme.test")
	if err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	api.Register(mux, "test", api.Services{
		Auth:       auth.NewService(pool),
		Consent:    consentSvc,
		Contacts:   contactsSvc,
		Templates:  templatesSvc,
		Messages:   messagesSvc,
		Segments:   segments.NewService(pool),
		Users:      usersSvc,
		Broadcasts: &broadcasts.Service{},
		Settings:   settingsSvc,
		Mailers:    mailersSvc,
	}, false)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL, usersSvc
}

func exec(t *testing.T, pool *pgxpool.Pool, query string) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), query); err != nil {
		t.Fatal(err)
	}
}

func mailedToken(t *testing.T, pool *pgxpool.Pool, to string) string {
	t.Helper()
	var text string
	err := pool.QueryRow(t.Context(), `
		SELECT b.text FROM messages m JOIN message_bodies b ON b.message_id = m.id
		WHERE m.addresses @> ARRAY[$1] AND NOT b.keep
		ORDER BY m.id DESC
		LIMIT 1`, to).Scan(&text)
	if err != nil {
		t.Fatal(err)
	}

	link := text[strings.Index(text, "http://acme.test/password#"):]
	return linkToken(strings.Fields(link)[0])
}

func linkToken(link string) string {
	_, token, _ := strings.Cut(link, "#")
	return token
}

func redeemBody(token, password string) string {
	return fmt.Sprintf(`{"token":%q,"password":%q}`, token, password)
}

func loginBody(email, password string) string {
	return fmt.Sprintf(`{"email":%q,"password":%q}`, email, password)
}

func settingsBody(marketing, domain string) string {
	return fmt.Sprintf(`{
		"transactional": %s,
		"marketing": %s,
		"organization": {"name": "", "address": "", "timezone": "UTC", "domains": [%q]},
		"brand": {"logo_url": "", "dark_logo_url": "", "color": ""},
		"utm": {"enabled": true, "source": "acme", "medium": "email"},
		"marketing_gap_hours": 24,
		"broadcast_share": 50,
		"body_days": 7,
		"message_days": 30
	}`, sender, marketing, domain)
}

func TestUsers(t *testing.T) {
	pool := dbtest.New(t)
	address, usersSvc := newServer(t, pool)
	first, err := usersSvc.Create(t.Context(), "Ada@acme.test", users.Admin)
	if err != nil {
		t.Fatal(err)
	}

	link, err := usersSvc.Link(t.Context(), first)
	if err != nil {
		t.Fatal(err)
	}

	ada := newBrowser(t, address)
	bob := newBrowser(t, address)
	ada.do(t, "GET", "/v1/session", "", 401)
	ada.do(t, "GET", "/v1/users", "", 401)
	ada.do(t, "POST", "/v1/session", loginBody("ada@acme.test", ""), 401)
	ada.do(t, "POST", "/v1/password-links/redeem", redeemBody(linkToken(link), "short"), 422)
	ada.do(t, "POST", "/v1/password-links/redeem", redeemBody(linkToken(link), "correct horse 1"), 200)
	bob.do(t, "POST", "/v1/password-links/redeem", redeemBody(linkToken(link), "correct horse 2"), 422)
	if user := ada.do(t, "GET", "/v1/session", "", 200); user["email"] != "ada@acme.test" || user["invited"] != false {
		t.Fatalf("got %+v", user)
	}

	invited := ada.do(t, "POST", "/v1/users", `{"email":"bob@acme.test","role":"viewer"}`, 200)
	if invited["role"] != "viewer" {
		t.Fatalf("got %+v", invited)
	}

	ada.do(t, "POST", "/v1/users", `{"email":"Bob@acme.test","role":"admin"}`, 409)
	invite := mailedToken(t, pool, "bob@acme.test")
	bob.do(t, "POST", "/v1/password-links/redeem", redeemBody(invite, "correct horse 2"), 200)
	bob.do(t, "GET", "/v1/messages", "", 200)
	bob.do(t, "POST", "/v1/suppressions", `{"email":"a@acme.test"}`, 403)
	bob.do(t, "GET", "/v1/users", "", 403)
	bob.do(t, "GET", "/v1/keys", "", 403)
	bob.do(t, "PUT", "/v1/settings", `{}`, 403)

	checkPreview(t, ada)
	checkMessages(t, ada)
	checkSettings(t, ada)

	ada.do(t, "PATCH", "/v1/users/1", `{"role":"viewer"}`, 409)
	ada.do(t, "DELETE", "/v1/users/1", "", 409)
	ada.do(t, "PATCH", "/v1/users/2", `{"role":"editor"}`, 200)
	bob.do(t, "POST", "/v1/suppressions", `{"email":"a@acme.test"}`, 200)

	stale := newBrowser(t, address)
	at, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}

	stale.client.Jar.SetCookies(at, bob.client.Jar.Cookies(at))
	bob.do(t, "PUT", "/v1/session/password", `{"current":"wrong","password":"correct horse 3"}`, 422)
	bob.do(t, "PUT", "/v1/session/password", `{"current":"correct horse 2","password":"correct horse 3"}`, 200)
	bob.do(t, "GET", "/v1/session", "", 200)
	stale.do(t, "GET", "/v1/session", "", 401)

	stale.do(t, "POST", "/v1/password-links", `{"email":"nobody@acme.test"}`, 204)
	exec(t, pool, "UPDATE password_links SET created_at = now() - interval '2 minutes'")
	stale.do(t, "POST", "/v1/password-links", `{"email":"bob@acme.test"}`, 204)
	stale.do(t, "POST", "/v1/password-links", `{"email":"bob@acme.test"}`, 204)
	reset := mailedToken(t, pool, "bob@acme.test")
	exec(t, pool, "UPDATE password_links SET expires_at = now()")
	stale.do(t, "POST", "/v1/password-links/redeem", redeemBody(reset, "correct horse 4"), 422)

	for range 5 {
		stale.do(t, "POST", "/v1/session", loginBody("bob@acme.test", "wrong"), 401)
	}

	stale.do(t, "POST", "/v1/session", loginBody("bob@acme.test", "correct horse 3"), 401)
	exec(t, pool, "UPDATE users SET attempts_since = now() - interval '2 minutes'")
	stale.do(t, "POST", "/v1/session", loginBody("Bob@acme.test", "correct horse 3"), 200)
	stale.do(t, "DELETE", "/v1/session", "", 204)
	stale.do(t, "GET", "/v1/session", "", 401)

	ada.do(t, "DELETE", "/v1/users/2", "", 204)
	bob.do(t, "GET", "/v1/session", "", 401)

	created := ada.do(t, "POST", "/v1/keys", `{"name":"app","scopes":["send"]}`, 200)
	key, err := auth.NewService(pool).Verify(t.Context(), created["key"].(string))
	if err != nil || key.Name != "app" {
		t.Fatalf("got %+v %v", key, err)
	}

	ada.do(t, "POST", "/v1/keys", `{"name":"app","scopes":["admin"]}`, 422)
	ada.do(t, "DELETE", "/v1/keys/1", "", 204)
	ada.do(t, "DELETE", "/v1/keys/1", "", 404)
}

func checkPreview(t *testing.T, admin *browser) {
	t.Helper()
	body := `{
		"subject": "Hi {{ contact.first_name }}",
		"html": "{{ unsubscribe_url }} {{ preferences_url }}",
		"contact_id": "user_1"
	}`
	page := "http://acme.test/preferences/preview"
	admin.do(t, "PUT", "/v1/contacts/user_1", `{"attributes":{"first_name":"Grace"}}`, 200)
	out := admin.do(t, "POST", "/v1/templates/preview", body, 200)
	if out["subject"] != "Hi Grace" || out["html"] != page+"?topic=preview "+page {
		t.Fatalf("got %v", out)
	}

	admin.do(t, "POST", "/v1/templates/preview", strings.Replace(body, "user_1", "user_2", 1), 404)
}

func checkMessages(t *testing.T, admin *browser) {
	t.Helper()
	out := admin.do(t, "POST", "/v1/messages", `{"to":"nowhere","subject":"Hi","text":"Hi"}`, 422)
	if e := out["errors"].([]any)[0].(map[string]any); e["location"] != "body.to" {
		t.Fatalf("got %v", out)
	}

	admin.do(t, "POST", "/v1/messages", `{"to":"ada@acme.test","subject":"Hi","text":"a\u0000b"}`, 422)
}

func checkSettings(t *testing.T, admin *browser) {
	t.Helper()
	unknownMailer := `{"mailer_id":9,"whatsapp_id":null,"push_id":null,"from":""}`
	badSender := `{"mailer_id":1,"whatsapp_id":null,"push_id":null,"from":"acme"}`
	admin.do(t, "PUT", "/v1/settings", settingsBody(unknownMailer, " Acme.test"), 422)
	admin.do(t, "PUT", "/v1/settings", settingsBody(badSender, " Acme.test"), 422)
	admin.do(t, "PUT", "/v1/settings", settingsBody(sender, " Acme.test"), 200)
	admin.do(t, "PUT", "/v1/settings", settingsBody(sender, "ada@acme.test"), 422)

	unreachable := `{"name":"a","smtp":{"host":"127.0.0.1","port":1,"encryption":"none"}}`
	admin.do(t, "PUT", "/v1/mailers/1", unreachable, 422)
	admin.do(t, "POST", "/v1/mailers/1/events", `{"opens":true,"clicks":false}`, 422)
	admin.do(t, "DELETE", "/v1/mailers/1", "", 409)
	admin.do(t, "DELETE", "/v1/mailers/9", "", 404)

	out := admin.do(t, "GET", "/v1/settings", "", 200)
	domains := out["organization"].(map[string]any)["domains"].([]any)
	if out["broadcast_share"] != 50.0 || out["marketing_gap_hours"] != 24.0 || domains[0] != "acme.test" {
		t.Fatalf("got %+v", out)
	}
}

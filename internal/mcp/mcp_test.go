package mcp_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/azuradara/notorgo/internal/api"
	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/broadcasts"
	"github.com/azuradara/notorgo/internal/consent"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db/dbtest"
	"github.com/azuradara/notorgo/internal/journeys"
	"github.com/azuradara/notorgo/internal/mcp"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/segments"
	"github.com/azuradara/notorgo/internal/settings"
	"github.com/azuradara/notorgo/internal/templates"
)

type bearer string

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+string(b))
	return http.DefaultTransport.RoundTrip(r)
}

type testServer struct {
	pool *pgxpool.Pool
	svc  api.Services
	url  string
}

func newServer(t *testing.T) testServer {
	t.Helper()
	pool := dbtest.New(t)
	contactsSvc := contacts.NewService(pool, dbtest.Jobs(t, pool))
	templatesSvc := templates.NewService(pool, "en")
	segmentsSvc := segments.NewService(pool)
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
	svc := api.Services{
		Auth:       auth.NewService(pool),
		Consent:    consentSvc,
		Contacts:   contactsSvc,
		Templates:  templatesSvc,
		Messages:   messagesSvc,
		Segments:   segmentsSvc,
		Broadcasts: &broadcasts.Service{},
		Journeys:   journeys.NewService(pool, messagesSvc, segmentsSvc),
	}

	mux := http.NewServeMux()
	api.Register(mux, "test", svc, true)
	mux.Handle("/mcp", mcp.Handler("test", svc))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return testServer{pool: pool, svc: svc, url: srv.URL}
}

func (s testServer) key(t *testing.T, name string, scopes ...string) string {
	t.Helper()
	key, err := s.svc.Auth.Create(t.Context(), name, scopes)
	if err != nil {
		t.Fatal(err)
	}

	return key
}

func (s testServer) status(t *testing.T, key, method, path, body string) int {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, s.url+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}

	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}

	_ = res.Body.Close()
	return res.StatusCode
}

func (s testServer) call(t *testing.T, key, tool string, args map[string]any) *sdk.CallToolResult {
	t.Helper()
	client := sdk.NewClient(&sdk.Implementation{Name: "test"}, nil)
	session, err := client.Connect(t.Context(), &sdk.StreamableClientTransport{
		Endpoint:   s.url + "/mcp",
		HTTPClient: &http.Client{Transport: bearer(key)},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = session.Close() }()

	out, err := session.CallTool(t.Context(), &sdk.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}

	return out
}

func structured(out *sdk.CallToolResult) map[string]any {
	return out.StructuredContent.(map[string]any)
}

func messageOf(size int) string {
	return `{"to":"ada@example.test","subject":"a","text":"` + strings.Repeat("a", size) + `"}`
}

func TestScopes(t *testing.T) {
	s := newServer(t)
	reader := s.key(t, "reader", auth.Read)
	editor := s.key(t, "editor", auth.Read, auth.Write, auth.Send)
	writer := s.key(t, "writer", auth.Read, auth.Write)
	sender := s.key(t, "sender", auth.Send)
	if _, err := s.pool.Exec(t.Context(), "UPDATE settings SET domains = '{example.test}'"); err != nil {
		t.Fatal(err)
	}

	const (
		missing           = "01890000-0000-7000-8000-000000000000"
		message           = `{"type":"alert","to":"ada@example.test","subject":"a","text":"b"}`
		test              = `{"to":"ada@example.test","subject":"a","text":"b"}`
		brokenAttachment  = `{"to":"ada@example.test","subject":"a","text":"b","attachments":[{"filename":"a.pdf","content":"%"}]}`
		twoLogins         = `{"events":[{"contact":{"id":"usr_1"},"name":"login"},{"contact":{"id":"usr_2"},"name":"login"}]}`
		loginWithoutOrder = `{"conditions":{"and":[{"event":{"name":"login"}},{"not":{"event":{"name":"order"}}}]}}`
		journeyBody       = `{"name":"a","definition":{"trigger":{"event":{"name":"order"}},"steps":[]}}`
		yearlyWait        = `{"name":"a","definition":{"trigger":{"event":{"name":"order"}},"steps":[{"id":"a","wait":{"amount":1,"unit":"years"}}]}}`
	)
	for _, c := range []struct {
		key, method, path, body string
		want                    int
	}{
		{"", "GET", "/v1/messages", "", 401},
		{"notorgo_wrong", "GET", "/v1/messages", "", 401},
		{reader, "GET", "/v1/messages", "", 200},
		{reader, "POST", "/v1/messages", message, 403},
		{reader, "PUT", "/v1/contacts/usr_1", `{}`, 403},
		{editor, "POST", "/v1/messages", message, 202},
		{sender, "POST", "/v1/messages", message, 202},
		{sender, "POST", "/v1/messages/test", test, 403},
		{reader, "POST", "/v1/messages/test", test, 403},
		{editor, "POST", "/v1/messages/test", test, 202},
		{sender, "POST", "/v1/broadcasts/" + missing + "/test", `{"to":"ada@example.test"}`, 403},
		{editor, "POST", "/v1/messages", `{"type":"alert","subject":"a","text":"b"}`, 422},
		{editor, "POST", "/v1/messages", `{"to":["ada@example.test"],"cc":"bob@example.test","subject":"a","text":"b"}`, 202},
		{editor, "POST", "/v1/messages", `{"to":[1],"subject":"a","text":"b"}`, 422},
		{editor, "POST", "/v1/messages", brokenAttachment, 422},
		{editor, "POST", "/v1/messages", messageOf(2 << 20), 202},
		{editor, "POST", "/v1/messages", messageOf(messages.MaxBytes), 413},
		{editor, "POST", "/v1/messages/" + missing + "/cancel", "", 404},
		{reader, "GET", "/v1/messages?metadata=order_id:1&recipient=ada@example.test", "", 200},
		{editor, "POST", "/v1/suppressions", `{"email":"ada@example.test"}`, 200},
		{editor, "POST", "/v1/events", `{"contact":{"id":"usr_1","phone":"+212600000001"},"name":"login"}`, 202},
		{editor, "POST", "/v1/events/batch", twoLogins, 202},
		{editor, "POST", "/v1/events/batch", `{"events":[]}`, 422},
		{editor, "PUT", "/v1/segments/active", loginWithoutOrder, 200},
		{editor, "PUT", "/v1/segments/active", `{"conditions":{}}`, 422},
		{reader, "PUT", "/v1/segments/active", `{"conditions":{"event":{"name":"login"}}}`, 403},
		{reader, "POST", "/v1/segments/preview", `{"conditions":{"event":{"name":"login"}}}`, 200},
		{reader, "GET", "/v1/segments/active", "", 200},
		{reader, "GET", "/v1/suppressions", "", 200},
		{reader, "POST", "/v1/templates/missing/render", `{}`, 404},
		{editor, "GET", "/v1/contacts/usr_1/events", "", 200},
		{editor, "GET", "/v1/messages/stats", "", 200},
		{editor, "GET", "/v1/messages/" + missing, "", 404},
		{editor, "GET", "/v1/users", "", 403},
		{editor, "POST", "/v1/keys", `{"name":"a","scopes":["read"]}`, 403},
		{editor, "GET", "/v1/settings", "", 403},
		{editor, "GET", "/v1/mailers", "", 403},
		{reader, "POST", "/v1/journeys", journeyBody, 403},
		{writer, "POST", "/v1/journeys", journeyBody, 200},
		{writer, "POST", "/v1/journeys", yearlyWait, 422},
		{writer, "POST", "/v1/journeys/" + missing + "/publish", "", 403},
		{writer, "POST", "/v1/journeys/" + missing + "/stop", `{}`, 403},
		{editor, "POST", "/v1/journeys/" + missing + "/publish", "", 404},
		{reader, "GET", "/v1/journeys", "", 200},
		{reader, "GET", "/v1/event-names", "", 200},
		{reader, "GET", "/v1/events", "", 200},
		{sender, "GET", "/v1/events", "", 403},
		{reader, "GET", "/v1/events/activity?timezone=Mars/Base", "", 422},
		{reader, "GET", "/v1/journey-runs/" + missing, "", 404},
		{"", "POST", "/mcp", `{}`, 401},
	} {
		if got := s.status(t, c.key, c.method, c.path, c.body); got != c.want {
			t.Errorf("%s %s: got %d, want %d", c.method, c.path, got, c.want)
		}
	}

	checkTools(t, s, reader, writer, editor)

	keys, err := s.svc.Auth.List(t.Context())
	if err != nil || len(keys) != 4 || keys[0].LastUsedAt == nil {
		t.Fatalf("got %+v, %v", keys, err)
	}

	if err := s.svc.Auth.Revoke(t.Context(), keys[0].ID); err != nil {
		t.Fatal(err)
	}

	if _, err := s.svc.Auth.Verify(t.Context(), reader); !errors.Is(err, auth.ErrInvalid) {
		t.Errorf("a revoked key was accepted: %v", err)
	}
}

func checkTools(t *testing.T, s testServer, reader, writer, editor string) {
	t.Helper()
	args := map[string]any{"type": "alert", "to": "ada@example.test", "subject": "a", "text": "b"}
	if out := s.call(t, reader, "send_message", args); !out.IsError {
		t.Error("a read key sent a message")
	}

	if out := s.call(t, editor, "send_message", args); out.IsError {
		t.Errorf("got %+v", out.Content[0])
	}

	for tool, args := range map[string]map[string]any{
		"list_messages": {"limit": 1000},
		"message_stats": {"days": 5000},
		"get_message":   {"id": "1"},
		"save_template": {"name": "Not Valid", "locales": map[string]any{"en": map[string]any{"subject": "a", "html": "b"}}},
	} {
		out := s.call(t, editor, tool, args)
		text := out.Content[0].(*sdk.TextContent).Text
		if !out.IsError || strings.Contains(text, "internal error") {
			t.Errorf("%s: got %+v", tool, text)
		}
	}

	withoutOrder := map[string]any{"not": map[string]any{"event": map[string]any{"name": "order"}}}
	segment := map[string]any{"conditions": withoutOrder}
	if out := s.call(t, reader, "preview_segment", segment); out.IsError || fmt.Sprint(structured(out)["count"]) != "2" {
		t.Errorf("got %+v", out.Content[0])
	}

	journey := map[string]any{
		"name": "a",
		"definition": map[string]any{
			"trigger": map[string]any{"event": map[string]any{"name": "login"}, "conditions": withoutOrder},
			"steps":   []any{map[string]any{"id": "a", "wait": map[string]any{"amount": 1, "unit": "days"}}},
		},
	}
	out := s.call(t, editor, "save_journey", journey)
	if out.IsError {
		t.Fatalf("got %+v", out.Content[0])
	}

	target := map[string]any{"id": structured(out)["id"]}
	if out := s.call(t, writer, "publish_journey", target); !out.IsError {
		t.Error("a key without send published a journey")
	}

	if out := s.call(t, editor, "publish_journey", target); out.IsError || structured(out)["status"] != "active" {
		t.Errorf("got %+v", out.Content[0])
	}

	if out := s.call(t, reader, "get_journey", target); out.IsError {
		t.Errorf("got %+v", out.Content[0])
	}

	if out := s.call(t, reader, "list_segments", nil); out.IsError {
		t.Errorf("got %+v", out.Content[0])
	}

	if out := s.call(t, reader, "list_templates", nil); out.IsError {
		t.Errorf("got %+v", out.Content[0])
	}

	if out := s.call(t, reader, "list_messages", nil); out.IsError || len(structured(out)["data"].([]any)) != 6 {
		t.Errorf("got %+v", out)
	}
}

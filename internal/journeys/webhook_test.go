package journeys_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/azuradara/notorgo/internal/journeys"
)

func TestWebhook(t *testing.T) {
	f := setup(t)
	key, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(f.courier.Secret(), "whsec_"))
	if err != nil {
		t.Fatal(err)
	}

	var calls, followed atomic.Int32
	var id, body atomic.Value
	busyOnce := func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		webhookID := r.Header.Get("webhook-id")
		mac := hmac.New(sha256.New, key)
		_, _ = fmt.Fprintf(mac, "%s.%s.%s", webhookID, r.Header.Get("webhook-timestamp"), raw)
		signature := "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
		if got := r.Header.Get("webhook-signature"); got != signature {
			t.Errorf("wrong signature %s", got)
		}

		if calls.Add(1) == 1 {
			id.Store(webhookID)
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}

		if id.Load() != webhookID {
			t.Errorf("another ID on the second attempt: %s", webhookID)
		}

		body.Store(raw)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/busy", busyOnce)
	mux.HandleFunc("/moved", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/target", http.StatusTemporaryRedirect)
	})
	mux.HandleFunc("/target", func(http.ResponseWriter, *http.Request) { followed.Add(1) })
	mux.HandleFunc("/gone", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) })
	server := httptest.NewTLSServer(mux)
	defer server.Close()
	server.URL = strings.Replace(server.URL, "127.0.0.1", "localhost", 1)
	run := func(address string) journeys.RunStep {
		t.Helper()
		id := f.publish(t, fmt.Sprintf(`{"trigger":{"event":{"name":"store_created"}},"steps":[{"id":"hook","name":"Tell the CRM","webhook":{"url":%q}}]}`, address))
		f.track(t, event("ada", "store_created", "s1"))
		if _, err := f.Stop(t.Context(), id, false); err != nil {
			t.Fatal(err)
		}

		runs, err := f.Runs(t.Context(), id, journeys.RunFilter{Limit: 1})
		if err != nil || len(runs.Data) != 1 || runs.Data[0].Status != "completed" {
			t.Fatalf("got %+v, %v", runs, err)
		}

		detail, err := f.Run(t.Context(), runs.Data[0].ID)
		if err != nil {
			t.Fatal(err)
		}

		return detail.Steps[0]
	}

	if s := run(server.URL + "/busy"); s.Error == nil || *s.Error != "the webhook address is not public" || calls.Load() != 0 {
		t.Fatalf("got %+v with %d calls", s, calls.Load())
	}

	transport := server.Client().Transport.(*http.Transport).Clone()
	transport.TLSClientConfig.ServerName = "example.com"
	f.courier.Client.Transport = transport
	if s := run(server.URL + "/busy"); s.Error != nil || calls.Load() != 2 {
		t.Fatalf("got %+v with %d calls", s, calls.Load())
	}

	var got struct {
		Type string
		Data struct {
			Step           struct{ ID, Name string }
			Contact, Event map[string]any
		}
	}
	if err := json.Unmarshal(body.Load().([]byte), &got); err != nil {
		t.Fatal(err)
	}

	if got.Type != "journey.step_reached" || got.Data.Step.Name != "Tell the CRM" {
		t.Fatalf("got %+v", got)
	}

	if got.Data.Contact["email"] != "ada@example.test" || got.Data.Event["store_id"] != "s1" {
		t.Fatalf("got %+v", got)
	}

	for path, want := range map[string]string{
		"/gone":  "the webhook address answered with 404",
		"/moved": "the webhook address answered with 307",
	} {
		if s := run(server.URL + path); s.Error == nil || *s.Error != want {
			t.Fatalf("got %+v for %s", s, path)
		}
	}

	if followed.Load() != 0 {
		t.Fatal("a redirect was followed")
	}
}

func TestWebhookAddress(t *testing.T) {
	f := setup(t)
	for address, valid := range map[string]bool{
		"https://example.com/hook":       true,
		"https://93.184.215.14/hook":     true,
		"http://example.com/hook":        false,
		"example.com":                    false,
		"https://":                       false,
		"https://ada:secret@example.com": false,
		"https://127.0.0.1":              false,
		"https://10.0.0.8:8443":          false,
		"https://169.254.169.254/latest": false,
		"https://[::1]":                  false,
		"https://[::ffff:10.0.0.1]":      false,
		"https://[64:ff9b::a00:1]":       false,
		"https://100.64.0.1":             false,
	} {
		id := f.create(t, fmt.Sprintf(`{"trigger":{"event":{"name":"store_created"}},"steps":[{"id":"hook","webhook":{"url":%q}}]}`, address))
		if _, err := f.Publish(t.Context(), id); (err == nil) != valid {
			t.Errorf("got %v for %s", err, address)
		}
	}
}

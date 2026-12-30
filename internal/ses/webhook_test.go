package ses

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/azuradara/notorgo/internal/delivery"
)

const (
	topic = "arn:aws:sns:eu-central-1:000000000000:mail"
	host  = "https://sns.eu-central-1.amazonaws.com"

	bounceMessage = `{
		"eventType": "Bounce",
		"mail": {"tags": {"message_id": ["m1"]}},
		"bounce": {
			"bounceType": "Permanent",
			"bounceSubType": "General",
			"timestamp": "2026-01-01T00:00:00Z",
			"bouncedRecipients": [
				{"emailAddress": "<Ada@example.test>", "diagnosticCode": "550"},
				{"emailAddress": "Bob <bob@example.test>"}
			]
		}
	}`
	clickMessage = `{
		"eventType": "Click",
		"mail": {"tags": {"message_id": ["m1"]}},
		"click": {"timestamp": "2026-01-01T00:00:00Z", "link": "https://acme.test/verify#secret?signature=secret"}
	}`
)

type transport struct {
	cert []byte
	urls []string
}

func (t *transport) RoundTrip(r *http.Request) (*http.Response, error) {
	t.urls = append(t.urls, r.URL.String())
	status := http.StatusOK
	if strings.HasSuffix(r.URL.Path, "-0dead.pem") {
		status = http.StatusInternalServerError
	}

	return &http.Response{StatusCode: status, Body: io.NopCloser(bytes.NewReader(t.cert)), Request: r}, nil
}

type fixture struct {
	webhook   *Webhook
	key       *rsa.PrivateKey
	transport *transport
	recorded  []delivery.Event
	queueErr  error
}

func setup(t *testing.T) *fixture {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	template := &x509.Certificate{SerialNumber: big.NewInt(1)}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}

	f := &fixture{
		key:       key,
		transport: &transport{cert: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})},
	}
	f.webhook = &Webhook{
		Topics: func(_ context.Context, arn string) (bool, error) { return arn == topic, nil },
		Queue: func(_ context.Context, events []delivery.Event) error {
			f.recorded = append(f.recorded, events...)
			return f.queueErr
		},
		HTTP: &http.Client{Transport: f.transport},
	}
	return f
}

func (f *fixture) signed(t *testing.T, n notification) notification {
	t.Helper()
	n.TopicArn = topic
	n.MessageID = "1"
	n.Timestamp = "2026-01-01T00:00:00.000Z"
	n.SignatureVersion = "2"
	n.SigningCertURL = host + "/SimpleNotificationService-0a1b.pem"
	sum := sha256.Sum256(n.canonical())
	signature, err := rsa.SignPKCS1v15(rand.Reader, f.key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}

	n.Signature = base64.StdEncoding.EncodeToString(signature)
	return n
}

func (f *fixture) post(t *testing.T, n notification) int {
	t.Helper()
	b, err := json.Marshal(n)
	if err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	f.webhook.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(b)))
	return w.Code
}

func (f *fixture) postMessage(t *testing.T, message string) int {
	t.Helper()
	return f.post(t, f.signed(t, notification{Type: "Notification", Message: message}))
}

func TestWebhookRefuses(t *testing.T) {
	f := setup(t)
	bounce := f.signed(t, notification{Type: "Notification", Message: bounceMessage})
	for name, change := range map[string]func(*notification){
		"changed message": func(n *notification) { n.Message = strings.Replace(n.Message, "m1", "m2", 1) },
		"other topic":     func(n *notification) { n.TopicArn = topic + "2" },
		"foreign cert": func(n *notification) {
			n.SigningCertURL = host + ".evil.test/SimpleNotificationService-0a1b.pem"
		},
		"other sns page": func(n *notification) {
			n.SigningCertURL = host + "/?Action=x&y=SimpleNotificationService-0a1b.pem"
		},
		"other region": func(n *notification) {
			n.SigningCertURL = "https://sns.us-east-1.amazonaws.com/SimpleNotificationService-0a1b.pem"
		},
		"plain http cert": func(n *notification) {
			n.SigningCertURL = "http://sns.eu-central-1.amazonaws.com/SimpleNotificationService-0a1b.pem"
		},
	} {
		n := bounce
		change(&n)
		if code := f.post(t, n); code != http.StatusForbidden {
			t.Errorf("%s: got %d", name, code)
		}
	}

	if len(f.recorded) != 0 || len(f.transport.urls) != 1 {
		t.Fatalf("recorded %+v, called %v", f.recorded, f.transport.urls)
	}

	bounce.SigningCertURL = host + "/SimpleNotificationService-0dead.pem"
	if code := f.post(t, bounce); code != http.StatusServiceUnavailable {
		t.Errorf("got %d without a certificate", code)
	}
}

func TestWebhook(t *testing.T) {
	f := setup(t)
	if code := f.postMessage(t, bounceMessage); code != http.StatusOK || len(f.recorded) != 2 {
		t.Fatalf("got %d, recorded %+v", code, f.recorded)
	}

	e := f.recorded[0]
	if e.MessageID != "m1" || e.Type != delivery.Bounced || !e.Suppress {
		t.Errorf("got %+v", e)
	}

	if e.Recipient != "ada@example.test" || e.Detail != "Permanent General: 550" {
		t.Errorf("got %+v", e)
	}

	f.postMessage(t, clickMessage)
	if e := f.recorded[2]; e.Detail != "https://acme.test/verify" {
		t.Errorf("got %+v", e)
	}

	f.recorded = nil
	if code := f.postMessage(t, `{"mail":[]}`); code != http.StatusOK || len(f.recorded) != 0 {
		t.Errorf("got %d, recorded %+v", code, f.recorded)
	}

	f.queueErr = errors.New("database unavailable")
	if code := f.postMessage(t, bounceMessage); code != http.StatusInternalServerError {
		t.Errorf("got %d for events that were not saved", code)
	}
}

func TestWebhookConfirms(t *testing.T) {
	f := setup(t)
	url := host + "/?Action=ConfirmSubscription&Token=t"
	confirmation := notification{Type: "SubscriptionConfirmation", Token: "t", SubscribeURL: url, Message: "confirm"}
	code := f.post(t, f.signed(t, confirmation))
	if code != http.StatusOK || f.transport.urls[len(f.transport.urls)-1] != url {
		t.Errorf("got %d, called %v", code, f.transport.urls)
	}
}

func TestWebhookEvents(t *testing.T) {
	f := setup(t)
	for name, c := range map[string]struct {
		message string
		want    []delivery.Event
	}{
		"out of office": {
			message: `"Bounce","bounce":{"bounceType":"Transient","bounceSubType":"AutoReply"}`,
		},
		"not spam": {
			message: `"Complaint","complaint":{"complaintFeedbackType":"not-spam"}`,
		},
		"account list": {
			message: `"Bounce","bounce":{"bounceType":"Permanent","bounceSubType":"OnAccountSuppressionList"}`,
			want: []delivery.Event{
				{MessageID: "m1", Type: delivery.Suppressed, Detail: "Permanent OnAccountSuppressionList"},
			},
		},
		"complaint": {
			message: `"Complaint","complaint":{"complaintFeedbackType":"abuse",
				"complainedRecipients":[{"emailAddress":"ada@example.test"}]}`,
			want: []delivery.Event{
				{MessageID: "m1", Type: delivery.Complained, Detail: "abuse", Recipient: "ada@example.test", Suppress: true},
			},
		},
		"unclear complaint": {
			message: `"Complaint","complaint":{"complaintFeedbackType":"abuse",
				"complainedRecipients":[{"emailAddress":"ada@example.test"},{"emailAddress":"bob@example.test"}]}`,
			want: []delivery.Event{
				{MessageID: "m1", Type: delivery.Complained, Detail: "abuse", Recipient: "ada@example.test"},
				{MessageID: "m1", Type: delivery.Complained, Detail: "abuse", Recipient: "bob@example.test"},
			},
		},
		"bot open": {
			message: `"Open","open":{"isBotEvent":"Likely"}`,
			want:    []delivery.Event{{MessageID: "m1", Type: delivery.Opened, Bot: true}},
		},
	} {
		f.recorded = nil
		f.postMessage(t, `{"mail":{"tags":{"message_id":["m1"]}},"eventType":`+c.message+`}`)
		if !slices.Equal(f.recorded, c.want) {
			t.Errorf("%s: got %+v", name, f.recorded)
		}
	}
}

package ses

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"sync"

	"github.com/azuradara/notorgo/internal/delivery"
)

const (
	Path = "/webhooks/ses"

	maxBytes = 1 << 20
)

var (
	confirmationPath = regexp.MustCompile(`^/\?Action=ConfirmSubscription&`)
	certificatePath  = regexp.MustCompile(`^/SimpleNotificationService-[0-9a-f]+\.pem$`)

	errRefusedURL = errors.New("refused SNS URL")
)

type Webhook struct {
	Topics func(ctx context.Context, arn string) (bool, error)
	Queue  func(ctx context.Context, events []delivery.Event) error
	HTTP   *http.Client

	keys sync.Map
}

func (h *Webhook) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var n notification
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBytes)).Decode(&n); err != nil {
		http.Error(w, "invalid notification", http.StatusBadRequest)
		return
	}

	known, err := h.Topics(r.Context(), n.TopicArn)
	if err != nil {
		slog.Error("sns topic lookup failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if !known {
		http.Error(w, "unknown topic", http.StatusForbidden)
		return
	}

	key, err := h.signingKey(r.Context(), n)
	if errors.Is(err, errRefusedURL) {
		refuse(w, err)
		return
	}

	if err != nil {
		slog.Error("sns certificate failed", "err", err)
		http.Error(w, "certificate unavailable", http.StatusServiceUnavailable)
		return
	}

	if err := n.verify(key); err != nil {
		refuse(w, err)
		return
	}

	if err := h.handle(r.Context(), n); err != nil {
		slog.Error("sns notification failed", "id", n.MessageID, "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}

func refuse(w http.ResponseWriter, err error) {
	slog.Warn("sns notification refused", "err", err)
	http.Error(w, "invalid signature", http.StatusForbidden)
}

func (h *Webhook) signingKey(ctx context.Context, n notification) (*rsa.PublicKey, error) {
	if key, ok := h.keys.Load(n.SigningCertURL); ok {
		return key.(*rsa.PublicKey), nil
	}

	if err := n.checkURL(n.SigningCertURL, certificatePath); err != nil {
		return nil, err
	}

	content, err := h.get(ctx, n.SigningCertURL)
	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(content)
	if block == nil {
		return nil, errors.New("invalid signing certificate")
	}

	certificate, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, err
	}

	key, ok := certificate.PublicKey.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("signing certificate has no RSA key")
	}

	h.keys.Store(n.SigningCertURL, key)
	return key, nil
}

func (h *Webhook) handle(ctx context.Context, n notification) error {
	switch n.Type {
	case "SubscriptionConfirmation":
		return h.confirm(ctx, n)
	case typeNotification:
		return h.queue(ctx, n)
	}

	return nil
}

func (h *Webhook) confirm(ctx context.Context, n notification) error {
	if err := n.checkURL(n.SubscribeURL, confirmationPath); err != nil {
		return err
	}

	_, err := h.get(ctx, n.SubscribeURL)
	return err
}

func (h *Webhook) queue(ctx context.Context, n notification) error {
	events, err := parse(n.Message)
	if err != nil {
		slog.Error("sns notification is not an ses event", "id", n.MessageID, "err", err)
		return nil
	}

	if len(events) == 0 {
		return nil
	}

	return h.Queue(ctx, events)
}

func (h *Webhook) get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	res, err := h.HTTP.Do(req)
	if err != nil {
		return nil, err
	}

	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("SNS answered %s", res.Status)
	}

	return io.ReadAll(io.LimitReader(res.Body, maxBytes))
}

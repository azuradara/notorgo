package push

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/jwt"

	"github.com/azuradara/notorgo/internal/delivery"
)

const (
	FirebaseURL = "https://fcm.googleapis.com"

	messagingScope   = "https://www.googleapis.com/auth/firebase.messaging"
	codeUnregistered = "UNREGISTERED"
	codeWrongSender  = "SENDER_ID_MISMATCH"
)

type serviceAccount struct {
	ProjectID   string `json:"project_id"`
	ClientEmail string `json:"client_email"`
	PrivateKey  string `json:"private_key"`
	KeyID       string `json:"private_key_id"`
	TokenURI    string `json:"token_uri"`
}

func (a serviceAccount) complete() bool {
	return a.ProjectID != "" && a.ClientEmail != "" && a.PrivateKey != "" && a.TokenURI != ""
}

type firebase struct {
	client  *http.Client
	sendURL string
}

func connect(address, key string) (client gateway, project string, err error) {
	var account serviceAccount
	if err := json.Unmarshal([]byte(key), &account); err != nil || !account.complete() {
		return nil, "", huma.Error422UnprocessableEntity("the service account is not a JSON key from Firebase")
	}

	config := jwt.Config{
		Email:        account.ClientEmail,
		PrivateKey:   []byte(account.PrivateKey),
		PrivateKeyID: account.KeyID,
		TokenURL:     account.TokenURI,
		Scopes:       []string{messagingScope},
	}
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, &http.Client{Timeout: 20 * time.Second})
	return &firebase{
		client:  config.Client(ctx),
		sendURL: address + "/v1/projects/" + url.PathEscape(account.ProjectID) + "/messages:send",
	}, account.ProjectID, nil
}

type message struct {
	Token        string            `json:"token,omitempty"`
	Topic        string            `json:"topic,omitempty"`
	Notification alert             `json:"notification"`
	Data         map[string]string `json:"data,omitempty"`
	Android      map[string]any    `json:"android,omitempty"`
	APNs         map[string]any    `json:"apns,omitempty"`
}

type alert struct {
	Title string `json:"title"`
	Body  string `json:"body,omitempty"`
	Image string `json:"image,omitempty"`
}

func (f *firebase) Check(ctx context.Context) error {
	_, err := f.post(ctx, message{
		Topic:        "notorgo",
		Notification: alert{Title: "Test", Body: "Test"},
	}, true)
	return err
}

func (f *firebase) Send(ctx context.Context, token string, n notification) (string, error) {
	androidSound := strings.TrimSuffix(n.Sound, path.Ext(n.Sound))
	aps := map[string]any{"sound": n.Sound}
	if n.Image != "" {
		aps["mutable-content"] = 1
	}

	id, err := f.post(ctx, message{
		Token:        token,
		Notification: alert{Title: n.Title, Body: n.Body, Image: n.Image},
		Data:         n.Data,
		Android:      map[string]any{"notification": map[string]any{"sound": androidSound}},
		APNs:         map[string]any{"payload": map[string]any{"aps": aps}},
	}, false)
	return id, sendError(err)
}

func (f *firebase) post(ctx context.Context, m message, dryRun bool) (string, error) {
	body, err := json.Marshal(map[string]any{"message": m, "validate_only": dryRun})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.sendURL, bytes.NewReader(body))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	res, err := f.client.Do(req)
	if err != nil {
		return "", err
	}

	defer func() { _ = res.Body.Close() }()

	b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return "", err
	}

	if res.StatusCode >= http.StatusBadRequest {
		return "", parseError(res, b)
	}

	var output struct {
		Name string `json:"name"`
	}
	err = json.Unmarshal(b, &output)
	return output.Name, err
}

type firebaseError struct {
	status     int
	retryAfter time.Duration
	Message    string `json:"message"`
	Details    []struct {
		ErrorCode string `json:"errorCode"`
	} `json:"details"`
}

func parseError(res *http.Response, body []byte) firebaseError {
	var failed struct{ Error firebaseError }
	_ = json.Unmarshal(body, &failed)
	seconds, _ := strconv.Atoi(res.Header.Get("Retry-After"))
	failed.Error.status = res.StatusCode
	failed.Error.retryAfter = time.Duration(seconds) * time.Second
	return failed.Error
}

func (e firebaseError) Error() string { return cmp.Or(e.Message, http.StatusText(e.status)) }

func (e firebaseError) code() string {
	for _, d := range e.Details {
		if d.ErrorCode != "" {
			return d.ErrorCode
		}
	}

	return ""
}

func (e firebaseError) temporary() bool {
	if e.status == http.StatusForbidden {
		return e.code() != codeWrongSender
	}

	return e.status == http.StatusUnauthorized || e.status >= http.StatusInternalServerError
}

func sendError(err error) error {
	failed, ok := errors.AsType[firebaseError](err)
	switch {
	case !ok:
		return err
	case failed.status == http.StatusTooManyRequests:
		return delivery.ThrottledError{Err: failed, Wait: max(failed.retryAfter, retryAfter)}
	case failed.temporary():
		return err
	case failed.code() == codeUnregistered:
		return delivery.RejectedError{Err: unregisteredError{failed}}
	default:
		return delivery.RejectedError{Err: failed}
	}
}

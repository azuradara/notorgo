package whatsapp

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
)

const (
	GraphURL = "https://graph.facebook.com/v27.0"

	codeOptedOut   = 131050
	numberFields   = "display_phone_number,quality_rating,whatsapp_business_manager_messaging_limit"
	templateFields = "id,name,language,category,status,rejected_reason,components"
)

var (
	client = &http.Client{Timeout: 20 * time.Second}

	throttledCodes = []int{4, 80007, 130429, 131056}
	temporaryCodes = []int{0, 1, 2, 10, 190, 200, 131000, 131005, 131016, 131031, 131042, 131048, 131057, 133010}
)

type graphError struct {
	status  int
	Code    int    `json:"code"`
	Message string `json:"message"`
	Reason  string `json:"error_user_msg"`
	Data    struct {
		Details string `json:"details"`
	} `json:"error_data"`
}

func (e graphError) Error() string {
	text := cmp.Or(e.Reason, e.Data.Details, e.Message, http.StatusText(e.status))
	if e.Code == 0 {
		return text
	}

	return fmt.Sprintf("%s (%d)", text, e.Code)
}

type graph struct {
	url   string
	token string
}

func (g graph) call(ctx context.Context, method, path string, input, output any) error {
	var body io.Reader
	if input != nil {
		b, err := json.Marshal(input)
		if err != nil {
			return err
		}

		body = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, g.url+"/"+path, body)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+g.token)
	req.Header.Set("Content-Type", "application/json")
	return do(req, output)
}

func do(req *http.Request, output any) error {
	res, err := client.Do(req)
	if err != nil {
		return err
	}

	defer func() { _ = res.Body.Close() }()

	b, err := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	if err != nil {
		return err
	}

	if res.StatusCode >= http.StatusBadRequest {
		var failed struct{ Error graphError }
		_ = json.Unmarshal(b, &failed)
		failed.Error.status = res.StatusCode
		return failed.Error
	}

	return json.Unmarshal(b, output)
}

type page[T any] struct {
	Data   []T `json:"data"`
	Paging struct {
		Next    string `json:"next"`
		Cursors struct {
			After string `json:"after"`
		} `json:"cursors"`
	} `json:"paging"`
}

func listAll[T any](ctx context.Context, g graph, path, fields string) ([]T, error) {
	query := url.Values{"fields": {fields}, "limit": {"100"}}
	var items []T
	for {
		var p page[T]
		if err := g.call(ctx, http.MethodGet, path+"?"+query.Encode(), nil, &p); err != nil {
			return nil, err
		}

		items = append(items, p.Data...)
		if p.Paging.Next == "" {
			return items, nil
		}

		query.Set("after", p.Paging.Cursors.After)
	}
}

type numberDetails struct {
	Phone   string `json:"display_phone_number"`
	Quality string `json:"quality_rating"`
	Limit   string `json:"whatsapp_business_manager_messaging_limit"`
}

func (g graph) number(ctx context.Context, id string) (numberDetails, error) {
	var details numberDetails
	err := g.call(ctx, http.MethodGet, url.PathEscape(id)+"?fields="+numberFields, nil, &details)
	return details, err
}

func (g graph) hasNumber(ctx context.Context, account, id string) (bool, error) {
	type phoneNumber struct{ ID string }
	numbers, err := listAll[phoneNumber](ctx, g, url.PathEscape(account)+"/phone_numbers", "id")
	return slices.Contains(numbers, phoneNumber{ID: id}), err
}

func (g graph) onboarding(ctx context.Context, account string) (string, error) {
	var output struct {
		Status string `json:"marketing_messages_onboarding_status"`
	}
	err := g.call(ctx, http.MethodGet, url.PathEscape(account)+"?fields=marketing_messages_onboarding_status", nil, &output)
	return output.Status, err
}

func (g graph) subscribe(ctx context.Context, account string) error {
	return g.call(ctx, http.MethodPost, url.PathEscape(account)+"/subscribed_apps", nil, new(any))
}

type remoteTemplate struct {
	ID         string          `json:"id"`
	Reason     string          `json:"rejected_reason"`
	Name       string          `json:"name"`
	Language   string          `json:"language"`
	Category   string          `json:"category"`
	Status     string          `json:"status"`
	Components json.RawMessage `json:"components"`
}

func (t remoteTemplate) params(account string) db.CreateWhatsAppTemplateParams {
	return db.CreateWhatsAppTemplateParams{
		AccountID:  account,
		Name:       t.Name,
		Language:   t.Language,
		Category:   t.Category,
		Status:     t.Status,
		Components: t.Components,
		ID:         t.ID,
		Reason:     strings.TrimPrefix(t.Reason, "NONE"),
	}
}

func (g graph) templates(ctx context.Context, account string) ([]remoteTemplate, error) {
	return listAll[remoteTemplate](ctx, g, url.PathEscape(account)+"/message_templates", templateFields)
}

func (g graph) template(ctx context.Context, id string) (remoteTemplate, error) {
	var t remoteTemplate
	err := g.call(ctx, http.MethodGet, url.PathEscape(id)+"?fields="+templateFields, nil, &t)
	return t, err
}

func (g graph) createTemplate(ctx context.Context, account string, fields map[string]any) (string, error) {
	var output struct{ ID string }
	err := g.call(ctx, http.MethodPost, url.PathEscape(account)+"/message_templates", fields, &output)
	return output.ID, err
}

func (g graph) editTemplate(ctx context.Context, id string, fields map[string]any) error {
	return g.call(ctx, http.MethodPost, url.PathEscape(id), fields, new(any))
}

func (g graph) deleteTemplate(ctx context.Context, account, name, id string) error {
	query := url.Values{"name": {name}, "hsm_id": {id}}
	return g.call(ctx, http.MethodDelete, url.PathEscape(account)+"/message_templates?"+query.Encode(), nil, new(any))
}

func (g graph) upload(ctx context.Context, app, filename, mediaType string, file []byte) (string, error) {
	query := url.Values{
		"file_name":   {filename},
		"file_length": {strconv.Itoa(len(file))},
		"file_type":   {mediaType},
	}
	var session struct{ ID string }
	if err := g.call(ctx, http.MethodPost, url.PathEscape(app)+"/uploads?"+query.Encode(), nil, &session); err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.url+"/"+session.ID, bytes.NewReader(file))
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "OAuth "+g.token)
	req.Header.Set("file_offset", "0")
	var output struct {
		Handle string `json:"h"`
	}
	err = do(req, &output)
	return output.Handle, err
}

func (g graph) send(ctx context.Context, number string, m delivery.Message) (string, error) {
	endpoint := "/messages"
	message := map[string]any{
		"messaging_product":        "whatsapp",
		"recipient_type":           "individual",
		"to":                       m.To[0],
		"biz_opaque_callback_data": m.ID,
	}
	if m.Payload == nil {
		message["type"] = "text"
		message["text"] = map[string]string{"body": m.Text}
	} else {
		message["type"] = "template"
		message["template"] = m.Payload
		if m.Marketing {
			endpoint = "/marketing_messages"
		}
	}

	var output struct {
		Messages []struct{ ID string }
	}
	if err := g.call(ctx, http.MethodPost, url.PathEscape(number)+endpoint, message, &output); err != nil {
		return "", sendError(err)
	}

	if len(output.Messages) == 0 {
		return "", nil
	}

	return output.Messages[0].ID, nil
}

func sendError(err error) error {
	failed, ok := errors.AsType[graphError](err)
	switch {
	case !ok:
		return err
	case slices.Contains(throttledCodes, failed.Code):
		return delivery.ThrottledError{Err: err, Wait: time.Minute}
	case slices.Contains(temporaryCodes, failed.Code), failed.status >= http.StatusInternalServerError:
		return err
	default:
		return delivery.RejectedError{Err: err}
	}
}

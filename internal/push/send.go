package push

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
)

const (
	perSecond  = 300
	retryAfter = time.Minute
)

var (
	errNoDevice = huma.Error410Gone("the contact has no device")
	platforms   = map[string]string{"android": "Android", "ios": "iOS"}
)

func (s *Service) Limits(ctx context.Context) (delivery.Limits, error) {
	_, err := s.app(ctx, true)
	if refused, ok := errors.AsType[huma.StatusError](err); ok {
		err = delivery.ThrottledError{Err: refused, Wait: retryAfter}
	}

	return delivery.Limits{PerSecond: perSecond}, err
}

func (s *Service) CheckDevices(ctx context.Context, marketing bool, contact int64) error {
	app, err := s.app(ctx, marketing)
	if err != nil {
		return err
	}

	devices, err := s.q.PushDevices(ctx, db.PushDevicesParams{AppID: app.ID, ContactID: contact})
	if err != nil {
		return err
	}

	if len(devices) == 0 {
		return errNoDevice
	}

	return nil
}

func (s *Service) Send(ctx context.Context, m delivery.Message) (delivery.Receipt, error) {
	app, err := s.app(ctx, m.Marketing)
	if err != nil {
		return delivery.Receipt{}, delivery.AsRejected(err)
	}

	devices, err := s.q.PushDevices(ctx, db.PushDevicesParams{AppID: app.ID, ContactID: *m.ContactID})
	if err != nil {
		return delivery.Receipt{}, err
	}

	if len(devices) == 0 {
		return delivery.Receipt{}, delivery.RejectedError{Err: errNoDevice}
	}

	n, err := s.notification(ctx, app, m)
	if err != nil {
		return delivery.Receipt{}, err
	}

	client, err := s.gateway(app)
	if err != nil {
		return delivery.Receipt{}, err
	}

	var receipt delivery.Receipt
	var rejected, temporary error
	for _, device := range devices {
		id, sendErr := client.Send(ctx, device.Token, n)
		if _, ok := errors.AsType[unregisteredError](sendErr); ok {
			if _, err := s.q.DeleteDevice(ctx, device.Token); err != nil {
				return delivery.Receipt{}, err
			}
		}

		receipt.Events = append(receipt.Events, deviceEvent(device, sendErr))
		receipt.ProviderID = cmp.Or(receipt.ProviderID, id)
		if _, ok := errors.AsType[delivery.RejectedError](sendErr); ok {
			rejected = sendErr
		} else if sendErr != nil {
			temporary = sendErr
		}
	}

	switch {
	case receipt.ProviderID != "":
		return receipt, nil
	case temporary != nil:
		return delivery.Receipt{}, temporary
	default:
		return receipt, rejected
	}
}

func (s *Service) notification(ctx context.Context, app db.PushApp, m delivery.Message) (notification, error) {
	var content PushContent
	if err := json.Unmarshal(m.Payload, &content); err != nil {
		return notification{}, err
	}

	var appData map[string]string
	if err := json.Unmarshal(app.Data, &appData); err != nil {
		return notification{}, err
	}

	values := map[string]any{
		"title":      content.Title,
		"body":       content.Body,
		"image":      content.Image,
		"link":       content.Link,
		"message_id": m.ID,
	}
	data := map[string]string{"link": content.Link, "message_id": m.ID}
	for key, value := range appData {
		if err := s.templates.FillTexts(ctx, values, false, &value); err != nil {
			return notification{}, delivery.RejectedError{Err: err}
		}

		data[key] = value
	}

	maps.Copy(data, content.Data)
	maps.DeleteFunc(data, func(_, value string) bool { return value == "" })
	return notification{
		Title: content.Title,
		Body:  content.Body,
		Image: content.Image,
		Sound: cmp.Or(app.Sound, "default"),
		Data:  data,
	}, nil
}

func (s *Service) gateway(app db.PushApp) (gateway, error) {
	key := string(app.Credentials)
	if client, ok := s.gateways.Get(key); ok {
		return client, nil
	}

	account, err := s.box.Open(app.Credentials)
	if err != nil {
		return nil, err
	}

	client, _, err := connect(s.firebaseURL, account)
	if err != nil {
		return nil, err
	}

	s.gateways.Add(key, client)
	return client, nil
}

func deviceEvent(device db.Device, err error) delivery.Event {
	event := delivery.Event{
		Type:      delivery.Sent,
		Recipient: device.Token,
		Detail:    strings.TrimSpace(platforms[device.Platform] + " " + device.AppVersion),
	}
	if err != nil {
		event.Type = delivery.Failed
		event.Detail += ": " + err.Error()
	}

	return event
}

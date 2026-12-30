package whatsapp_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/azuradara/notorgo/internal/delivery"
)

func transactionalMessage(phone string) delivery.Message {
	return delivery.Message{
		ID:      "1",
		To:      []string{phone},
		Content: delivery.Content{Payload: json.RawMessage(`{"name":"order_shipped","language":{"code":"en_US"}}`)},
	}
}

func marketingMessage(phone string) delivery.Message {
	return delivery.Message{
		ID:        "1",
		To:        []string{phone},
		Marketing: true,
		Content:   delivery.Content{Payload: json.RawMessage(`{"name":"promo","language":{"code":"fr"}}`)},
	}
}

func TestLimit(t *testing.T) {
	f := setup(t)
	phone := func(i int) string { return fmt.Sprintf("+21260000%04d", i) }
	set := func(limit, quality string) {
		t.Helper()
		f.meta.limit = limit
		f.meta.quality = quality
		f.sync(t)
	}
	send := func(promo bool, to int, want string) {
		t.Helper()
		m := transactionalMessage(phone(to))
		if promo {
			m = marketingMessage(phone(to))
		}

		_, err := f.whatsapp.Send(t.Context(), m)
		if want == "" {
			if err != nil {
				t.Errorf("got %v for %d", err, to)
			}

			return
		}

		if _, waits := errors.AsType[delivery.ThrottledError](err); !waits || !strings.Contains(err.Error(), want) {
			t.Errorf("got %v for %d, want %q", err, to, want)
		}
	}

	set("TIER_10", "GREEN")
	var group sync.WaitGroup
	for i := range 20 {
		group.Go(func() {
			_, _ = f.whatsapp.Send(t.Context(), marketingMessage(phone(i)))
		})
	}

	group.Wait()
	if len(f.meta.sent) != 8 {
		t.Fatalf("got %d messages", len(f.meta.sent))
	}

	send(true, 100, "daily limit")
	send(false, 101, "")
	send(false, 102, "")
	send(false, 103, "daily limit")
	send(false, 101, "")
	send(true, 101, "")
	set("TIER_10", "RED")
	send(true, 101, "quality")
	send(false, 101, "")
	set("", "GREEN")
	send(true, 101, "not known")
	send(false, 103, "")
	set("TIER_UNLIMITED", "GREEN")
	send(true, 104, "")
	if _, err := f.pool.Exec(t.Context(), `UPDATE whatsapp_reach SET reached_at = now() - interval '25 hours'`); err != nil {
		t.Fatal(err)
	}

	set("TIER_1K", "GREEN")
	send(true, 100, "")
	list, err := f.whatsapp.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if got, err := f.whatsapp.Status(t.Context(), list[0].ID); err != nil || got.Reached != 1 {
		t.Fatalf("got %+v, %v", got, err)
	}
}

package mcp

import (
	"cmp"
	"context"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/azuradara/notorgo/internal/api"
	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/messages"
)

type statsInput struct {
	Days int `json:"days,omitempty" minimum:"1" maximum:"365" doc:"Number of days back, 7 by default"`
}

func addMessageTools(s *sdk.Server, svc api.Services) {
	add(s, auth.Read, "list_messages",
		"List messages, newest first. Filter by type, status, recipient or metadata. Pass the last ID as after for the next page.",
		svc.Messages.List)

	add(s, auth.Read, "get_message",
		"Get a message with its body and its delivery events",
		byID(svc.Messages.Get))

	add(s, auth.Read, "message_stats",
		"Count messages per type and status",
		func(ctx context.Context, in statsInput) (list[messages.Stats], error) {
			return wrap(svc.Messages.Stats(ctx, cmp.Or(in.Days, 7), ""))
		})

	add(s, auth.Send, "send_message",
		"Send an email with a template or with subject, html and text, a WhatsApp message with a template from list_whatsapp_templates or with text, or a push notification with a template from list_push_templates",
		svc.Messages.Send)

	add(s, auth.Test, "test_message",
		"Send a test of a template, filled in for a contact, to your own addresses",
		svc.Messages.SendTest)

	add(s, auth.Send, "cancel_message", "Cancel a scheduled message", byID(svc.Messages.Cancel))
}

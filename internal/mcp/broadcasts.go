package mcp

import (
	"context"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/azuradara/notorgo/internal/api"
	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/broadcasts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/messages"
)

type pageInput struct {
	After string `json:"after,omitempty" pattern:"^[0-9a-f-]{36}$" doc:"The ID of the last broadcast of the previous page"`
}

type broadcastInput struct {
	ID string `json:"id,omitempty" pattern:"^[0-9a-f-]{36}$" doc:"Set it to change a draft"`
	broadcasts.Draft
}

type testInput struct {
	ID        string             `json:"id" pattern:"^[0-9a-f-]{36}$"`
	To        messages.Addresses `json:"to,omitempty" doc:"Only for email, where it is required"`
	ContactID string             `json:"contact_id,omitempty" doc:"Defaults to the first contact who would get the broadcast. Required for push, where the test is sent to the devices of this contact"`
}

type sendInput struct {
	ID     string     `json:"id" pattern:"^[0-9a-f-]{36}$"`
	SendAt *time.Time `json:"send_at,omitempty" doc:"Defaults to now"`
}

func addBroadcastTools(s *sdk.Server, svc api.Services) {
	add(s, auth.Read, "list_broadcasts",
		"List the last 50 broadcasts, newest first",
		func(ctx context.Context, in pageInput) (db.Page[broadcasts.Broadcast], error) {
			return svc.Broadcasts.List(ctx, broadcasts.Filter{After: in.After, Limit: 50})
		})

	add(s, auth.Read, "get_broadcast", "Get a broadcast with its status and stats", byID(svc.Broadcasts.Get))

	add(s, auth.Write, "save_broadcast",
		"Create a draft broadcast, or change one with its ID. Nothing is sent.",
		func(ctx context.Context, in broadcastInput) (broadcasts.Broadcast, error) {
			if in.ID == "" {
				return svc.Broadcasts.Create(ctx, in.Draft)
			}

			return svc.Broadcasts.Update(ctx, in.ID, in.Draft)
		})

	add(s, auth.Read, "preview_broadcast",
		"Count the recipients and render the message for the first one. Nothing is sent.",
		byID(svc.Broadcasts.Preview))

	add(s, auth.Read, "check_broadcast",
		"Find problems in the message of a broadcast. Use it before send_broadcast and tell the user about them.",
		byID(svc.Broadcasts.Check))

	add(s, auth.Test, "test_broadcast",
		"Send a test of an email broadcast to your own addresses, or of a push broadcast to a contact with an address of the organization",
		func(ctx context.Context, in testInput) (messages.Message, error) {
			return svc.Broadcasts.SendTest(ctx, in.ID, in.ContactID, in.To)
		})

	add(s, auth.Send, "send_broadcast",
		"Send a draft broadcast to its whole segment, now or at send_at. Tell the user the number of recipients and ask first.",
		func(ctx context.Context, in sendInput) (broadcasts.Broadcast, error) {
			return svc.Broadcasts.Send(ctx, in.ID, in.SendAt)
		})

	add(s, auth.Send, "pause_broadcast", "Pause a broadcast that is sending", byID(svc.Broadcasts.Pause))

	add(s, auth.Send, "resume_broadcast", "Resume a paused broadcast", byID(svc.Broadcasts.Resume))

	add(s, auth.Send, "cancel_broadcast",
		"Stop a broadcast for good, or set a scheduled one back to draft",
		byID(svc.Broadcasts.Cancel))
}

package mcp

import (
	"cmp"
	"context"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/azuradara/notorgo/internal/api"
	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/consent"
	"github.com/azuradara/notorgo/internal/delivery"
)

type channelInput struct {
	contactInput
	Channel string `json:"channel,omitempty" enum:"email,whatsapp,push" doc:"Defaults to 'email'"`
}

type subscriptionsInput struct {
	ContactID string `json:"contact_id"`
	consent.Change
}

func addConsentTools(s *sdk.Server, svc api.Services) {
	add(s, auth.Read, "list_topics", "List the topics a contact can subscribe to", all(svc.Consent.Topics))

	add(s, auth.Write, "save_topic",
		"Create a topic or replace its titles and descriptions",
		svc.Consent.SaveTopic)

	add(s, auth.Read, "get_subscriptions",
		"Get the topics a contact is subscribed to",
		func(ctx context.Context, in channelInput) (consent.Subscriptions, error) {
			return svc.Consent.Get(ctx, in.ID, cmp.Or(in.Channel, delivery.Email))
		})

	add(s, auth.Write, "save_subscriptions",
		"Change the topics a contact is subscribed to. Only subscribe a contact who asked for it.",
		func(ctx context.Context, in subscriptionsInput) (consent.Subscriptions, error) {
			return svc.Consent.Update(ctx, in.ContactID, in.Change)
		})
}

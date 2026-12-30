package mcp

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/azuradara/notorgo/internal/api"
	"github.com/azuradara/notorgo/internal/auth"
)

type list[T any] struct {
	Data []T `json:"data"`
}

type idInput struct {
	ID string `json:"id" pattern:"^[0-9a-f-]{36}$"`
}

func add[In, Out any](s *sdk.Server, scopes, name, description string, run func(context.Context, In) (Out, error)) {
	tool := &sdk.Tool{
		Name:         name,
		Description:  description,
		InputSchema:  schema[In](),
		OutputSchema: schema[Out](),
		Annotations:  &sdk.ToolAnnotations{ReadOnlyHint: scopes == auth.Read},
	}
	sdk.AddTool(s, tool, func(ctx context.Context, req *sdk.CallToolRequest, in In) (*sdk.CallToolResult, Out, error) {
		var none Out
		for scope := range strings.FieldsSeq(scopes) {
			if !slices.Contains(req.Extra.TokenInfo.Scopes, scope) {
				return nil, none, errors.New("the API key has no " + scope + " scope")
			}
		}

		out, err := run(ctx, in)
		if err != nil {
			return nil, none, api.Internal(err)
		}

		return nil, out, nil
	})
}

func schema[T any]() map[string]any {
	defs := huma.NewMapRegistry("#/$defs/", huma.DefaultSchemaNamer)
	root := defs.Schema(reflect.TypeFor[T](), false, "Input")
	return map[string]any{
		"type":                 "object",
		"properties":           root.Properties,
		"required":             root.Required,
		"additionalProperties": false,
		"$defs":                defs.Map(),
	}
}

func byID[T any](f func(context.Context, string) (T, error)) func(context.Context, idInput) (T, error) {
	return func(ctx context.Context, in idInput) (T, error) { return f(ctx, in.ID) }
}

func all[T any](f func(context.Context) ([]T, error)) func(context.Context, struct{}) (list[T], error) {
	return func(ctx context.Context, _ struct{}) (list[T], error) { return wrap(f(ctx)) }
}

func wrap[T any](v []T, err error) (list[T], error) { return list[T]{v}, err }

package api

import "context"

type object[T any] struct {
	Body T
}

type list[T any] struct {
	Body struct {
		Data []T `json:"data"`
	}
}

type rowPath struct {
	ID int64 `path:"id"`
}

type uuidPath struct {
	ID string `path:"id" format:"uuid"`
}

type input[T any] struct {
	Body T
}

func one[T any](v T, err error) (*object[T], error) {
	if err != nil {
		return nil, Internal(err)
	}

	return &object[T]{v}, nil
}

func many[T any](v []T, err error) (*list[T], error) {
	if err != nil {
		return nil, Internal(err)
	}

	out := &list[T]{}
	out.Body.Data = v
	return out, nil
}

func none(err error) (*struct{}, error) { return nil, Internal(err) }

func all[T any](f func(context.Context) ([]T, error)) func(context.Context, *struct{}) (*list[T], error) {
	return func(ctx context.Context, _ *struct{}) (*list[T], error) { return many(f(ctx)) }
}

func byID[T any](f func(context.Context, string) (T, error)) func(context.Context, *uuidPath) (*object[T], error) {
	return func(ctx context.Context, in *uuidPath) (*object[T], error) { return one(f(ctx, in.ID)) }
}

func byRow[T any](f func(context.Context, int64) (T, error)) func(context.Context, *rowPath) (*object[T], error) {
	return func(ctx context.Context, in *rowPath) (*object[T], error) { return one(f(ctx, in.ID)) }
}

func onRow(f func(context.Context, int64) error) func(context.Context, *rowPath) (*struct{}, error) {
	return func(ctx context.Context, in *rowPath) (*struct{}, error) { return none(f(ctx, in.ID)) }
}

func byBody[In, Out any](f func(context.Context, In) (Out, error)) func(context.Context, *input[In]) (*object[Out], error) {
	return func(ctx context.Context, in *input[In]) (*object[Out], error) { return one(f(ctx, in.Body)) }
}

package api

import (
	"context"
	"errors"
	"log/slog"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	characterNotInRepertoire = "22021"
	untranslatableCharacter  = "22P05"
)

func Internal(err error) error {
	if err == nil {
		return nil
	}

	if _, ok := errors.AsType[huma.StatusError](err); ok {
		return err
	}

	if hasNullCharacter(err) {
		return huma.Error422UnprocessableEntity("the request has a null character")
	}

	if !errors.Is(err, context.Canceled) {
		slog.Error("request failed", "err", err)
	}

	return huma.Error500InternalServerError("internal error")
}

func hasNullCharacter(err error) bool {
	e, ok := errors.AsType[*pgconn.PgError](err)
	return ok && (e.Code == characterNotInRepertoire || e.Code == untranslatableCharacter)
}

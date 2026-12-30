package db

import (
	"errors"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	invalidParameterValue = "22023"
	foreignKeyViolation   = "23503"
	uniqueViolation       = "23505"
)

func NoRows(err, notFound error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound
	}

	return err
}

func Found(n int64, err, missing error) error {
	if err == nil && n == 0 {
		return missing
	}

	return err
}

func Conflict(err error, duplicate, used string) error {
	switch code(err) {
	case uniqueViolation:
		return huma.Error409Conflict(duplicate)
	case foreignKeyViolation:
		return huma.Error409Conflict(used)
	}

	return err
}

func Timezone(err error) error {
	if code(err) == invalidParameterValue {
		return huma.Error422UnprocessableEntity("unknown timezone")
	}

	return err
}

func UnknownType(err error) error {
	if e, ok := errors.AsType[*pgconn.PgError](err); ok && e.ConstraintName == "objects_type_fkey" {
		return huma.Error422UnprocessableEntity("unknown object type")
	}

	return err
}

func code(err error) string {
	if e, ok := errors.AsType[*pgconn.PgError](err); ok {
		return e.Code
	}

	return ""
}

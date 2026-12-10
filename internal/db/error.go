package db

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

const foreignKeyViolationCode = "23503"

func IsForeignKeyViolation(err error, constraint string) bool {
	postgresErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && postgresErr.Code == foreignKeyViolationCode && postgresErr.ConstraintName == constraint
}

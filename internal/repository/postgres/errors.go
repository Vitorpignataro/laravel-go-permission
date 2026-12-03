package postgres

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/Vitorpignataro/laravel-go-permission/contracts"
)

const (
	sqlStateUniqueViolation = "23505"
)

type sqlStateError interface {
	SQLState() string
}

func hasSQLState(err error, state string) bool {
	var stateErr sqlStateError

	return errors.As(err, &stateErr) &&
		stateErr.SQLState() == state
}

func mapRoleError(operation string, err error) error {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return fmt.Errorf(
			"%s: %w",
			operation,
			contracts.ErrRoleNotFound,
		)

	case hasSQLState(err, sqlStateUniqueViolation):
		return fmt.Errorf(
			"%s: %w",
			operation,
			contracts.ErrConflict,
		)

	default:
		return fmt.Errorf(
			"%s: %w",
			operation,
			err,
		)
	}
}

package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
	"github.com/Vitorpignataro/laravel-go-permission/contracts"
)

// DBTX represents a database connection or transaction.
type DBTX interface {
	ExecContext(
		ctx context.Context,
		query string,
		args ...any,
	) (sql.Result, error)

	QueryContext(
		ctx context.Context,
		query string,
		args ...any,
	) (*sql.Rows, error)

	QueryRowContext(
		ctx context.Context,
		query string,
		args ...any,
	) *sql.Row
}

// Repository implements PostgreSQL persistence operations.
type Repository struct {
	db DBTX
}

var (
	_ DBTX = (*sql.DB)(nil)
	_ DBTX = (*sql.Tx)(nil)

	_ contracts.RoleRepository = (*Repository)(nil)
)

// New creates a repository using a caller-owned database handle.
// The provided database handle must be non-nil.
func New(db DBTX) *Repository {
	return &Repository{
		db: db,
	}
}

func validateID(id int64) error {
	if id <= 0 {
		return fmt.Errorf(
			"%w: ID must be greater than zero",
			authz.ErrInvalidInput,
		)
	}

	return nil
}

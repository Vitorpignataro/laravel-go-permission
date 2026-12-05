package permission

import (
	"context"
	"fmt"

	"go.laravel.com/db"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
	"github.com/Vitorpignataro/laravel-go-permission/internal/repository/postgres"
	"github.com/Vitorpignataro/laravel-go-permission/middleware"
)

var (
	_ middleware.Checker = (*Manager)(nil)
	_ postgres.DBTX      = (*db.DB)(nil)
)

// authorizationOnly exposes authorization methods
// without exposing the administrative Manager API.
type authorizationOnly struct {
	middleware.Checker
}

// NewLaravelAuthorization creates a read-only authorization
// checker using Laravel's managed primary database connection.
//
// The context must belong to a running Laravel application.
func NewLaravelAuthorization(
	ctx context.Context,
) (middleware.Checker, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	conn := db.Writer(ctx)

	if conn == nil {
		return nil, fmt.Errorf(
			"%w: Laravel database connection is required",
			authz.ErrInvalidInput,
		)
	}

	repo := postgres.New(conn)

	manager, err := newManager(repo)

	if err != nil {
		return nil, err
	}

	return authorizationOnly{
		Checker: manager,
	}, nil
}

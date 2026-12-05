// Package laravel provides native Laravel Go
// authorization middleware.
package laravel

import (
	"fmt"
	"log/slog"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	permission "github.com/Vitorpignataro/laravel-go-permission"
	"github.com/Vitorpignataro/laravel-go-permission/authz"
	"github.com/Vitorpignataro/laravel-go-permission/middleware"
)

// Guard provides native Laravel Go authorization middleware.
type Guard struct {
	provider middleware.Provider
}

// New creates a guard with a fixed authorization checker.
func New(
	checker middleware.Checker,
) *Guard {
	return NewWithProvider(
		middleware.Fixed(checker),
	)
}

// NewWithProvider creates a guard with a request-scoped
// authorization checker provider.
func NewWithProvider(
	provider middleware.Provider,
) *Guard {
	return &Guard{
		provider: provider,
	}
}

// NewFromContext creates a guard using Laravel's
// managed database connection.
func NewFromContext() *Guard {
	return NewWithProvider(
		permission.NewLaravelAuthorization,
	)
}

// Require requires one permission.
func (g *Guard) Require(
	name string,
) web.Middleware {
	return g.wrap(
		middleware.Permission(name),
	)
}

// RequireAny requires at least one permission.
func (g *Guard) RequireAny(
	names ...string,
) web.Middleware {
	return g.wrap(
		middleware.AnyPermission(names...),
	)
}

// RequireAll requires every permission.
func (g *Guard) RequireAll(
	names ...string,
) web.Middleware {
	return g.wrap(
		middleware.AllPermissions(names...),
	)
}

// RequireRole requires one role.
func (g *Guard) RequireRole(
	name string,
) web.Middleware {
	return g.wrap(
		middleware.Role(name),
	)
}

// RequireAnyRole requires at least one role.
func (g *Guard) RequireAnyRole(
	names ...string,
) web.Middleware {
	return g.wrap(
		middleware.AnyRole(names...),
	)
}

// RequireAllRoles requires every role.
func (g *Guard) RequireAllRoles(
	names ...string,
) web.Middleware {
	return g.wrap(
		middleware.AllRoles(names...),
	)
}

func (g *Guard) wrap(
	rule middleware.Rule,
) web.Middleware {
	return web.MiddlewareFunc(
		func(
			r *web.Request,
			next web.Next,
		) *web.Response {
			if err := rule.Validate(); err != nil {
				return failure(
					r,
					http.StatusInternalServerError,
					err,
				)
			}

			if g == nil ||
				g.provider == nil ||
				next == nil {
				return failure(
					r,
					http.StatusInternalServerError,
					fmt.Errorf(
						"%w: Laravel middleware is not configured",
						authz.ErrInvalidInput,
					),
				)
			}

			if err := r.Err(); err != nil {
				return failure(
					r,
					http.StatusInternalServerError,
					err,
				)
			}

			userID := auth.ID(r)

			status, err := rule.Check(
				r,
				g.provider,
				userID,
			)

			if err != nil || status != http.StatusOK {
				return failure(
					r,
					status,
					err,
				)
			}

			return next(r)
		},
	)
}

// failure returns a generic Laravel error response
// without exposing the underlying operational error.
func failure(
	r *web.Request,
	status int,
	err error,
) *web.Response {
	if err != nil {
		slog.ErrorContext(
			r,
			"Laravel authorization middleware failed",
			"error",
			err,
		)

		status = http.StatusInternalServerError
	}

	return web.Abort(status).
		WithHeader("Cache-Control", "no-store")
}

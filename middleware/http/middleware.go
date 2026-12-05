package httpmiddleware

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
	"github.com/Vitorpignataro/laravel-go-permission/middleware"
)

// SubjectResolver retrieves an authenticated subject
// from a trusted request context.
// An empty subject with no error represents a guest.
type SubjectResolver func(
	r *http.Request,
) (string, error)

// Guard provides authorization middleware for net/http.
type Guard struct {
	provider middleware.Provider
	resolve  SubjectResolver
}

// New creates a guard with a fixed authorization checker.
func New(
	checker middleware.Checker,
	resolver SubjectResolver,
) *Guard {
	return NewWithProvider(
		middleware.Fixed(checker),
		resolver,
	)
}

// NewWithProvider creates a guard with a request-scoped
// authorization checker provider.
func NewWithProvider(
	provider middleware.Provider,
	resolver SubjectResolver,
) *Guard {
	return &Guard{
		provider: provider,
		resolve:  resolver,
	}
}

// Require requires one permission.
func (g *Guard) Require(
	name string,
) func(http.Handler) http.Handler {
	return g.wrap(
		middleware.Permission(name),
	)
}

// RequireAny requires at least one permission.
func (g *Guard) RequireAny(
	names ...string,
) func(http.Handler) http.Handler {
	return g.wrap(
		middleware.AnyPermission(names...),
	)
}

// RequireAll requires every permission.
func (g *Guard) RequireAll(
	names ...string,
) func(http.Handler) http.Handler {
	return g.wrap(
		middleware.AllPermissions(names...),
	)
}

// RequireRole requires one role.
func (g *Guard) RequireRole(
	name string,
) func(http.Handler) http.Handler {
	return g.wrap(
		middleware.Role(name),
	)
}

// RequireAnyRole requires at least one role.
func (g *Guard) RequireAnyRole(
	names ...string,
) func(http.Handler) http.Handler {
	return g.wrap(
		middleware.AnyRole(names...),
	)
}

// RequireAllRoles requires every role.
func (g *Guard) RequireAllRoles(
	names ...string,
) func(http.Handler) http.Handler {
	return g.wrap(
		middleware.AllRoles(names...),
	)
}

func (g *Guard) wrap(
	rule middleware.Rule,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				ctx := r.Context()

				if err := rule.Validate(); err != nil {
					writeFailure(
						w,
						r,
						http.StatusInternalServerError,
						err,
					)

					return
				}

				if g == nil ||
					g.resolve == nil ||
					g.provider == nil ||
					next == nil {
					writeFailure(
						w,
						r,
						http.StatusInternalServerError,
						fmt.Errorf(
							"%w: middleware is not configured",
							authz.ErrInvalidInput,
						),
					)

					return
				}

				if err := ctx.Err(); err != nil {
					writeFailure(
						w,
						r,
						http.StatusInternalServerError,
						err,
					)

					return
				}

				userID, err := g.resolve(r)

				if err != nil {
					writeFailure(
						w,
						r,
						http.StatusInternalServerError,
						err,
					)

					return
				}

				status, err := rule.Check(
					ctx,
					g.provider,
					userID,
				)

				if err != nil || status != http.StatusOK {
					writeFailure(
						w,
						r,
						status,
						err,
					)

					return
				}

				next.ServeHTTP(w, r)
			},
		)
	}
}

// writeFailure writes a generic error response
// without exposing operational details.
func writeFailure(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	err error,
) {
	if err != nil {
		slog.ErrorContext(
			r.Context(),
			"authorization middleware failed",
			"error",
			err,
		)

		status = http.StatusInternalServerError
	}

	w.Header().Set(
		"Cache-Control",
		"no-store",
	)

	http.Error(
		w,
		http.StatusText(status),
		status,
	)
}

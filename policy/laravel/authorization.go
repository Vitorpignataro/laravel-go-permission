package laravel

import (
	"context"
	"fmt"

	permission "github.com/Vitorpignataro/laravel-go-permission"
	"github.com/Vitorpignataro/laravel-go-permission/authz"
	"github.com/Vitorpignataro/laravel-go-permission/policy"
	"go.laravel.com/auth"
)

// SubjectIdentifier maps an authenticated application
// user to its canonical authorization identifier.
type SubjectIdentifier[U any] func(
	user *U,
) string

// ResourceCondition evaluates a resource using
// the authenticated user and resource metadata.
type ResourceCondition[U any] func(
	ctx context.Context,
	user *U,
	resource authz.Resource,
) (bool, error)

// Authorize requires both a global RBAC permission and an application-defined resource condition.
// This function must run within an initialized Laravel context with an authentication guard for U.
func Authorize[U any](
	ctx context.Context,
	action string,
	resource authz.Resource,
	identify SubjectIdentifier[U],
	condition ResourceCondition[U],
) error {

	if ctx == nil {
		return fmt.Errorf(
			"%w: context is required",
			authz.ErrInvalidInput,
		)
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	ability := newAbility(
		ctx,
		action,
		resource,
		identify,
		condition,
		checkLaravelPermission,
	)

	return auth.Authorize(ctx, ability)
}

// checkLaravelPermission uses the primary-directed database connection managed by Laravel.
func checkLaravelPermission(
	ctx context.Context,
	subjectID string,
	action string,
) (bool, error) {
	checker, err := permission.NewLaravelAuthorization(
		ctx,
	)

	if err != nil {
		return false, err
	}

	return checker.Can(
		ctx,
		subjectID,
		action,
	)
}

// newAbility constructs a request-scoped Laravel
// Go v0.1.0 authorization ability.
//
// The request context is captured by the closure.
func newAbility[U any](
	ctx context.Context,
	action string,
	resource authz.Resource,
	identify SubjectIdentifier[U],
	condition ResourceCondition[U],
	check policy.PermissionCheck,
) auth.Ability[U] {
	return func(user *U) error {
		if user == nil {
			return auth.Allow(false)
		}

		if identify == nil {
			return fmt.Errorf(
				"%w: subject identifier is required",
				authz.ErrInvalidInput,
			)
		}

		if condition == nil {
			return fmt.Errorf(
				"%w: resource condition is required",
				authz.ErrInvalidInput,
			)
		}

		subjectID := identify(user)

		request := authz.Request{
			SubjectID: subjectID,
			Action:    action,
			Resource:  &resource,
		}

		decision, err := policy.Evaluate(
			ctx,
			check,
			request,
			func(
				ctx context.Context,
				request authz.Request,
			) (bool, error) {
				return condition(
					ctx,
					user,
					*request.Resource,
				)
			},
		)

		if err != nil {
			return err
		}

		return auth.Allow(
			decision.Allowed,
		)
	}
}

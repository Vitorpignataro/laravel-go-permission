package rbac

import (
	"context"
	"fmt"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
	"github.com/Vitorpignataro/laravel-go-permission/models"
)

// PermissionChecker provides effective permission checks.
// Implementations must use an authoritative data source.
type PermissionChecker interface {
	HasEffectivePermission(
		ctx context.Context,
		userID string,
		permissionName string,
	) (bool, error)
}

// Evaluator implements role-based access control.
type Evaluator struct {
	checker PermissionChecker
}

var _ authz.Evaluator = (*Evaluator)(nil)

// NewEvaluator creates an evaluator with an injected permission checker.
// The checker must be non-nil, including its underlying value.
func NewEvaluator(
	checker PermissionChecker,
) (*Evaluator, error) {
	if checker == nil {
		return nil, fmt.Errorf(
			"%w: permission checker is required",
			authz.ErrInvalidInput,
		)
	}

	return &Evaluator{
		checker: checker,
	}, nil
}

// Evaluate checks a global action, not access to
// a specific resource.
func (e *Evaluator) Evaluate(
	ctx context.Context,
	request authz.Request,
) (authz.Decision, error) {
	deny := authz.Decision{}

	if e == nil || e.checker == nil {
		return deny, fmt.Errorf(
			"%w: evaluator is not configured",
			authz.ErrInvalidInput,
		)
	}

	if err := ctx.Err(); err != nil {
		return deny, err
	}

	if err := authz.ValidateSubjectID(
		request.SubjectID,
	); err != nil {
		return deny, err
	}

	if err := models.ValidateName(
		request.Action,
	); err != nil {
		return deny, err
	}

	if request.Resource != nil {
		return deny, fmt.Errorf(
			"%w: resource-specific authorization is not supported by RBAC",
			authz.ErrInvalidInput,
		)
	}

	allowed, err := e.checker.HasEffectivePermission(
		ctx,
		request.SubjectID,
		request.Action,
	)

	if err != nil {
		return deny, fmt.Errorf(
			"rbac evaluation: %w",
			err,
		)
	}

	if err := ctx.Err(); err != nil {
		return deny, err
	}

	return authz.Decision{
		Allowed: allowed,
	}, nil

}

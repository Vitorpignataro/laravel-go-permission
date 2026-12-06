// Package policy composes global permissions with
// application-defined resource authorization conditions.
package policy

import (
	"context"
	"fmt"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
	"github.com/Vitorpignataro/laravel-go-permission/models"
)

// PermissionCheck verifies a global permission
// for a subject.
type PermissionCheck func(
	ctx context.Context,
	subjectID string,
	action string,
) (bool, error)

// Condition evaluates application-specific
// authorization rules for a resource.
type Condition func(
	ctx context.Context,
	request authz.Request,
) (bool, error)

// Evaluate requires both a global permission
// and a resource-specific condition.
//
// Missing configuration, invalid input and operational
// errors must never grant access.
func Evaluate(
	ctx context.Context,
	check PermissionCheck,
	request authz.Request,
	condition Condition,
) (authz.Decision, error) {
	deny := authz.Decision{}

	if ctx == nil {
		return deny, fmt.Errorf(
			"%w: context is required",
			authz.ErrInvalidInput,
		)
	}

	if err := ctx.Err(); err != nil {
		return deny, err
	}

	if check == nil {
		return deny, fmt.Errorf(
			"%w: permission checker is required",
			authz.ErrInvalidInput,
		)
	}

	if condition == nil {
		return deny, fmt.Errorf(
			"%w: resource condition is required",
			authz.ErrInvalidInput,
		)
	}

	if err := validateRequest(request); err != nil {
		return deny, err
	}

	// Copy resource metadata before evaluation.
	resource := *request.Resource
	request.Resource = &resource

	// The RBAC check evaluates only the global action.
	allowed, err := check(
		ctx,
		request.SubjectID,
		request.Action,
	)

	if err != nil {
		return deny, fmt.Errorf(
			"policy permission check: %w",
			err,
		)
	}

	if err := ctx.Err(); err != nil {
		return deny, err
	}

	if !allowed {
		return deny, nil
	}

	// Only evaluate contextual conditions after
	// the global permission has been granted.
	allowed, err = condition(
		ctx,
		request,
	)

	if err != nil {
		return deny, fmt.Errorf(
			"policy resource condition: %w",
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

// validateRequest validates resource-level
// authorization input.
func validateRequest(
	request authz.Request,
) error {
	if err := authz.ValidateSubjectID(
		request.SubjectID,
	); err != nil {
		return err
	}

	if err := models.ValidateName(
		request.Action,
	); err != nil {
		return err
	}

	if request.Resource == nil {
		return fmt.Errorf(
			"%w: resource is required",
			authz.ErrInvalidInput,
		)
	}

	if err := models.ValidateName(
		request.Resource.Type,
	); err != nil {
		return fmt.Errorf(
			"invalid resource type: %w",
			err,
		)
	}

	if err := authz.ValidateSubjectID(
		request.Resource.ID,
	); err != nil {
		return fmt.Errorf(
			"invalid resource ID: %w",
			err,
		)
	}

	return nil
}

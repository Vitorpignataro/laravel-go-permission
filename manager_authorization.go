package permission

import (
	"context"
	"fmt"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
	"github.com/Vitorpignataro/laravel-go-permission/models"
)

var _ authz.Evaluator = (*Manager)(nil)

// Evaluate evaluates a generic authorization request.
func (m *Manager) Evaluate(
	ctx context.Context,
	request authz.Request,
) (authz.Decision, error) {
	deny := authz.Decision{}

	if err := m.ready(); err != nil {
		return deny, err
	}

	if err := ctx.Err(); err != nil {
		return deny, err
	}

	decision, err := m.evaluator.Evaluate(
		ctx,
		request,
	)

	if err != nil {
		return deny, err
	}

	if err := ctx.Err(); err != nil {
		return deny, err
	}

	return decision, nil
}

// Can checks whether a subject has an effective
// permission for a global action.
func (m *Manager) Can(
	ctx context.Context,
	userID string,
	action string,
) (bool, error) {
	decision, err := m.Evaluate(
		ctx,
		authz.Request{
			SubjectID: userID,
			Action:    action,
		},
	)

	if err != nil {
		return false, err
	}

	return decision.Allowed, nil
}

// Authorize requires an effective permission.
func (m *Manager) Authorize(
	ctx context.Context,
	userID string,
	action string,
) error {
	allowed, err := m.Can(
		ctx,
		userID,
		action,
	)

	if err != nil {
		return err
	}

	if !allowed {
		return authz.ErrForbidden
	}

	return nil
}

// CanAny checks whether at least one requested
// permission belongs to the subject.
func (m *Manager) CanAny(
	ctx context.Context,
	userID string,
	actions ...string,
) (bool, error) {
	if err := m.ready(); err != nil {
		return false, err
	}

	return matchNames(
		ctx,
		userID,
		actions,
		false,
		m.store.ListEffectivePermissionNames,
	)
}

// CanAll checks whether every requested permission
// belongs to the subject.
func (m *Manager) CanAll(
	ctx context.Context,
	userID string,
	actions ...string,
) (bool, error) {
	if err := m.ready(); err != nil {
		return false, err
	}

	return matchNames(
		ctx,
		userID,
		actions,
		true,
		m.store.ListEffectivePermissionNames,
	)
}

// HasRole checks exact role membership.
func (m *Manager) HasRole(
	ctx context.Context,
	userID string,
	roleName string,
) (bool, error) {
	if err := m.ready(); err != nil {
		return false, err
	}

	allowed, err := m.store.HasRole(
		ctx,
		userID,
		roleName,
	)

	if err != nil {
		return false, err
	}

	if err := ctx.Err(); err != nil {
		return false, err
	}

	return allowed, nil
}

// HasAnyRole checks at least one role membership.
func (m *Manager) HasAnyRole(
	ctx context.Context,
	userID string,
	roleNames ...string,
) (bool, error) {
	if err := m.ready(); err != nil {
		return false, err
	}

	return matchNames(
		ctx,
		userID,
		roleNames,
		false,
		m.store.ListUserRoleNames,
	)
}

// HasAllRoles checks all requested role memberships.
func (m *Manager) HasAllRoles(
	ctx context.Context,
	userID string,
	roleNames ...string,
) (bool, error) {
	if err := m.ready(); err != nil {
		return false, err
	}

	return matchNames(
		ctx,
		userID,
		roleNames,
		true,
		m.store.ListUserRoleNames,
	)
}

// HasDirectPermission checks only permissions
// granted directly to a subject.
func (m *Manager) HasDirectPermission(
	ctx context.Context,
	userID string,
	permissionName string,
) (bool, error) {
	if err := m.ready(); err != nil {
		return false, err
	}

	allowed, err := m.store.HasDirectPermission(
		ctx,
		userID,
		permissionName,
	)

	if err != nil {
		return false, err
	}

	if err := ctx.Err(); err != nil {
		return false, err
	}

	return allowed, nil
}

// ListUserRoleNames returns assigned role names.
func (m *Manager) ListUserRoleNames(
	ctx context.Context,
	userID string,
) ([]string, error) {
	if err := m.ready(); err != nil {
		return nil, err
	}

	return m.store.ListUserRoleNames(
		ctx,
		userID,
	)
}

// ListDirectPermissionNames returns directly granted
// permission names.
func (m *Manager) ListDirectPermissionNames(
	ctx context.Context,
	userID string,
) ([]string, error) {
	if err := m.ready(); err != nil {
		return nil, err
	}

	return m.store.ListDirectPermissionNames(
		ctx,
		userID,
	)
}

// ListEffectivePermissionNames returns direct and
// inherited permission names.
func (m *Manager) ListEffectivePermissionNames(
	ctx context.Context,
	userID string,
) ([]string, error) {
	if err := m.ready(); err != nil {
		return nil, err
	}

	return m.store.ListEffectivePermissionNames(
		ctx,
		userID,
	)
}

// ListRolePermissionNames returns permissions
// assigned to a role.
func (m *Manager) ListRolePermissionNames(
	ctx context.Context,
	roleID int64,
) ([]string, error) {
	if err := m.ready(); err != nil {
		return nil, err
	}

	return m.store.ListRolePermissionNames(
		ctx,
		roleID,
	)
}

// nameLoader retrieves all names associated
// with a subject.
type nameLoader func(
	ctx context.Context,
	userID string,
) ([]string, error)

// matchNames evaluates a set of requested names
// against a single storage snapshot.
func matchNames(
	ctx context.Context,
	userID string,
	requested []string,
	requireAll bool,
	load nameLoader,
) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}

	if err := authz.ValidateSubjectID(userID); err != nil {
		return false, err
	}

	if len(requested) == 0 {
		return false, fmt.Errorf(
			"%w: at least one name is required",
			authz.ErrInvalidInput,
		)
	}

	// Validate the entire request before
	// performing any storage operation.
	for _, name := range requested {
		if err := models.ValidateName(name); err != nil {
			return false, err
		}
	}

	names, err := load(ctx, userID)

	if err != nil {
		return false, err
	}

	if err := ctx.Err(); err != nil {
		return false, err
	}

	available := make(
		map[string]struct{},
		len(names),
	)

	for _, name := range names {
		available[name] = struct{}{}
	}

	for _, name := range requested {
		_, exists := available[name]

		if requireAll && !exists {
			return false, nil
		}

		if !requireAll && exists {
			return true, nil
		}
	}

	return requireAll, nil
}

package permission

import (
	"context"

	"github.com/Vitorpignataro/laravel-go-permission/models"
)

// Role management.
// CreateRole creates a role using its name.
func (m *Manager) CreateRole(
	ctx context.Context,
	name string,
) (models.Role, error) {
	return m.CreateRoleWithInput(
		ctx,
		models.RoleInput{
			Name: name,
		},
	)
}

// CreateRoleWithInput creates a role with additional metadata.
func (m *Manager) CreateRoleWithInput(
	ctx context.Context,
	input models.RoleInput,
) (models.Role, error) {
	if err := m.ready(); err != nil {
		return models.Role{}, err
	}

	return m.store.CreateRole(ctx, input)
}

// FindRoleByID retrieves a role by its identifier.
func (m *Manager) FindRoleByID(
	ctx context.Context,
	id int64,
) (models.Role, error) {
	if err := m.ready(); err != nil {
		return models.Role{}, err
	}

	return m.store.FindRoleByID(ctx, id)
}

// FindRoleByName retrieves a role by its exact name.
func (m *Manager) FindRoleByName(
	ctx context.Context,
	name string,
) (models.Role, error) {
	if err := m.ready(); err != nil {
		return models.Role{}, err
	}

	return m.store.FindRoleByName(ctx, name)
}

// ListRoles retrieves a paginated list of roles.
func (m *Manager) ListRoles(
	ctx context.Context,
	page models.Page,
) ([]models.Role, error) {
	if err := m.ready(); err != nil {
		return nil, err
	}

	return m.store.ListRoles(ctx, page)
}

// UpdateRole updates the editable fields of a role.
func (m *Manager) UpdateRole(
	ctx context.Context,
	id int64,
	input models.RoleInput,
) (models.Role, error) {
	if err := m.ready(); err != nil {
		return models.Role{}, err
	}

	return m.store.UpdateRole(ctx, id, input)
}

// DeleteRole permanently removes a role.
func (m *Manager) DeleteRole(
	ctx context.Context,
	id int64,
) error {
	if err := m.ready(); err != nil {
		return err
	}

	return m.store.DeleteRole(ctx, id)
}

// Permission management.

// CreatePermission creates a permission using its name.
func (m *Manager) CreatePermission(
	ctx context.Context,
	name string,
) (models.Permission, error) {
	return m.CreatePermissionWithInput(
		ctx,
		models.PermissionInput{
			Name: name,
		},
	)
}

// CreatePermissionWithInput creates a permission
// with additional metadata.
func (m *Manager) CreatePermissionWithInput(
	ctx context.Context,
	input models.PermissionInput,
) (models.Permission, error) {
	if err := m.ready(); err != nil {
		return models.Permission{}, err
	}

	return m.store.CreatePermission(ctx, input)
}

// FindPermissionByID retrieves a permission by ID.
func (m *Manager) FindPermissionByID(
	ctx context.Context,
	id int64,
) (models.Permission, error) {
	if err := m.ready(); err != nil {
		return models.Permission{}, err
	}

	return m.store.FindPermissionByID(ctx, id)
}

// FindPermissionByName retrieves a permission by name.
func (m *Manager) FindPermissionByName(
	ctx context.Context,
	name string,
) (models.Permission, error) {
	if err := m.ready(); err != nil {
		return models.Permission{}, err
	}

	return m.store.FindPermissionByName(ctx, name)
}

// ListPermissions retrieves a paginated permission list.
func (m *Manager) ListPermissions(
	ctx context.Context,
	page models.Page,
) ([]models.Permission, error) {
	if err := m.ready(); err != nil {
		return nil, err
	}

	return m.store.ListPermissions(ctx, page)
}

// UpdatePermission updates a permission.
func (m *Manager) UpdatePermission(
	ctx context.Context,
	id int64,
	input models.PermissionInput,
) (models.Permission, error) {
	if err := m.ready(); err != nil {
		return models.Permission{}, err
	}

	return m.store.UpdatePermission(ctx, id, input)
}

// DeletePermission permanently removes a permission.
func (m *Manager) DeletePermission(
	ctx context.Context,
	id int64,
) error {
	if err := m.ready(); err != nil {
		return err
	}

	return m.store.DeletePermission(ctx, id)
}

// Role permissions.

// GrantPermissionToRole grants a permission to a role.
func (m *Manager) GrantPermissionToRole(
	ctx context.Context,
	roleID int64,
	permissionID int64,
) error {
	if err := m.ready(); err != nil {
		return err
	}

	return m.store.GrantPermissionToRole(
		ctx,
		roleID,
		permissionID,
	)
}

// RevokePermissionFromRole revokes a role permission.
func (m *Manager) RevokePermissionFromRole(
	ctx context.Context,
	roleID int64,
	permissionID int64,
) error {
	if err := m.ready(); err != nil {
		return err
	}

	return m.store.RevokePermissionFromRole(
		ctx,
		roleID,
		permissionID,
	)
}

// SyncRolePermissions replaces a role's permission set.
func (m *Manager) SyncRolePermissions(
	ctx context.Context,
	roleID int64,
	permissionIDs []int64,
) error {
	if err := m.ready(); err != nil {
		return err
	}

	return m.store.SyncRolePermissions(
		ctx,
		roleID,
		permissionIDs,
	)
}

// Subject roles.

// AssignRole assigns a role using its exact name.
func (m *Manager) AssignRole(
	ctx context.Context,
	userID string,
	roleName string,
) error {
	if err := m.ready(); err != nil {
		return err
	}

	return m.store.AssignRoleByName(
		ctx,
		userID,
		roleName,
	)
}

// AssignRoleToUser assigns a role using its ID.
func (m *Manager) AssignRoleToUser(
	ctx context.Context,
	userID string,
	roleID int64,
) error {
	if err := m.ready(); err != nil {
		return err
	}

	return m.store.AssignRoleToUser(
		ctx,
		userID,
		roleID,
	)
}

// RemoveRoleFromUser removes a role assignment.
func (m *Manager) RemoveRoleFromUser(
	ctx context.Context,
	userID string,
	roleID int64,
) error {
	if err := m.ready(); err != nil {
		return err
	}

	return m.store.RemoveRoleFromUser(
		ctx,
		userID,
		roleID,
	)
}

// SyncUserRoles replaces a subject's assigned roles.
func (m *Manager) SyncUserRoles(
	ctx context.Context,
	userID string,
	roleIDs []int64,
) error {
	if err := m.ready(); err != nil {
		return err
	}

	return m.store.SyncUserRoles(
		ctx,
		userID,
		roleIDs,
	)
}

// Direct permissions.

// GrantPermissionToUser grants a direct permission.
func (m *Manager) GrantPermissionToUser(
	ctx context.Context,
	userID string,
	permissionID int64,
) error {
	if err := m.ready(); err != nil {
		return err
	}

	return m.store.GrantPermissionToUser(
		ctx,
		userID,
		permissionID,
	)
}

// RevokePermissionFromUser revokes a direct permission.
func (m *Manager) RevokePermissionFromUser(
	ctx context.Context,
	userID string,
	permissionID int64,
) error {
	if err := m.ready(); err != nil {
		return err
	}

	return m.store.RevokePermissionFromUser(
		ctx,
		userID,
		permissionID,
	)
}

// SyncUserPermissions replaces direct permissions.
func (m *Manager) SyncUserPermissions(
	ctx context.Context,
	userID string,
	permissionIDs []int64,
) error {
	if err := m.ready(); err != nil {
		return err
	}

	return m.store.SyncUserPermissions(
		ctx,
		userID,
		permissionIDs,
	)
}

// ClearUserAssignments removes all role and direct
// permission assignments for a subject.
func (m *Manager) ClearUserAssignments(
	ctx context.Context,
	userID string,
) error {
	if err := m.ready(); err != nil {
		return err
	}

	return m.store.ClearUserAssignments(
		ctx,
		userID,
	)
}

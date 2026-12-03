package contracts

import "context"

// AssignmentRepository manages RBAC relationships.
type AssignmentRepository interface {
	// Role permissions.

	GrantPermissionToRole(
		ctx context.Context,
		roleID int64,
		permissionID int64,
	) error

	RevokePermissionFromRole(
		ctx context.Context,
		roleID int64,
		permissionID int64,
	) error

	SyncRolePermissions(
		ctx context.Context,
		roleID int64,
		permissionIDs []int64,
	) error

	// User roles.

	AssignRoleToUser(
		ctx context.Context,
		userID string,
		roleID int64,
	) error

	RemoveRoleFromUser(
		ctx context.Context,
		userID string,
		roleID int64,
	) error

	SyncUserRoles(
		ctx context.Context,
		userID string,
		roleIDs []int64,
	) error

	// Direct user permissions.

	GrantPermissionToUser(
		ctx context.Context,
		userID string,
		permissionID int64,
	) error

	RevokePermissionFromUser(
		ctx context.Context,
		userID string,
		permissionID int64,
	) error

	SyncUserPermissions(
		ctx context.Context,
		userID string,
		permissionIDs []int64,
	) error

	// Identity lifecycle.

	ClearUserAssignments(
		ctx context.Context,
		userID string,
	) error
}

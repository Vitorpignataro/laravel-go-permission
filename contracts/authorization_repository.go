package contracts

import "context"

// AuthorizationRepository provides RBAC
// authorization queries.
type AuthorizationRepository interface {
	HasRole(
		ctx context.Context,
		userID string,
		roleName string,
	) (bool, error)

	HasDirectPermission(
		ctx context.Context,
		userID string,
		permissionName string,
	) (bool, error)

	HasEffectivePermission(
		ctx context.Context,
		userID string,
		permissionName string,
	) (bool, error)

	ListUserRoleNames(
		ctx context.Context,
		userID string,
	) ([]string, error)

	ListDirectPermissionNames(
		ctx context.Context,
		userID string,
	) ([]string, error)

	ListEffectivePermissionNames(
		ctx context.Context,
		userID string,
	) ([]string, error)

	ListRolePermissionNames(
		ctx context.Context,
		roleID int64,
	) ([]string, error)
}

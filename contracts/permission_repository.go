package contracts

import (
	"context"

	"github.com/Vitorpignataro/laravel-go-permission/models"
)

// PermissionRepository defines permission
// persistence operations.
type PermissionRepository interface {
	CreatePermission(
		ctx context.Context,
		input models.PermissionInput,
	) (models.Permission, error)

	FindPermissionByID(
		ctx context.Context,
		id int64,
	) (models.Permission, error)

	FindPermissionByName(
		ctx context.Context,
		name string,
	) (models.Permission, error)

	ListPermissions(
		ctx context.Context,
		page models.Page,
	) ([]models.Permission, error)

	UpdatePermission(
		ctx context.Context,
		id int64,
		input models.PermissionInput,
	) (models.Permission, error)

	DeletePermission(
		ctx context.Context,
		id int64,
	) error
}

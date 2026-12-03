package contracts

import (
	"context"

	"github.com/Vitorpignataro/laravel-go-permission/models"
)

// RoleRepository defines role persistence operations.
type RoleRepository interface {
	CreateRole(
		ctx context.Context,
		input models.RoleInput,
	) (models.Role, error)

	FindRoleByID(
		ctx context.Context,
		id int64,
	) (models.Role, error)

	FindRoleByName(
		ctx context.Context,
		name string,
	) (models.Role, error)

	ListRoles(
		ctx context.Context,
		page models.Page,
	) ([]models.Role, error)

	UpdateRole(
		ctx context.Context,
		id int64,
		input models.RoleInput,
	) (models.Role, error)

	DeleteRole(
		ctx context.Context,
		id int64,
	) error
}

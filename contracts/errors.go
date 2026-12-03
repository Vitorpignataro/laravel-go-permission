package contracts

import "errors"

var (
	ErrRoleNotFound = errors.New(
		"role not found",
	)

	ErrPermissionNotFound = errors.New(
		"permission not found",
	)

	ErrConflict = errors.New(
		"resource already exists or conflicts",
	)
)

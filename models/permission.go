package models

import "time"

// Permission represents an authorized action.
type Permission struct {
	ID          int64
	Name        string
	Description *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// PermissionInput represents the data required
// to create or update a permission.
type PermissionInput struct {
	Name        string
	Description *string
}

// Validate validates the permission input.
func (input PermissionInput) Validate() error {
	return ValidateName(input.Name)
}

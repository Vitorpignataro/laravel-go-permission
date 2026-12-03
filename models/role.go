package models

import "time"

// Role represents a collection of permissions.
type Role struct {
	ID          int64
	Name        string
	Description *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// RoleInput represents the data required to create
// or update a role.
type RoleInput struct {
	Name        string
	Description *string
}

// Validate validates the role input.
func (input RoleInput) Validate() error {
	return ValidateName(input.Name)
}

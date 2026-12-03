package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
	"github.com/Vitorpignataro/laravel-go-permission/contracts"
)

var _ contracts.AssignmentRepository = (*Repository)(nil)

// assignmentSpec describes an internal assignment relationship.
//
// All SQL identifiers are defined internally.
// They must never originate from external input.
type assignmentSpec struct {
	table        string
	ownerColumn  string
	ownerCast    string
	targetColumn string
	targetTable  string
	notFound     error
}

var (
	rolePermissions = assignmentSpec{
		table:        "prbac_role_permissions",
		ownerColumn:  "role_id",
		ownerCast:    "bigint",
		targetColumn: "permission_id",
		targetTable:  "prbac_permissions",
		notFound:     contracts.ErrPermissionNotFound,
	}

	userRoles = assignmentSpec{
		table:        "prbac_user_roles",
		ownerColumn:  "user_id",
		ownerCast:    "varchar",
		targetColumn: "role_id",
		targetTable:  "prbac_roles",
		notFound:     contracts.ErrRoleNotFound,
	}

	userPermissions = assignmentSpec{
		table:        "prbac_user_permissions",
		ownerColumn:  "user_id",
		ownerCast:    "varchar",
		targetColumn: "permission_id",
		targetTable:  "prbac_permissions",
		notFound:     contracts.ErrPermissionNotFound,
	}
)

type assignmentOperation uint8

const (
	assignmentGrant assignmentOperation = iota + 1
	assignmentRevoke
	assignmentSync
)

// normalizeIDs validates, deduplicates and sorts identifiers.
// The original slice is not modified.
func normalizeIDs(ids []int64) ([]int64, error) {
	result := make([]int64, 0, len(ids))
	seen := make(map[int64]struct{}, len(ids))

	for _, id := range ids {
		if err := validateID(id); err != nil {
			return nil, err
		}

		if _, exists := seen[id]; exists {
			continue
		}

		seen[id] = struct{}{}
		result = append(result, id)
	}

	slices.Sort(result)

	return result, nil
}

// resolveAssignmentOwner validates the owner identifier
// and returns its advisory lock key.
func resolveAssignmentOwner(
	owner any,
) (int64, error) {
	switch id := owner.(type) {
	case int64:
		if err := validateID(id); err != nil {
			return 0, err
		}

		return roleAssignmentLockKey(id), nil

	case string:
		if err := authz.ValidateSubjectID(id); err != nil {
			return 0, err
		}

		return userAssignmentLockKey(id), nil

	default:
		return 0, fmt.Errorf(
			"%w: unsupported assignment owner",
			authz.ErrInvalidInput,
		)
	}
}

// requireEntity verifies that a referenced entity exists.
//
// FOR KEY SHARE prevents concurrent deletion or changes
// to the referenced key while the transaction is active.
func requireEntity(
	ctx context.Context,
	db DBTX,
	table string,
	id int64,
	notFound error,
) error {
	query := fmt.Sprintf(`
		SELECT id
		FROM %s
		WHERE id = $1
		FOR KEY SHARE
	`, table)

	var existingID int64

	err := db.QueryRowContext(
		ctx,
		query,
		id,
	).Scan(&existingID)

	if err != nil {
		return mapEntityError(
			fmt.Sprintf("validate %s ID %d", table, id),
			err,
			notFound,
		)
	}

	return nil
}

// changeAssignments implements the shared assignment
// mutation workflow.
func (r *Repository) changeAssignments(
	ctx context.Context,
	spec assignmentSpec,
	owner any,
	ids []int64,
	operation assignmentOperation,
) error {
	lockKey, err := resolveAssignmentOwner(owner)

	if err != nil {
		return err
	}

	normalizedIDs, err := normalizeIDs(ids)

	if err != nil {
		return err
	}

	switch operation {
	case assignmentGrant, assignmentRevoke:
		if len(normalizedIDs) != 1 {
			return fmt.Errorf(
				"%w: expected exactly one assignment ID",
				authz.ErrInvalidInput,
			)
		}

	case assignmentSync:
		// An empty list is allowed.

	default:
		return fmt.Errorf(
			"%w: unknown assignment operation",
			authz.ErrInvalidInput,
		)
	}

	return r.withAssignmentTx(
		ctx,
		func(db DBTX) error {
			if err := acquireAssignmentLock(
				ctx,
				db,
				lockKey,
			); err != nil {
				return err
			}

			// Revocation is idempotent and does not
			// require referenced entities to exist.
			if operation != assignmentRevoke {
				if roleID, ok := owner.(int64); ok {
					err := requireEntity(
						ctx,
						db,
						"prbac_roles",
						roleID,
						contracts.ErrRoleNotFound,
					)

					if err != nil {
						return err
					}
				}

				// Validate all targets before writing.
				for _, id := range normalizedIDs {
					err := requireEntity(
						ctx,
						db,
						spec.targetTable,
						id,
						spec.notFound,
					)

					if err != nil {
						return err
					}
				}
			}

			switch operation {
			case assignmentGrant:
				return insertAssignment(
					ctx,
					db,
					spec,
					owner,
					normalizedIDs[0],
				)

			case assignmentRevoke:
				return deleteAssignment(
					ctx,
					db,
					spec,
					owner,
					normalizedIDs[0],
				)

			case assignmentSync:
				return syncAssignments(
					ctx,
					db,
					spec,
					owner,
					normalizedIDs,
				)
			}

			return fmt.Errorf(
				"%w: unknown assignment operation",
				authz.ErrInvalidInput,
			)
		},
	)
}

// insertAssignment creates an assignment if it
// does not already exist.
func insertAssignment(
	ctx context.Context,
	db DBTX,
	spec assignmentSpec,
	owner any,
	targetID int64,
) error {
	query := fmt.Sprintf(`
		INSERT INTO %s (
			%s,
			%s
		)
		VALUES ($1, $2)
		ON CONFLICT (%s, %s)
		DO NOTHING
	`,
		spec.table,
		spec.ownerColumn,
		spec.targetColumn,
		spec.ownerColumn,
		spec.targetColumn,
	)

	_, err := db.ExecContext(
		ctx,
		query,
		owner,
		targetID,
	)

	if err != nil {
		return fmt.Errorf(
			"insert assignment into %s: %w",
			spec.table,
			err,
		)
	}

	return nil
}

// deleteAssignment removes an assignment if it exists.
func deleteAssignment(
	ctx context.Context,
	db DBTX,
	spec assignmentSpec,
	owner any,
	targetID int64,
) error {
	query := fmt.Sprintf(`
		DELETE FROM %s
		WHERE %s = $1
		  AND %s = $2
	`,
		spec.table,
		spec.ownerColumn,
		spec.targetColumn,
	)

	_, err := db.ExecContext(
		ctx,
		query,
		owner,
		targetID,
	)

	if err != nil {
		return fmt.Errorf(
			"delete assignment from %s: %w",
			spec.table,
			err,
		)
	}

	return nil
}

// syncAssignments replaces the assignment set while
// preserving existing assignments and their timestamps.
//
// This function must be executed within a locked transaction.
func syncAssignments(
	ctx context.Context,
	db DBTX,
	spec assignmentSpec,
	owner any,
	ids []int64,
) error {
	encoded, err := json.Marshal(ids)

	if err != nil {
		return fmt.Errorf(
			"encode assignment identifiers: %w",
			err,
		)
	}

	// Remove assignments absent from the desired set.
	deleteQuery := fmt.Sprintf(`
		DELETE FROM %s
		WHERE %s = $1
		  AND %s NOT IN (
			SELECT value::bigint
			FROM jsonb_array_elements_text($2::jsonb)
		  )
	`,
		spec.table,
		spec.ownerColumn,
		spec.targetColumn,
	)

	_, err = db.ExecContext(
		ctx,
		deleteQuery,
		owner,
		string(encoded),
	)

	if err != nil {
		return fmt.Errorf(
			"sync delete assignments from %s: %w",
			spec.table,
			err,
		)
	}

	// An empty set means all assignments were removed.
	if len(ids) == 0 {
		return nil
	}

	// Add missing assignments without modifying
	// assignments that already exist.
	insertQuery := fmt.Sprintf(`
		INSERT INTO %s (
			%s,
			%s
		)
		SELECT
			$1::%s,
			value::bigint
		FROM jsonb_array_elements_text($2::jsonb)
		WHERE TRUE
		ON CONFLICT (%s, %s)
		DO NOTHING
	`,
		spec.table,
		spec.ownerColumn,
		spec.targetColumn,
		spec.ownerCast,
		spec.ownerColumn,
		spec.targetColumn,
	)

	_, err = db.ExecContext(
		ctx,
		insertQuery,
		owner,
		string(encoded),
	)

	if err != nil {
		return fmt.Errorf(
			"sync insert assignments into %s: %w",
			spec.table,
			err,
		)
	}

	return nil
}

// GrantPermissionToRole grants a permission to a role.
func (r *Repository) GrantPermissionToRole(
	ctx context.Context,
	roleID int64,
	permissionID int64,
) error {
	return r.changeAssignments(
		ctx,
		rolePermissions,
		roleID,
		[]int64{permissionID},
		assignmentGrant,
	)
}

// RevokePermissionFromRole removes a role permission.
func (r *Repository) RevokePermissionFromRole(
	ctx context.Context,
	roleID int64,
	permissionID int64,
) error {
	return r.changeAssignments(
		ctx,
		rolePermissions,
		roleID,
		[]int64{permissionID},
		assignmentRevoke,
	)
}

// SyncRolePermissions replaces all permissions
// assigned to a role.
func (r *Repository) SyncRolePermissions(
	ctx context.Context,
	roleID int64,
	permissionIDs []int64,
) error {
	return r.changeAssignments(
		ctx,
		rolePermissions,
		roleID,
		permissionIDs,
		assignmentSync,
	)
}

// AssignRoleToUser assigns a role to a subject.
func (r *Repository) AssignRoleToUser(
	ctx context.Context,
	userID string,
	roleID int64,
) error {
	return r.changeAssignments(
		ctx,
		userRoles,
		userID,
		[]int64{roleID},
		assignmentGrant,
	)
}

// RemoveRoleFromUser removes a subject's role.
func (r *Repository) RemoveRoleFromUser(
	ctx context.Context,
	userID string,
	roleID int64,
) error {
	return r.changeAssignments(
		ctx,
		userRoles,
		userID,
		[]int64{roleID},
		assignmentRevoke,
	)
}

// SyncUserRoles replaces all roles assigned to a subject.
func (r *Repository) SyncUserRoles(
	ctx context.Context,
	userID string,
	roleIDs []int64,
) error {
	return r.changeAssignments(
		ctx,
		userRoles,
		userID,
		roleIDs,
		assignmentSync,
	)
}

// GrantPermissionToUser grants a direct permission
// to a subject.
func (r *Repository) GrantPermissionToUser(
	ctx context.Context,
	userID string,
	permissionID int64,
) error {
	return r.changeAssignments(
		ctx,
		userPermissions,
		userID,
		[]int64{permissionID},
		assignmentGrant,
	)
}

// RevokePermissionFromUser removes a direct permission.
func (r *Repository) RevokePermissionFromUser(
	ctx context.Context,
	userID string,
	permissionID int64,
) error {
	return r.changeAssignments(
		ctx,
		userPermissions,
		userID,
		[]int64{permissionID},
		assignmentRevoke,
	)
}

// SyncUserPermissions replaces all direct permissions
// assigned to a subject.
func (r *Repository) SyncUserPermissions(
	ctx context.Context,
	userID string,
	permissionIDs []int64,
) error {
	return r.changeAssignments(
		ctx,
		userPermissions,
		userID,
		permissionIDs,
		assignmentSync,
	)
}

// ClearUserAssignments removes all roles and direct
// permissions assigned to a subject.
func (r *Repository) ClearUserAssignments(
	ctx context.Context,
	userID string,
) error {
	if err := authz.ValidateSubjectID(userID); err != nil {
		return err
	}

	return r.withAssignmentTx(
		ctx,
		func(db DBTX) error {
			err := acquireAssignmentLock(
				ctx,
				db,
				userAssignmentLockKey(userID),
			)

			if err != nil {
				return err
			}

			_, err = db.ExecContext(
				ctx,
				`
				DELETE FROM prbac_user_roles
				WHERE user_id = $1
				`,
				userID,
			)

			if err != nil {
				return fmt.Errorf(
					"clear user roles: %w",
					err,
				)
			}

			_, err = db.ExecContext(
				ctx,
				`
				DELETE FROM prbac_user_permissions
				WHERE user_id = $1
				`,
				userID,
			)

			if err != nil {
				return fmt.Errorf(
					"clear user permissions: %w",
					err,
				)
			}

			return nil
		},
	)
}

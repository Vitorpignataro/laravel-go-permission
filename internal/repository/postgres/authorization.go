package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
	"github.com/Vitorpignataro/laravel-go-permission/contracts"
	"github.com/Vitorpignataro/laravel-go-permission/models"
)

var _ contracts.AuthorizationRepository = (*Repository)(nil)

func (r *Repository) authorizationDB() (DBTX, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf(
			"authorization: database is not configured",
		)
	}

	switch db := r.db.(type) {
	case *sql.DB:
		if db == nil {
			return nil, fmt.Errorf(
				"authorization: nil database",
			)
		}

	case *sql.Tx:
		if db == nil {
			return nil, fmt.Errorf(
				"authorization: nil transaction",
			)
		}
	}

	return r.db, nil
}

func validateNamedSubject(userID, name string) error {
	if err := authz.ValidateSubjectID(userID); err != nil {
		return err
	}

	return models.ValidateName(name)
}

// authorizationExists executes a boolean authorization query.
func (r *Repository) authorizationExists(
	ctx context.Context,
	operation string,
	query string,
	args ...any,
) (bool, error) {
	db, err := r.authorizationDB()

	if err != nil {
		return false, err
	}

	var exists bool

	err = db.QueryRowContext(
		ctx,
		query,
		args...,
	).Scan(&exists)

	if err != nil {
		return false, fmt.Errorf(
			"%s: %w",
			operation,
			err,
		)
	}

	return exists, nil
}

// authorizationNames retrieves authorization names.
func (r *Repository) authorizationNames(
	ctx context.Context,
	operation string,
	query string,
	args ...any,
) ([]string, error) {
	db, err := r.authorizationDB()

	if err != nil {
		return nil, err
	}

	rows, err := db.QueryContext(
		ctx,
		query,
		args...,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"%s: %w",
			operation,
			err,
		)
	}

	defer rows.Close()

	names := make([]string, 0)

	for rows.Next() {
		var name string

		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf(
				"%s: %w",
				operation,
				err,
			)
		}

		names = append(names, name)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"%s: %w",
			operation,
			err,
		)
	}

	return names, nil
}

// HasRole checks whether a subject has a role.
func (r *Repository) HasRole(
	ctx context.Context,
	userID string,
	roleName string,
) (bool, error) {
	if err := validateNamedSubject(
		userID,
		roleName,
	); err != nil {
		return false, err
	}

	query := `
		SELECT EXISTS (
			SELECT 1
			FROM prbac_user_roles ur
			INNER JOIN prbac_roles r
				ON r.id = ur.role_id
			WHERE ur.user_id = $1
			  AND r.name = $2
		)
	`

	return r.authorizationExists(
		ctx,
		"has role",
		query,
		userID,
		roleName,
	)
}

// HasDirectPermission checks permissions granted
// directly to a subject.
func (r *Repository) HasDirectPermission(
	ctx context.Context,
	userID string,
	permissionName string,
) (bool, error) {
	if err := validateNamedSubject(
		userID,
		permissionName,
	); err != nil {
		return false, err
	}

	query := `
		SELECT EXISTS (
			SELECT 1
			FROM prbac_user_permissions up
			INNER JOIN prbac_permissions p
				ON p.id = up.permission_id
			WHERE up.user_id = $1
			  AND p.name = $2
		)
	`

	return r.authorizationExists(
		ctx,
		"has direct permission",
		query,
		userID,
		permissionName,
	)
}

// HasEffectivePermission checks direct and
// role-inherited permissions in a single query.
func (r *Repository) HasEffectivePermission(
	ctx context.Context,
	userID string,
	permissionName string,
) (bool, error) {
	if err := validateNamedSubject(
		userID,
		permissionName,
	); err != nil {
		return false, err
	}

	query := `
		SELECT EXISTS (
			SELECT 1
			FROM prbac_permissions p
			WHERE p.name = $2
			  AND (
				EXISTS (
					SELECT 1
					FROM prbac_user_permissions up
					WHERE up.user_id = $1
					  AND up.permission_id = p.id
				)
				OR
				EXISTS (
					SELECT 1
					FROM prbac_user_roles ur
					INNER JOIN prbac_role_permissions rp
						ON rp.role_id = ur.role_id
					WHERE ur.user_id = $1
					  AND rp.permission_id = p.id
				)
			  )
		)
	`

	return r.authorizationExists(
		ctx,
		"has effective permission",
		query,
		userID,
		permissionName,
	)
}

// ListUserRoleNames retrieves all roles assigned
// to a subject.
func (r *Repository) ListUserRoleNames(
	ctx context.Context,
	userID string,
) ([]string, error) {
	if err := authz.ValidateSubjectID(userID); err != nil {
		return nil, err
	}

	query := `
		SELECT r.name
		FROM prbac_user_roles ur
		INNER JOIN prbac_roles r
			ON r.id = ur.role_id
		WHERE ur.user_id = $1
		ORDER BY r.name
	`

	return r.authorizationNames(
		ctx,
		"list user roles",
		query,
		userID,
	)
}

// ListDirectPermissionNames retrieves permissions
// granted directly to a subject.
func (r *Repository) ListDirectPermissionNames(
	ctx context.Context,
	userID string,
) ([]string, error) {
	if err := authz.ValidateSubjectID(userID); err != nil {
		return nil, err
	}

	query := `
		SELECT p.name
		FROM prbac_user_permissions up
		INNER JOIN prbac_permissions p
			ON p.id = up.permission_id
		WHERE up.user_id = $1
		ORDER BY p.name
	`

	return r.authorizationNames(
		ctx,
		"list direct permissions",
		query,
		userID,
	)
}

// ListEffectivePermissionNames retrieves the union
// of direct and inherited permissions.
func (r *Repository) ListEffectivePermissionNames(
	ctx context.Context,
	userID string,
) ([]string, error) {
	if err := authz.ValidateSubjectID(userID); err != nil {
		return nil, err
	}

	query := `
		SELECT p.name
		FROM prbac_user_permissions up
		INNER JOIN prbac_permissions p
			ON p.id = up.permission_id
		WHERE up.user_id = $1

		UNION

		SELECT p.name
		FROM prbac_user_roles ur
		INNER JOIN prbac_role_permissions rp
			ON rp.role_id = ur.role_id
		INNER JOIN prbac_permissions p
			ON p.id = rp.permission_id
		WHERE ur.user_id = $1

		ORDER BY name
	`

	return r.authorizationNames(
		ctx,
		"list effective permissions",
		query,
		userID,
	)
}

// ListRolePermissionNames retrieves permissions
// assigned to a role.
//
// An absent role returns an empty list.
func (r *Repository) ListRolePermissionNames(
	ctx context.Context,
	roleID int64,
) ([]string, error) {
	if err := validateID(roleID); err != nil {
		return nil, err
	}

	query := `
		SELECT p.name
		FROM prbac_role_permissions rp
		INNER JOIN prbac_permissions p
			ON p.id = rp.permission_id
		WHERE rp.role_id = $1
		ORDER BY p.name
	`

	return r.authorizationNames(
		ctx,
		"list role permissions",
		query,
		roleID,
	)
}

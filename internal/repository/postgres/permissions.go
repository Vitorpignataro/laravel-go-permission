package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Vitorpignataro/laravel-go-permission/contracts"
	"github.com/Vitorpignataro/laravel-go-permission/models"
)

var _ contracts.PermissionRepository = (*Repository)(nil)

const permissionColumns = `id, name, description, created_at, updated_at`

func scanPermission(row scanner) (models.Permission, error) {
	var permission models.Permission
	var description sql.NullString
	err := row.Scan(&permission.ID, &permission.Name, &description,
		&permission.CreatedAt, &permission.UpdatedAt)
	if err != nil {
		return models.Permission{}, err
	}
	if description.Valid {
		permission.Description = &description.String
	}
	return permission, nil
}

// CreatePermission creates a permission with an exact, unique name.
func (r *Repository) CreatePermission(ctx context.Context, input models.PermissionInput) (models.Permission, error) {
	if err := input.Validate(); err != nil {
		return models.Permission{}, err
	}
	query := `INSERT INTO prbac_permissions (name, description)
 VALUES ($1, $2) RETURNING ` + permissionColumns
	permission, err := scanPermission(r.db.QueryRowContext(ctx, query, input.Name, input.Description))
	if err != nil {
		return models.Permission{}, mapPermissionError("create permission", err)
	}
	return permission, nil
}

// FindPermissionByID retrieves a permission by ID.
func (r *Repository) FindPermissionByID(ctx context.Context, id int64) (models.Permission, error) {
	if err := validateID(id); err != nil {
		return models.Permission{}, err
	}
	query := `SELECT ` + permissionColumns + ` FROM prbac_permissions WHERE id = $1`
	permission, err := scanPermission(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		return models.Permission{}, mapPermissionError("find permission by ID", err)
	}
	return permission, nil
}

// FindPermissionByName retrieves a permission by exact name.
func (r *Repository) FindPermissionByName(ctx context.Context, name string) (models.Permission, error) {
	if err := models.ValidateName(name); err != nil {
		return models.Permission{}, err
	}
	query := `SELECT ` + permissionColumns + ` FROM prbac_permissions WHERE name = $1`
	permission, err := scanPermission(r.db.QueryRowContext(ctx, query, name))
	if err != nil {
		return models.Permission{}, mapPermissionError("find permission by name", err)
	}
	return permission, nil
}

// ListPermissions retrieves a paginated list ordered by ID.
func (r *Repository) ListPermissions(ctx context.Context, page models.Page) ([]models.Permission, error) {
	if err := page.Validate(); err != nil {
		return nil, err
	}
	query := `SELECT ` + permissionColumns + ` FROM prbac_permissions
 ORDER BY id ASC LIMIT $1 OFFSET $2`
	rows, err := r.db.QueryContext(ctx, query, page.Limit, page.Offset)
	if err != nil {
		return nil, fmt.Errorf("list permissions: %w", err)
	}
	defer rows.Close()
	permissions := make([]models.Permission, 0)
	for rows.Next() {
		permission, err := scanPermission(rows)
		if err != nil {
			return nil, fmt.Errorf("scan permission: %w", err)
		}
		permissions = append(permissions, permission)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate permissions: %w", err)
	}
	return permissions, nil
}

// UpdatePermission replaces the editable fields of a permission.
func (r *Repository) UpdatePermission(ctx context.Context, id int64, input models.PermissionInput) (models.Permission, error) {
	if err := validateID(id); err != nil {
		return models.Permission{}, err
	}
	if err := input.Validate(); err != nil {
		return models.Permission{}, err
	}
	query := `UPDATE prbac_permissions SET name = $1, description = $2,
 updated_at = statement_timestamp() WHERE id = $3 RETURNING ` + permissionColumns
	permission, err := scanPermission(r.db.QueryRowContext(ctx, query, input.Name, input.Description, id))
	if err != nil {
		return models.Permission{}, mapPermissionError("update permission", err)
	}
	return permission, nil
}

// DeletePermission permanently removes a permission and its assignments.
func (r *Repository) DeletePermission(ctx context.Context, id int64) error {
	if err := validateID(id); err != nil {
		return err
	}
	result, err := r.db.ExecContext(ctx, `DELETE FROM prbac_permissions WHERE id = $1`, id)
	if err != nil {
		return mapPermissionError("delete permission", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete permission: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("delete permission: %w", contracts.ErrPermissionNotFound)
	}
	return nil
}

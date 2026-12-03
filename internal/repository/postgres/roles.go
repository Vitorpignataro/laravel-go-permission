package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Vitorpignataro/laravel-go-permission/contracts"
	"github.com/Vitorpignataro/laravel-go-permission/models"
)

const roleColumns = `
	id,
	name,
	description,
	created_at,
	updated_at
`

// scanner represents a SQL row or result set.
type scanner interface {
	Scan(dest ...any) error
}

func scanRole(row scanner) (models.Role, error) {
	var role models.Role
	var description sql.NullString

	err := row.Scan(
		&role.ID,
		&role.Name,
		&description,
		&role.CreatedAt,
		&role.UpdatedAt,
	)

	if err != nil {
		return models.Role{}, err
	}

	if description.Valid {
		role.Description = &description.String
	}

	return role, nil
}

// CreateRole creates a new role.
func (r *Repository) CreateRole(
	ctx context.Context,
	input models.RoleInput,
) (models.Role, error) {
	if err := input.Validate(); err != nil {
		return models.Role{}, err
	}

	query := `
		INSERT INTO prbac_roles (
			name,
			description
		)
		VALUES ($1, $2)
		RETURNING ` + roleColumns

	role, err := scanRole(
		r.db.QueryRowContext(
			ctx,
			query,
			input.Name,
			input.Description,
		),
	)

	if err != nil {
		return models.Role{},
			mapRoleError("create role", err)
	}

	return role, nil
}

// FindRoleByID retrieves a role by its identifier.
func (r *Repository) FindRoleByID(
	ctx context.Context,
	id int64,
) (models.Role, error) {
	if err := validateID(id); err != nil {
		return models.Role{}, err
	}

	query := `
		SELECT ` + roleColumns + `
		FROM prbac_roles
		WHERE id = $1
	`

	role, err := scanRole(
		r.db.QueryRowContext(ctx, query, id),
	)

	if err != nil {
		return models.Role{},
			mapRoleError("find role by ID", err)
	}

	return role, nil
}

// FindRoleByName retrieves a role by its exact name.
func (r *Repository) FindRoleByName(
	ctx context.Context,
	name string,
) (models.Role, error) {
	if err := models.ValidateName(name); err != nil {
		return models.Role{}, err
	}

	query := `
		SELECT ` + roleColumns + `
		FROM prbac_roles
		WHERE name = $1
	`

	role, err := scanRole(
		r.db.QueryRowContext(ctx, query, name),
	)

	if err != nil {
		return models.Role{},
			mapRoleError("find role by name", err)
	}

	return role, nil
}

// ListRoles retrieves a paginated list of roles.
func (r *Repository) ListRoles(
	ctx context.Context,
	page models.Page,
) ([]models.Role, error) {
	if err := page.Validate(); err != nil {
		return nil, err
	}

	query := `
		SELECT ` + roleColumns + `
		FROM prbac_roles
		ORDER BY id ASC
		LIMIT $1
		OFFSET $2
	`

	rows, err := r.db.QueryContext(
		ctx,
		query,
		page.Limit,
		page.Offset,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"list roles: %w",
			err,
		)
	}

	defer rows.Close()

	roles := make([]models.Role, 0)

	for rows.Next() {
		role, err := scanRole(rows)

		if err != nil {
			return nil, fmt.Errorf(
				"scan role: %w",
				err,
			)
		}

		roles = append(roles, role)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate roles: %w",
			err,
		)
	}

	return roles, nil
}

// UpdateRole replaces the editable fields of a role.
func (r *Repository) UpdateRole(
	ctx context.Context,
	id int64,
	input models.RoleInput,
) (models.Role, error) {
	if err := validateID(id); err != nil {
		return models.Role{}, err
	}

	if err := input.Validate(); err != nil {
		return models.Role{}, err
	}

	query := `
		UPDATE prbac_roles
		SET
			name = $1,
			description = $2,
			updated_at = statement_timestamp()
		WHERE id = $3
		RETURNING ` + roleColumns

	role, err := scanRole(
		r.db.QueryRowContext(
			ctx,
			query,
			input.Name,
			input.Description,
			id,
		),
	)

	if err != nil {
		return models.Role{},
			mapRoleError("update role", err)
	}

	return role, nil
}

// DeleteRole permanently removes a role.
func (r *Repository) DeleteRole(
	ctx context.Context,
	id int64,
) error {
	if err := validateID(id); err != nil {
		return err
	}

	query := `
		DELETE FROM prbac_roles
		WHERE id = $1
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		id,
	)

	if err != nil {
		return mapRoleError("delete role", err)
	}

	affected, err := result.RowsAffected()

	if err != nil {
		return fmt.Errorf(
			"delete role: %w",
			err,
		)
	}

	if affected == 0 {
		return contracts.ErrRoleNotFound
	}

	return nil
}

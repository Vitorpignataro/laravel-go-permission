package postgres

import (
	"context"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
	"github.com/Vitorpignataro/laravel-go-permission/models"
)

func (r *Repository) AssignRoleByName(
	ctx context.Context,
	userID string,
	roleName string,
) error {
	if err := authz.ValidateSubjectID(userID); err != nil {
		return err
	}

	if err := models.ValidateName(roleName); err != nil {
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

			var roleID int64

			query := `
				SELECT id
				from prbac_roles
				WHERE name = $1
				FOR SHARE
			`

			err = db.QueryRowContext(
				ctx,
				query,
				roleName,
			).Scan(&roleID)

			if err != nil {
				return mapRoleError(
					"resolve role by name",
					err,
				)
			}

			return insertAssignment(
				ctx,
				db,
				userRoles,
				userID,
				roleID,
			)
		},
	)
}

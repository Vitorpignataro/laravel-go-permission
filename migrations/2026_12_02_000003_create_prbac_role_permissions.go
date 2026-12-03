package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRolePermissionsTable(ctx context.Context) error {
	return schema.Create(ctx, "prbac_role_permissions", func(table *schema.Blueprint) {
		table.ForeignID("role_id").
			References("prbac_roles").
			CascadeOnDelete()

		table.ForeignID("permission_id").
			References("prbac_permissions").
			CascadeOnDelete()

		table.Timestamp("created_at").UseCurrent()

		table.Primary("role_id", "permission_id")

		table.Index("permission_id")
	})
}

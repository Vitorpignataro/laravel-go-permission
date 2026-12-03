package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUserPermissionsTable(ctx context.Context) error {
	return schema.Create(ctx, "prbac_user_permissions", func(table *schema.Blueprint) {
		table.String("user_id").Length(191)

		table.ForeignID("permission_id").
			References("prbac_permissions").
			CascadeOnDelete()

		table.Timestamp("created_at").UseCurrent()

		table.Primary("user_id", "permission_id")

		table.Index("permission_id")
	})
}

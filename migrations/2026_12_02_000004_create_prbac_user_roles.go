package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUserRolesTable(ctx context.Context) error {
	return schema.Create(ctx, "prbac_user_roles", func(table *schema.Blueprint) {
		table.String("user_id").Length(191)

		table.ForeignID("role_id").
			References("prbac_roles").
			CascadeOnDelete()

		table.Timestamp("created_at").UseCurrent()

		table.Primary("user_id", "role_id")

		table.Index("role_id")
	})
}

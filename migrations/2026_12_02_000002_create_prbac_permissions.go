package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPermissionsTable(ctx context.Context) error {
	return schema.Create(ctx, "prbac_permissions", func(table *schema.Blueprint) {
		table.ID()

		table.String("name").
			Length(191).
			Unique()

		table.Text("description").Nullable()

		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()
	})
}

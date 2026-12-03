package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{
		Name: "2026_12_02_000001_create_prbac_roles",
		Run:  createRolesTable,
	},
	{
		Name: "2026_12_02_000002_create_prbac_permissions",
		Run:  createPermissionsTable,
	},
	{
		Name: "2026_12_02_000003_create_prbac_role_permissions",
		Run:  createRolePermissionsTable,
	},
	{
		Name: "2026_12_02_000004_create_prbac_user_roles",
		Run:  createUserRolesTable,
	},
	{
		Name: "2026_12_02_000005_create_prbac_user_permissions",
		Run:  createUserPermissionsTable,
	},
}

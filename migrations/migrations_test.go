package migrations

import "testing"

func TestMigrationRegistry(t *testing.T) {
	if len(All) != 5 {
		t.Fatalf(
			"expected 5 migrations, got %d",
			len(All),
		)
	}

	seen := make(map[string]struct{})

	for i, migration := range All {
		if migration.Name == "" {
			t.Fatal("migration name cannot be empty")
		}

		if migration.Run == nil {
			t.Fatalf(
				"migration %s has no Run function",
				migration.Name,
			)
		}

		if _, exists := seen[migration.Name]; exists {
			t.Fatalf(
				"duplicate migration: %s",
				migration.Name,
			)
		}

		seen[migration.Name] = struct{}{}

		if i > 0 && All[i-1].Name >= migration.Name {
			t.Fatalf(
				"migration %s is out of order",
				migration.Name,
			)
		}
	}
}

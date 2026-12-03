package postgres

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
	"github.com/Vitorpignataro/laravel-go-permission/contracts"
	"github.com/Vitorpignataro/laravel-go-permission/models"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dsn := os.Getenv("PRBAC_TEST_DATABASE_URL")

	if dsn == "" {
		t.Skip("PRBAC_TEST_DATABASE_URL is not configured")
	}

	db, err := sql.Open("pgx", dsn)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = db.Close()
	})

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		t.Fatal(err)
	}

	return db
}

func newTestRepository(
	t *testing.T,
	db *sql.DB,
) (context.Context, *Repository) {
	t.Helper()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)

	t.Cleanup(cancel)

	tx, err := db.BeginTx(ctx, nil)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = tx.Rollback()
	})

	return ctx, New(tx)
}

func randomRoleName(t *testing.T) string {
	t.Helper()

	var value [16]byte

	if _, err := rand.Read(value[:]); err != nil {
		t.Fatal(err)
	}

	return "test.role." + hex.EncodeToString(value[:])
}

func createTestRole(
	t *testing.T,
	ctx context.Context,
	repo *Repository,
) models.Role {
	t.Helper()

	role, err := repo.CreateRole(
		ctx,
		models.RoleInput{
			Name: randomRoleName(t),
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	return role
}

func TestRoleRepositoryIntegration(t *testing.T) {
	db := openTestDB(t)

	t.Run("CRUD lifecycle", func(t *testing.T) {
		ctx, repo := newTestRepository(t, db)

		description := "Integration test role"

		role, err := repo.CreateRole(
			ctx,
			models.RoleInput{
				Name:        randomRoleName(t),
				Description: &description,
			},
		)

		if err != nil {
			t.Fatal(err)
		}

		if role.ID <= 0 {
			t.Fatal("expected a valid role ID")
		}

		if role.CreatedAt.IsZero() ||
			role.UpdatedAt.IsZero() {
			t.Fatal("expected valid timestamps")
		}

		if role.Description == nil ||
			*role.Description != description {
			t.Fatal("unexpected description")
		}

		byID, err := repo.FindRoleByID(
			ctx,
			role.ID,
		)

		if err != nil {
			t.Fatal(err)
		}

		if byID.Name != role.Name {
			t.Fatal("unexpected role name")
		}

		byName, err := repo.FindRoleByName(
			ctx,
			role.Name,
		)

		if err != nil {
			t.Fatal(err)
		}

		if byName.ID != role.ID {
			t.Fatal("unexpected role ID")
		}

		newName := randomRoleName(t)

		updated, err := repo.UpdateRole(
			ctx,
			role.ID,
			models.RoleInput{
				Name:        newName,
				Description: nil,
			},
		)

		if err != nil {
			t.Fatal(err)
		}

		if updated.Name != newName {
			t.Fatal("role name was not updated")
		}

		if updated.Description != nil {
			t.Fatal("expected a null description")
		}

		if !updated.CreatedAt.Equal(role.CreatedAt) {
			t.Fatal("created_at must not change")
		}

		if updated.UpdatedAt.Before(role.UpdatedAt) {
			t.Fatal("unexpected updated_at")
		}

		_, err = repo.FindRoleByName(
			ctx,
			role.Name,
		)

		if !errors.Is(err, contracts.ErrRoleNotFound) {
			t.Fatalf("expected old name to be absent, got %v", err)
		}

		if err := repo.DeleteRole(ctx, role.ID); err != nil {
			t.Fatal(err)
		}

		_, err = repo.FindRoleByID(ctx, role.ID)

		if !errors.Is(err, contracts.ErrRoleNotFound) {
			t.Fatalf("expected ErrRoleNotFound, got %v", err)
		}
	})

	t.Run("duplicate role", func(t *testing.T) {
		ctx, repo := newTestRepository(t, db)

		role := createTestRole(t, ctx, repo)

		_, err := repo.CreateRole(
			ctx,
			models.RoleInput{
				Name: role.Name,
			},
		)

		if !errors.Is(err, contracts.ErrConflict) {
			t.Fatalf("expected ErrConflict, got %v", err)
		}
	})

	t.Run("duplicate on update", func(t *testing.T) {
		ctx, repo := newTestRepository(t, db)

		first := createTestRole(t, ctx, repo)
		second := createTestRole(t, ctx, repo)

		_, err := repo.UpdateRole(
			ctx,
			second.ID,
			models.RoleInput{
				Name: first.Name,
			},
		)

		if !errors.Is(err, contracts.ErrConflict) {
			t.Fatalf("expected ErrConflict, got %v", err)
		}
	})

	t.Run("pagination", func(t *testing.T) {
		ctx, repo := newTestRepository(t, db)

		createTestRole(t, ctx, repo)
		createTestRole(t, ctx, repo)

		firstPage, err := repo.ListRoles(
			ctx,
			models.Page{
				Limit:  1,
				Offset: 0,
			},
		)

		if err != nil {
			t.Fatal(err)
		}

		secondPage, err := repo.ListRoles(
			ctx,
			models.Page{
				Limit:  1,
				Offset: 1,
			},
		)

		if err != nil {
			t.Fatal(err)
		}

		if len(firstPage) != 1 ||
			len(secondPage) != 1 {
			t.Fatal("unexpected page size")
		}

		if firstPage[0].ID >= secondPage[0].ID {
			t.Fatal("unexpected pagination order")
		}
	})

	t.Run("missing role", func(t *testing.T) {
		ctx, repo := newTestRepository(t, db)

		role := createTestRole(t, ctx, repo)

		if err := repo.DeleteRole(ctx, role.ID); err != nil {
			t.Fatal(err)
		}

		_, err := repo.FindRoleByID(ctx, role.ID)

		if !errors.Is(err, contracts.ErrRoleNotFound) {
			t.Fatalf("expected ErrRoleNotFound, got %v", err)
		}

		_, err = repo.FindRoleByName(ctx, role.Name)

		if !errors.Is(err, contracts.ErrRoleNotFound) {
			t.Fatalf("expected ErrRoleNotFound, got %v", err)
		}

		_, err = repo.UpdateRole(
			ctx,
			role.ID,
			models.RoleInput{
				Name: randomRoleName(t),
			},
		)

		if !errors.Is(err, contracts.ErrRoleNotFound) {
			t.Fatalf("expected ErrRoleNotFound, got %v", err)
		}

		err = repo.DeleteRole(ctx, role.ID)

		if !errors.Is(err, contracts.ErrRoleNotFound) {
			t.Fatalf("expected ErrRoleNotFound, got %v", err)
		}
	})
}

func TestRoleRepositoryValidation(t *testing.T) {
	ctx := context.Background()

	// No database is required: invalid inputs must
	// be rejected before executing any SQL.
	repo := New(nil)

	t.Run("invalid name", func(t *testing.T) {
		_, err := repo.CreateRole(
			ctx,
			models.RoleInput{Name: ""},
		)

		if !errors.Is(err, authz.ErrInvalidInput) {
			t.Fatalf("expected ErrInvalidInput, got %v", err)
		}
	})

	t.Run("invalid ID", func(t *testing.T) {
		_, err := repo.FindRoleByID(ctx, -1)

		if !errors.Is(err, authz.ErrInvalidInput) {
			t.Fatalf("expected ErrInvalidInput, got %v", err)
		}
	})

	t.Run("invalid pagination", func(t *testing.T) {
		_, err := repo.ListRoles(
			ctx,
			models.Page{
				Limit:  0,
				Offset: 0,
			},
		)

		if !errors.Is(err, authz.ErrInvalidInput) {
			t.Fatalf("expected ErrInvalidInput, got %v", err)
		}
	})
}

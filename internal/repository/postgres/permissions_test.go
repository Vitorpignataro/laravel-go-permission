package postgres

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"testing"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
	"github.com/Vitorpignataro/laravel-go-permission/contracts"
	"github.com/Vitorpignataro/laravel-go-permission/models"
	"github.com/jackc/pgx/v5/pgconn"
)

func randomPermissionName(t *testing.T) string {
	t.Helper()
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		t.Fatal(err)
	}
	return "test.permission." + hex.EncodeToString(value[:])
}

func createTestPermission(t *testing.T, ctx context.Context, repo *Repository) models.Permission {
	t.Helper()
	p, err := repo.CreatePermission(ctx, models.PermissionInput{Name: randomPermissionName(t)})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func requirePermissionError(t *testing.T, got, want error) {
	t.Helper()
	if want == nil || !errors.Is(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
}

func TestMapPermissionError(t *testing.T) {
	if got := mapPermissionError("test", nil); got != nil {
		t.Fatalf("expected nil, got %v", got)
	}
	requirePermissionError(t, mapPermissionError("test", sql.ErrNoRows), contracts.ErrPermissionNotFound)
	requirePermissionError(t, mapPermissionError("test", &pgconn.PgError{Code: "23505"}), contracts.ErrConflict)
	requirePermissionError(t, mapPermissionError("test", context.Canceled), context.Canceled)
	if errors.Is(mapPermissionError("test", sql.ErrNoRows), contracts.ErrRoleNotFound) {
		t.Fatal("permission error mapped to role error")
	}
}

func TestScanPermissionError(t *testing.T) {
	_, err := scanPermission(failingScanner{err: sql.ErrNoRows})
	requirePermissionError(t, err, sql.ErrNoRows)
}

func TestPermissionRepositoryValidation(t *testing.T) {
	ctx := context.Background()
	repo := New(nil) // Invalid inputs must never access the database.
	valid := models.PermissionInput{Name: "invoices.read"}
	_, err := repo.CreatePermission(ctx, models.PermissionInput{})
	requirePermissionError(t, err, authz.ErrInvalidInput)
	_, err = repo.FindPermissionByID(ctx, 0)
	requirePermissionError(t, err, authz.ErrInvalidInput)
	_, err = repo.FindPermissionByName(ctx, " ")
	requirePermissionError(t, err, authz.ErrInvalidInput)
	_, err = repo.ListPermissions(ctx, models.Page{Limit: 0})
	requirePermissionError(t, err, authz.ErrInvalidInput)
	_, err = repo.UpdatePermission(ctx, -1, valid)
	requirePermissionError(t, err, authz.ErrInvalidInput)
	_, err = repo.UpdatePermission(ctx, 1, models.PermissionInput{})
	requirePermissionError(t, err, authz.ErrInvalidInput)
	requirePermissionError(t, repo.DeletePermission(ctx, -1), authz.ErrInvalidInput)
}

func TestPermissionRepositoryIntegration(t *testing.T) {
	db := openTestDB(t)

	t.Run("CRUD lifecycle", func(t *testing.T) {
		ctx, repo := newTestRepository(t, db)
		name := randomPermissionName(t)
		description := "Integration test permission"
		p, err := repo.CreatePermission(ctx, models.PermissionInput{Name: name, Description: &description})
		if err != nil {
			t.Fatal(err)
		}
		if p.ID <= 0 || p.Name != name || p.Description == nil || *p.Description != description || p.CreatedAt.IsZero() || p.UpdatedAt.IsZero() {
			t.Fatalf("unexpected permission: %+v", p)
		}
		byID, err := repo.FindPermissionByID(ctx, p.ID)
		if err != nil || byID.Name != p.Name {
			t.Fatalf("find by ID: %+v, %v", byID, err)
		}
		byName, err := repo.FindPermissionByName(ctx, p.Name)
		if err != nil || byName.ID != p.ID {
			t.Fatalf("find by name: %+v, %v", byName, err)
		}
		newName := randomPermissionName(t)
		updated, err := repo.UpdatePermission(ctx, p.ID, models.PermissionInput{Name: newName})
		if err != nil {
			t.Fatal(err)
		}
		if updated.ID != p.ID || updated.Name != newName || updated.Description != nil || !updated.CreatedAt.Equal(p.CreatedAt) || updated.UpdatedAt.Before(p.UpdatedAt) {
			t.Fatalf("unexpected updated permission: %+v", updated)
		}
		_, err = repo.FindPermissionByName(ctx, p.Name)
		requirePermissionError(t, err, contracts.ErrPermissionNotFound)
		if err := repo.DeletePermission(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		_, err = repo.FindPermissionByID(ctx, p.ID)
		requirePermissionError(t, err, contracts.ErrPermissionNotFound)
	})

	t.Run("duplicate permission", func(t *testing.T) {
		ctx, repo := newTestRepository(t, db)
		p := createTestPermission(t, ctx, repo)
		_, err := repo.CreatePermission(ctx, models.PermissionInput{Name: p.Name})
		requirePermissionError(t, err, contracts.ErrConflict)
	})

	t.Run("duplicate on update", func(t *testing.T) {
		ctx, repo := newTestRepository(t, db)
		first := createTestPermission(t, ctx, repo)
		second := createTestPermission(t, ctx, repo)
		_, err := repo.UpdatePermission(ctx, second.ID, models.PermissionInput{Name: first.Name})
		requirePermissionError(t, err, contracts.ErrConflict)
	})

	t.Run("pagination", func(t *testing.T) {
		ctx, repo := newTestRepository(t, db)
		first := createTestPermission(t, ctx, repo)
		second := createTestPermission(t, ctx, repo)
		var offset int
		if err := repo.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM prbac_permissions WHERE id < $1`, first.ID).Scan(&offset); err != nil {
			t.Fatal(err)
		}
		for i, want := range []int64{first.ID, second.ID} {
			page, err := repo.ListPermissions(ctx, models.Page{Limit: 1, Offset: offset + i})
			if err != nil {
				t.Fatal(err)
			}
			if len(page) != 1 || page[0].ID != want {
				t.Fatalf("unexpected page: %+v, want ID %d", page, want)
			}
		}
	})

	t.Run("missing permission", func(t *testing.T) {
		ctx, repo := newTestRepository(t, db)
		p := createTestPermission(t, ctx, repo)
		if err := repo.DeletePermission(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		_, err := repo.FindPermissionByID(ctx, p.ID)
		requirePermissionError(t, err, contracts.ErrPermissionNotFound)
		_, err = repo.FindPermissionByName(ctx, p.Name)
		requirePermissionError(t, err, contracts.ErrPermissionNotFound)
		_, err = repo.UpdatePermission(ctx, p.ID, models.PermissionInput{Name: randomPermissionName(t)})
		requirePermissionError(t, err, contracts.ErrPermissionNotFound)
		requirePermissionError(t, repo.DeletePermission(ctx, p.ID), contracts.ErrPermissionNotFound)
	})

	t.Run("cascade deletion", func(t *testing.T) {
		ctx, repo := newTestRepository(t, db)
		role := createTestRole(t, ctx, repo)
		deleted := createTestPermission(t, ctx, repo)
		retained := createTestPermission(t, ctx, repo)
		userID := randomPermissionName(t)
		for _, p := range []models.Permission{deleted, retained} {
			if _, err := repo.db.ExecContext(ctx, `INSERT INTO prbac_role_permissions (role_id, permission_id) VALUES ($1, $2)`, role.ID, p.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := repo.db.ExecContext(ctx, `INSERT INTO prbac_user_permissions (user_id, permission_id) VALUES ($1, $2)`, userID, p.ID); err != nil {
				t.Fatal(err)
			}
		}
		if err := repo.DeletePermission(ctx, deleted.ID); err != nil {
			t.Fatal(err)
		}
		for _, query := range []string{
			`SELECT COUNT(*) FROM prbac_role_permissions WHERE permission_id = $1`,
			`SELECT COUNT(*) FROM prbac_user_permissions WHERE permission_id = $1`,
		} {
			var count int
			if err := repo.db.QueryRowContext(ctx, query, deleted.ID).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 0 {
				t.Fatalf("expected no remaining assignments, got %d", count)
			}
			if err := repo.db.QueryRowContext(ctx, query, retained.ID).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("expected unrelated assignment to survive, got %d", count)
			}
		}
		if _, err := repo.FindRoleByID(ctx, role.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := repo.FindPermissionByID(ctx, retained.ID); err != nil {
			t.Fatal(err)
		}
	})
}

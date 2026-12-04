package permission

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
	"github.com/Vitorpignataro/laravel-go-permission/contracts"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// managerStoreStub implements the storage methods
// required by authorization unit tests.
//
// Unexpected calls to other methods will fail.
type managerStoreStub struct {
	managerRepository

	permissions []string
	roles       []string
	err         error

	permissionListCalls int
	roleListCalls       int
}

func (s *managerStoreStub) HasEffectivePermission(
	ctx context.Context,
	userID string,
	name string,
) (bool, error) {
	return slices.Contains(
		s.permissions,
		name,
	), s.err
}

func (s *managerStoreStub) ListEffectivePermissionNames(
	ctx context.Context,
	userID string,
) ([]string, error) {
	s.permissionListCalls++

	return s.permissions, s.err
}

func (s *managerStoreStub) ListUserRoleNames(
	ctx context.Context,
	userID string,
) ([]string, error) {
	s.roleListCalls++

	return s.roles, s.err
}

func requireManagerSuccess(
	t *testing.T,
	err error,
) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}

func requireManagerError(
	t *testing.T,
	err error,
	expected error,
) {
	t.Helper()

	if !errors.Is(err, expected) {
		t.Fatalf(
			"expected %v, got %v",
			expected,
			err,
		)
	}
}

func assertManagerDecision(
	t *testing.T,
	got bool,
	err error,
	want bool,
) {
	t.Helper()

	if err != nil || got != want {
		t.Fatalf(
			"expected %t, got %t, error=%v",
			want,
			got,
			err,
		)
	}
}

func TestManagerConstructors(t *testing.T) {
	manager, err := NewManager(nil)

	if manager != nil {
		t.Fatal("expected nil manager")
	}

	requireManagerError(
		t,
		err,
		authz.ErrInvalidInput,
	)

	manager, err = NewManagerWithTx(nil)

	if manager != nil {
		t.Fatal("expected nil manager")
	}

	requireManagerError(
		t,
		err,
		authz.ErrInvalidInput,
	)
}

func TestManagerCan(t *testing.T) {
	store := &managerStoreStub{
		permissions: []string{
			"invoices.read",
		},
	}

	manager, err := newManager(store)

	requireManagerSuccess(t, err)

	ctx := context.Background()

	allowed, err := manager.Can(
		ctx,
		"42",
		"invoices.read",
	)

	assertManagerDecision(
		t,
		allowed,
		err,
		true,
	)

	allowed, err = manager.Can(
		ctx,
		"42",
		"invoices.delete",
	)

	assertManagerDecision(
		t,
		allowed,
		err,
		false,
	)

	// A true result accompanied by an error
	// must still deny access.
	store.err = errors.New(
		"database unavailable",
	)

	allowed, err = manager.Can(
		ctx,
		"42",
		"invoices.read",
	)

	if allowed {
		t.Fatal("storage failure must deny access")
	}

	requireManagerError(t, err, store.err)
}

func TestManagerAuthorize(t *testing.T) {
	store := &managerStoreStub{
		permissions: []string{
			"invoices.read",
		},
	}

	manager, err := newManager(store)

	requireManagerSuccess(t, err)

	ctx := context.Background()

	err = manager.Authorize(
		ctx,
		"42",
		"invoices.read",
	)

	requireManagerSuccess(t, err)

	err = manager.Authorize(
		ctx,
		"42",
		"invoices.delete",
	)

	requireManagerError(
		t,
		err,
		authz.ErrForbidden,
	)

	store.err = errors.New(
		"database unavailable",
	)

	err = manager.Authorize(
		ctx,
		"42",
		"invoices.read",
	)

	requireManagerError(
		t,
		err,
		store.err,
	)
}

func TestManagerMultiplePermissions(t *testing.T) {
	store := &managerStoreStub{
		permissions: []string{
			"invoices.read",
			"invoices.update",
		},
	}

	manager, err := newManager(store)

	requireManagerSuccess(t, err)

	ctx := context.Background()

	tests := []struct {
		name    string
		actions []string
		all     bool
		want    bool
		wantErr error
		calls   int
	}{
		{
			name: "any permission",
			actions: []string{
				"invoices.read",
				"invoices.delete",
			},
			want:  true,
			calls: 1,
		},
		{
			name: "no matching permission",
			actions: []string{
				"invoices.delete",
				"users.manage",
			},
			want:  false,
			calls: 1,
		},
		{
			name: "all permissions",
			actions: []string{
				"invoices.read",
				"invoices.update",
			},
			all:   true,
			want:  true,
			calls: 1,
		},
		{
			name: "missing required permission",
			actions: []string{
				"invoices.read",
				"invoices.delete",
			},
			all:   true,
			want:  false,
			calls: 1,
		},
		{
			name: "duplicate names",
			actions: []string{
				"invoices.read",
				"invoices.read",
			},
			all:   true,
			want:  true,
			calls: 1,
		},
		{
			name:    "empty any",
			wantErr: authz.ErrInvalidInput,
		},
		{
			name:    "empty all",
			all:     true,
			wantErr: authz.ErrInvalidInput,
		},
		{
			name: "validate every name",
			actions: []string{
				"invoices.read",
				"",
			},
			wantErr: authz.ErrInvalidInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store.permissionListCalls = 0

			var allowed bool
			var err error

			if tt.all {
				allowed, err = manager.CanAll(
					ctx,
					"42",
					tt.actions...,
				)
			} else {
				allowed, err = manager.CanAny(
					ctx,
					"42",
					tt.actions...,
				)
			}

			if allowed != tt.want {
				t.Fatalf(
					"expected %t, got %t",
					tt.want,
					allowed,
				)
			}

			requireManagerError(
				t,
				err,
				tt.wantErr,
			)

			if store.permissionListCalls != tt.calls {
				t.Fatalf(
					"expected %d storage calls, got %d",
					tt.calls,
					store.permissionListCalls,
				)
			}
		})
	}
}

func TestManagerMultipleRoles(t *testing.T) {
	store := &managerStoreStub{
		roles: []string{
			"manager",
			"auditor",
		},
	}

	manager, err := newManager(store)

	requireManagerSuccess(t, err)

	ctx := context.Background()

	allowed, err := manager.HasAnyRole(
		ctx,
		"42",
		"admin",
		"manager",
	)

	assertManagerDecision(t, allowed, err, true)

	allowed, err = manager.HasAllRoles(
		ctx,
		"42",
		"manager",
		"auditor",
	)

	assertManagerDecision(t, allowed, err, true)

	allowed, err = manager.HasAllRoles(
		ctx,
		"42",
		"manager",
		"admin",
	)

	assertManagerDecision(t, allowed, err, false)

	if store.roleListCalls != 3 {
		t.Fatal("expected one lookup per role check")
	}
}

func TestManagerMultiplePermissionsFailClosed(
	t *testing.T,
) {
	store := &managerStoreStub{
		permissions: []string{
			"invoices.read",
		},
		err: errors.New("storage unavailable"),
	}

	manager, err := newManager(store)

	requireManagerSuccess(t, err)

	allowed, err := manager.CanAny(
		context.Background(),
		"42",
		"invoices.read",
	)

	if allowed {
		t.Fatal("storage failure must deny access")
	}

	requireManagerError(t, err, store.err)

	allowed, err = manager.CanAll(
		context.Background(),
		"42",
		"invoices.read",
	)

	if allowed {
		t.Fatal("storage failure must deny access")
	}

	requireManagerError(t, err, store.err)
}

func TestManagerUnconfigured(t *testing.T) {
	var manager Manager

	allowed, err := manager.Can(
		context.Background(),
		"42",
		"invoices.read",
	)

	if allowed {
		t.Fatal("unconfigured manager must deny")
	}

	requireManagerError(
		t,
		err,
		authz.ErrInvalidInput,
	)
}

func TestManagerCanceledContext(t *testing.T) {
	store := &managerStoreStub{
		permissions: []string{
			"invoices.read",
		},
	}

	manager, err := newManager(store)

	requireManagerSuccess(t, err)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	allowed, err := manager.CanAll(
		ctx,
		"42",
		"invoices.read",
	)

	if allowed {
		t.Fatal("canceled context must deny access")
	}

	requireManagerError(
		t,
		err,
		context.Canceled,
	)

	if store.permissionListCalls != 0 {
		t.Fatal("canceled request reached storage")
	}
}

// PostgreSQL integration tests.

func randomManagerName(t *testing.T) string {
	t.Helper()

	var value [16]byte

	if _, err := rand.Read(value[:]); err != nil {
		t.Fatal(err)
	}

	return "test.manager." +
		hex.EncodeToString(value[:])
}

func TestManagerIntegration(t *testing.T) {
	dsn := os.Getenv("PRBAC_TEST_DATABASE_URL")

	if dsn == "" {
		t.Skip(
			"PRBAC_TEST_DATABASE_URL is not configured",
		)
	}

	db, err := sql.Open("pgx", dsn)

	requireManagerSuccess(t, err)

	defer db.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)

	defer cancel()

	requireManagerSuccess(
		t,
		db.PingContext(ctx),
	)

	tx, err := db.BeginTx(
		ctx,
		&sql.TxOptions{
			Isolation: sql.LevelReadCommitted,
		},
	)

	requireManagerSuccess(t, err)

	defer tx.Rollback()

	manager, err := NewManagerWithTx(tx)

	requireManagerSuccess(t, err)

	userID := randomManagerName(t)

	// Create definitions.

	role, err := manager.CreateRole(
		ctx,
		randomManagerName(t),
	)

	requireManagerSuccess(t, err)

	read, err := manager.CreatePermission(
		ctx,
		randomManagerName(t),
	)

	requireManagerSuccess(t, err)

	update, err := manager.CreatePermission(
		ctx,
		randomManagerName(t),
	)

	requireManagerSuccess(t, err)

	// Default deny.

	allowed, err := manager.Can(
		ctx,
		userID,
		read.Name,
	)

	assertManagerDecision(t, allowed, err, false)

	// Grant permissions to a role.

	requireManagerSuccess(
		t,
		manager.GrantPermissionToRole(
			ctx,
			role.ID,
			read.ID,
		),
	)

	// Assign role by name twice.

	for i := 0; i < 2; i++ {
		requireManagerSuccess(
			t,
			manager.AssignRole(
				ctx,
				userID,
				role.Name,
			),
		)
	}

	roles, err := manager.ListUserRoleNames(
		ctx,
		userID,
	)

	requireManagerSuccess(t, err)

	if !slices.Equal(
		roles,
		[]string{role.Name},
	) {
		t.Fatalf("unexpected roles: %v", roles)
	}

	// A missing role must return the correct error.

	err = manager.AssignRole(
		ctx,
		userID,
		randomManagerName(t),
	)

	requireManagerError(
		t,
		err,
		contracts.ErrRoleNotFound,
	)

	// Inherited permission.

	allowed, err = manager.Can(
		ctx,
		userID,
		read.Name,
	)

	assertManagerDecision(t, allowed, err, true)

	// Inherited permission is not a direct grant.

	allowed, err = manager.HasDirectPermission(
		ctx,
		userID,
		read.Name,
	)

	assertManagerDecision(t, allowed, err, false)

	// Any of the permissions is sufficient.

	allowed, err = manager.CanAny(
		ctx,
		userID,
		read.Name,
		update.Name,
	)

	assertManagerDecision(t, allowed, err, true)

	// The update permission has not been granted.

	allowed, err = manager.CanAll(
		ctx,
		userID,
		read.Name,
		update.Name,
	)

	assertManagerDecision(t, allowed, err, false)

	// Grant the update permission directly.

	requireManagerSuccess(
		t,
		manager.GrantPermissionToUser(
			ctx,
			userID,
			update.ID,
		),
	)

	allowed, err = manager.CanAll(
		ctx,
		userID,
		read.Name,
		update.Name,
	)

	assertManagerDecision(t, allowed, err, true)

	// Verify role membership.

	allowed, err = manager.HasRole(
		ctx,
		userID,
		role.Name,
	)

	assertManagerDecision(t, allowed, err, true)

	// Verify that both permissions are listed.

	names, err := manager.ListEffectivePermissionNames(
		ctx,
		userID,
	)

	requireManagerSuccess(t, err)

	expected := []string{
		read.Name,
		update.Name,
	}

	slices.Sort(expected)
	slices.Sort(names)

	if !slices.Equal(names, expected) {
		t.Fatalf(
			"expected permissions %v, got %v",
			expected,
			names,
		)
	}

	// Remove the role assignment.

	requireManagerSuccess(
		t,
		manager.RemoveRoleFromUser(
			ctx,
			userID,
			role.ID,
		),
	)

	err = manager.Authorize(
		ctx,
		userID,
		read.Name,
	)

	requireManagerError(
		t,
		err,
		authz.ErrForbidden,
	)

	// Direct grant must remain available.

	requireManagerSuccess(
		t,
		manager.Authorize(
			ctx,
			userID,
			update.Name,
		),
	)

	// Clear all remaining grants.

	requireManagerSuccess(
		t,
		manager.ClearUserAssignments(
			ctx,
			userID,
		),
	)

	allowed, err = manager.CanAny(
		ctx,
		userID,
		read.Name,
		update.Name,
	)

	assertManagerDecision(t, allowed, err, false)
}

package postgres

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
	"github.com/Vitorpignataro/laravel-go-permission/contracts"
	"github.com/Vitorpignataro/laravel-go-permission/models"
)

func requireSuccess(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}

func requireAssignmentError(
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

func readAssignmentIDs(
	t *testing.T,
	ctx context.Context,
	repo *Repository,
	query string,
	owner any,
) []int64 {
	t.Helper()

	rows, err := repo.db.QueryContext(
		ctx,
		query,
		owner,
	)

	if err != nil {
		t.Fatal(err)
	}

	defer rows.Close()

	ids := make([]int64, 0)

	for rows.Next() {
		var id int64

		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}

		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	return ids
}

func assertAssignmentIDs(
	t *testing.T,
	ctx context.Context,
	repo *Repository,
	query string,
	owner any,
	expected []int64,
) {
	t.Helper()

	actual := readAssignmentIDs(
		t,
		ctx,
		repo,
		query,
		owner,
	)

	if !slices.Equal(actual, expected) {
		t.Fatalf(
			"expected assignments %v, got %v",
			expected,
			actual,
		)
	}
}

const (
	queryUserRoleIDs = `
		SELECT role_id
		FROM prbac_user_roles
		WHERE user_id = $1
		ORDER BY role_id
	`

	queryRolePermissionIDs = `
		SELECT permission_id
		FROM prbac_role_permissions
		WHERE role_id = $1
		ORDER BY permission_id
	`

	queryUserPermissionIDs = `
		SELECT permission_id
		FROM prbac_user_permissions
		WHERE user_id = $1
		ORDER BY permission_id
	`
)

func TestNormalizeIDs(t *testing.T) {
	input := []int64{3, 1, 3, 2, 1}

	result, err := normalizeIDs(input)

	requireSuccess(t, err)

	if !slices.Equal(result, []int64{1, 2, 3}) {
		t.Fatalf(
			"unexpected normalized IDs: %v",
			result,
		)
	}

	if !slices.Equal(
		input,
		[]int64{3, 1, 3, 2, 1},
	) {
		t.Fatal("original slice was modified")
	}

	empty, err := normalizeIDs(nil)

	requireSuccess(t, err)

	if empty == nil || len(empty) != 0 {
		t.Fatal("expected a non-nil empty slice")
	}

	_, err = normalizeIDs([]int64{1, -1})

	requireAssignmentError(
		t,
		err,
		authz.ErrInvalidInput,
	)
}

func TestAssignmentLockKeys(t *testing.T) {
	first := userAssignmentLockKey("42")
	second := userAssignmentLockKey("42")

	if first != second {
		t.Fatal("lock key must be deterministic")
	}

	if first == roleAssignmentLockKey(42) {
		t.Fatal("unexpected lock namespace collision")
	}
}

func TestAssignmentRepositoryIntegration(t *testing.T) {
	db := openTestDB(t)

	t.Run("role permissions", func(t *testing.T) {
		ctx, repo := newTestRepository(t, db)

		role := createTestRole(t, ctx, repo)

		first := createTestPermission(t, ctx, repo)
		second := createTestPermission(t, ctx, repo)
		third := createTestPermission(t, ctx, repo)

		requireSuccess(
			t,
			repo.GrantPermissionToRole(
				ctx,
				role.ID,
				first.ID,
			),
		)

		// Repeated grant must be idempotent.
		requireSuccess(
			t,
			repo.GrantPermissionToRole(
				ctx,
				role.ID,
				first.ID,
			),
		)

		assertAssignmentIDs(
			t,
			ctx,
			repo,
			queryRolePermissionIDs,
			role.ID,
			[]int64{first.ID},
		)

		requireSuccess(
			t,
			repo.SyncRolePermissions(
				ctx,
				role.ID,
				[]int64{
					third.ID,
					second.ID,
					second.ID,
				},
			),
		)

		assertAssignmentIDs(
			t,
			ctx,
			repo,
			queryRolePermissionIDs,
			role.ID,
			[]int64{second.ID, third.ID},
		)

		requireSuccess(
			t,
			repo.RevokePermissionFromRole(
				ctx,
				role.ID,
				second.ID,
			),
		)

		// Repeated revocation must be idempotent.
		requireSuccess(
			t,
			repo.RevokePermissionFromRole(
				ctx,
				role.ID,
				second.ID,
			),
		)

		assertAssignmentIDs(
			t,
			ctx,
			repo,
			queryRolePermissionIDs,
			role.ID,
			[]int64{third.ID},
		)

		requireSuccess(
			t,
			repo.SyncRolePermissions(
				ctx,
				role.ID,
				nil,
			),
		)

		assertAssignmentIDs(
			t,
			ctx,
			repo,
			queryRolePermissionIDs,
			role.ID,
			nil,
		)
	})

	t.Run("user roles", func(t *testing.T) {
		ctx, repo := newTestRepository(t, db)

		userID := randomRoleName(t)

		first := createTestRole(t, ctx, repo)
		second := createTestRole(t, ctx, repo)

		for i := 0; i < 2; i++ {
			requireSuccess(
				t,
				repo.AssignRoleToUser(
					ctx,
					userID,
					first.ID,
				),
			)
		}

		assertAssignmentIDs(
			t,
			ctx,
			repo,
			queryUserRoleIDs,
			userID,
			[]int64{first.ID},
		)

		requireSuccess(
			t,
			repo.SyncUserRoles(
				ctx,
				userID,
				[]int64{first.ID, second.ID},
			),
		)

		assertAssignmentIDs(
			t,
			ctx,
			repo,
			queryUserRoleIDs,
			userID,
			[]int64{first.ID, second.ID},
		)

		for i := 0; i < 2; i++ {
			requireSuccess(
				t,
				repo.RemoveRoleFromUser(
					ctx,
					userID,
					first.ID,
				),
			)
		}

		assertAssignmentIDs(
			t,
			ctx,
			repo,
			queryUserRoleIDs,
			userID,
			[]int64{second.ID},
		)

		requireSuccess(
			t,
			repo.SyncUserRoles(ctx, userID, nil),
		)

		assertAssignmentIDs(
			t,
			ctx,
			repo,
			queryUserRoleIDs,
			userID,
			nil,
		)
	})

	t.Run("direct user permissions", func(t *testing.T) {
		ctx, repo := newTestRepository(t, db)

		userID := randomRoleName(t)

		first := createTestPermission(t, ctx, repo)
		second := createTestPermission(t, ctx, repo)

		for i := 0; i < 2; i++ {
			requireSuccess(
				t,
				repo.GrantPermissionToUser(
					ctx,
					userID,
					first.ID,
				),
			)
		}

		assertAssignmentIDs(
			t,
			ctx,
			repo,
			queryUserPermissionIDs,
			userID,
			[]int64{first.ID},
		)

		requireSuccess(
			t,
			repo.SyncUserPermissions(
				ctx,
				userID,
				[]int64{second.ID, second.ID},
			),
		)

		assertAssignmentIDs(
			t,
			ctx,
			repo,
			queryUserPermissionIDs,
			userID,
			[]int64{second.ID},
		)

		for i := 0; i < 2; i++ {
			requireSuccess(
				t,
				repo.RevokePermissionFromUser(
					ctx,
					userID,
					second.ID,
				),
			)
		}

		assertAssignmentIDs(
			t,
			ctx,
			repo,
			queryUserPermissionIDs,
			userID,
			nil,
		)
	})

	t.Run("missing referenced entities", func(t *testing.T) {
		ctx, repo := newTestRepository(t, db)

		userID := randomRoleName(t)

		role := createTestRole(t, ctx, repo)
		permission := createTestPermission(t, ctx, repo)

		requireSuccess(
			t,
			repo.DeleteRole(ctx, role.ID),
		)

		requireSuccess(
			t,
			repo.DeletePermission(
				ctx,
				permission.ID,
			),
		)

		requireAssignmentError(
			t,
			repo.AssignRoleToUser(
				ctx,
				userID,
				role.ID,
			),
			contracts.ErrRoleNotFound,
		)

		requireAssignmentError(
			t,
			repo.GrantPermissionToUser(
				ctx,
				userID,
				permission.ID,
			),
			contracts.ErrPermissionNotFound,
		)

		requireAssignmentError(
			t,
			repo.SyncRolePermissions(
				ctx,
				role.ID,
				nil,
			),
			contracts.ErrRoleNotFound,
		)

		// Removing absent entities remains idempotent.
		requireSuccess(
			t,
			repo.RemoveRoleFromUser(
				ctx,
				userID,
				role.ID,
			),
		)
	})

	t.Run("atomic synchronization", func(t *testing.T) {
		ctx, repo := newTestRepository(t, db)

		userID := randomRoleName(t)

		first := createTestRole(t, ctx, repo)
		second := createTestRole(t, ctx, repo)
		missing := createTestRole(t, ctx, repo)

		requireSuccess(
			t,
			repo.DeleteRole(ctx, missing.ID),
		)

		requireSuccess(
			t,
			repo.AssignRoleToUser(
				ctx,
				userID,
				first.ID,
			),
		)

		err := repo.SyncUserRoles(
			ctx,
			userID,
			[]int64{
				second.ID,
				missing.ID,
			},
		)

		requireAssignmentError(
			t,
			err,
			contracts.ErrRoleNotFound,
		)

		// The original assignment must remain unchanged.
		assertAssignmentIDs(
			t,
			ctx,
			repo,
			queryUserRoleIDs,
			userID,
			[]int64{first.ID},
		)
	})

	t.Run("preserve assignment timestamp", func(t *testing.T) {
		ctx, repo := newTestRepository(t, db)

		userID := randomRoleName(t)

		first := createTestRole(t, ctx, repo)
		second := createTestRole(t, ctx, repo)

		requireSuccess(
			t,
			repo.AssignRoleToUser(
				ctx,
				userID,
				first.ID,
			),
		)

		// Use an older timestamp to detect replacement
		// even when both operations share a transaction.
		_, err := repo.db.ExecContext(
			ctx,
			`
			UPDATE prbac_user_roles
			SET created_at = TIMESTAMP '2000-01-01'
			WHERE user_id = $1
			  AND role_id = $2
			`,
			userID,
			first.ID,
		)

		requireSuccess(t, err)

		var before time.Time

		err = repo.db.QueryRowContext(
			ctx,
			`
			SELECT created_at
			FROM prbac_user_roles
			WHERE user_id = $1
			  AND role_id = $2
			`,
			userID,
			first.ID,
		).Scan(&before)

		requireSuccess(t, err)

		requireSuccess(
			t,
			repo.SyncUserRoles(
				ctx,
				userID,
				[]int64{first.ID, second.ID},
			),
		)

		var after time.Time

		err = repo.db.QueryRowContext(
			ctx,
			`
			SELECT created_at
			FROM prbac_user_roles
			WHERE user_id = $1
			  AND role_id = $2
			`,
			userID,
			first.ID,
		).Scan(&after)

		requireSuccess(t, err)

		if !before.Equal(after) {
			t.Fatal("existing timestamp was modified")
		}
	})

	t.Run("clear user assignments", func(t *testing.T) {
		ctx, repo := newTestRepository(t, db)

		userID := randomRoleName(t)
		otherUserID := randomRoleName(t)

		role := createTestRole(t, ctx, repo)
		permission := createTestPermission(t, ctx, repo)

		requireSuccess(
			t,
			repo.GrantPermissionToRole(
				ctx,
				role.ID,
				permission.ID,
			),
		)

		for _, id := range []string{
			userID,
			otherUserID,
		} {
			requireSuccess(
				t,
				repo.AssignRoleToUser(
					ctx,
					id,
					role.ID,
				),
			)

			requireSuccess(
				t,
				repo.GrantPermissionToUser(
					ctx,
					id,
					permission.ID,
				),
			)
		}

		for i := 0; i < 2; i++ {
			requireSuccess(
				t,
				repo.ClearUserAssignments(
					ctx,
					userID,
				),
			)
		}

		assertAssignmentIDs(
			t,
			ctx,
			repo,
			queryUserRoleIDs,
			userID,
			nil,
		)

		assertAssignmentIDs(
			t,
			ctx,
			repo,
			queryUserPermissionIDs,
			userID,
			nil,
		)

		// Other subjects must remain unaffected.
		assertAssignmentIDs(
			t,
			ctx,
			repo,
			queryUserRoleIDs,
			otherUserID,
			[]int64{role.ID},
		)

		assertAssignmentIDs(
			t,
			ctx,
			repo,
			queryUserPermissionIDs,
			otherUserID,
			[]int64{permission.ID},
		)

		// Role permissions must remain unaffected.
		assertAssignmentIDs(
			t,
			ctx,
			repo,
			queryRolePermissionIDs,
			role.ID,
			[]int64{permission.ID},
		)
	})

	t.Run("savepoint rollback after write", func(t *testing.T) {
		ctx, repo := newTestRepository(t, db)

		userID := randomRoleName(t)
		role := createTestRole(t, ctx, repo)

		requireSuccess(
			t,
			repo.AssignRoleToUser(
				ctx,
				userID,
				role.ID,
			),
		)

		err := repo.withAssignmentTx(
			ctx,
			func(tx DBTX) error {
				_, err := tx.ExecContext(
					ctx,
					`
					DELETE FROM prbac_user_roles
					WHERE user_id = $1
					`,
					userID,
				)

				if err != nil {
					return err
				}

				// Intentionally produce a PostgreSQL error.
				_, err = tx.ExecContext(
					ctx,
					"SELECT 1 / 0",
				)

				return err
			},
		)

		if err == nil {
			t.Fatal("expected transaction error")
		}

		// The delete must have been rolled back,
		// and the outer transaction must remain usable.
		assertAssignmentIDs(
			t,
			ctx,
			repo,
			queryUserRoleIDs,
			userID,
			[]int64{role.ID},
		)
	})
}

func TestAssignmentRepositoryValidation(t *testing.T) {
	ctx := context.Background()

	// Invalid input must be rejected before accessing SQL.
	repo := New(nil)

	tests := []struct {
		name string
		run  func() error
	}{
		{
			name: "invalid user",
			run: func() error {
				return repo.AssignRoleToUser(
					ctx,
					"",
					1,
				)
			},
		},
		{
			name: "invalid role ID",
			run: func() error {
				return repo.AssignRoleToUser(
					ctx,
					"42",
					-1,
				)
			},
		},
		{
			name: "invalid permission ID",
			run: func() error {
				return repo.GrantPermissionToRole(
					ctx,
					1,
					0,
				)
			},
		},
		{
			name: "invalid sync identifiers",
			run: func() error {
				return repo.SyncUserRoles(
					ctx,
					"42",
					[]int64{1, -2},
				)
			},
		},
		{
			name: "invalid clear subject",
			run: func() error {
				return repo.ClearUserAssignments(
					ctx,
					"",
				)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireAssignmentError(
				t,
				tt.run(),
				authz.ErrInvalidInput,
			)
		})
	}
}

func TestAssignmentConcurrentSync(t *testing.T) {
	db := openTestDB(t)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)

	defer cancel()

	repo := New(db)
	userID := randomRoleName(t)

	// Concurrency tests require committed fixtures so
	// separate connections can see the same entities.
	roleIDs := make([]int64, 0, 3)

	for i := 0; i < 3; i++ {
		role, err := repo.CreateRole(
			ctx,
			models.RoleInput{
				Name: randomRoleName(t),
			},
		)

		requireSuccess(t, err)

		roleID := role.ID
		roleIDs = append(roleIDs, roleID)

		t.Cleanup(func() {
			cleanupCtx, cancel := context.WithTimeout(
				context.Background(),
				5*time.Second,
			)

			defer cancel()

			if err := repo.DeleteRole(
				cleanupCtx,
				roleID,
			); err != nil {
				t.Errorf(
					"cleanup role %d: %v",
					roleID,
					err,
				)
			}
		})
	}

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)

		defer cancel()

		if err := repo.ClearUserAssignments(
			cleanupCtx,
			userID,
		); err != nil {
			t.Errorf(
				"cleanup assignments: %v",
				err,
			)
		}
	})

	firstSet := []int64{roleIDs[0]}

	secondSet := []int64{
		roleIDs[1],
		roleIDs[2],
	}

	for i := 0; i < 10; i++ {
		start := make(chan struct{})
		results := make(chan error, 2)

		go func() {
			<-start

			results <- repo.SyncUserRoles(
				ctx,
				userID,
				firstSet,
			)
		}()

		go func() {
			<-start

			results <- repo.SyncUserRoles(
				ctx,
				userID,
				secondSet,
			)
		}()

		close(start)

		firstErr := <-results
		secondErr := <-results

		requireSuccess(t, firstErr)
		requireSuccess(t, secondErr)

		actual := readAssignmentIDs(
			t,
			ctx,
			repo,
			queryUserRoleIDs,
			userID,
		)

		// The final state must be one complete set,
		// never a mixture of both requests.
		if !slices.Equal(actual, firstSet) &&
			!slices.Equal(actual, secondSet) {
			t.Fatalf(
				"iteration %d: inconsistent assignment state: %v",
				i,
				actual,
			)
		}
	}
}

func TestAssignmentLockHeldUntilTransactionEnd(
	t *testing.T,
) {
	db := openTestDB(t)

	ctx, repo := newTestRepository(t, db)

	userID := randomRoleName(t)
	role := createTestRole(t, ctx, repo)

	requireSuccess(
		t,
		repo.AssignRoleToUser(
			ctx,
			userID,
			role.ID,
		),
	)

	// A separate connection must not acquire the same
	// lock while the outer transaction is still active.
	var acquired bool

	err := db.QueryRowContext(
		ctx,
		"SELECT pg_try_advisory_xact_lock($1)",
		userAssignmentLockKey(userID),
	).Scan(&acquired)

	requireSuccess(t, err)

	if acquired {
		t.Fatal("assignment lock was released prematurely")
	}
}

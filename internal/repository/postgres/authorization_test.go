package postgres

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
	"github.com/Vitorpignataro/laravel-go-permission/contracts"
	"github.com/Vitorpignataro/laravel-go-permission/models"
	"github.com/Vitorpignataro/laravel-go-permission/rbac"
)

func TestAuthorizationRepositoryIntegration(
	t *testing.T,
) {
	db := openTestDB(t)

	ctx, repo := newTestRepository(t, db)

	user := randomRoleName(t)
	other := randomRoleName(t)

	first := createTestRole(t, ctx, repo)
	second := createTestRole(t, ctx, repo)

	shared := createTestPermission(t, ctx, repo)
	inherited := createTestPermission(t, ctx, repo)
	direct := createTestPermission(t, ctx, repo)
	ungranted := createTestPermission(t, ctx, repo)

	// Assign roles.

	requireSuccess(
		t,
		repo.AssignRoleToUser(
			ctx,
			user,
			first.ID,
		),
	)

	requireSuccess(
		t,
		repo.AssignRoleToUser(
			ctx,
			user,
			second.ID,
		),
	)

	// Grant role permissions.

	requireSuccess(
		t,
		repo.GrantPermissionToRole(
			ctx,
			first.ID,
			shared.ID,
		),
	)

	requireSuccess(
		t,
		repo.GrantPermissionToRole(
			ctx,
			second.ID,
			shared.ID,
		),
	)

	requireSuccess(
		t,
		repo.GrantPermissionToRole(
			ctx,
			second.ID,
			inherited.ID,
		),
	)

	// Grant direct permissions.

	requireSuccess(
		t,
		repo.GrantPermissionToUser(
			ctx,
			user,
			shared.ID,
		),
	)

	requireSuccess(
		t,
		repo.GrantPermissionToUser(
			ctx,
			user,
			direct.ID,
		),
	)

	// Assertion helpers.

	allow := func(got bool, err error) {
		t.Helper()

		if err != nil || !got {
			t.Fatalf(
				"expected allow, got %t, %v",
				got,
				err,
			)
		}
	}

	deny := func(got bool, err error) {
		t.Helper()

		if err != nil || got {
			t.Fatalf(
				"expected deny, got %t, %v",
				got,
				err,
			)
		}
	}

	checkNames := func(
		got []string,
		want []string,
		err error,
	) {
		t.Helper()

		if err != nil {
			t.Fatal(err)
		}

		if got == nil {
			t.Fatal("expected non-nil list")
		}

		slices.Sort(got)
		slices.Sort(want)

		if !slices.Equal(got, want) {
			t.Fatalf(
				"expected names %v, got %v",
				want,
				got,
			)
		}
	}

	// Role verification.

	allow(
		repo.HasRole(
			ctx,
			user,
			first.Name,
		),
	)

	deny(
		repo.HasRole(
			ctx,
			other,
			first.Name,
		),
	)

	deny(
		repo.HasRole(
			ctx,
			user,
			randomRoleName(t),
		),
	)

	// Direct permission verification.

	allow(
		repo.HasDirectPermission(
			ctx,
			user,
			shared.Name,
		),
	)

	deny(
		repo.HasDirectPermission(
			ctx,
			user,
			inherited.Name,
		),
	)

	// Effective permission verification.

	allow(
		repo.HasEffectivePermission(
			ctx,
			user,
			shared.Name,
		),
	)

	allow(
		repo.HasEffectivePermission(
			ctx,
			user,
			inherited.Name,
		),
	)

	allow(
		repo.HasEffectivePermission(
			ctx,
			user,
			direct.Name,
		),
	)

	deny(
		repo.HasEffectivePermission(
			ctx,
			user,
			ungranted.Name,
		),
	)

	// Unknown permission.

	deny(
		repo.HasEffectivePermission(
			ctx,
			user,
			randomPermissionName(t),
		),
	)

	// Subject isolation.

	deny(
		repo.HasEffectivePermission(
			ctx,
			other,
			shared.Name,
		),
	)

	// Exact permission matching.

	deny(
		repo.HasEffectivePermission(
			ctx,
			user,
			strings.ToUpper(shared.Name),
		),
	)

	// User role listing.

	names, err := repo.ListUserRoleNames(
		ctx,
		user,
	)

	checkNames(
		names,
		[]string{
			first.Name,
			second.Name,
		},
		err,
	)

	// Direct permission listing.

	names, err = repo.ListDirectPermissionNames(
		ctx,
		user,
	)

	checkNames(
		names,
		[]string{
			shared.Name,
			direct.Name,
		},
		err,
	)

	// Effective permission listing.
	// The shared permission must appear only once.

	names, err = repo.ListEffectivePermissionNames(
		ctx,
		user,
	)

	checkNames(
		names,
		[]string{
			shared.Name,
			inherited.Name,
			direct.Name,
		},
		err,
	)

	// Role permission listing.

	names, err = repo.ListRolePermissionNames(
		ctx,
		second.ID,
	)

	checkNames(
		names,
		[]string{
			shared.Name,
			inherited.Name,
		},
		err,
	)

	// An unrelated subject has no permissions.

	names, err = repo.ListEffectivePermissionNames(
		ctx,
		other,
	)

	checkNames(names, nil, err)

	// Connect the real repository to the RBAC evaluator.

	evaluator, err := rbac.NewEvaluator(repo)

	requireSuccess(t, err)

	request := authz.Request{
		SubjectID: user,
		Action:    shared.Name,
	}

	evaluate := func(want bool) {
		t.Helper()

		got, err := evaluator.Evaluate(
			ctx,
			request,
		)

		if err != nil || got.Allowed != want {
			t.Fatalf(
				"expected %t, got %+v, %v",
				want,
				got,
				err,
			)
		}
	}

	evaluate(true)

	// Remove the direct grant.
	// Two inherited grants remain.

	requireSuccess(
		t,
		repo.RevokePermissionFromUser(
			ctx,
			user,
			shared.ID,
		),
	)

	evaluate(true)

	// Remove the first role.
	// One inherited grant remains.

	requireSuccess(
		t,
		repo.RemoveRoleFromUser(
			ctx,
			user,
			first.ID,
		),
	)

	evaluate(true)

	// Revoke the last inherited grant.
	// Access must now be denied.

	requireSuccess(
		t,
		repo.RevokePermissionFromRole(
			ctx,
			second.ID,
			shared.ID,
		),
	)

	evaluate(false)

	// Unrelated grants must remain available.

	allow(
		repo.HasEffectivePermission(
			ctx,
			user,
			direct.Name,
		),
	)

	allow(
		repo.HasEffectivePermission(
			ctx,
			user,
			inherited.Name,
		),
	)

	// Delete a permission and verify cascade behavior.

	requireSuccess(
		t,
		repo.DeletePermission(
			ctx,
			inherited.ID,
		),
	)

	deny(
		repo.HasEffectivePermission(
			ctx,
			user,
			inherited.Name,
		),
	)

	// Clear the subject's assignments.

	requireSuccess(
		t,
		repo.ClearUserAssignments(
			ctx,
			user,
		),
	)

	names, err = repo.ListEffectivePermissionNames(
		ctx,
		user,
	)

	checkNames(names, nil, err)
}

func TestRBACAdminHasNoImplicitAccess(t *testing.T) {
	db := openTestDB(t)

	ctx, repo := newTestRepository(t, db)

	admin, err := repo.FindRoleByName(
		ctx,
		"admin",
	)

	if errors.Is(err, contracts.ErrRoleNotFound) {
		admin, err = repo.CreateRole(
			ctx,
			models.RoleInput{
				Name: "admin",
			},
		)
	}

	requireSuccess(t, err)

	permission := createTestPermission(
		t,
		ctx,
		repo,
	)

	user := randomRoleName(t)

	requireSuccess(
		t,
		repo.AssignRoleToUser(
			ctx,
			user,
			admin.ID,
		),
	)

	evaluator, err := rbac.NewEvaluator(repo)

	requireSuccess(t, err)

	got, err := evaluator.Evaluate(
		ctx,
		authz.Request{
			SubjectID: user,
			Action:    permission.Name,
		},
	)

	if got.Allowed || err != nil {
		t.Fatalf(
			"admin role must not grant implicit access: %+v %v",
			got,
			err,
		)
	}
}

func TestAuthorizationRepositoryValidation(
	t *testing.T,
) {
	ctx := context.Background()

	repo := New(nil)

	got, err := repo.HasRole(
		ctx,
		"",
		"admin",
	)

	if got || !errors.Is(err, authz.ErrInvalidInput) {
		t.Fatalf(
			"expected invalid subject: %t %v",
			got,
			err,
		)
	}

	got, err = repo.HasDirectPermission(
		ctx,
		"42",
		" ",
	)

	if got || !errors.Is(err, authz.ErrInvalidInput) {
		t.Fatalf(
			"expected invalid permission: %t %v",
			got,
			err,
		)
	}

	got, err = repo.HasEffectivePermission(
		ctx,
		"42",
		"",
	)

	if got || !errors.Is(err, authz.ErrInvalidInput) {
		t.Fatalf(
			"expected invalid action: %t %v",
			got,
			err,
		)
	}

	_, err = repo.ListRolePermissionNames(
		ctx,
		0,
	)

	requireAssignmentError(
		t,
		err,
		authz.ErrInvalidInput,
	)

	_, err = repo.ListUserRoleNames(
		ctx,
		"",
	)

	requireAssignmentError(
		t,
		err,
		authz.ErrInvalidInput,
	)

	_, err = repo.ListDirectPermissionNames(
		ctx,
		"",
	)

	requireAssignmentError(
		t,
		err,
		authz.ErrInvalidInput,
	)

	_, err = repo.ListEffectivePermissionNames(
		ctx,
		"",
	)

	requireAssignmentError(
		t,
		err,
		authz.ErrInvalidInput,
	)

	// A valid request with an unavailable repository
	// must fail closed instead of panicking.

	evaluator, err := rbac.NewEvaluator(repo)

	requireSuccess(t, err)

	decision, err := evaluator.Evaluate(
		ctx,
		authz.Request{
			SubjectID: "42",
			Action:    "invoices.read",
		},
	)

	if decision.Allowed || err == nil {
		t.Fatalf(
			"expected fail-closed decision: %+v %v",
			decision,
			err,
		)
	}
}

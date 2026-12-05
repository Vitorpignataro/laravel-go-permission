package middleware

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
)

type checkerStub struct {
	permissions []string
	roles       []string

	calls int
	err   error
}

func (s *checkerStub) Can(
	ctx context.Context,
	userID string,
	action string,
) (bool, error) {
	s.calls++

	return slices.Contains(
		s.permissions,
		action,
	), s.err
}

func (s *checkerStub) CanAny(
	ctx context.Context,
	userID string,
	actions ...string,
) (bool, error) {
	s.calls++

	for _, action := range actions {
		if slices.Contains(s.permissions, action) {
			return true, s.err
		}
	}

	return false, s.err
}

func (s *checkerStub) CanAll(
	ctx context.Context,
	userID string,
	actions ...string,
) (bool, error) {
	s.calls++

	for _, action := range actions {
		if !slices.Contains(s.permissions, action) {
			return false, s.err
		}
	}

	return true, s.err
}

func (s *checkerStub) HasRole(
	ctx context.Context,
	userID string,
	roleName string,
) (bool, error) {
	s.calls++

	return slices.Contains(
		s.roles,
		roleName,
	), s.err
}

func (s *checkerStub) HasAnyRole(
	ctx context.Context,
	userID string,
	roleNames ...string,
) (bool, error) {
	s.calls++

	for _, name := range roleNames {
		if slices.Contains(s.roles, name) {
			return true, s.err
		}
	}

	return false, s.err
}

func (s *checkerStub) HasAllRoles(
	ctx context.Context,
	userID string,
	roleNames ...string,
) (bool, error) {
	s.calls++

	for _, name := range roleNames {
		if !slices.Contains(s.roles, name) {
			return false, s.err
		}
	}

	return true, s.err
}

var _ Checker = (*checkerStub)(nil)

func TestRuleCheck(t *testing.T) {
	checker := &checkerStub{
		permissions: []string{
			"invoices.read",
			"invoices.update",
		},
		roles: []string{
			"manager",
			"auditor",
		},
	}

	tests := []struct {
		name   string
		rule   Rule
		userID string
		status int
		calls  int
		err    error
	}{
		{
			"permission allowed",
			Permission("invoices.read"),
			"42",
			http.StatusOK,
			1,
			nil,
		},
		{
			"permission denied",
			Permission("invoices.delete"),
			"42",
			http.StatusForbidden,
			1,
			nil,
		},
		{
			"any permission",
			AnyPermission(
				"invoices.read",
				"invoices.delete",
			),
			"42",
			http.StatusOK,
			1,
			nil,
		},
		{
			"all permissions",
			AllPermissions(
				"invoices.read",
				"invoices.update",
			),
			"42",
			http.StatusOK,
			1,
			nil,
		},
		{
			"missing permission",
			AllPermissions(
				"invoices.read",
				"invoices.delete",
			),
			"42",
			http.StatusForbidden,
			1,
			nil,
		},
		{
			"role allowed",
			Role("manager"),
			"42",
			http.StatusOK,
			1,
			nil,
		},
		{
			"role denied",
			Role("admin"),
			"42",
			http.StatusForbidden,
			1,
			nil,
		},
		{
			"any role",
			AnyRole("admin", "auditor"),
			"42",
			http.StatusOK,
			1,
			nil,
		},
		{
			"all roles",
			AllRoles("manager", "auditor"),
			"42",
			http.StatusOK,
			1,
			nil,
		},
		{
			"missing role",
			AllRoles("manager", "admin"),
			"42",
			http.StatusForbidden,
			1,
			nil,
		},
		{
			"guest",
			Permission("invoices.read"),
			"",
			http.StatusUnauthorized,
			0,
			nil,
		},
		{
			"empty any",
			AnyPermission(),
			"42",
			http.StatusInternalServerError,
			0,
			authz.ErrInvalidInput,
		},
		{
			"empty all",
			AllPermissions(),
			"42",
			http.StatusInternalServerError,
			0,
			authz.ErrInvalidInput,
		},
		{
			"invalid permission",
			Permission(""),
			"42",
			http.StatusInternalServerError,
			0,
			authz.ErrInvalidInput,
		},
		{
			"invalid subject",
			Permission("invoices.read"),
			" 42 ",
			http.StatusInternalServerError,
			0,
			authz.ErrInvalidInput,
		},
		{
			"zero value rule",
			Rule{},
			"42",
			http.StatusInternalServerError,
			0,
			authz.ErrInvalidInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checker.calls = 0

			status, err := tt.rule.Check(
				context.Background(),
				Fixed(checker),
				tt.userID,
			)

			if status != tt.status {
				t.Fatalf(
					"expected status %d, got %d",
					tt.status,
					status,
				)
			}

			if !errors.Is(err, tt.err) {
				t.Fatalf(
					"expected error %v, got %v",
					tt.err,
					err,
				)
			}

			if checker.calls != tt.calls {
				t.Fatalf(
					"expected %d calls, got %d",
					tt.calls,
					checker.calls,
				)
			}
		})
	}
}

func TestRuleFailsClosed(t *testing.T) {
	unavailable := errors.New(
		"database unavailable",
	)

	checker := &checkerStub{
		permissions: []string{
			"invoices.read",
		},
		err: unavailable,
	}

	status, err := Permission(
		"invoices.read",
	).Check(
		context.Background(),
		Fixed(checker),
		"42",
	)

	if status != http.StatusInternalServerError {
		t.Fatalf(
			"expected fail-closed status, got %d",
			status,
		)
	}

	if !errors.Is(err, unavailable) {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}
}

func TestRuleNilChecker(t *testing.T) {
	var checker *checkerStub

	status, err := Permission(
		"invoices.read",
	).Check(
		context.Background(),
		Fixed(checker),
		"42",
	)

	if status != http.StatusInternalServerError {
		t.Fatalf(
			"unexpected status: %d",
			status,
		)
	}

	if !errors.Is(err, authz.ErrInvalidInput) {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}
}

func TestRuleProviderFailure(t *testing.T) {
	unavailable := errors.New(
		"provider unavailable",
	)

	provider := func(
		context.Context,
	) (Checker, error) {
		return nil, unavailable
	}

	status, err := Permission(
		"invoices.read",
	).Check(
		context.Background(),
		provider,
		"42",
	)

	if status != http.StatusInternalServerError ||
		!errors.Is(err, unavailable) {
		t.Fatalf(
			"unexpected result: %d %v",
			status,
			err,
		)
	}
}

func TestRuleImmutableNames(t *testing.T) {
	names := []string{
		"invoices.read",
	}

	rule := AllPermissions(names...)

	names[0] = "invoices.delete"

	checker := &checkerStub{
		permissions: []string{
			"invoices.read",
		},
	}

	status, err := rule.Check(
		context.Background(),
		Fixed(checker),
		"42",
	)

	if status != http.StatusOK || err != nil {
		t.Fatalf(
			"rule configuration changed: %d %v",
			status,
			err,
		)
	}
}

func TestRuleCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	checker := &checkerStub{
		permissions: []string{
			"invoices.read",
		},
	}

	status, err := Permission(
		"invoices.read",
	).Check(
		ctx,
		Fixed(checker),
		"42",
	)

	if status != http.StatusInternalServerError ||
		!errors.Is(err, context.Canceled) {
		t.Fatalf(
			"unexpected result: %d %v",
			status,
			err,
		)
	}

	if checker.calls != 0 {
		t.Fatal("canceled request reached checker")
	}
}

package laravel

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"testing"

	"go.laravel.com/auth"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
)

type testUser struct {
	ID int64
}

func identifyTestUser(
	user *testUser,
) string {
	return strconv.FormatInt(
		user.ID,
		10,
	)
}

func TestNativeAbility(t *testing.T) {
	databaseError := errors.New(
		"database unavailable",
	)

	tests := []struct {
		name string

		user *testUser

		permissionAllowed bool
		permissionErr     error

		wantDenied     bool
		wantErr        error
		wantCheckCalls int
		wantRuleCalls  int
	}{
		{
			name:              "owner with permission",
			user:              &testUser{ID: 42},
			permissionAllowed: true,
			wantCheckCalls:    1,
			wantRuleCalls:     1,
		},
		{
			name:              "non-owner with permission",
			user:              &testUser{ID: 43},
			permissionAllowed: true,
			wantDenied:        true,
			wantCheckCalls:    1,
			wantRuleCalls:     1,
		},
		{
			name:           "owner without permission",
			user:           &testUser{ID: 42},
			wantDenied:     true,
			wantCheckCalls: 1,
		},
		{
			name:       "guest",
			wantDenied: true,
		},
		{
			name:              "database failure",
			user:              &testUser{ID: 42},
			permissionAllowed: true,
			permissionErr:     databaseError,
			wantErr:           databaseError,
			wantCheckCalls:    1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkCalls := 0
			ruleCalls := 0

			check := func(
				ctx context.Context,
				subjectID string,
				action string,
			) (bool, error) {
				checkCalls++

				if subjectID != strconv.FormatInt(
					tt.user.ID,
					10,
				) {
					t.Fatal("unexpected subject")
				}

				if action != "invoices.update" {
					t.Fatal("unexpected action")
				}

				return tt.permissionAllowed,
					tt.permissionErr
			}

			condition := func(
				ctx context.Context,
				user *testUser,
				resource authz.Resource,
			) (bool, error) {
				ruleCalls++

				if resource.Type != "invoice" ||
					resource.ID != "101" {
					t.Fatal("unexpected resource")
				}

				return user.ID == 42, nil
			}

			ability := newAbility(
				context.Background(),
				"invoices.update",
				authz.Resource{
					Type: "invoice",
					ID:   "101",
				},
				identifyTestUser,
				condition,
				check,
			)

			err := auth.AuthorizeFor(
				tt.user,
				ability,
			)

			if tt.wantDenied {
				var denial *auth.Denial

				if !errors.As(err, &denial) {
					t.Fatalf(
						"expected native denial, got %v",
						err,
					)
				}

				if denial.StatusCode() != http.StatusForbidden {
					t.Fatalf(
						"unexpected denial status: %d",
						denial.StatusCode(),
					)
				}
			} else if !errors.Is(err, tt.wantErr) {
				t.Fatalf(
					"expected error %v, got %v",
					tt.wantErr,
					err,
				)
			}

			if checkCalls != tt.wantCheckCalls {
				t.Fatalf(
					"expected %d permission checks, got %d",
					tt.wantCheckCalls,
					checkCalls,
				)
			}

			if ruleCalls != tt.wantRuleCalls {
				t.Fatalf(
					"expected %d policy checks, got %d",
					tt.wantRuleCalls,
					ruleCalls,
				)
			}
		})
	}
}

func TestNativeAbilityMissingConfiguration(
	t *testing.T,
) {
	user := &testUser{
		ID: 42,
	}

	resource := authz.Resource{
		Type: "invoice",
		ID:   "101",
	}

	check := func(
		context.Context,
		string,
		string,
	) (bool, error) {
		t.Fatal("invalid configuration reached checker")

		return false, nil
	}

	condition := func(
		context.Context,
		*testUser,
		authz.Resource,
	) (bool, error) {
		t.Fatal("invalid configuration reached condition")

		return false, nil
	}

	t.Run("missing subject identifier", func(t *testing.T) {
		ability := newAbility[testUser](
			context.Background(),
			"invoices.update",
			resource,
			nil,
			condition,
			check,
		)

		err := auth.AuthorizeFor(
			user,
			ability,
		)

		if !errors.Is(err, authz.ErrInvalidInput) {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("missing resource condition", func(t *testing.T) {
		ability := newAbility(
			context.Background(),
			"invoices.update",
			resource,
			identifyTestUser,
			nil,
			check,
		)

		err := auth.AuthorizeFor(
			user,
			ability,
		)

		if !errors.Is(err, authz.ErrInvalidInput) {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

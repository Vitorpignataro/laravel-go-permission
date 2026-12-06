package integration_test

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	permission "github.com/Vitorpignataro/laravel-go-permission"
	"github.com/Vitorpignataro/laravel-go-permission/authz"
	"github.com/Vitorpignataro/laravel-go-permission/middleware"

	httpguard "github.com/Vitorpignataro/laravel-go-permission/middleware/http"
	laravelguard "github.com/Vitorpignataro/laravel-go-permission/middleware/laravel"
	policylaravel "github.com/Vitorpignataro/laravel-go-permission/policy/laravel"
)

func uniqueName(t *testing.T) string {
	t.Helper()

	var value [16]byte

	_, err := rand.Read(value[:])

	requireSuccess(t, err)

	return "test.e2e." + hex.EncodeToString(value[:])
}

func uniqueUserID(t *testing.T) int64 {
	t.Helper()

	var value [8]byte

	_, err := rand.Read(value[:])

	requireSuccess(t, err)

	return int64(
		binary.BigEndian.Uint64(value[:])&
			((uint64(1)<<62)-1),
	) + 1
}

func subjectID(user *testUser) string {
	if user == nil || user.ID <= 0 {
		return ""
	}

	return strconv.FormatInt(user.ID, 10)
}

func TestAuthorizationEndToEnd(t *testing.T) {
	db := openIntegrationDatabase(t)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		60*time.Second,
	)

	defer cancel()

	manager, err := permission.NewManager(db)

	requireSuccess(t, err)

	prefix := uniqueName(t)

	owner := &testUser{
		ID: uniqueUserID(t),
	}

	other := &testUser{
		ID: owner.ID + 1,
	}

	// Create role using the public API.

	role, err := manager.CreateRole(
		ctx,
		prefix+".operator",
	)

	requireSuccess(t, err)

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)

		defer cancel()

		if err := manager.DeleteRole(
			ctx,
			role.ID,
		); err != nil {
			t.Errorf("role cleanup: %v", err)
		}
	})

	// Create permission using the public API.

	perm, err := manager.CreatePermission(
		ctx,
		prefix+".invoices.update",
	)

	requireSuccess(t, err)

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)

		defer cancel()

		if err := manager.DeletePermission(
			ctx,
			perm.ID,
		); err != nil {
			t.Errorf("permission cleanup: %v", err)
		}
	})

	// Count executions of the protected handler.

	var executions atomic.Int64

	guard := laravelguard.NewFromContext()

	brokenGuard := laravelguard.NewWithProvider(
		func(
			context.Context,
		) (middleware.Checker, error) {
			return nil, errors.New(
				"simulated infrastructure failure",
			)
		},
	)

	protected := func(
		r *web.Request,
	) *web.Response {
		executions.Add(1)

		return web.JSON(
			map[string]any{
				"authorized": true,
			},
		)
	}

	client := newLaravelClient(
		t,
		laravel.Routes{
			Web: func(
				route *routing.Router,
				cfg *config.Config,
			) {
				route.Get(
					"/protected",
					protected,
				).Middleware(
					guard.Require(perm.Name),
				)

				route.Get(
					"/role",
					func(r *web.Request) *web.Response {
						return web.JSON(
							map[string]any{
								"authorized": true,
							},
						)
					},
				).Middleware(
					guard.RequireRole(role.Name),
				)

				route.Get(
					"/failure",
					protected,
				).Middleware(
					brokenGuard.Require(perm.Name),
				)

				route.Get(
					"/invoice/pending",
					invoiceHandler(
						perm.Name,
						owner.ID,
						"pending",
					),
				)

				route.Get(
					"/invoice/finished",
					invoiceHandler(
						perm.Name,
						owner.ID,
						"finished",
					),
				)
			},
		},
	)

	ownerClient := client.ActingAs(owner)
	otherClient := client.ActingAs(other)

	// Guest requests must be denied.

	client.Get("/protected").
		AssertStatus(http.StatusUnauthorized)

	client.Get("/invoice/pending").
		AssertStatus(http.StatusUnauthorized)

	// An arbitrary identity header must not authenticate
	// a guest.

	client.WithHeader(
		"X-User-ID",
		subjectID(owner),
	).Get("/protected").
		AssertStatus(http.StatusUnauthorized)

	// Authenticated subjects have no implicit access.

	ownerClient.Get("/protected").
		AssertStatus(http.StatusForbidden)

	ownerClient.Get("/invoice/pending").
		AssertStatus(http.StatusForbidden)

	otherClient.Get("/protected").
		AssertStatus(http.StatusForbidden)

	// Grant an inherited permission.

	requireSuccess(
		t,
		manager.GrantPermissionToRole(
			ctx,
			role.ID,
			perm.ID,
		),
	)

	requireSuccess(
		t,
		manager.AssignRole(
			ctx,
			subjectID(owner),
			role.Name,
		),
	)

	ownerClient.Get("/protected").
		AssertOK()

	ownerClient.Get("/role").
		AssertOK()

	ownerClient.Get("/invoice/pending").
		AssertOK()

	// Resource status must still restrict access.

	ownerClient.Get("/invoice/finished").
		AssertStatus(http.StatusForbidden)

	// The grant belongs only to the owner.

	otherClient.Get("/protected").
		AssertStatus(http.StatusForbidden)

	otherClient.Get("/role").
		AssertStatus(http.StatusForbidden)

	// Verify the standard net/http adapter against
	// the same persisted data.

	testStandardHTTP(
		t,
		manager,
		perm.Name,
		subjectID(owner),
		subjectID(other),
	)

	// Grant permission directly to another subject.

	requireSuccess(
		t,
		manager.GrantPermissionToUser(
			ctx,
			subjectID(other),
			perm.ID,
		),
	)

	otherClient.Get("/protected").
		AssertOK()

	// Direct permission does not grant a role.

	otherClient.Get("/role").
		AssertStatus(http.StatusForbidden)

	// Global permission does not grant ownership.

	otherClient.Get("/invoice/pending").
		AssertStatus(http.StatusForbidden)

	// Operational failure must prevent execution.

	ownerClient.Get("/failure").
		AssertStatus(http.StatusInternalServerError)

	// Revoke the inherited permission.

	requireSuccess(
		t,
		manager.RevokePermissionFromRole(
			ctx,
			role.ID,
			perm.ID,
		),
	)

	ownerClient.Get("/protected").
		AssertStatus(http.StatusForbidden)

	ownerClient.Get("/invoice/pending").
		AssertStatus(http.StatusForbidden)

	// Role membership still exists.

	ownerClient.Get("/role").
		AssertOK()

	// Revoking a role permission must not remove
	// an unrelated subject's direct grant.

	otherClient.Get("/protected").
		AssertOK()

	// Revoke the remaining direct permission.

	requireSuccess(
		t,
		manager.RevokePermissionFromUser(
			ctx,
			subjectID(other),
			perm.ID,
		),
	)

	otherClient.Get("/protected").
		AssertStatus(http.StatusForbidden)

	// Only three successful protected requests
	// should have executed the handler.

	if got := executions.Load(); got != 3 {
		t.Fatalf(
			"expected exactly 3 protected executions, got %d",
			got,
		)
	}
}

// invoiceHandler simulates resource authorization
// with a fixed, server-controlled resource.
func invoiceHandler(
	action string,
	ownerID int64,
	status string,
) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		if auth.ID(r) == "" {
			return web.Abort(
				http.StatusUnauthorized,
			)
		}

		resource := authz.Resource{
			Type: "invoice",
			ID:   "101",
		}

		err := policylaravel.Authorize(
			r,
			action,
			resource,
			subjectID,
			func(
				ctx context.Context,
				user *testUser,
				resource authz.Resource,
			) (bool, error) {
				if resource.Type != "invoice" ||
					resource.ID != "101" {
					return false, nil
				}

				return user.ID == ownerID &&
					status == "pending", nil
			},
		)

		if err != nil {
			return web.Fail(err)
		}

		return web.JSON(
			map[string]any{
				"authorized": true,
			},
		)
	}
}

// testStandardHTTP validates the framework-independent
// adapter using the real PostgreSQL manager.
func testStandardHTTP(
	t *testing.T,
	manager *permission.Manager,
	action string,
	ownerID string,
	otherID string,
) {
	t.Helper()

	type identityKey struct{}

	guard := httpguard.New(
		manager,
		func(r *http.Request) (string, error) {
			id, _ := r.Context().
				Value(identityKey{}).(string)

			return id, nil
		},
	)

	executions := 0

	handler := guard.Require(action)(
		http.HandlerFunc(
			func(
				w http.ResponseWriter,
				r *http.Request,
			) {
				executions++

				w.WriteHeader(
					http.StatusNoContent,
				)
			},
		),
	)

	tests := []struct {
		name   string
		userID string
		status int
	}{
		{
			name:   "guest",
			status: http.StatusUnauthorized,
		},
		{
			name:   "owner",
			userID: ownerID,
			status: http.StatusNoContent,
		},
		{
			name:   "unrelated subject",
			userID: otherID,
			status: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(
				http.MethodGet,
				"/protected",
				nil,
			)

			req = req.WithContext(
				context.WithValue(
					req.Context(),
					identityKey{},
					tt.userID,
				),
			)

			response := httptest.NewRecorder()

			handler.ServeHTTP(
				response,
				req,
			)

			if response.Code != tt.status {
				t.Fatalf(
					"expected status %d, got %d",
					tt.status,
					response.Code,
				)
			}
		})
	}

	if executions != 1 {
		t.Fatalf(
			"expected exactly one HTTP handler execution, got %d",
			executions,
		)
	}
}

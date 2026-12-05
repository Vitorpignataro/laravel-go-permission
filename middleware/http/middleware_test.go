package httpmiddleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Vitorpignataro/laravel-go-permission/middleware"
)

// httpCheckerStub implements only the operation
// required by these HTTP adapter tests.
type httpCheckerStub struct {
	middleware.Checker

	allowed bool
	err     error
	calls   int
}

func (s *httpCheckerStub) Can(
	ctx context.Context,
	userID string,
	action string,
) (bool, error) {
	s.calls++

	return s.allowed, s.err
}

func TestRequirePermission(t *testing.T) {
	tests := []struct {
		name        string
		userID      string
		allowed     bool
		checkerErr  error
		resolverErr error

		wantStatus  int
		wantHandler bool
		wantCalls   int
	}{
		{
			name:        "authorized",
			userID:      "42",
			allowed:     true,
			wantStatus:  http.StatusCreated,
			wantHandler: true,
			wantCalls:   1,
		},
		{
			name:       "guest",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "forbidden",
			userID:     "42",
			wantStatus: http.StatusForbidden,
			wantCalls:  1,
		},
		{
			name:   "database failure",
			userID: "42",
			checkerErr: errors.New(
				"private database error",
			),
			wantStatus: http.StatusInternalServerError,
			wantCalls:  1,
		},
		{
			name:    "allow with error",
			userID:  "42",
			allowed: true,
			checkerErr: errors.New(
				"private database error",
			),
			wantStatus: http.StatusInternalServerError,
			wantCalls:  1,
		},
		{
			name:   "identity resolver failure",
			userID: "42",
			resolverErr: errors.New(
				"private resolver error",
			),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checker := &httpCheckerStub{
				allowed: tt.allowed,
				err:     tt.checkerErr,
			}

			guard := New(
				checker,
				func(
					*http.Request,
				) (string, error) {
					return tt.userID,
						tt.resolverErr
				},
			)

			executed := false

			protected := http.HandlerFunc(
				func(
					w http.ResponseWriter,
					r *http.Request,
				) {
					executed = true

					w.WriteHeader(
						http.StatusCreated,
					)

					_, _ = w.Write(
						[]byte("invoice created"),
					)
				},
			)

			handler := guard.Require(
				"invoices.create",
			)(protected)

			request := httptest.NewRequest(
				http.MethodPost,
				"/invoices",
				nil,
			)

			response := httptest.NewRecorder()

			handler.ServeHTTP(
				response,
				request,
			)

			if response.Code != tt.wantStatus {
				t.Fatalf(
					"expected status %d, got %d",
					tt.wantStatus,
					response.Code,
				)
			}

			if executed != tt.wantHandler {
				t.Fatalf(
					"unexpected handler execution: %t",
					executed,
				)
			}

			if checker.calls != tt.wantCalls {
				t.Fatalf(
					"expected %d calls, got %d",
					tt.wantCalls,
					checker.calls,
				)
			}

			body := response.Body.String()

			if !tt.wantHandler {
				if strings.Contains(
					body,
					"invoice created",
				) {
					t.Fatal(
						"protected response was exposed",
					)
				}

				if response.Header().Get(
					"Cache-Control",
				) != "no-store" {
					t.Fatal(
						"failure response must not be cached",
					)
				}
			}

			if strings.Contains(body, "private") {
				t.Fatal(
					"operational error was exposed",
				)
			}
		})
	}
}

func TestRequireEmptyPermissionList(t *testing.T) {
	checker := &httpCheckerStub{
		allowed: true,
	}

	guard := New(
		checker,
		func(
			*http.Request,
		) (string, error) {
			return "42", nil
		},
	)

	handler := guard.RequireAll()(
		http.HandlerFunc(
			func(
				http.ResponseWriter,
				*http.Request,
			) {
				t.Fatal(
					"invalid middleware executed handler",
				)
			},
		),
	)

	response := httptest.NewRecorder()

	handler.ServeHTTP(
		response,
		httptest.NewRequest(
			http.MethodGet,
			"/protected",
			nil,
		),
	)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf(
			"unexpected status: %d",
			response.Code,
		)
	}

	if checker.calls != 0 {
		t.Fatal(
			"invalid configuration reached checker",
		)
	}
}

func TestRequireCanceledRequest(t *testing.T) {
	checker := &httpCheckerStub{
		allowed: true,
	}

	guard := New(
		checker,
		func(
			*http.Request,
		) (string, error) {
			return "42", nil
		},
	)

	handler := guard.Require("invoices.read")(
		http.HandlerFunc(
			func(
				http.ResponseWriter,
				*http.Request,
			) {
				t.Fatal(
					"canceled request executed handler",
				)
			},
		),
	)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	request := httptest.NewRequest(
		http.MethodGet,
		"/invoices",
		nil,
	).WithContext(ctx)

	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf(
			"unexpected status: %d",
			response.Code,
		)
	}

	if checker.calls != 0 {
		t.Fatal(
			"canceled request reached checker",
		)
	}
}

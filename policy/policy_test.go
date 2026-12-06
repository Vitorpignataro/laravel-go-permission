package policy

import (
	"context"
	"errors"
	"testing"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
)

func validRequest() authz.Request {
	return authz.Request{
		SubjectID: "42",
		Action:    "invoices.update",
		Resource: &authz.Resource{
			Type: "invoice",
			ID:   "101",
		},
	}
}

func TestEvaluate(t *testing.T) {
	databaseError := errors.New(
		"database unavailable",
	)

	conditionError := errors.New(
		"resource lookup failed",
	)

	tests := []struct {
		name string

		permissionAllowed bool
		permissionErr     error

		conditionAllowed bool
		conditionErr     error

		wantAllowed        bool
		wantErr            error
		wantConditionCalls int
	}{
		{
			name:               "permission and condition allowed",
			permissionAllowed:  true,
			conditionAllowed:   true,
			wantAllowed:        true,
			wantConditionCalls: 1,
		},
		{
			name:               "condition denied",
			permissionAllowed:  true,
			conditionAllowed:   false,
			wantConditionCalls: 1,
		},
		{
			name:             "permission denied",
			conditionAllowed: true,
		},
		{
			name: "both denied",
		},
		{
			name:          "permission lookup failed",
			permissionErr: databaseError,
			wantErr:       databaseError,
		},
		{
			name:              "permission allowed with error",
			permissionAllowed: true,
			permissionErr:     databaseError,
			wantErr:           databaseError,
		},
		{
			name:               "condition failed",
			permissionAllowed:  true,
			conditionErr:       conditionError,
			wantErr:            conditionError,
			wantConditionCalls: 1,
		},
		{
			name:               "condition allowed with error",
			permissionAllowed:  true,
			conditionAllowed:   true,
			conditionErr:       conditionError,
			wantErr:            conditionError,
			wantConditionCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			permissionCalls := 0
			conditionCalls := 0

			check := func(
				ctx context.Context,
				subjectID string,
				action string,
			) (bool, error) {
				permissionCalls++

				if subjectID != "42" ||
					action != "invoices.update" {
					t.Fatal("unexpected permission lookup")
				}

				return tt.permissionAllowed,
					tt.permissionErr
			}

			condition := func(
				ctx context.Context,
				request authz.Request,
			) (bool, error) {
				conditionCalls++

				if request.Resource.Type != "invoice" ||
					request.Resource.ID != "101" ||
					request.SubjectID != "42" ||
					request.Action != "invoices.update" {
					t.Fatal("unexpected policy request")
				}

				return tt.conditionAllowed,
					tt.conditionErr
			}

			decision, err := Evaluate(
				context.Background(),
				check,
				validRequest(),
				condition,
			)

			if decision.Allowed != tt.wantAllowed {
				t.Fatalf(
					"expected allowed=%t, got %t",
					tt.wantAllowed,
					decision.Allowed,
				)
			}

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf(
					"expected error %v, got %v",
					tt.wantErr,
					err,
				)
			}

			if permissionCalls != 1 {
				t.Fatalf(
					"expected one permission check, got %d",
					permissionCalls,
				)
			}

			if conditionCalls != tt.wantConditionCalls {
				t.Fatalf(
					"expected %d condition calls, got %d",
					tt.wantConditionCalls,
					conditionCalls,
				)
			}
		})
	}
}

func TestEvaluateInvalidRequests(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*authz.Request)
	}{
		{
			name: "empty subject",
			modify: func(r *authz.Request) {
				r.SubjectID = ""
			},
		},
		{
			name: "empty action",
			modify: func(r *authz.Request) {
				r.Action = ""
			},
		},
		{
			name: "missing resource",
			modify: func(r *authz.Request) {
				r.Resource = nil
			},
		},
		{
			name: "empty resource type",
			modify: func(r *authz.Request) {
				r.Resource.Type = ""
			},
		},
		{
			name: "empty resource ID",
			modify: func(r *authz.Request) {
				r.Resource.ID = ""
			},
		},
	}

	check := func(
		context.Context,
		string,
		string,
	) (bool, error) {
		t.Fatal("invalid request reached permission checker")

		return false, nil
	}

	condition := func(
		context.Context,
		authz.Request,
	) (bool, error) {
		t.Fatal("invalid request reached condition")

		return false, nil
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := validRequest()

			tt.modify(&request)

			decision, err := Evaluate(
				context.Background(),
				check,
				request,
				condition,
			)

			if decision.Allowed ||
				!errors.Is(err, authz.ErrInvalidInput) {
				t.Fatalf(
					"unexpected result: %+v %v",
					decision,
					err,
				)
			}
		})
	}
}

func TestEvaluateMissingDependencies(t *testing.T) {
	ctx := context.Background()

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
		authz.Request,
	) (bool, error) {
		t.Fatal("invalid configuration reached condition")

		return false, nil
	}

	tests := []struct {
		name      string
		check     PermissionCheck
		condition Condition
	}{
		{
			name:      "missing checker",
			condition: condition,
		},
		{
			name:  "missing condition",
			check: check,
		},
		{
			name: "missing both",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decision, err := Evaluate(
				ctx,
				tt.check,
				validRequest(),
				tt.condition,
			)

			if decision.Allowed ||
				!errors.Is(err, authz.ErrInvalidInput) {
				t.Fatalf(
					"unexpected result: %+v %v",
					decision,
					err,
				)
			}
		})
	}
}

func TestEvaluateCancellation(t *testing.T) {
	t.Run("before evaluation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(
			context.Background(),
		)

		cancel()

		decision, err := Evaluate(
			ctx,
			nil,
			validRequest(),
			nil,
		)

		if decision.Allowed ||
			!errors.Is(err, context.Canceled) {
			t.Fatalf(
				"unexpected result: %+v %v",
				decision,
				err,
			)
		}
	})

	t.Run("during permission check", func(t *testing.T) {
		ctx, cancel := context.WithCancel(
			context.Background(),
		)

		defer cancel()

		check := func(
			context.Context,
			string,
			string,
		) (bool, error) {
			cancel()

			return true, nil
		}

		condition := func(
			context.Context,
			authz.Request,
		) (bool, error) {
			t.Fatal("canceled request reached condition")

			return false, nil
		}

		decision, err := Evaluate(
			ctx,
			check,
			validRequest(),
			condition,
		)

		if decision.Allowed ||
			!errors.Is(err, context.Canceled) {
			t.Fatalf(
				"unexpected result: %+v %v",
				decision,
				err,
			)
		}
	})

	t.Run("during condition", func(t *testing.T) {
		ctx, cancel := context.WithCancel(
			context.Background(),
		)

		defer cancel()

		check := func(
			context.Context,
			string,
			string,
		) (bool, error) {
			return true, nil
		}

		condition := func(
			context.Context,
			authz.Request,
		) (bool, error) {
			cancel()

			return true, nil
		}

		decision, err := Evaluate(
			ctx,
			check,
			validRequest(),
			condition,
		)

		if decision.Allowed ||
			!errors.Is(err, context.Canceled) {
			t.Fatalf(
				"unexpected result: %+v %v",
				decision,
				err,
			)
		}
	})
}

func TestEvaluateResourceCopy(t *testing.T) {
	request := validRequest()

	check := func(
		context.Context,
		string,
		string,
	) (bool, error) {
		return true, nil
	}

	condition := func(
		ctx context.Context,
		r authz.Request,
	) (bool, error) {
		r.Resource.ID = "changed"

		return true, nil
	}

	_, err := Evaluate(
		context.Background(),
		check,
		request,
		condition,
	)

	if err != nil {
		t.Fatal(err)
	}

	if request.Resource.ID != "101" {
		t.Fatal("original resource was modified")
	}
}

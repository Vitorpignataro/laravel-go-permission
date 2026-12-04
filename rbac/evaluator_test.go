package rbac

import (
	"context"
	"errors"
	"testing"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
)

type checkerFunc func(
	context.Context,
	string,
	string,
) (bool, error)

func (f checkerFunc) HasEffectivePermission(
	ctx context.Context,
	userID string,
	name string,
) (bool, error) {
	return f(ctx, userID, name)
}

func TestEvaluator(t *testing.T) {
	unavailable := errors.New("database unavailable")

	tests := []struct {
		name    string
		allowed bool
		err     error
		want    bool
	}{
		{
			"granted",
			true,
			nil,
			true,
		},
		{
			"denied",
			false,
			nil,
			false,
		},
		{
			"database failure",
			false,
			unavailable,
			false,
		},
		{
			"allow with error must deny",
			true,
			unavailable,
			false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0

			checker := checkerFunc(
				func(
					ctx context.Context,
					userID string,
					name string,
				) (bool, error) {
					calls++

					if userID != "42" ||
						name != "invoices.read" {
						t.Fatalf(
							"unexpected lookup: %q %q",
							userID,
							name,
						)
					}

					return tt.allowed, tt.err
				},
			)

			e, err := NewEvaluator(checker)

			if err != nil {
				t.Fatal(err)
			}

			got, err := e.Evaluate(
				context.Background(),
				authz.Request{
					SubjectID: "42",
					Action:    "invoices.read",
				},
			)

			if got.Allowed != tt.want ||
				!errors.Is(err, tt.err) ||
				calls != 1 {
				t.Fatalf(
					"decision=%+v error=%v calls=%d",
					got,
					err,
					calls,
				)
			}
		})
	}
}

func TestEvaluatorInvalidRequests(t *testing.T) {
	e, err := NewEvaluator(
		checkerFunc(
			func(
				context.Context,
				string,
				string,
			) (bool, error) {
				t.Fatal(
					"invalid request must not reach storage",
				)

				return false, nil
			},
		),
	)

	if err != nil {
		t.Fatal(err)
	}

	requests := []authz.Request{
		{
			SubjectID: "",
			Action:    "read",
		},
		{
			SubjectID: "42",
			Action:    " ",
		},
		{
			SubjectID: "42",
			Action:    "read",
			Resource: &authz.Resource{
				Type: "invoice",
				ID:   "123",
			},
		},
	}

	for _, request := range requests {
		got, err := e.Evaluate(
			context.Background(),
			request,
		)

		if got.Allowed ||
			!errors.Is(err, authz.ErrInvalidInput) {
			t.Fatalf(
				"expected invalid request denial: %+v %v",
				got,
				err,
			)
		}
	}

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	got, err := e.Evaluate(
		ctx,
		authz.Request{
			SubjectID: "42",
			Action:    "read",
		},
	)

	if got.Allowed ||
		!errors.Is(err, context.Canceled) {
		t.Fatalf(
			"expected cancellation denial: %+v %v",
			got,
			err,
		)
	}
}

func TestEvaluatorCancellationDuringLookup(
	t *testing.T,
) {
	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	defer cancel()

	e, err := NewEvaluator(
		checkerFunc(
			func(
				context.Context,
				string,
				string,
			) (bool, error) {
				cancel()

				return true, nil
			},
		),
	)

	if err != nil {
		t.Fatal(err)
	}

	got, err := e.Evaluate(
		ctx,
		authz.Request{
			SubjectID: "42",
			Action:    "read",
		},
	)

	if got.Allowed ||
		!errors.Is(err, context.Canceled) {
		t.Fatalf(
			"expected cancellation denial: %+v %v",
			got,
			err,
		)
	}
}

func TestEvaluatorUnconfigured(t *testing.T) {
	e, err := NewEvaluator(nil)

	if e != nil ||
		!errors.Is(err, authz.ErrInvalidInput) {
		t.Fatalf(
			"expected constructor error: %v %v",
			e,
			err,
		)
	}

	var zero Evaluator

	got, err := zero.Evaluate(
		context.Background(),
		authz.Request{
			SubjectID: "42",
			Action:    "read",
		},
	)

	if got.Allowed ||
		!errors.Is(err, authz.ErrInvalidInput) {
		t.Fatalf(
			"expected unconfigured denial: %+v %v",
			got,
			err,
		)
	}
}

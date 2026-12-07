package policy

import (
	"context"
	"errors"
	"testing"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
	"github.com/Vitorpignataro/laravel-go-permission/models"
)

func FuzzPolicyEvaluate(f *testing.F) {
	f.Add(
		"42",
		"invoices.update",
		"invoice",
		"101",
		true,
		true,
		false,
		false,
	)

	f.Add(
		"42",
		"invoices.update",
		"invoice",
		"101",
		false,
		true,
		false,
		false,
	)

	f.Add(
		"42",
		"invoices.update",
		"invoice",
		"101",
		true,
		false,
		false,
		false,
	)

	f.Add(
		"42",
		"invoices.update",
		"invoice",
		"101",
		true,
		true,
		true,
		false,
	)

	f.Add(
		"42",
		"invoices.update",
		"invoice",
		"101",
		true,
		true,
		false,
		true,
	)

	f.Add(
		"",
		"",
		"",
		"",
		true,
		true,
		false,
		false,
	)

	f.Fuzz(func(
		t *testing.T,
		subject string,
		action string,
		resourceType string,
		resourceID string,
		permissionAllowed bool,
		conditionAllowed bool,
		permissionFailed bool,
		conditionFailed bool,
	) {
		simulatedError := errors.New(
			"simulated evaluation failure",
		)

		permissionCalls := 0
		conditionCalls := 0

		check := func(
			ctx context.Context,
			userID string,
			action string,
		) (bool, error) {
			permissionCalls++

			if permissionFailed {
				return permissionAllowed,
					simulatedError
			}

			return permissionAllowed, nil
		}

		condition := func(
			ctx context.Context,
			request authz.Request,
		) (bool, error) {
			conditionCalls++

			if conditionFailed {
				return conditionAllowed,
					simulatedError
			}

			return conditionAllowed, nil
		}

		request := authz.Request{
			SubjectID: subject,
			Action:    action,
			Resource: &authz.Resource{
				Type: resourceType,
				ID:   resourceID,
			},
		}

		decision, err := Evaluate(
			context.Background(),
			check,
			request,
			condition,
		)

		valid := authz.ValidateSubjectID(subject) == nil &&
			models.ValidateName(action) == nil &&
			models.ValidateName(resourceType) == nil &&
			authz.ValidateSubjectID(resourceID) == nil

		expectedAllow := valid &&
			permissionAllowed &&
			conditionAllowed &&
			!permissionFailed &&
			!conditionFailed

		if decision.Allowed != expectedAllow {
			t.Fatalf(
				"authorization invariant violated: expected %t, got %t",
				expectedAllow,
				decision.Allowed,
			)
		}

		// Invalid requests must never reach storage
		// or application-defined conditions.

		if !valid {
			if permissionCalls != 0 ||
				conditionCalls != 0 {
				t.Fatal(
					"invalid request reached evaluation",
				)
			}

			if !errors.Is(err, authz.ErrInvalidInput) {
				t.Fatalf(
					"expected invalid input error: %v",
					err,
				)
			}

			return
		}

		if permissionCalls != 1 {
			t.Fatalf(
				"expected one permission check, got %d",
				permissionCalls,
			)
		}

		// Permission errors must fail closed.

		if permissionFailed {
			if !errors.Is(err, simulatedError) {
				t.Fatalf(
					"permission error was lost: %v",
					err,
				)
			}

			if conditionCalls != 0 {
				t.Fatal(
					"condition evaluated after permission failure",
				)
			}

			return
		}

		// Denial must short-circuit the condition.

		if !permissionAllowed {
			if conditionCalls != 0 {
				t.Fatal(
					"condition evaluated after RBAC denial",
				)
			}

			if err != nil {
				t.Fatalf(
					"unexpected error after RBAC denial: %v",
					err,
				)
			}

			return
		}

		if conditionCalls != 1 {
			t.Fatalf(
				"expected one condition evaluation, got %d",
				conditionCalls,
			)
		}

		if conditionFailed {
			if !errors.Is(err, simulatedError) {
				t.Fatalf(
					"condition error was lost: %v",
					err,
				)
			}
		} else if err != nil {
			t.Fatalf(
				"unexpected evaluation error: %v",
				err,
			)
		}

		if err != nil && decision.Allowed {
			t.Fatal(
				"fail-closed guarantee violated",
			)
		}
	})
}

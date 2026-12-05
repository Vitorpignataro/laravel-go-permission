package middleware

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"slices"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
	"github.com/Vitorpignataro/laravel-go-permission/models"
)

type Checker interface {
	Can(
		ctx context.Context,
		userID string,
		action string,
	) (bool, error)

	CanAny(
		ctx context.Context,
		userID string,
		actions ...string,
	) (bool, error)

	CanAll(
		ctx context.Context,
		userID string,
		action ...string,
	) (bool, error)

	HasRole(
		ctx context.Context,
		userID string,
		roleName string,
	) (bool, error)

	HasAnyRole(
		ctx context.Context,
		userID string,
		roleNames ...string,
	) (bool, error)

	HasAllRoles(
		ctx context.Context,
		userID string,
		roleNames ...string,
	) (bool, error)
}

// Provider resolves a checker for the current request.
type Provider func(
	ctx context.Context,
) (Checker, error)

// Fixed creates a provider that always returns
// the same authorization checker.
func Fixed(checker Checker) Provider {
	return func(context.Context) (Checker, error) {
		return checker, nil
	}
}

type ruleKind uint8

const (
	singlePermission ruleKind = iota + 1
	anyPermission
	allPermissions
	singleRole
	anyRole
	allRoles
)

type Rule struct {
	kind  ruleKind
	names []string
	err   error
}

func newRule(
	kind ruleKind,
	names []string,
) Rule {
	rule := Rule{
		kind:  kind,
		names: slices.Clone(names),
	}

	if len(names) == 0 {
		rule.err = fmt.Errorf(
			"%w: at least one authorization name is required",
			authz.ErrInvalidInput,
		)
		return rule
	}

	if (kind == singlePermission || kind == singleRole) &&
		len(names) != 1 {
		rule.err = fmt.Errorf(
			"%w: exactly one name is required",
			authz.ErrInvalidInput,
		)
		return rule
	}

	for _, name := range names {
		if err := models.ValidateName(name); err != nil {
			rule.err = err
			return rule
		}
	}

	return rule
}

// Permission requires one permission.
func Permission(name string) Rule {
	return newRule(
		singlePermission,
		[]string{name},
	)
}

// AnyPermission requires at least one permission.
func AnyPermission(names ...string) Rule {
	return newRule(anyPermission, names)
}

// AllPermissions requires every permission.
func AllPermissions(names ...string) Rule {
	return newRule(allPermissions, names)
}

// Role requires one role.
func Role(name string) Rule {
	return newRule(
		singleRole,
		[]string{name},
	)
}

// AnyRole requires at least one role.
func AnyRole(names ...string) Rule {
	return newRule(anyRole, names)
}

// AllRoles requires every role.
func AllRoles(names ...string) Rule {
	return newRule(allRoles, names)
}

// Validate reports an invalid middleware configuration.
func (rule Rule) Validate() error {
	if rule.err != nil {
		return rule.err
	}

	if rule.kind < singlePermission ||
		rule.kind > allRoles ||
		len(rule.names) == 0 {
		return fmt.Errorf(
			"%w: unconfigured authorization rule",
			authz.ErrInvalidInput,
		)
	}

	return nil
}

// isNilChecker also detects typed nil values
// stored inside a non-nil interface.
func isNilChecker(checker Checker) bool {
	if checker == nil {
		return true
	}

	value := reflect.ValueOf(checker)

	switch value.Kind() {
	case reflect.Pointer,
		reflect.Interface,
		reflect.Func,
		reflect.Map,
		reflect.Slice,
		reflect.Chan:
		return value.IsNil()
	default:
		return false
	}
}

// Check evaluates an authorization rule.
// StatusOK means that the request may continue.
// Every other status prevents handler execution.
func (rule Rule) Check(
	ctx context.Context,
	provider Provider,
	userID string,
) (int, error) {
	if err := rule.Validate(); err != nil {
		return http.StatusInternalServerError, err
	}

	if err := ctx.Err(); err != nil {
		return http.StatusInternalServerError, err
	}

	if userID == "" {
		return http.StatusUnauthorized, nil
	}

	if err := authz.ValidateSubjectID(userID); err != nil {
		return http.StatusInternalServerError, err
	}

	if provider == nil {
		return http.StatusInternalServerError, fmt.Errorf(
			"%w: authorization provider is required",
			authz.ErrInvalidInput,
		)
	}

	checker, err := provider(ctx)

	if err != nil {
		return http.StatusInternalServerError, err
	}

	if isNilChecker(checker) {
		return http.StatusInternalServerError, fmt.Errorf(
			"%w: authorization checker is required",
			authz.ErrInvalidInput,
		)
	}

	if err := ctx.Err(); err != nil {
		return http.StatusInternalServerError, err
	}

	var allowed bool

	switch rule.kind {
	case singlePermission:
		allowed, err = checker.Can(
			ctx,
			userID,
			rule.names[0],
		)
	case anyPermission:
		allowed, err = checker.CanAny(
			ctx,
			userID,
			slices.Clone(rule.names)...,
		)

	case allPermissions:
		allowed, err = checker.CanAll(
			ctx,
			userID,
			slices.Clone(rule.names)...,
		)

	case singleRole:
		allowed, err = checker.HasRole(
			ctx,
			userID,
			rule.names[0],
		)

	case anyRole:
		allowed, err = checker.HasAnyRole(
			ctx,
			userID,
			slices.Clone(rule.names)...,
		)

	case allRoles:
		allowed, err = checker.HasAllRoles(
			ctx,
			userID,
			slices.Clone(rule.names)...,
		)

	default:
		return http.StatusInternalServerError, fmt.Errorf(
			"%w: unsupported authorization rule",
			authz.ErrInvalidInput,
		)
	}

	if err != nil {
		return http.StatusInternalServerError, err
	}

	if err := ctx.Err(); err != nil {
		return http.StatusInternalServerError, err
	}

	if !allowed {
		return http.StatusForbidden, nil
	}

	return http.StatusOK, nil

}

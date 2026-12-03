package models

import (
	"errors"
	"strings"
	"testing"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
)

func TestValidateName(t *testing.T) {
	tests := []struct {
		name  string
		value string
		valid bool
	}{
		{"role", "admin", true},
		{"permission", "invoices.create", true},
		{"colon", "billing:read", true},
		{"unicode", "administrador_gerência", true},
		{"wildcard literal", "documents.*", true},
		{"empty", "", false},
		{"whitespace", "   ", false},
		{"leading space", " admin", false},
		{"trailing space", "admin ", false},
		{"control character", "admin\nroot", false},
		{"invalid utf8", "\xff", false},
		{"maximum length", strings.Repeat("a", 191), true},
		{"too long", strings.Repeat("a", 192), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateName(tt.value)

			if tt.valid {
				if err != nil {
					t.Fatalf(
						"unexpected error: %v",
						err,
					)
				}

				return
			}

			if !errors.Is(err, authz.ErrInvalidInput) {
				t.Fatalf(
					"expected ErrInvalidInput, got %v",
					err,
				)
			}
		})
	}
}

func TestRoleInputValidation(t *testing.T) {
	input := RoleInput{
		Name: "manager",
	}

	if err := input.Validate(); err != nil {
		t.Fatal(err)
	}

	input.Name = ""

	if !errors.Is(input.Validate(), authz.ErrInvalidInput) {
		t.Fatal("expected invalid role name error")
	}
}

func TestPermissionInputValidation(t *testing.T) {
	input := PermissionInput{
		Name: "invoices.read",
	}

	if err := input.Validate(); err != nil {
		t.Fatal(err)
	}

	input.Name = ""

	if !errors.Is(input.Validate(), authz.ErrInvalidInput) {
		t.Fatal("expected invalid permission name error")
	}
}

func TestPageValidation(t *testing.T) {
	tests := []struct {
		page  Page
		valid bool
	}{
		{DefaultPage(), true},
		{Page{Limit: 1, Offset: 0}, true},
		{Page{Limit: 1000, Offset: 100}, true},
		{Page{Limit: 0, Offset: 0}, false},
		{Page{Limit: -1, Offset: 0}, false},
		{Page{Limit: 1001, Offset: 0}, false},
		{Page{Limit: 10, Offset: -1}, false},
	}

	for _, tt := range tests {
		err := tt.page.Validate()

		if tt.valid && err != nil {
			t.Fatalf(
				"unexpected error for %+v: %v",
				tt.page,
				err,
			)
		}

		if !tt.valid && !errors.Is(
			err,
			authz.ErrInvalidInput,
		) {
			t.Fatalf(
				"expected invalid input for %+v",
				tt.page,
			)
		}
	}
}

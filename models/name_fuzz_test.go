package models

import (
	"errors"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
)

func FuzzValidateName(f *testing.F) {
	seeds := []string{
		"",
		"admin",
		"invoices.read",
		"invoices.update",
		"users.manage",
		"invoices.*",
		"*",
		" admin",
		"admin ",
		"admin\n",
		"\x00",
		"\xff",
		"管理者",
		"relatórios.exportar",
		strings.Repeat("a", 191),
		strings.Repeat("a", 192),
		strings.Repeat("é", 191),
		strings.Repeat("é", 192),
	}

	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, name string) {
		err := ValidateName(name)

		valid := utf8.ValidString(name) &&
			name != "" &&
			strings.TrimSpace(name) == name &&
			utf8.RuneCountInString(name) <= MaxNameLength

		for _, char := range name {
			if unicode.IsControl(char) {
				valid = false
				break
			}
		}

		if valid && err != nil {
			t.Fatalf(
				"valid name rejected: %q: %v",
				name,
				err,
			)
		}

		if !valid &&
			!errors.Is(err, authz.ErrInvalidInput) {
			t.Fatalf(
				"invalid name accepted: %q: %v",
				name,
				err,
			)
		}

		roleErr := RoleInput{
			Name: name,
		}.Validate()

		permissionErr := PermissionInput{
			Name: name,
		}.Validate()

		if (roleErr == nil) != (err == nil) {
			t.Fatal(
				"role validation differs from name validation",
			)
		}

		if (permissionErr == nil) != (err == nil) {
			t.Fatal(
				"permission validation differs from name validation",
			)
		}
	})
}

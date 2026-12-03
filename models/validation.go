package models

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
)

const MaxNameLength = 191

// ValidateName validates a role or permission name.
func ValidateName(name string) error {
	if !utf8.ValidString(name) {
		return fmt.Errorf(
			"%w: name must be valid UTF-8",
			authz.ErrInvalidInput,
		)
	}

	if name == "" || strings.TrimSpace(name) != name {
		return fmt.Errorf(
			"%w: invalid name",
			authz.ErrInvalidInput,
		)
	}

	if utf8.RuneCountInString(name) > MaxNameLength {
		return fmt.Errorf(
			"%w: name exceeds maximum length",
			authz.ErrInvalidInput,
		)
	}

	for _, char := range name {
		if unicode.IsControl(char) {
			return fmt.Errorf(
				"%w: name contains control characters",
				authz.ErrInvalidInput,
			)
		}
	}

	return nil
}

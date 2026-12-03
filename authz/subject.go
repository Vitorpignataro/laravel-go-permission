package authz

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MaxSubjectIDLenght = 191

// ValidateSubjectID validates an opaque subject identifier.
func ValidateSubjectID(id string) error {
	if !utf8.ValidString(id) {
		return fmt.Errorf(
			"%w: subject ID must be valid UTF-8",
			ErrInvalidInput,
		)
	}

	if id == "" || strings.TrimSpace(id) != id {
		return fmt.Errorf(
			"%w: invalid subject ID",
			ErrInvalidInput,
		)
	}

	if utf8.RuneCountInString(id) > MaxSubjectIDLenght {
		return fmt.Errorf(
			"%w: subject ID exceeds maximum length",
			ErrInvalidInput,
		)
	}

	for _, char := range id {
		if unicode.IsControl(char) {
			return fmt.Errorf(
				"%w: subject ID contains control characters",
				ErrInvalidInput,
			)
		}
	}

	return nil
}

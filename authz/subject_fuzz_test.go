package authz

import (
	"errors"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func FuzzValidateSubjectID(f *testing.F) {
	seeds := []string{
		"",
		"42",
		"00042",
		"user-123",
		"550e8400-e29b-41d4-a716-446655440000",
		" usuário ",
		"日本語",
		"\x00",
		"user\n42",
		"user\t42",
		"\xff",
		strings.Repeat("a", 191),
		strings.Repeat("a", 192),
		strings.Repeat("é", 191),
		strings.Repeat("é", 192),
	}

	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, id string) {
		err := ValidateSubjectID(id)

		valid := utf8.ValidString(id) &&
			id != "" &&
			strings.TrimSpace(id) == id &&
			utf8.RuneCountInString(id) <= MaxSubjectIDLenght

		for _, char := range id {
			if unicode.IsControl(char) {
				valid = false
				break
			}
		}

		if valid && err != nil {
			t.Fatalf(
				"valid subject rejected: %q: %v",
				id,
				err,
			)
		}

		if !valid &&
			!errors.Is(err, ErrInvalidInput) {
			t.Fatalf(
				"invalid subject was not rejected correctly: %q: %v",
				id,
				err,
			)
		}
	})
}

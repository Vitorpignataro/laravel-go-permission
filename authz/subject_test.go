package authz

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateSubjectID(t *testing.T) {
	tests := []struct {
		name  string
		value string
		valid bool
	}{
		{"numeric", "42", true},
		{"uuid", "550e8400-e29b-41d4-a716-446655440000", true},
		{"service", "service:billing", true},
		{"empty", "", false},
		{"whitespace", "   ", false},
		{"leading space", " 42", false},
		{"trailing space", "42 ", false},
		{"control character", "42\x00", false},
		{"invalid utf8", "\xff", false},
		{"maximum length", strings.Repeat("a", 191), true},
		{"too long", strings.Repeat("a", 192), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSubjectID(tt.value)

			if tt.valid {
				if err != nil {
					t.Fatalf(
						"unexpected error: %v",
						err,
					)
				}

				return
			}

			if !errors.Is(err, ErrInvalidInput) {
				t.Fatalf(
					"expected ErrInvalidInput, got %v",
					err,
				)
			}
		})
	}
}

func TestDecisionDefaultsToDeny(t *testing.T) {
	var decision Decision

	if decision.Allowed {
		t.Fatal("zero-value decision must deny access")
	}
}

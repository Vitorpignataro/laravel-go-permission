package postgres

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/Vitorpignataro/laravel-go-permission/contracts"
	"github.com/jackc/pgx/v5/pgconn"
)

type failingScanner struct {
	err error
}

func (s failingScanner) Scan(dest ...any) error {
	return s.err
}

func TestScanRoleError(t *testing.T) {
	_, err := scanRole(failingScanner{
		err: sql.ErrNoRows,
	})

	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf(
			"expected sql.ErrNoRows, got %v",
			err,
		)
	}
}
func TestMapRoleError(t *testing.T) {
	operationalErr := errors.New("database unavailable")

	tests := []struct {
		name     string
		input    error
		expected error
	}{
		{
			name:     "nil error",
			input:    nil,
			expected: nil,
		},
		{
			name:     "role not found",
			input:    sql.ErrNoRows,
			expected: contracts.ErrRoleNotFound,
		},
		{
			name: "unique violation",
			input: &pgconn.PgError{
				Code: "23505",
			},
			expected: contracts.ErrConflict,
		},
		{
			name:     "operational error",
			input:    operationalErr,
			expected: operationalErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mapRoleError("test", tt.input)

			if !errors.Is(got, tt.expected) {
				t.Fatalf(
					"expected %v, got %v",
					tt.expected,
					got,
				)
			}
		})
	}
}

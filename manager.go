package permission

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
	"github.com/Vitorpignataro/laravel-go-permission/contracts"
	"github.com/Vitorpignataro/laravel-go-permission/internal/repository/postgres"
	"github.com/Vitorpignataro/laravel-go-permission/rbac"
)

// managerRepository aggregates the persistence contracts
// required by the public manager.
type managerRepository interface {
	contracts.RoleRepository
	contracts.PermissionRepository
	contracts.AssignmentRepository
	contracts.AuthorizationRepository

	AssignRoleByName(
		ctx context.Context,
		userID string,
		roleName string,
	) error
}

// Manager provides a public API for managing roles,
// permissions and authorization decisions.
type Manager struct {
	store     managerRepository
	evaluator authz.Evaluator
}

// NewManager creates a PostgreSQL-backed authorization
// manager using a caller-owned database connection pool.
func NewManager(db *sql.DB) (*Manager, error) {
	if db == nil {
		return nil, fmt.Errorf(
			"%w: database connection is required",
			authz.ErrInvalidInput,
		)
	}

	return newManager(postgres.New(db))
}

// NewManagerWithTx creates a manager bound to an
// existing caller-owned transaction.
func NewManagerWithTx(tx *sql.Tx) (*Manager, error) {
	if tx == nil {
		return nil, fmt.Errorf(
			"%w: database transaction is required",
			authz.ErrInvalidInput,
		)
	}

	return newManager(postgres.New(tx))
}

// newManager initializes the manager with a
// persistence implementation.
func newManager(
	store managerRepository,
) (*Manager, error) {
	if store == nil {
		return nil, fmt.Errorf(
			"%w: repository is required",
			authz.ErrInvalidInput,
		)
	}

	evaluator, err := rbac.NewEvaluator(store)
	if err != nil {
		return nil, err
	}

	return &Manager{
		store:     store,
		evaluator: evaluator,
	}, nil
}

// ready validates the manager configuration.
func (m *Manager) ready() error {
	if m == nil ||
		m.store == nil ||
		m.evaluator == nil {
		return fmt.Errorf(
			"%w: manager is not configured",
			authz.ErrInvalidInput,
		)
	}

	return nil
}

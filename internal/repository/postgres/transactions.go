package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/Vitorpignataro/laravel-go-permission/authz"
)

var savepointSequence atomic.Uint64

// withAssignmentTx executes an assignment operation
// inside a transaction or an existing transaction's savepoint.

func (r *Repository) withAssignmentTx(
	ctx context.Context,
	fn func(DBTX) error,
) error {
	switch db := r.db.(type) {
	case *sql.DB:
		if db == nil {
			return fmt.Errorf(
				"%w: nil database connection",
				authz.ErrInvalidInput,
			)
		}
		tx, err := db.BeginTx(
			ctx,
			&sql.TxOptions{
				Isolation: sql.LevelReadCommitted,
			},
		)

		if err != nil {
			return fmt.Errorf(
				"begin assignment transaction: %w",
				err,
			)
		}

		defer tx.Rollback()

		if err := fn(tx); err != nil {
			return err
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf(
				"commit assignment transaction: %w",
				err,
			)
		}

		return nil

	case *sql.Tx:
		if db == nil {
			return fmt.Errorf(
				"%w: nil transaction",
				authz.ErrInvalidInput,
			)
		}

		return withAssignmentSavepoint(
			ctx,
			db,
			fn,
		)

	default:
		return fmt.Errorf(
			"%w: assignment operations require *sql.DB or *sql.Tx",
			authz.ErrInvalidInput,
		)
	}
}

// withAssignmentSavepoint isolates an operation
// without committing the caller-owned transaction.
func withAssignmentSavepoint(
	ctx context.Context,
	tx *sql.Tx,
	fn func(DBTX) error,
) error {
	var isolation string

	err := tx.QueryRowContext(
		ctx,
		"SHOW transaction_isolation",
	).Scan(&isolation)

	if err != nil {
		return fmt.Errorf(
			"check transaction isolation: %w",
			err,
		)
	}

	if isolation != "read committed" {
		return fmt.Errorf(
			"%w: assignment operations require READ COMMITTED isolation",
			authz.ErrInvalidInput,
		)
	}

	name := fmt.Sprintf(
		"prbac_assignment_%d",
		savepointSequence.Add(1),
	)

	_, err = tx.ExecContext(
		ctx,
		"SAVEPOINT "+name,
	)

	if err != nil {
		return fmt.Errorf(
			"create assignment savepoint: %w",
			err,
		)
	}

	if err := fn(tx); err != nil {
		return rollbackAssignmentSavepoint(
			ctx,
			tx,
			name,
			err,
		)
	}

	_, err = tx.ExecContext(
		ctx,
		"RELEASE SAVEPOINT "+name,
	)

	if err != nil {
		return rollbackAssignmentSavepoint(
			ctx,
			tx,
			name,
			err,
		)
	}

	return nil
}

// rollbackAssignmentSavepoint restores the transaction
// to its state before the assignment operation.
func rollbackAssignmentSavepoint(
	ctx context.Context,
	tx *sql.Tx,
	name string,
	originalErr error,
) error {
	cleanupCtx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx),
		5*time.Second,
	)

	defer cancel()

	_, rollbackErr := tx.ExecContext(
		cleanupCtx,
		"ROLLBACK TO SAVEPOINT "+name,
	)

	if rollbackErr != nil {
		return errors.Join(
			originalErr,
			fmt.Errorf(
				"savepoint rollback failed; outer transaction must be rolled back: %w",
				rollbackErr,
			),
		)
	}

	_, releaseErr := tx.ExecContext(
		cleanupCtx,
		"RELEASE SAVEPOINT "+name,
	)

	if releaseErr != nil {
		return errors.Join(
			originalErr,
			fmt.Errorf(
				"release savepoint failed; outer transaction must be rolled back: %w",
				releaseErr,
			),
		)
	}

	return originalErr
}

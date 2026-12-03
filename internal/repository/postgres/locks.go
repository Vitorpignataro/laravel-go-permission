package postgres

import (
	"context"
	"fmt"
	"hash/fnv"
	"strconv"
)

// assignmentLockKey generates a deterministic
// PostgreSQL advisory lock key.
func assignmentLockKey(value string) int64 {
	hash := fnv.New64a()

	_, _ = hash.Write([]byte(value))

	return int64(hash.Sum64())
}

// userAssignmentLockKey identifies all assignment
// operations belonging to the same subject.
func userAssignmentLockKey(userID string) int64 {
	return assignmentLockKey(
		"prbac:subject:" + userID,
	)
}

// roleAssignmentLockKey identifies permission
// assignments belonging to a role.
func roleAssignmentLockKey(roleID int64) int64 {
	return assignmentLockKey(
		"prbac:role:" +
			strconv.FormatInt(roleID, 10),
	)
}

// acquireAssignmentLock acquires a transaction-scoped
// PostgreSQL advisory lock.
func acquireAssignmentLock(
	ctx context.Context,
	db DBTX,
	key int64,
) error {
	_, err := db.ExecContext(
		ctx,
		"SELECT pg_advisory_xact_lock($1)",
		key,
	)

	if err != nil {
		return fmt.Errorf(
			"acquire assignment lock: %w",
			err,
		)
	}

	return nil
}

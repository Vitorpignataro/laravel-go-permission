package integration_test

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"testing"
	"time"

	permission "github.com/Vitorpignataro/laravel-go-permission"
)

func assertSecurityCan(t *testing.T, ctx context.Context, manager *permission.Manager, subject, action string, want bool) {
	t.Helper()
	got, err := manager.Can(ctx, subject, action)
	if err != nil || got != want {
		t.Fatalf("Can(%q, %q) = %t, %v; want %t, nil", subject, action, got, err, want)
	}
}

func securityPermission(t *testing.T, ctx context.Context, manager *permission.Manager, name string) int64 {
	t.Helper()
	p, err := manager.CreatePermission(ctx, name)
	requireSuccess(t, err)
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := manager.DeletePermission(cleanup, p.ID); err != nil {
			t.Errorf("permission cleanup: %v", err)
		}
	})
	return p.ID
}

func TestSecurityExactNamesAndIdentity(t *testing.T) {
	db := openIntegrationDatabase(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	manager, err := permission.NewManager(db)
	requireSuccess(t, err)
	prefix := uniqueName(t)
	subject := prefix + ".user"
	wildcard := prefix + ".invoice.*"
	exact := prefix + ".invoice.read"
	literal := prefix + ".' OR '1'='1"
	wildcardID := securityPermission(t, ctx, manager, wildcard)
	securityPermission(t, ctx, manager, exact)
	literalID := securityPermission(t, ctx, manager, literal)
	requireSuccess(t, manager.GrantPermissionToUser(ctx, subject, wildcardID))
	requireSuccess(t, manager.GrantPermissionToUser(ctx, subject, literalID))
	assertSecurityCan(t, ctx, manager, subject, wildcard, true)
	assertSecurityCan(t, ctx, manager, subject, exact, false)
	assertSecurityCan(t, ctx, manager, subject, literal, true)
	assertSecurityCan(t, ctx, manager, subject+"' OR '1'='1", literal, false)
	assertSecurityCan(t, ctx, manager, subject+".other", wildcard, false)
}

func TestSecurityTransactionVisibility(t *testing.T) {
	db := openIntegrationDatabase(t)
	db.SetMaxOpenConns(8)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	manager, err := permission.NewManager(db)
	requireSuccess(t, err)
	prefix := uniqueName(t)
	subject, action := prefix+".user", prefix+".read"
	id := securityPermission(t, ctx, manager, action)

	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	requireSuccess(t, err)
	defer tx.Rollback()
	writer, err := permission.NewManagerWithTx(tx)
	requireSuccess(t, err)
	requireSuccess(t, writer.GrantPermissionToUser(ctx, subject, id))
	assertSecurityCan(t, ctx, writer, subject, action, true)
	assertSecurityCan(t, ctx, manager, subject, action, false)

	// The caller-owned transaction holds the subject lock until commit.
	// A conflicting writer must not report success while it is held.
	blocked, stop := context.WithTimeout(ctx, 300*time.Millisecond)
	err = manager.SyncUserPermissions(blocked, subject, []int64{})
	deadlineErr := blocked.Err()
	stop()
	if err == nil || deadlineErr != context.DeadlineExceeded {
		t.Fatalf("expected blocked writer to time out, got %v (context: %v)", err, deadlineErr)
	}
	requireSuccess(t, tx.Commit())
	assertSecurityCan(t, ctx, manager, subject, action, true)

	tx2, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	requireSuccess(t, err)
	defer tx2.Rollback()
	writer2, err := permission.NewManagerWithTx(tx2)
	requireSuccess(t, err)
	requireSuccess(t, writer2.RevokePermissionFromUser(ctx, subject, id))
	assertSecurityCan(t, ctx, writer2, subject, action, false)
	assertSecurityCan(t, ctx, manager, subject, action, true)
	requireSuccess(t, tx2.Rollback())
	assertSecurityCan(t, ctx, manager, subject, action, true)

	// The failed contender and rollback must not leave the lock stuck.
	requireSuccess(t, manager.RevokePermissionFromUser(ctx, subject, id))
	assertSecurityCan(t, ctx, manager, subject, action, false)
}

func TestSecurityConcurrentSyncVisibility(t *testing.T) {
	db := openIntegrationDatabase(t)
	db.SetMaxOpenConns(8)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	manager, err := permission.NewManager(db)
	requireSuccess(t, err)
	prefix := uniqueName(t)
	subject := prefix + ".user"
	nameA, nameB := prefix+".a", prefix+".b"
	a := securityPermission(t, ctx, manager, nameA)
	b := securityPermission(t, ctx, manager, nameB)
	requireSuccess(t, manager.SyncUserPermissions(ctx, subject, []int64{a}))

	start := make(chan struct{})
	results := make(chan error, 3)
	var wg sync.WaitGroup
	for _, id := range []int64{a, b} {
		wg.Add(1)
		go func(id int64) {
			defer wg.Done()
			<-start
			for i := 0; i < 40; i++ {
				if err := manager.SyncUserPermissions(ctx, subject, []int64{id}); err != nil {
					results <- fmt.Errorf("sync: %w", err)
					return
				}
			}
			results <- nil
		}(id)
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 100; i++ {
			names, err := manager.ListEffectivePermissionNames(ctx, subject)
			if err != nil {
				results <- err
				return
			}
			if len(names) != 1 || (names[0] != nameA && names[0] != nameB) {
				results <- fmt.Errorf("observed partial or mixed assignment: %v", names)
				return
			}
		}
		results <- nil
	}()
	close(start)
	wg.Wait()
	close(results)
	for err := range results {
		requireSuccess(t, err)
	}
	names, err := manager.ListEffectivePermissionNames(ctx, subject)
	requireSuccess(t, err)
	if len(names) != 1 || (names[0] != nameA && names[0] != nameB) {
		t.Fatalf("unexpected final permissions: %v", names)
	}
}

func TestSecurityConcurrentGrantRevoke(t *testing.T) {
	db := openIntegrationDatabase(t)
	db.SetMaxOpenConns(8)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	manager, err := permission.NewManager(db)
	requireSuccess(t, err)
	prefix := uniqueName(t)
	subject, control, action := prefix+".user", prefix+".control", prefix+".read"
	id := securityPermission(t, ctx, manager, action)
	requireSuccess(t, manager.GrantPermissionToUser(ctx, control, id))
	start := make(chan struct{})
	results := make(chan error, 2)
	for _, grant := range []bool{true, false} {
		go func(grant bool) {
			<-start
			for i := 0; i < 50; i++ {
				var err error
				if grant {
					err = manager.GrantPermissionToUser(ctx, subject, id)
				} else {
					err = manager.RevokePermissionFromUser(ctx, subject, id)
				}
				if err != nil {
					results <- err
					return
				}
			}
			results <- nil
		}(grant)
	}
	close(start)
	// Always join both writers before reporting a failure or cleaning fixtures.
	first, second := <-results, <-results
	requireSuccess(t, first)
	requireSuccess(t, second)
	names, err := manager.ListEffectivePermissionNames(ctx, subject)
	requireSuccess(t, err)
	if len(names) > 1 || (len(names) == 1 && names[0] != action) {
		t.Fatalf("unexpected assignments: %v", names)
	}
	// The last concurrent writer is unspecified. Explicitly revoke after both finish.
	requireSuccess(t, manager.RevokePermissionFromUser(ctx, subject, id))
	assertSecurityCan(t, ctx, manager, subject, action, false)
	assertSecurityCan(t, ctx, manager, control, action, true)
}

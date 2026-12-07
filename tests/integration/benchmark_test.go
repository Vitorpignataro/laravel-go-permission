package integration_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	permission "github.com/Vitorpignataro/laravel-go-permission"
)

func BenchmarkAuthorization(b *testing.B) {
	if os.Getenv("PRBAC_BENCHMARK") != "1" {
		b.Skip("set PRBAC_BENCHMARK=1 to enable database benchmarks")
	}
	if os.Getenv("PRBAC_E2E_DATABASE_URL") != testDatabaseURL {
		b.Fatal("benchmarks require the dedicated test database DSN")
	}
	db, err := sql.Open("pgx", testDatabaseURL)
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(16)
	db.SetMaxIdleConns(16)
	manager, err := permission.NewManager(db)
	if err != nil {
		b.Fatal(err)
	}

	for _, size := range []int{1000, 10000, 100000} {
		b.Run(fmt.Sprintf("users_%d", size), func(b *testing.B) {
			prefix := seedBenchmark(b, db, size)
			subjects := make([]string, size)
			for i := range subjects {
				subjects[i] = prefix + ".user." + strconv.Itoa(i+1)
			}
			cases := []struct {
				name, action string
				allowed      bool
			}{
				{"inherited", prefix + ".perm.0", true},
				{"direct", prefix + ".perm.101", true},
				{"denied", prefix + ".perm.102", false},
			}
			for _, tc := range cases {
				b.Run(tc.name+"/serial", func(b *testing.B) {
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						if err := benchmarkCheck(manager, subjects[i%size], tc.action, tc.allowed); err != nil {
							b.Fatal(err)
						}
					}
					b.StopTimer()
					b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "ops/s")
				})
				b.Run(tc.name+"/parallel", func(b *testing.B) {
					var worker atomic.Uint64
					b.ReportAllocs()
					b.ResetTimer()
					b.RunParallel(func(pb *testing.PB) {
						i := int((worker.Add(1) - 1) % uint64(size))
						for pb.Next() {
							if err := benchmarkCheck(manager, subjects[i], tc.action, tc.allowed); err != nil {
								b.Error(err)
								return
							}
							i = (i + 1) % size
						}
					})
					b.StopTimer()
					b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "ops/s")
				})
			}
			if os.Getenv("PRBAC_BENCH_EXPLAIN") == "1" {
				benchmarkExplain(b, db, subjects[0], prefix+".perm.0")
			}
		})
	}
}

func benchmarkCheck(manager *permission.Manager, subject, action string, want bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	got, err := manager.Can(ctx, subject, action)
	if err != nil {
		return err
	}
	if got != want {
		return fmt.Errorf("unexpected decision: got %t, want %t", got, want)
	}
	return nil
}

func seedBenchmark(b *testing.B, db *sql.DB, size int) string {
	b.Helper()
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		b.Fatal(err)
	}
	prefix := "bench." + hex.EncodeToString(random[:])
	b.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		// The prefix is internally generated and contains no LIKE wildcards.
		if _, err := db.ExecContext(ctx, "DELETE FROM prbac_roles WHERE name LIKE $1", prefix+".role.%"); err != nil {
			b.Error(err)
		}
		if _, err := db.ExecContext(ctx, "DELETE FROM prbac_permissions WHERE name LIKE $1", prefix+".perm.%"); err != nil {
			b.Error(err)
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		b.Fatal(err)
	}
	defer tx.Rollback()
	queries := []string{
		`INSERT INTO prbac_roles(name)
         SELECT $1::text || '.role.' || n::text FROM generate_series(0,19) AS g(n)`,
		`INSERT INTO prbac_permissions(name)
         SELECT $1::text || '.perm.' || n::text FROM generate_series(0,102) AS g(n)`,
		`INSERT INTO prbac_role_permissions(role_id,permission_id)
         SELECT r.id,p.id FROM generate_series(0,19) AS g(n)
         CROSS JOIN generate_series(0,5) AS offsets(k)
         JOIN prbac_roles r ON r.name=$1::text || '.role.' || n::text
         JOIN prbac_permissions p ON p.name=$1::text || '.perm.' ||
         (CASE WHEN k=0 THEN 0 ELSE n*5+k END)::text`,
		`INSERT INTO prbac_user_roles(user_id,role_id)
         SELECT $1::text || '.user.' || n::text,r.id
         FROM generate_series(1,$2::int) AS g(n)
         JOIN prbac_roles r ON r.name=$1::text || '.role.' || ((n-1)%20)::text`,
		`INSERT INTO prbac_user_permissions(user_id,permission_id)
         SELECT $1::text || '.user.' || n::text,p.id
         FROM generate_series(1,$2::int) AS g(n)
         JOIN prbac_permissions p ON p.name=$1::text || '.perm.101'`,
	}
	for i, query := range queries {
		args := []any{prefix}
		if i >= 3 {
			args = append(args, size)
		}
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			b.Fatalf("seed query %d: %v", i+1, err)
		}
	}
	if err := tx.Commit(); err != nil {
		b.Fatal(err)
	}
	for _, table := range []string{"prbac_roles", "prbac_permissions", "prbac_role_permissions", "prbac_user_roles", "prbac_user_permissions"} {
		if _, err := db.ExecContext(ctx, "ANALYZE "+table); err != nil {
			b.Fatal(err)
		}
	}
	return prefix
}

func benchmarkExplain(b *testing.B, db *sql.DB, subject, action string) {
	b.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// Mirrors the effective-permission query from stage 6.
	rows, err := db.QueryContext(ctx, `EXPLAIN (ANALYZE, BUFFERS)
        SELECT EXISTS (SELECT 1 FROM prbac_permissions p WHERE p.name=$2 AND (
          EXISTS (SELECT 1 FROM prbac_user_permissions up WHERE up.user_id=$1 AND up.permission_id=p.id)
          OR EXISTS (SELECT 1 FROM prbac_user_roles ur JOIN prbac_role_permissions rp ON rp.role_id=ur.role_id
                     WHERE ur.user_id=$1 AND rp.permission_id=p.id)))`, subject, action)
	if err != nil {
		b.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			b.Fatal(err)
		}
		b.Log(line)
	}
	if err := rows.Err(); err != nil {
		b.Fatal(err)
	}
}
